// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package ui

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/joestump-agent/a2tea/render"
	"github.com/muncus/a2term/pkg/a2ui"
	a2aclient "github.com/muncus/a2term/pkg/a2a"
	"github.com/muncus/a2term/pkg/agent"
)

// Tab represents one of the main UI screens.
type Tab int

const (
	TabChat Tab = iota
	TabSurfaces
	TabLogs
)

// FocusMode indicates which UI component currently has keyboard focus.
type FocusMode int

const (
	FocusInput FocusMode = iota
	FocusSurface
)

// Model represents the top-level Bubble Tea state for github.com/muncus/a2term.
type Model struct {
	client    agent.Client
	agentURL  string
	cardURL   string
	authToken string
	items     []FeedItem

	activeTab        Tab
	chatViewport     viewport.Model
	surfacesViewport viewport.Model
	logsViewport     viewport.Model
	viewport         viewport.Model // mirror of currently active tab's viewport

	input   textinput.Model
	spinner spinner.Model
	styles  Styles

	width int
	height int
	ready bool

	focusMode           FocusMode
	focusedSurfaceIndex int // Index into items pointing to the focused KindAgentSurface, or -1

	surfaceManager *a2ui.SurfaceManager
	dispatcher     *a2ui.Dispatcher
	surfaceFeedMap map[string]string // surfaceID -> feedItem.ID

	status        string
	authFailed    bool
	isLoading     bool
	isStreaming   bool
	streamingText string
	streamItemID  string

	actionTimeout time.Duration

	history      []string
	historyIndex int
	historyDraft string

	toast      string
	toastTicks int
}

// Config holds initial settings for creating a new Model.
type Config struct {
	Client     agent.Client
	AgentURL   string
	CardURL    string
	AuthToken  string
	Timeout    time.Duration
	InitialErr error
}

// NewModel initializes the Bubble Tea application model.
func NewModel(cfg Config) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#00D7AF"))

	ti := textinput.New()
	ti.Placeholder = "Type a message or /help..."
	ti.Focus()
	ti.Prompt = "❯ "
	tiStyles := textinput.DefaultDarkStyles()
	tiStyles.Focused.Prompt = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00D7AF"))
	ti.SetStyles(tiStyles)

	chatVP := viewport.New()
	chatVP.MouseWheelEnabled = true
	chatVP.MouseWheelDelta = 3
	chatVP.SoftWrap = true

	surfacesVP := viewport.New()
	surfacesVP.MouseWheelEnabled = true
	surfacesVP.MouseWheelDelta = 3
	surfacesVP.SoftWrap = true

	logsVP := viewport.New()
	logsVP.MouseWheelEnabled = true
	logsVP.MouseWheelDelta = 3
	logsVP.SoftWrap = true

	styles := DefaultStyles()

	target := cfg.AgentURL
	if target == "" {
		target = cfg.CardURL
	}

	initialStatus := "Ready"
	var authFailed bool
	var isLoading bool
	if cfg.InitialErr != nil {
		if errors.Is(cfg.InitialErr, agent.ErrAuthFailed) {
			initialStatus = "Auth Failed"
			authFailed = true
		} else {
			initialStatus = "Connection Failed"
		}
	} else if cfg.Client != nil {
		initialStatus = "Connected"
	} else if target != "" {
		initialStatus = "Connecting..."
		isLoading = true
	} else {
		initialStatus = "Disconnected"
	}

	sm := a2ui.NewSurfaceManager()
	disp := a2ui.NewDispatcher(sm, render.WithStyles(a2ui.DefaultTerminalStyles()))

	actionTimeout := cfg.Timeout
	if actionTimeout <= 0 {
		actionTimeout = 2 * time.Minute
	}

	m := Model{
		client:              cfg.Client,
		agentURL:            cfg.AgentURL,
		cardURL:             cfg.CardURL,
		authToken:           cfg.AuthToken,
		actionTimeout:       actionTimeout,
		items:               make([]FeedItem, 0),
		activeTab:           TabChat,
		chatViewport:        chatVP,
		surfacesViewport:    surfacesVP,
		logsViewport:        logsVP,
		viewport:            chatVP,
		input:               ti,
		spinner:             s,
		styles:              styles,
		focusMode:           FocusInput,
		focusedSurfaceIndex: -1,
		surfaceManager:      sm,
		dispatcher:          disp,
		surfaceFeedMap:      make(map[string]string),
		status:              initialStatus,
		authFailed:          authFailed,
		isLoading:           isLoading,
		history:             make([]string, 0),
		historyIndex:        0,
		historyDraft:        "",
	}

	var welcome strings.Builder
	welcome.WriteString("✨ Welcome to github.com/muncus/a2term! Terminal client for A2A agents with A2UI.\n")
	welcome.WriteString("Type a message to chat, or use commands like /help, /clear, /agent <url>, /card <url>.\n")
	welcome.WriteString("When an A2UI card appears, press [Tab] to focus and interact with controls.")

	m.items = append(m.items, NewSystemItem("welcome", welcome.String()))

	if cfg.InitialErr != nil {
		diag := DiagnosticInfo{
			Title:     "Agent Connection Error",
			TargetURL: target,
			Phase:     "Startup Connection / Agent Card Discovery",
			ErrorMsg:  cfg.InitialErr.Error(),
			Tips: []string{
				"Ensure the agent server is running and accessible at the specified URL.",
				"Check if /.well-known/agent-card.json returns valid JSON.",
				"Use '/agent <url>' or '/card <url>' to reconnect once the agent is ready.",
				"Use '/help' to inspect command usage and options.",
			},
		}
		m.items = append(m.items, NewDiagnosticItem("init-err", diag))
	} else if cfg.Client != nil {
		m.items = append(m.items, NewSystemItem("conn-ok", fmt.Sprintf("✅ Connected to %s (%s)", cfg.Client.AgentName(), target)))
	} else if target != "" {
		m.items = append(m.items, NewSystemItem("connecting", fmt.Sprintf("Connecting to %s...", target)))
	} else {
		m.items = append(m.items, NewSystemItem("no-agent", "⚠️ No agent connected. Use '/agent <url>' or '/card <url>' to connect to an A2A agent."))
	}

	return m
}

