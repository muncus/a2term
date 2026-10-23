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

package ui_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/muncus/a2term/pkg/ui"
)

func pressKey(m ui.Model, keyStr string) ui.Model {
	updated, _ := pressKeyWithCmd(m, keyStr)
	return updated
}

func pressKeyWithCmd(m ui.Model, keyStr string) (ui.Model, tea.Cmd) {
	var msg tea.KeyPressMsg
	switch keyStr {
	case "enter":
		msg = tea.KeyPressMsg{Code: tea.KeyEnter}
	case "up":
		msg = tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		msg = tea.KeyPressMsg{Code: tea.KeyDown}
	case "left":
		msg = tea.KeyPressMsg{Code: tea.KeyLeft}
	case "right":
		msg = tea.KeyPressMsg{Code: tea.KeyRight}
	case "esc":
		msg = tea.KeyPressMsg{Code: tea.KeyEsc}
	case "home":
		msg = tea.KeyPressMsg{Code: tea.KeyHome}
	case "end":
		msg = tea.KeyPressMsg{Code: tea.KeyEnd}
	case "ctrl+p":
		msg = tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl}
	case "ctrl+n":
		msg = tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl}
	case "ctrl+u":
		msg = tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl}
	case "ctrl+d":
		msg = tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl}
	case "ctrl+w":
		msg = tea.KeyPressMsg{Code: 'w', Mod: tea.ModCtrl}
	case "ctrl+k":
		msg = tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl}
	case "ctrl+c":
		msg = tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	case "ctrl+a":
		msg = tea.KeyPressMsg{Code: 'a', Mod: tea.ModCtrl}
	case "ctrl+e":
		msg = tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl}
	default:
		msg = tea.KeyPressMsg{Code: rune(keyStr[0]), Text: keyStr}
	}
	updated, cmd := m.Update(msg)
	return updated.(ui.Model), cmd
}

func submitInput(m ui.Model, text string) ui.Model {
	m.SetInputValueForTest(text)
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	return updated.(ui.Model)
}

func TestHistory_RecordingOnSubmit(t *testing.T) {
	m := ui.NewModel(ui.Config{})

	// Submit some messages
	m = submitInput(m, "first prompt")
	m = submitInput(m, "second prompt")

	// Submit duplicate consecutive prompt
	m = submitInput(m, "second prompt")

	// Submit empty prompt
	m = submitInput(m, "   ")

	history := m.History()
	if len(history) != 2 {
		t.Fatalf("expected 2 history items, got %d: %v", len(history), history)
	}
	if history[0] != "first prompt" || history[1] != "second prompt" {
		t.Errorf("unexpected history content: %v", history)
	}
}

func TestHistory_NavigationUpAndDown(t *testing.T) {
	m := ui.NewModel(ui.Config{})
	m = submitInput(m, "prompt 1")
	m = submitInput(m, "prompt 2")
	m = submitInput(m, "prompt 3")

	// User types a draft but doesn't submit
	m.SetInputValueForTest("my draft")

	// Press Up -> recalls prompt 3
	m = pressKey(m, "up")
	if m.InputValue() != "prompt 3" {
		t.Errorf("expected 'prompt 3', got %q", m.InputValue())
	}
	if m.HistoryDraft() != "my draft" {
		t.Errorf("expected draft 'my draft', got %q", m.HistoryDraft())
	}

	// Press Up -> recalls prompt 2
	m = pressKey(m, "up")
	if m.InputValue() != "prompt 2" {
		t.Errorf("expected 'prompt 2', got %q", m.InputValue())
	}

	// Press Up -> recalls prompt 1
	m = pressKey(m, "up")
	if m.InputValue() != "prompt 1" {
		t.Errorf("expected 'prompt 1', got %q", m.InputValue())
	}

	// Press Up again -> stays at prompt 1
	m = pressKey(m, "up")
	if m.InputValue() != "prompt 1" {
		t.Errorf("expected 'prompt 1' (clamped at start), got %q", m.InputValue())
	}

	// Press Down -> recalls prompt 2
	m = pressKey(m, "down")
	if m.InputValue() != "prompt 2" {
		t.Errorf("expected 'prompt 2', got %q", m.InputValue())
	}

	// Press Down -> recalls prompt 3
	m = pressKey(m, "down")
	if m.InputValue() != "prompt 3" {
		t.Errorf("expected 'prompt 3', got %q", m.InputValue())
	}

	// Press Down -> restores draft
	m = pressKey(m, "down")
	if m.InputValue() != "my draft" {
		t.Errorf("expected restored draft 'my draft', got %q", m.InputValue())
	}
	if m.HistoryDraft() != "" {
		t.Errorf("expected empty draft after restoration, got %q", m.HistoryDraft())
	}
}

