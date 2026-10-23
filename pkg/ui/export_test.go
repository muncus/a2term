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
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/a2aproject/a2a-go/v2/a2a"
)

// Export internal messages and inspectors for testing in ui_test package

// NewAgentResponseMsgForTest creates an agentResponseMsg for tests.
func NewAgentResponseMsgForTest(text string) tea.Msg {
	return agentResponseMsg{parts: []*a2a.Part{a2a.NewTextPart(text)}}
}

// NewAgentResponsePartsMsgForTest creates an agentResponseMsg with parts for tests.
func NewAgentResponsePartsMsgForTest(parts []*a2a.Part) tea.Msg {
	return agentResponseMsg{parts: parts}
}

// NewAgentStreamChunkMsgForTest creates an agentStreamChunkMsg for tests.
func NewAgentStreamChunkMsgForTest(chunk string, isFinal bool) tea.Msg {
	return agentStreamChunkMsg{chunk: chunk, isFinal: isFinal}
}

// ViewportYOffset returns the vertical scroll offset of the viewport.
func (m Model) ViewportYOffset() int {
	return m.viewport.YOffset()
}

// ViewportScrollPercent returns the scroll percentage of the viewport.
func (m Model) ViewportScrollPercent() float64 {
	return m.viewport.ScrollPercent()
}

// ViewportAtBottom returns true if the viewport is scrolled to the bottom.
func (m Model) ViewportAtBottom() bool {
	return m.viewport.AtBottom()
}

// ViewportAtTop returns true if the viewport is scrolled to the top.
func (m Model) ViewportAtTop() bool {
	return m.viewport.AtTop()
}

// FocusedSurfaceIndex returns the index of the focused surface or -1.
func (m Model) FocusedSurfaceIndex() int {
	return m.focusedSurfaceIndex
}

// FocusMode returns the current focus mode.
func (m Model) FocusMode() FocusMode {
	return m.focusMode
}

// EnsureLineRangeVisibleForTest runs ensureLineRangeVisible for testing.
func (m *Model) EnsureLineRangeVisibleForTest(startLine, endLine int) {
	m.ensureLineRangeVisible(startLine, endLine)
}

// AuthToken returns the model's configured auth token for testing.
func (m Model) AuthToken() string {
	return m.authToken
}

// Items returns the list of feed items for testing.
func (m Model) Items() []FeedItem {
	return m.items
}

// ChatViewportYOffset returns the YOffset of the chat viewport.
func (m Model) ChatViewportYOffset() int {
	return m.chatViewport.YOffset()
}

// SurfacesViewportYOffset returns the YOffset of the surfaces viewport.
func (m Model) SurfacesViewportYOffset() int {
	return m.surfacesViewport.YOffset()
}

// LogsViewportYOffset returns the YOffset of the logs viewport.
func (m Model) LogsViewportYOffset() int {
	return m.logsViewport.YOffset()
}

// LogsViewportContentForTest returns the rendered content of the logs viewport.
func (m Model) LogsViewportContentForTest() string {
	return m.logsViewport.View()
}

// ChatViewportContentForTest returns the rendered content of the chat viewport.
func (m Model) ChatViewportContentForTest() string {
	return m.chatViewport.View()
}

// SetOpenBrowserFuncForTest overrides openBrowserFunc for testing and returns a cleanup func.
func SetOpenBrowserFuncForTest(fn func(string) error) func() {
	orig := openBrowserFunc
	openBrowserFunc = fn
	return func() {
		openBrowserFunc = orig
	}
}

// RenderHeaderForTest returns the rendered header string for testing.
func (m *Model) RenderHeaderForTest() string {
	return m.renderHeader()
}

// RenderFooterForTest returns the rendered footer string for testing.
func (m *Model) RenderFooterForTest() string {
	return m.renderFooter()
}

// RenderInputForTest returns the rendered input string for testing.
func (m *Model) RenderInputForTest() string {
	return m.renderInput()
}

// ViewportHeightForTest returns the viewport height.
func (m *Model) ViewportHeightForTest() int {
	return m.viewport.Height()
}

// ViewportYOffsetForTest returns the viewport YOffset.
func (m *Model) ViewportYOffsetForTest() int {
	return m.viewport.YOffset()
}

// ItemsForTest returns items.
func (m *Model) ItemsForTest() []FeedItem {
	return m.items
}

// RenderFeedItemForTest returns rendered feed item.
func (m *Model) RenderFeedItemForTest(i int, item FeedItem) string {
	return m.renderChatFeedItem(i, item)
}

// Status returns the current status string for testing.
func (m Model) Status() string {
	return m.status
}

// IsLoading returns the loading state for testing.
func (m Model) IsLoading() bool {
	return m.isLoading
}

// ActionTimeoutForTest returns the configured action timeout.
func (m Model) ActionTimeoutForTest() time.Duration {
	return m.actionTimeout
}

// History returns a copy of history for testing.
func (m Model) History() []string {
	h := make([]string, len(m.history))
	copy(h, m.history)
	return h
}

// HistoryIndex returns the current historyIndex for testing.
func (m Model) HistoryIndex() int {
	return m.historyIndex
}

// HistoryDraft returns the current historyDraft for testing.
func (m Model) HistoryDraft() string {
	return m.historyDraft
}

// InputValue returns the current input value for testing.
func (m Model) InputValue() string {
	return m.input.Value()
}

// SetInputValueForTest sets the input value and moves cursor to end for testing.
func (m *Model) SetInputValueForTest(s string) {
	m.input.SetValue(s)
	m.input.CursorEnd()
}

// SetInputCursorForTest sets the cursor position in input for testing.
func (m *Model) SetInputCursorForTest(pos int) {
	m.input.SetCursor(pos)
}
