package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/image"
	"github.com/moby/moby/client"
)

type DockerSection int
type DockerView int

const (
	DockerImagesSection DockerSection = iota
	DockerContainersSection
)

const (
	MainView DockerView = iota
	ImageDetailView
	ContainerDetailView
)

type DockerModel struct {
	dockerClient             *client.Client
	containers               []container.Summary
	images                   []image.Summary
	activeSection            DockerSection
	currentView              DockerView
	selectedIndex            int
	containerViewport        viewport.Model
	imageViewport            viewport.Model
	detailViewport           viewport.Model
	ready                    bool
	width                    int
	height                   int
	err                      error
	statusMsg                string
	loading                  bool
	lastUpdate               time.Time
	selectedImageDetails     *ImageDetails
	selectedContainerDetails *ContainerDetails
}

// ImageDetails holds detailed information about a Docker image
type ImageDetails struct {
	ID           string
	RepoTags     []string
	Size         int64
	Created      time.Time
	Author       string
	Config       *container.Config
	Architecture string
	OS           string
	Layers       []string
	Labels       map[string]string
	Ports        []string
}

// ContainerDetails holds detailed information about a Docker container
type ContainerDetails struct {
	ID       string
	Name     string
	Image    string
	State    string
	Status   string
	Created  time.Time
	Ports    []string
	Mounts   []string
	Networks map[string]interface{}
	Config   *container.Config
	Uptime   string
}

// Messages
type dockerDataMsg struct {
	containers []container.Summary
	images     []image.Summary
	err        error
}

type imageDetailMsg struct {
	details *ImageDetails
	err     error
}

type containerDetailMsg struct {
	details *ContainerDetails
	err     error
}

type dockerStatusMsg string
type dockerErrorMsg error

func NewDockerModel() (DockerModel, error) {
	// On macOS, Docker Desktop uses ~/.docker/run/docker.sock
	// Set DOCKER_HOST if not already set
	if os.Getenv("DOCKER_HOST") == "" {
		homeDir, err := os.UserHomeDir()
		if err == nil {
			macDockerSock := filepath.Join(homeDir, ".docker", "run", "docker.sock")
			if _, err := os.Stat(macDockerSock); err == nil {
				os.Setenv("DOCKER_HOST", "unix://"+macDockerSock)
			}
		}
	}

	// Try to create client with default settings
	cli, err := client.NewClientWithOpts(
		client.FromEnv,
		client.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return DockerModel{}, fmt.Errorf("failed to connect to Docker: %w", err)
	}

	// Test the connection
	ctx := context.Background()
	_, err = cli.Ping(ctx)
	if err != nil {
		return DockerModel{}, fmt.Errorf("ocker daemon not responding: %w", err)
	}

	return DockerModel{
		dockerClient:      cli,
		activeSection:     DockerContainersSection,
		currentView:       MainView,
		selectedIndex:     0,
		containerViewport: viewport.New(100, 15),
		imageViewport:     viewport.New(100, 15),
		detailViewport:    viewport.New(80, 40),
		ready:             false,
		loading:           true,
	}, nil
}

func (m DockerModel) Init() tea.Cmd {
	return tea.Batch(
		m.fetchDockerData(),
		m.tickCmd(),
	)
}

func (m DockerModel) fetchDockerData() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()

		containers, err := m.dockerClient.ContainerList(ctx, client.ContainerListOptions{All: true})
		if err != nil {
			return dockerErrorMsg(err)
		}

		images, err := m.dockerClient.ImageList(ctx, client.ImageListOptions{})
		if err != nil {
			return dockerErrorMsg(err)
		}

		return dockerDataMsg{
			containers: containers,
			images:     images,
		}
	}
}

func (m DockerModel) tickCmd() tea.Cmd {
	return tea.Tick(time.Second*5, func(t time.Time) tea.Msg {
		return m.fetchDockerData()()
	})
}

