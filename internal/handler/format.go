package handler

import (
	"errors"
	"log/slog"
	"strings"
	"time"
)

var errNoText = errors.New("alert missing summary and description annotations")

// FormatMessage formats an alert into a message string ready to be sent via SMS:
// [prefix ]["RESOLVED: "]["[alertname] "]"<text>" alert starts at <time>
// where <text> is the summary (or description) with $labels.xxx replaced.
// The quotes and start time are only added when startsAt is valid RFC3339.
// The result is truncated to MaxMessageLength runes.
func FormatMessage(alert *Alert, status string, config *Config) (string, error) {
	text := alert.Annotations.Summary
	if strings.TrimSpace(text) == "" {
		text = alert.Annotations.Description
		if strings.TrimSpace(text) == "" {
			slog.Error("send: alert missing summary and description annotations")
			return "", errNoText
		}
	}

	var b strings.Builder
	b.Grow(len(config.MessagePrefix) + len(text) + 96)
	if config.MessagePrefix != "" {
		b.WriteString(config.MessagePrefix)
		b.WriteByte(' ')
	}
	if status == "resolved" {
		b.WriteString("RESOLVED: ")
	}
	if name := alert.Labels["alertname"]; strings.TrimSpace(name) != "" {
		b.WriteByte('[')
		b.WriteString(name)
		b.WriteString("] ")
	}

	var startsAt time.Time
	timed := false
	if alert.StartsAt != "" {
		var err error
		startsAt, err = time.Parse(time.RFC3339, alert.StartsAt)
		timed = err == nil
	}
	if timed {
		b.WriteByte('"')
	}
	writeLabels(&b, text, alert.Labels)
	if timed {
		var buf [len(time.RFC1123) + 8]byte
		b.WriteString(`" alert starts at `)
		b.Write(startsAt.AppendFormat(buf[:0], time.RFC1123))
	}

	maxLen := config.MaxMessageLength
	if maxLen <= 0 {
		maxLen = DefaultMaxMessageLength
	}
	return TruncateMessage(b.String(), maxLen), nil
}
