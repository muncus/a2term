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
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// LogMsg carries structured log data dispatched to a Bubble Tea program.
type LogMsg struct {
	Timestamp time.Time
	Level     slog.Level
	Message   string
	Attrs     string
}

// Options configure the behavior of Handler.
type Options struct {
	Level  slog.Leveler
	Writer io.Writer // optional secondary output (e.g. file or buffer)
}

type groupedAttr struct {
	prefix string
	attr   slog.Attr
}

// Handler implements slog.Handler by forwarding log records to Bubble Tea.
type Handler struct {
	send   func(tea.Msg)
	opts   Options
	attrs  []groupedAttr
	groups []string
}

var _ slog.Handler = (*Handler)(nil)

// NewHandler creates a new tuilog.Handler that routes log records to the given send function.
func NewHandler(send func(tea.Msg), opts Options) *Handler {
	if opts.Level == nil {
		opts.Level = slog.LevelInfo
	}
	return &Handler{
		send: send,
		opts: opts,
	}
}

// Enabled reports whether the handler handles records at the given level.
func (h *Handler) Enabled(_ context.Context, level slog.Level) bool {
	minLevel := slog.LevelInfo
	if h.opts.Level != nil {
		minLevel = h.opts.Level.Level()
	}
	return level >= minLevel
}

// Handle processes the log record, formats attributes, and delivers LogMsg via send.
func (h *Handler) Handle(_ context.Context, r slog.Record) error {
	var attrParts []string

	formatAttr := func(prefix string, a slog.Attr) {
		key := a.Key
		if prefix != "" {
			key = prefix + "." + key
		}
		attrParts = append(attrParts, fmt.Sprintf("%s=%v", key, a.Value.Any()))
	}

	for _, ga := range h.attrs {
		formatAttr(ga.prefix, ga.attr)
	}

	currentPrefix := strings.Join(h.groups, ".")
	r.Attrs(func(a slog.Attr) bool {
		formatAttr(currentPrefix, a)
		return true
	})

	attrStr := strings.Join(attrParts, " ")
	msg := LogMsg{
		Timestamp: r.Time,
		Level:     r.Level,
		Message:   r.Message,
		Attrs:     attrStr,
	}

	if h.send != nil {
		h.send(msg)
	}

	if h.opts.Writer != nil {
		ts := r.Time
		if ts.IsZero() {
			ts = time.Now()
		}
		if attrStr != "" {
			fmt.Fprintf(h.opts.Writer, "%s [%s] %s %s\n", ts.Format("15:04:05"), r.Level, r.Message, attrStr)
		} else {
			fmt.Fprintf(h.opts.Writer, "%s [%s] %s\n", ts.Format("15:04:05"), r.Level, r.Message)
		}
	}

	return nil
}

// WithAttrs returns a new Handler with the given attributes added.
func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	prefix := strings.Join(h.groups, ".")
	newAttrs := make([]groupedAttr, len(attrs))
	for i, a := range attrs {
		newAttrs[i] = groupedAttr{prefix: prefix, attr: a}
	}
	h2 := *h
	h2.attrs = append(append([]groupedAttr(nil), h.attrs...), newAttrs...)
	return &h2
}

// WithGroup returns a new Handler with the given group name appended.
func (h *Handler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	h2 := *h
	h2.groups = append(append([]string(nil), h.groups...), name)
	return &h2
}