func (m DockerModel) fetchImageDetails(imageID string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()

		// Try to find the image summary from cached list
		var found *image.Summary
		for _, img := range m.images {
			if img.ID == imageID {
				tmp := img
				found = &tmp
				break
			}
		}

		// If not found in cache, fetch a fresh list
		if found == nil {
			imgs, err := m.dockerClient.ImageList(ctx, client.ImageListOptions{})
			if err != nil {
				return imageDetailMsg{err: err}
			}
			for _, img := range imgs {
				if img.ID == imageID {
					tmp := img
					found = &tmp
					break
				}
			}
		}

		if found == nil {
			return imageDetailMsg{err: fmt.Errorf("image not found: %s", imageID)}
		}

		// Get image history to list layers
		history, err := m.dockerClient.ImageHistory(ctx, imageID)
		var layers []string
		if err == nil {
			for _, h := range history {
				if h.ID != "<missing>" && h.ID != "" {
					if len(h.ID) >= 12 {
						layers = append(layers, h.ID[:12])
					} else {
						layers = append(layers, h.ID)
					}
				}
			}
		}

		details := &ImageDetails{
			ID:           found.ID,
			RepoTags:     found.RepoTags,
			Size:         found.Size,
			Created:      time.Unix(found.Created, 0),
			Author:       "",
			Config:       nil,
			Architecture: "",
			OS:           "",
			Layers:       layers,
			Labels:       found.Labels,
			Ports:        []string{},
		}

		return imageDetailMsg{details: details}
	}
}

func (m DockerModel) fetchContainerDetails(containerID string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()

		// Get detailed container information
		inspect, err := m.dockerClient.ContainerInspect(ctx, containerID)
		if err != nil {
			return containerDetailMsg{err: err}
		}

		// Extract port mappings
		var ports []string
		if inspect.NetworkSettings != nil && inspect.NetworkSettings.Ports != nil {
			for containerPort, hostBindings := range inspect.NetworkSettings.Ports {
				portStr := fmt.Sprintf("%s", containerPort)
				if len(hostBindings) > 0 {
					for _, binding := range hostBindings {
						ports = append(ports, fmt.Sprintf("%s:%s->%s", binding.HostIP, binding.HostPort, portStr))
					}
				} else {
					ports = append(ports, portStr)
				}
			}
		}

		// Extract mount points
		var mounts []string
		for _, mount := range inspect.Mounts {
			mounts = append(mounts, fmt.Sprintf("%s:%s (%s)", mount.Source, mount.Destination, mount.Type))
		}

		// Calculate uptime
		var uptime string
		if inspect.State != nil && inspect.State.StartedAt != "" {
			startTime, err := time.Parse(time.RFC3339Nano, inspect.State.StartedAt)
			if err == nil && inspect.State.Running {
				uptime = time.Since(startTime).Round(time.Second).String()
			}
		}

		// Parse created time
		createdTime, _ := time.Parse(time.RFC3339Nano, inspect.Created)

		// Convert networks to interface map
		networks := make(map[string]interface{})
		for name, settings := range inspect.NetworkSettings.Networks {
			networks[name] = settings
		}

		details := &ContainerDetails{
			ID:       inspect.ID,
			Name:     inspect.Name,
			Image:    inspect.Config.Image,
			State:    inspect.State.Status,
			Status:   inspect.State.Status,
			Created:  createdTime,
			Ports:    ports,
			Mounts:   mounts,
			Networks: networks,
			Config:   inspect.Config,
			Uptime:   uptime,
		}

		return containerDetailMsg{details: details}
	}
}