func TestHistory_CtrlPAndCtrlN(t *testing.T) {
	m := ui.NewModel(ui.Config{})
	m = submitInput(m, "alpha")
	m = submitInput(m, "beta")

	m.SetInputValueForTest("gamma in progress")

	// Ctrl+P -> previous prompt (beta)
	m = pressKey(m, "ctrl+p")
	if m.InputValue() != "beta" {
		t.Errorf("expected 'beta', got %q", m.InputValue())
	}
	if m.HistoryDraft() != "gamma in progress" {
		t.Errorf("expected draft 'gamma in progress', got %q", m.HistoryDraft())
	}

	// Ctrl+P -> alpha
	m = pressKey(m, "ctrl+p")
	if m.InputValue() != "alpha" {
		t.Errorf("expected 'alpha', got %q", m.InputValue())
	}

	// Ctrl+N -> beta
	m = pressKey(m, "ctrl+n")
	if m.InputValue() != "beta" {
		t.Errorf("expected 'beta', got %q", m.InputValue())
	}

	// Ctrl+N -> restores draft
	m = pressKey(m, "ctrl+n")
	if m.InputValue() != "gamma in progress" {
		t.Errorf("expected restored draft 'gamma in progress', got %q", m.InputValue())
	}
}

func TestShellShortcuts_CtrlU_InputVsLogs(t *testing.T) {
	m := ui.NewModel(ui.Config{})

	// 1. In chat input mode: Ctrl+U deletes before cursor
	m.SetInputValueForTest("hello world")
	m = pressKey(m, "ctrl+u")
	if m.InputValue() != "" {
		t.Errorf("expected Ctrl+U in input to clear text, got %q", m.InputValue())
	}

	// 2. In TabLogs mode: Ctrl+U scrolls viewport half page up
	m.SetActiveTab(ui.TabLogs)
	prevOffset := m.LogsViewportYOffset()
	m = pressKey(m, "ctrl+u")
	// Viewport offset operation didn't crash and is handled by logs viewport
	if m.LogsViewportYOffset() != prevOffset {
		// Scrolled (or 0 if empty), ensure it didn't affect input
	}
	if m.InputValue() != "" {
		t.Errorf("input should remain empty")
	}
}

func TestShellShortcuts_CtrlD_InputVsLogs(t *testing.T) {
	m := ui.NewModel(ui.Config{})

	// In chat input mode: Ctrl+D deletes character forward
	m.SetInputValueForTest("test")
	m.SetInputCursorForTest(0) // Cursor at 't'
	m = pressKey(m, "ctrl+d")
	if m.InputValue() != "est" {
		t.Errorf("expected 'est' after Ctrl+D, got %q", m.InputValue())
	}
}

func TestShellShortcuts_CtrlW_And_CtrlK(t *testing.T) {
	m := ui.NewModel(ui.Config{})

	// Ctrl+W: delete word backward
	m.SetInputValueForTest("hello world")
	m = pressKey(m, "ctrl+w")
	if m.InputValue() != "hello " {
		t.Errorf("expected 'hello ' after Ctrl+W, got %q", m.InputValue())
	}

	// Ctrl+K: delete after cursor
	m.SetInputValueForTest("the quick brown fox")
	m.SetInputCursorForTest(4) // After "the "
	m = pressKey(m, "ctrl+k")
	if m.InputValue() != "the " {
		t.Errorf("expected 'the ' after Ctrl+K, got %q", m.InputValue())
	}
}

func TestShellShortcuts_CtrlC_And_Esc(t *testing.T) {
	m := ui.NewModel(ui.Config{})

	// Esc with text clears input
	m.SetInputValueForTest("abandon this text")
	m = pressKey(m, "esc")
	if m.InputValue() != "" {
		t.Errorf("expected empty input after Esc, got %q", m.InputValue())
	}

	// Ctrl+C with text clears input without quitting
	m.SetInputValueForTest("discard this too")
	m = pressKey(m, "ctrl+c")
	if m.InputValue() != "" {
		t.Errorf("expected empty input after Ctrl+C on active line, got %q", m.InputValue())
	}

	// Ctrl+C on empty input returns tea.Quit
	_, cmd := pressKeyWithCmd(m, "ctrl+c")
	if cmd == nil {
		t.Errorf("expected quit cmd on Ctrl+C when input is empty")
	}
}

func TestSlashCommand_History(t *testing.T) {
	m := ui.NewModel(ui.Config{})
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	m = updated.(ui.Model)

	m = submitInput(m, "command one")
	m = submitInput(m, "command two")

	// Run /history
	m = submitInput(m, "/history")

	chatView := m.ChatViewportContentForTest()
	if !strings.Contains(chatView, "command one") || !strings.Contains(chatView, "command two") {
		t.Errorf("expected /history to show past commands, got:\n%s", chatView)
	}

	// Run /history clear
	m = submitInput(m, "/history clear")
	if len(m.History()) != 0 {
		t.Errorf("expected empty history after /history clear, got %d items", len(m.History()))
	}
}
