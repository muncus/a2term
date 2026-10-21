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
	"log/slog"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/muncus/a2term/pkg/tuilog"
	"github.com/muncus/a2term/pkg/ui"
)

func TestLogMsg_IngestionAndViewportPartitioning(t *testing.T) {
	m := ui.NewModel(ui.Config{})

	// Initialize terminal window size so viewports have height/width
	updatedModel, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = updatedModel.(ui.Model)

	logTime := time.Date(2026, 10, 19, 14, 30, 0, 0, time.UTC)
	logMsg := tuilog.LogMsg{
		Timestamp: logTime,
		Level:     slog.LevelInfo,
		Message:   "action reply received",
		Attrs:     "mime=text/plain size=128",
	}

	updatedModel, _ = m.Update(logMsg)
	m = updatedModel.(ui.Model)

	// Verify item added to items
	items := m.Items()
	found := false
	for _, it := range items {
		if it.Kind == ui.KindLog && strings.Contains(it.Content, "action reply received") {
			found = true
			if it.LogLevel != slog.LevelInfo {
				t.Errorf("expected LogLevel LevelInfo, got %v", it.LogLevel)
			}
			break
		}
	}
	if !found {
		t.Fatalf("expected KindLog item in m.Items(), but not found")
	}

	// Verify log appears in logs viewport
	logsContent := m.LogsViewportContentForTest()
	if !strings.Contains(logsContent, "[INFO]") {
		t.Errorf("expected [INFO] badge in logs viewport, got: %s", logsContent)
	}
	if !strings.Contains(logsContent, "action reply received") {
		t.Errorf("expected message in logs viewport, got: %s", logsContent)
	}
	if !strings.Contains(logsContent, "mime=text/plain size=128") {
		t.Errorf("expected attrs in logs viewport, got: %s", logsContent)
	}

	// Verify log DOES NOT appear in chat viewport
	chatContent := m.ChatViewportContentForTest()
	if strings.Contains(chatContent, "action reply received") {
		t.Errorf("log message should NOT appear in chat viewport, but found it: %s", chatContent)
	}
}

func TestLogMsg_AllLevels(t *testing.T) {
	m := ui.NewModel(ui.Config{})
	updatedModel, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = updatedModel.(ui.Model)

	levels := []struct {
		level slog.Level
		tag   string
		msg   string
	}{
		{slog.LevelDebug, "[DEBUG]", "debugging details"},
		{slog.LevelInfo, "[INFO]", "informational notice"},
		{slog.LevelWarn, "[WARN]", "warning condition"},
		{slog.LevelError, "[ERROR]", "fatal error occurred"},
	}

	for _, lvl := range levels {
		updated, _ := m.Update(tuilog.LogMsg{
			Timestamp: time.Now(),
			Level:     lvl.level,
			Message:   lvl.msg,
		})
		m = updated.(ui.Model)
	}

	logsContent := m.LogsViewportContentForTest()
	for _, lvl := range levels {
		if !strings.Contains(logsContent, lvl.tag) {
			t.Errorf("expected %s in logs viewport, got: %s", lvl.tag, logsContent)
		}
		if !strings.Contains(logsContent, lvl.msg) {
			t.Errorf("expected %q in logs viewport, got: %s", lvl.msg, logsContent)
		}
	}
}

func TestModel_StartupAsyncConnection(t *testing.T) {
	cfg := ui.Config{
		AgentURL: "http://localhost:8080",
	}
	m := ui.NewModel(cfg)

	if m.Status() != "Connecting..." {
		t.Errorf("expected status 'Connecting...', got %q", m.Status())
	}
	if !m.IsLoading() {
		t.Errorf("expected isLoading to be true on startup with AgentURL")
	}

	// Init should return a non-nil batch Cmd containing reconnectCmd
	initCmd := m.Init()
	if initCmd == nil {
		t.Fatalf("expected non-nil Init command for async reconnect")
	}
}

func TestModel_ActionTimeout(t *testing.T) {
	// Default should be 2 minutes
	defaultModel := ui.NewModel(ui.Config{})
	if defaultModel.ActionTimeoutForTest() != 2*time.Minute {
		t.Errorf("expected default action timeout 2m, got %v", defaultModel.ActionTimeoutForTest())
	}

	// Custom timeout should be honored
	customModel := ui.NewModel(ui.Config{
		Timeout: 45 * time.Second,
	})
	if customModel.ActionTimeoutForTest() != 45*time.Second {
		t.Errorf("expected custom action timeout 45s, got %v", customModel.ActionTimeoutForTest())
	}
}