func (m DockerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Resize or create viewports to fit terminal dimensions
		// Calculate content height for main views
		contentHeight := msg.Height - 12
		if contentHeight < 10 {
			contentHeight = 10
		}

		// Always resize viewports to match terminal size
		m.containerViewport = viewport.New(msg.Width-10, contentHeight)
		m.imageViewport = viewport.New(msg.Width-10, contentHeight)
		m.detailViewport = viewport.New(msg.Width-4, msg.Height)
		m.containerViewport.YPosition = 0
		m.imageViewport.YPosition = 0
		m.detailViewport.YPosition = 0
		m.ready = true

		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, func() tea.Msg { return SwitchViewMsg{View: MainMenuView} }

		case "esc":
			// Go back to main view if in detail view
			if m.currentView != MainView {
				m.currentView = MainView
				m.selectedImageDetails = nil
				m.selectedContainerDetails = nil
				return m, nil
			}
			return m, func() tea.Msg { return SwitchViewMsg{View: MainMenuView} }

		case "tab", "right":
			if m.currentView == MainView {
				// Switch between sections
				if m.activeSection == DockerContainersSection {
					m.activeSection = DockerImagesSection
				} else {
					m.activeSection = DockerContainersSection
				}
				m.selectedIndex = 0
			}
			return m, nil

		case "shift+tab", "left":
			if m.currentView == MainView {
				if m.activeSection == DockerImagesSection {
					m.activeSection = DockerContainersSection
				} else {
					m.activeSection = DockerImagesSection
				}
				m.selectedIndex = 0
			}
			return m, nil

		case "up", "k":
			if m.currentView == MainView {
				if m.selectedIndex > 0 {
					m.selectedIndex--
				}
				// Scroll the active viewport
				if m.activeSection == DockerContainersSection {
					m.containerViewport.LineUp(1)
				} else {
					m.imageViewport.LineUp(1)
				}
			} else {
				// Scroll detail view
				m.detailViewport.LineUp(1)
			}
			return m, nil

		case "down", "j":
			if m.currentView == MainView {
				maxIndex := m.getMaxIndex()
				if m.selectedIndex < maxIndex {
					m.selectedIndex++
				}
				// Scroll the active viewport
				if m.activeSection == DockerContainersSection {
					m.containerViewport.LineDown(1)
				} else {
					m.imageViewport.LineDown(1)
				}
			} else {
				// Scroll detail view
				m.detailViewport.LineDown(1)
			}
			return m, nil

		case "i":
			// Open detail view for images or containers with 'i'
			if m.currentView == MainView {
				if m.activeSection == DockerImagesSection && len(m.images) > 0 {
					return m, m.fetchImageDetails(m.images[m.selectedIndex].ID)
				}
				if m.activeSection == DockerContainersSection && len(m.containers) > 0 {
					cnt := m.containers[m.selectedIndex]
					// Only open details for running containers
					if cnt.State == "running" {
						return m, m.fetchContainerDetails(cnt.ID)
					}
					m.statusMsg = "Select a running container to view details (press 'r' to refresh)"
					return m, nil
				}
			}
			return m, nil

		case "c":
			// Open container detail view
			if m.currentView == MainView && m.activeSection == DockerContainersSection && len(m.containers) > 0 {
				return m, m.fetchContainerDetails(m.containers[m.selectedIndex].ID)
			}
			return m, nil

		case "enter", "s":
			// Start/Stop container (only in main view)
			if m.currentView == MainView {
				return m, m.handleStartStop()
			}
			return m, nil

		case "d":
			// Delete container or image (only in main view)
			if m.currentView == MainView {
				return m, m.handleDelete()
			}
			return m, nil

		case "r":
			// Refresh data
			if m.currentView == MainView {
				m.statusMsg = "Refreshing..."
				m.loading = true
				return m, m.fetchDockerData()
			}
			return m, nil
		}

	case dockerDataMsg:
		m.containers = msg.containers
		m.images = msg.images
		m.loading = false
		m.lastUpdate = time.Now()
		if m.err == nil && m.statusMsg == "Refreshing..." {
			m.statusMsg = "Data refreshed"
		}
		return m, m.tickCmd()

	case dockerStatusMsg:
		m.statusMsg = string(msg)
		m.loading = true
		return m, m.fetchDockerData()

	case dockerErrorMsg:
		m.err = msg
		m.loading = false
		return m, nil

	case imageDetailMsg:
		if msg.err != nil {
			m.statusMsg = fmt.Sprintf("Error fetching image details: %v", msg.err)
		} else {
			m.selectedImageDetails = msg.details
			m.currentView = ImageDetailView
			m.detailViewport.SetContent(m.renderImageDetails())
		}
		return m, nil

	case containerDetailMsg:
		if msg.err != nil {
			m.statusMsg = fmt.Sprintf("Error fetching container details: %v", msg.err)
		} else {
			m.selectedContainerDetails = msg.details
			m.currentView = ContainerDetailView
			m.detailViewport.SetContent(m.renderContainerDetails())
		}
		return m, nil
	}

	return m, nil
}