// Init starts the blinking cursor, spinner, and initiates connection if target is configured.
func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{
		textinput.Blink,
		m.spinner.Tick,
	}
	if m.client == nil && (m.agentURL != "" || m.cardURL != "") {
		target := m.agentURL
		if target == "" {
			target = m.cardURL
		}
		cmds = append(cmds, m.reconnectCmd(a2aclient.ClientOptions{
			AgentURL:  m.agentURL,
			CardURL:   m.cardURL,
			AuthToken: m.authToken,
		}, target))
	}
	return tea.Batch(cmds...)
}

// FindSurfaceIndices returns all indices in items that contain an interactive surface.
func (m *Model) FindSurfaceIndices() []int {
	var indices []int
	for i, item := range m.items {
		if item.Kind == KindAgentSurface && item.Surface != nil {
			indices = append(indices, i)
		}
	}
	return indices
}

// setFocusedSurface sets focus to the surface at the given index in items,
// or returns focus to chat input if index is -1.
func (m *Model) setFocusedSurface(index int) tea.Cmd {
	if index < 0 || index >= len(m.items) || m.items[index].Kind != KindAgentSurface || m.items[index].Surface == nil {
		return m.ReturnFocusToInput()
	}

	var cmds []tea.Cmd
	// Blur previously focused surface if different
	if m.focusedSurfaceIndex >= 0 && m.focusedSurfaceIndex < len(m.items) && m.focusedSurfaceIndex != index && m.items[m.focusedSurfaceIndex].Surface != nil {
		m.items[m.focusedSurfaceIndex].Surface.Blur()
	}

	m.input.Blur()
	m.focusMode = FocusSurface
	m.focusedSurfaceIndex = index
	if cmd := m.items[index].Surface.Focus(); cmd != nil {
		cmds = append(cmds, cmd)
	}
	return tea.Batch(cmds...)
}

// FocusNextSurface moves focus to the next available A2UI surface, or wraps to input.
func (m *Model) FocusNextSurface() tea.Cmd {
	surfaces := m.FindSurfaceIndices()
	if len(surfaces) == 0 {
		return m.ReturnFocusToInput()
	}

	if m.focusMode == FocusInput {
		// Switch to the most recent surface
		return m.setFocusedSurface(surfaces[len(surfaces)-1])
	}

	// Currently on a surface: find next surface or cycle back to input
	for pos, idx := range surfaces {
		if idx == m.focusedSurfaceIndex {
			if pos+1 < len(surfaces) {
				return m.setFocusedSurface(surfaces[pos+1])
			}
			break
		}
	}

	return m.ReturnFocusToInput()
}

