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

package tuilog

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestHandler_HandleDeliversLogMsg(t *testing.T) {
	var received []LogMsg
	send := func(msg tea.Msg) {
		if lm, ok := msg.(LogMsg); ok {
			received = append(received, lm)
		}
	}

	h := NewHandler(send, Options{
		Level: slog.LevelInfo,
	})
	logger := slog.New(h)

	logger.Info("hello world", "key", "val", "count", 42)

	if len(received) != 1 {
		t.Fatalf("expected 1 received message, got %d", len(received))
	}
	msg := received[0]
	if msg.Message != "hello world" {
		t.Errorf("expected message 'hello world', got %q", msg.Message)
	}
	if msg.Level != slog.LevelInfo {
		t.Errorf("expected level INFO, got %v", msg.Level)
	}
	if msg.Attrs != "key=val count=42" {
		t.Errorf("expected attrs 'key=val count=42', got %q", msg.Attrs)
	}
}

func TestHandler_LevelFiltering(t *testing.T) {
	var received []LogMsg
	send := func(msg tea.Msg) {
		if lm, ok := msg.(LogMsg); ok {
			received = append(received, lm)
		}
	}

	h := NewHandler(send, Options{
		Level: slog.LevelWarn,
	})
	logger := slog.New(h)

	logger.Debug("debug message")
	logger.Info("info message")
	logger.Warn("warn message")
	logger.Error("error message")

	if len(received) != 2 {
		t.Fatalf("expected 2 messages (warn and error), got %d", len(received))
	}
	if received[0].Message != "warn message" {
		t.Errorf("expected first message 'warn message', got %q", received[0].Message)
	}
	if received[1].Message != "error message" {
		t.Errorf("expected second message 'error message', got %q", received[1].Message)
	}
}

func TestHandler_WithAttrsAndGroup(t *testing.T) {
	var received []LogMsg
	send := func(msg tea.Msg) {
		if lm, ok := msg.(LogMsg); ok {
			received = append(received, lm)
		}
	}

	h := NewHandler(send, Options{Level: slog.LevelDebug})
	logger := slog.New(h).With("service", "a2term").WithGroup("client")

	logger.Info("connected", "target", "http://localhost:8080")

	if len(received) != 1 {
		t.Fatalf("expected 1 message, got %d", len(received))
	}
	msg := received[0]
	expectedAttrs := "service=a2term client.target=http://localhost:8080"
	if msg.Attrs != expectedAttrs {
		t.Errorf("expected attrs %q, got %q", expectedAttrs, msg.Attrs)
	}
}

func TestHandler_SecondaryWriter(t *testing.T) {
	var buf bytes.Buffer
	h := NewHandler(nil, Options{
		Level:  slog.LevelInfo,
		Writer: &buf,
	})
	logger := slog.New(h)
	logger.Info("test write", "foo", "bar")

	out := buf.String()
	if !strings.Contains(out, "[INFO] test write foo=bar") {
		t.Errorf("unexpected buffer output: %q", out)
	}
}