func (m DockerModel) Reset() (DockerModel, error) {
	return NewDockerModel()
}

func (m DockerModel) getMaxIndex() int {
	if m.activeSection == DockerContainersSection {
		return max(0, len(m.containers)-1)
	}
	return max(0, len(m.images)-1)
}

func (m DockerModel) handleStartStop() tea.Cmd {
	if m.activeSection == DockerContainersSection && len(m.containers) > 0 {
		cnt := m.containers[m.selectedIndex]
		ctx := context.Background()

		if cnt.State == "running" {
			// Stop container
			return func() tea.Msg {
				timeout := 10
				stopOpts := client.ContainerStopOptions{Timeout: &timeout}
				err := m.dockerClient.ContainerStop(ctx, cnt.ID, stopOpts)
				if err != nil {
					return dockerStatusMsg(fmt.Sprintf("Error stopping container: %v", err))
				}
				return dockerStatusMsg(fmt.Sprintf("Stopped: %s", cnt.Names[0]))
			}
		} else {
			// Start container
			return func() tea.Msg {
				startOpts := client.ContainerStartOptions{}
				err := m.dockerClient.ContainerStart(ctx, cnt.ID, startOpts)
				if err != nil {
					return dockerStatusMsg(fmt.Sprintf("Error starting container: %v", err))
				}
				return dockerStatusMsg(fmt.Sprintf("Started: %s", cnt.Names[0]))
			}
		}
	}
	return nil
}

func (m DockerModel) handleDelete() tea.Cmd {
	ctx := context.Background()

	if m.activeSection == DockerContainersSection && len(m.containers) > 0 {
		cnt := m.containers[m.selectedIndex]
		return func() tea.Msg {
			removeOpts := client.ContainerRemoveOptions{Force: true}
			err := m.dockerClient.ContainerRemove(ctx, cnt.ID, removeOpts)
			if err != nil {
				return dockerStatusMsg(fmt.Sprintf("Error removing container: %v", err))
			}
			return dockerStatusMsg(fmt.Sprintf("Removed: %s", cnt.Names[0]))
		}
	} else if m.activeSection == DockerImagesSection && len(m.images) > 0 {
		img := m.images[m.selectedIndex]
		return func() tea.Msg {
			removeOpts := client.ImageRemoveOptions{Force: true}
			_, err := m.dockerClient.ImageRemove(ctx, img.ID, removeOpts)
			if err != nil {
				return dockerStatusMsg(fmt.Sprintf("Error removing image: %v", err))
			}
			tag := "none"
			if len(img.RepoTags) > 0 {
				tag = img.RepoTags[0]
			}
			return dockerStatusMsg(fmt.Sprintf("Removed image: %s", tag))
		}
	}
	return nil
}

func (m DockerModel) View() string {
	if m.err != nil {
		return errorStyle.Render(fmt.Sprintf("❌ Docker Error: %v\n\nPress 'q' to quit", m.err))
	}

	switch m.currentView {
	case ImageDetailView:
		return m.renderImageDetailView()
	case ContainerDetailView:
		return m.renderContainerDetailView()
	default:
		return m.renderMainView()
	}
}