// FocusPreviousSurface moves focus to the previous A2UI surface or back to input.
func (m *Model) FocusPreviousSurface() tea.Cmd {
	surfaces := m.FindSurfaceIndices()
	if len(surfaces) == 0 {
		return m.ReturnFocusToInput()
	}

	if m.focusMode == FocusInput {
		return m.setFocusedSurface(surfaces[0])
	}

	for pos, idx := range surfaces {
		if idx == m.focusedSurfaceIndex {
			if pos > 0 {
				return m.setFocusedSurface(surfaces[pos-1])
			}
			break
		}
	}

	return m.ReturnFocusToInput()
}

// ReturnFocusToInput returns keyboard focus back to the text input box.
func (m *Model) ReturnFocusToInput() tea.Cmd {
	if m.focusedSurfaceIndex >= 0 && m.focusedSurfaceIndex < len(m.items) && m.items[m.focusedSurfaceIndex].Surface != nil {
		m.items[m.focusedSurfaceIndex].Surface.Blur()
	}
	m.focusMode = FocusInput
	m.focusedSurfaceIndex = -1
	m.viewport.GotoBottom()
	return m.input.Focus()
}

// IsConnected returns true if the client is connected without errors or auth failures.
func (m *Model) IsConnected() bool {
	if m.client == nil || m.authFailed {
		return false
	}
	if m.status == "Connection Failed" || m.status == "Error" || m.status == "Disconnected" || m.status == "Auth Failed" {
		return false
	}
	return true
}

// AuthFailed returns true if an authorization failure has occurred.
func (m *Model) AuthFailed() bool {
	return m.authFailed || m.status == "Auth Failed"
}

// Layout metrics and sizing defaults
var (
	defaultFooterHeight = 2
	defaultInputHeight  = 3
	minViewportHeight   = 4
	minContentWidth     = 4
	surfaceMarginH      = 8
	surfaceContainerPad = 4
	noticePaddingH      = 6
)

// surfaceInnerWidth computes the available inner width for an A2UI surface inside the surface container box.
// Outer SurfaceContainer width is (totalWidth - 4). The container has 2 cells border + 2 cells padding = 4 cells chrome,
// so inner width available to the surface without wrapping is totalWidth - surfaceMarginH.
func surfaceInnerWidth(totalWidth int) int {
	w := totalWidth - surfaceMarginH
	if w < minContentWidth {
		return minContentWidth
	}
	return w
}

// recalculateLayout adjusts viewport dimensions, input prompt width, and active surface sizes.
func (m *Model) recalculateLayout() {
	if m.width <= 0 || m.height <= 0 {
		return
	}

	headerHeight := lipgloss.Height(m.renderHeader()) + lipgloss.Height(m.renderTabBar())
	chatVpHeight := m.height - headerHeight - defaultFooterHeight - defaultInputHeight
	if chatVpHeight < minViewportHeight {
		chatVpHeight = minViewportHeight
	}

	fullVpHeight := m.height - headerHeight - defaultFooterHeight
	if fullVpHeight < minViewportHeight {
		fullVpHeight = minViewportHeight
	}

	m.chatViewport.SetWidth(m.width)
	m.chatViewport.SetHeight(chatVpHeight)

	m.surfacesViewport.SetWidth(m.width)
	m.surfacesViewport.SetHeight(fullVpHeight)

	m.logsViewport.SetWidth(m.width)
	m.logsViewport.SetHeight(fullVpHeight)

	inpWidth := m.width - noticePaddingH
	if inpWidth < minContentWidth {
		inpWidth = minContentWidth
	}
	m.input.SetWidth(inpWidth)

	surfWidth := surfaceInnerWidth(m.width)
	for _, item := range m.items {
		if item.Surface != nil {
			item.Surface.SetSize(surfWidth, fullVpHeight)
		}
	}

	m.syncActiveViewportMirror()
}

// ActiveTab returns the current active tab.
func (m Model) ActiveTab() Tab {
	return m.activeTab
}

// activeViewport returns a pointer to the viewport for the active tab.
func (m *Model) activeViewport() *viewport.Model {
	switch m.activeTab {
	case TabSurfaces:
		return &m.surfacesViewport
	case TabLogs:
		return &m.logsViewport
	default:
		return &m.chatViewport
	}
}

// syncActiveViewportMirror updates m.viewport to match the active tab's viewport.
func (m *Model) syncActiveViewportMirror() {
	m.viewport = *m.activeViewport()
}

// syncCurrentFromActiveViewport copies the active tab's viewport into m.viewport.
func (m *Model) syncCurrentFromActiveViewport() {
	m.viewport = *m.activeViewport()
}

// syncActiveViewportFromCurrent copies m.viewport into the active tab's viewport.
func (m *Model) syncActiveViewportFromCurrent() {
	switch m.activeTab {
	case TabSurfaces:
		m.surfacesViewport = m.viewport
	case TabLogs:
		m.logsViewport = m.viewport
	default:
		m.chatViewport = m.viewport
	}
}

// SetActiveTab switches the active tab and manages focus and viewports.
func (m *Model) SetActiveTab(tab Tab) tea.Cmd {
	if tab < TabChat || tab > TabLogs {
		return nil
	}
	m.syncActiveViewportFromCurrent()
	m.activeTab = tab
	m.syncCurrentFromActiveViewport()

	var cmds []tea.Cmd
	switch tab {
	case TabChat:
		cmds = append(cmds, m.ReturnFocusToInput())
	case TabSurfaces:
		m.input.Blur()
		surfaces := m.FindSurfaceIndices()
		if len(surfaces) > 0 {
			if m.focusedSurfaceIndex < 0 {
				m.focusedSurfaceIndex = surfaces[len(surfaces)-1]
			}
			cmd := m.setFocusedSurface(m.focusedSurfaceIndex)
			if cmd != nil {
				cmds = append(cmds, cmd)
			}
		}
	case TabLogs:
		m.input.Blur()
		if m.focusedSurfaceIndex >= 0 && m.focusedSurfaceIndex < len(m.items) && m.items[m.focusedSurfaceIndex].Surface != nil {
			m.items[m.focusedSurfaceIndex].Surface.Blur()
		}
	}

	m.updateViewportContent()
	return tea.Batch(cmds...)
}

// NextTab cycles to the next tab.
func (m *Model) NextTab() tea.Cmd {
	next := (m.activeTab + 1) % 3
	return m.SetActiveTab(next)
}

// PrevTab cycles to the previous tab.
func (m *Model) PrevTab() tea.Cmd {
	prev := (m.activeTab + 2) % 3
	return m.SetActiveTab(prev)
}

const maxHistorySize = 500

// RecordHistory adds a command/prompt to history, avoiding duplicate consecutive entries.
func (m *Model) RecordHistory(val string) {
	val = strings.TrimSpace(val)
	if val == "" {
		return
	}
	if len(m.history) == 0 || m.history[len(m.history)-1] != val {
		m.history = append(m.history, val)
		if len(m.history) > maxHistorySize {
			m.history = m.history[len(m.history)-maxHistorySize:]
		}
	}
	m.historyIndex = len(m.history)
	m.historyDraft = ""
}

// HistoryPrev moves back to the previous item in prompt history.
// Returns true if history was navigated or already at the earliest item.
func (m *Model) HistoryPrev() bool {
	if len(m.history) == 0 {
		return false
	}
	if m.historyIndex == len(m.history) {
		m.historyDraft = m.input.Value()
	}
	if m.historyIndex > 0 {
		m.historyIndex--
		m.input.SetValue(m.history[m.historyIndex])
		m.input.CursorEnd()
		return true
	}
	m.input.SetValue(m.history[0])
	m.input.CursorEnd()
	return true
}

// HistoryNext moves forward to the next item in prompt history or restores the draft.
// Returns true if history was navigated forward.
func (m *Model) HistoryNext() bool {
	if len(m.history) == 0 {
		return false
	}
	if m.historyIndex < len(m.history) {
		m.historyIndex++
		if m.historyIndex == len(m.history) {
			m.input.SetValue(m.historyDraft)
			m.historyDraft = ""
			m.input.CursorEnd()
		} else {
			m.input.SetValue(m.history[m.historyIndex])
			m.input.CursorEnd()
		}
		return true
	}
	return false
}