func (m DockerModel) renderMainView() string {
	var s strings.Builder

	// Header
	header := headerStyle.Render("🐳 DOCKER DASHBOARD")
	s.WriteString(header + "\n\n")

	// Top Status Panel
	statusPanel := m.renderStatusPanel()
	s.WriteString(statusPanel + "\n\n")

	// Tab indicators
	tabs := m.renderTabs()
	s.WriteString(tabs + "\n\n")

	// Main content - containers or images
	if m.activeSection == DockerContainersSection {
		s.WriteString(m.renderContainers())
	} else {
		s.WriteString(m.renderImages())
	}

	// Status message
	if m.statusMsg != "" {
		s.WriteString("\n" + successStyle.Render("ℹ️  "+m.statusMsg))
	}

	// Help text
	help := helpStyle.Render(
		"↑/↓: Navigate • Tab: Switch Section • Enter: Start/Stop • d: Delete • i: Image Details • c: Container Details • r: Refresh • q: Quit",
	)
	s.WriteString("\n\n" + help)

	return docStyle.Render(s.String())
}

func (m DockerModel) renderStatusPanel() string {
	runningCount := 0
	stoppedCount := 0
	for _, c := range m.containers {
		if c.State == "running" {
			runningCount++
		} else {
			stoppedCount++
		}
	}

	status := fmt.Sprintf(
		"Running: %s | Stopped: %s | Total Containers: %s | Images: %s",
		successStyle.Render(fmt.Sprintf("%d", runningCount)),
		warningStyle.Render(fmt.Sprintf("%d", stoppedCount)),
		metricValueStyle.Render(fmt.Sprintf("%d", len(m.containers))),
		metricValueStyle.Render(fmt.Sprintf("%d", len(m.images))),
	)

	lastUpdate := ""
	if !m.lastUpdate.IsZero() {
		lastUpdate = metricLabelStyle.Render(fmt.Sprintf("Last update: %s", m.lastUpdate.Format("15:04:05")))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, status, lastUpdate)
	return boxStyle.Width(m.width - 4).Render(content)
}

func (m DockerModel) renderTabs() string {
	containerTab := fmt.Sprintf("Containers (%d)", len(m.containers))
	imageTab := fmt.Sprintf("Images (%d)", len(m.images))

	if m.activeSection == DockerContainersSection {
		containerTab = activeBoxStyle.Width(25).Render(containerTab)
		imageTab = boxStyle.Width(25).Render(imageTab)
	} else {
		containerTab = boxStyle.Width(25).Render(containerTab)
		imageTab = activeBoxStyle.Width(25).Render(imageTab)
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, containerTab, imageTab)
}

func (m DockerModel) renderContainers() string {
	if len(m.containers) == 0 {
		return boxStyle.Width(m.width - 4).Render("No containers found")
	}

	// Build all container items
	var items []string
	for i, cnt := range m.containers {
		name := strings.TrimPrefix(cnt.Names[0], "/")
		status := cnt.State
		imageName := cnt.Image

		statusStyle := successStyle
		statusIcon := "●"
		if status != "running" {
			statusStyle = warningStyle
			statusIcon = "○"
		}

		line := fmt.Sprintf("%-3s %-30s %s %-35s",
			statusIcon,
			truncate(name, 30),
			statusStyle.Render(fmt.Sprintf("%-10s", status)),
			metricLabelStyle.Render(truncate(imageName, 35)),
		)

		if i == m.selectedIndex {
			line = "▶ " + line
		} else {
			line = "  " + line
		}

		items = append(items, line)
	}

	// Set content to viewport and render
	content := strings.Join(items, "\n")
	m.containerViewport.SetContent(content)

	return boxStyle.Width(m.width - 4).Height(m.height - 10).Render(m.containerViewport.View())
}

func (m DockerModel) renderImages() string {
	if len(m.images) == 0 {
		return boxStyle.Width(m.width - 4).Render("No images found")
	}

	// Build all image items
	var items []string
	for i, img := range m.images {
		tag := "none"
		if len(img.RepoTags) > 0 {
			tag = img.RepoTags[0]
		}

		size := fmt.Sprintf("%.2f MB", float64(img.Size)/1024/1024)
		id := img.ID[7:19] // Short ID
		created := time.Unix(img.Created, 0).Format("Jan 2, 2006")

		line := fmt.Sprintf("%-50s %s %s %s",
			truncate(tag, 50),
			metricValueStyle.Render(fmt.Sprintf("%10s", size)),
			metricLabelStyle.Render(fmt.Sprintf("%-12s", id)),
			metricLabelStyle.Render(created),
		)

		if i == m.selectedIndex {
			line = "▶ " + line
		} else {
			line = "  " + line
		}

		items = append(items, line)
	}

	// Set content to viewport and render
	content := strings.Join(items, "\n")
	m.imageViewport.SetContent(content)

	return boxStyle.Width(m.width - 4).Height(m.height - 10).Render(m.imageViewport.View())
}

// Helper to truncate long strings
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// Helper to get min of two ints
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (m DockerModel) renderImageDetailView() string {
	if m.selectedImageDetails == nil {
		return "Loading image details..."
	}

	return m.detailViewport.View()
}

func (m DockerModel) renderContainerDetailView() string {
	if m.selectedContainerDetails == nil {
		return "Loading container details..."
	}

	return m.detailViewport.View()
}

func (m DockerModel) renderImageDetails() string {
	if m.selectedImageDetails == nil {
		return "No image details available"
	}

	details := m.selectedImageDetails
	var s strings.Builder

	// Header
	header := headerStyle.Render("🖼️  IMAGE DETAILS")
	s.WriteString(header + "\n\n")

	// Basic Information
	s.WriteString(boxStyle.Width(m.width - 4).Render(lipgloss.JoinVertical(lipgloss.Left,
		fmt.Sprintf("ID: %s", metricValueStyle.Render(details.ID[:12])),
		fmt.Sprintf("Tags: %s", metricValueStyle.Render(strings.Join(details.RepoTags, ", "))),
		fmt.Sprintf("Size: %s", metricValueStyle.Render(fmt.Sprintf("%.2f MB", float64(details.Size)/1024/1024))),
		fmt.Sprintf("Created: %s", metricValueStyle.Render(details.Created.Format("Jan 2, 2006 15:04:05"))),
		fmt.Sprintf("Architecture: %s", metricValueStyle.Render(details.Architecture)),
		fmt.Sprintf("OS: %s", metricValueStyle.Render(details.OS)),
	)))

	s.WriteString("\n\n")

	// Author and Labels
	if details.Author != "" {
		s.WriteString(boxStyle.Width(m.width - 4).Render(fmt.Sprintf("Author: %s", metricValueStyle.Render(details.Author))))
		s.WriteString("\n\n")
	}

	// Exposed Ports
	if len(details.Ports) > 0 {
		s.WriteString(boxStyle.Width(m.width - 4).Render(lipgloss.JoinVertical(lipgloss.Left,
			"Exposed Ports:",
			strings.Join(details.Ports, ", "),
		)))
		s.WriteString("\n\n")
	}

	// Labels
	if len(details.Labels) > 0 {
		var labelLines []string
		labelLines = append(labelLines, "Labels:")
		for key, value := range details.Labels {
			labelLines = append(labelLines, fmt.Sprintf("  %s: %s", key, truncate(value, 50)))
		}
		s.WriteString(boxStyle.Width(m.width - 4).Render(strings.Join(labelLines, "\n")))
		s.WriteString("\n\n")
	}

	// Layers
	if len(details.Layers) > 0 {
		var layerLines []string
		layerLines = append(layerLines, fmt.Sprintf("Layers (%d):", len(details.Layers)))
		for i, layer := range details.Layers {
			if i < 10 { // Show only first 10 layers
				layerLines = append(layerLines, fmt.Sprintf("  %s", layer))
			}
		}
		if len(details.Layers) > 10 {
			layerLines = append(layerLines, fmt.Sprintf("  ... and %d more layers", len(details.Layers)-10))
		}
		s.WriteString(boxStyle.Width(m.width - 4).Render(strings.Join(layerLines, "\n")))
		s.WriteString("\n\n")
	}

	// Help text
	help := helpStyle.Render("↑/↓: Scroll • ESC: Back to main view • q: Quit")
	s.WriteString(help)

	return docStyle.Render(s.String())
}

func (m DockerModel) renderContainerDetails() string {
	if m.selectedContainerDetails == nil {
		return "No container details available"
	}

	details := m.selectedContainerDetails
	var s strings.Builder

	detailBoxStyle := lipgloss.NewStyle().Padding(1)

	// Header
	header := headerStyle.Render("📦 CONTAINER DETAILS")
	s.WriteString(header + "\n\n")

	columnWidth := (m.width - 4) / 3

	// Basic Information
	basicBox := detailBoxStyle.Width(columnWidth).Render(lipgloss.JoinVertical(lipgloss.Left,
		fmt.Sprintf("ID: %s", metricValueStyle.Render(details.ID[:12])),
		fmt.Sprintf("Name: %s", metricValueStyle.Render(details.Name)),
		fmt.Sprintf("Image: %s", metricValueStyle.Render(details.Image)),
		fmt.Sprintf("State: %s", metricValueStyle.Render(details.State)),
		fmt.Sprintf("Status: %s", metricValueStyle.Render(details.Status)),
		fmt.Sprintf("Created: %s", metricValueStyle.Render(details.Created.Format("Jan 2, 2006 15:04:05"))),
	))

	uptimeBox := ""
	if details.Uptime != "" {
		uptimeBox = detailBoxStyle.Width(columnWidth).Render(fmt.Sprintf("Uptime: %s", successStyle.Render(details.Uptime)))
	}

	portsBox := ""
	if len(details.Ports) > 0 {
		var portLines []string
		portLines = append(portLines, "Port Mappings:")
		for _, port := range details.Ports {
			portLines = append(portLines, fmt.Sprintf("  %s", port))
		}
		portsBox = detailBoxStyle.Width(columnWidth).Render(strings.Join(portLines, "\n"))
	}

	s.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, basicBox, uptimeBox, portsBox))
	s.WriteString("\n")

	// Mount Points
	if len(details.Mounts) > 0 {
		var mountLines []string
		mountLines = append(mountLines, "Mounts:")
		for _, mount := range details.Mounts {
			mountLines = append(mountLines, fmt.Sprintf("  %s", truncate(mount, 70)))
		}
		s.WriteString(detailBoxStyle.Width(m.width - 4).Render(strings.Join(mountLines, "\n")))
		s.WriteString("\n")
	}

	// Networks
	if len(details.Networks) > 0 {
		var networkLines []string
		networkLines = append(networkLines, "Networks:")
		for networkName := range details.Networks {
			networkLines = append(networkLines, fmt.Sprintf("  %s", networkName))
		}
		s.WriteString(detailBoxStyle.Width(m.width - 4).Render(strings.Join(networkLines, "\n")))
		s.WriteString("\n")
	}

	// Environment Variables (if any)
	if details.Config != nil && len(details.Config.Env) > 0 {
		var envLines []string
		envLines = append(envLines, "Environment Variables:")
		for i, env := range details.Config.Env {
			if i < 10 { // Show only first 10 env vars
				envLines = append(envLines, fmt.Sprintf("  %s", truncate(env, 70)))
			}
		}
		if len(details.Config.Env) > 10 {
			envLines = append(envLines, fmt.Sprintf("  ... and %d more variables", len(details.Config.Env)-10))
		}
		s.WriteString(detailBoxStyle.Width(m.width - 4).Render(strings.Join(envLines, "\n")))
		s.WriteString("\n")
	}

	// Help text
	help := helpStyle.Render("↑/↓: Scroll • ESC: Back to main view • q: Quit")
	s.WriteString(help)

	return docStyle.Render(s.String())
}

var (
	errorStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FF0000")).
		Bold(true)
)
