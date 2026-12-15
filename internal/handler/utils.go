package handler

import (
	"slices"
	"strings"
	"unicode/utf8"
)

const labelPrefix = "$labels."

// ParseReceivers splits a comma-separated string of phone numbers into a slice,
// dropping empty entries and duplicates so no number gets the same SMS twice.
func ParseReceivers(receivers string) []string {
	if receivers == "" {
		return nil
	}
	parts := strings.Split(receivers, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" && !slices.Contains(result, trimmed) {
			result = append(result, trimmed)
		}
	}
	return result
}

// FindAndReplaceLabels replaces $labels.xxx placeholders with actual label values.
// Missing labels are replaced with an empty string.
func FindAndReplaceLabels(body string, alert *Alert) string {
	if !strings.Contains(body, labelPrefix) {
		return body
	}
	var b strings.Builder
	writeLabels(&b, body, alert.Labels)
	return b.String()
}

// writeLabels writes s to b, replacing each $labels.<name> placeholder, where
// <name> matches [a-zA-Z_][a-zA-Z0-9_]*, with that label's value.
func writeLabels(b *strings.Builder, s string, labels map[string]string) {
	for {
		i := strings.Index(s, labelPrefix)
		if i < 0 {
			b.WriteString(s)
			return
		}
		b.WriteString(s[:i])
		s = s[i+len(labelPrefix):]
		n := 0
		for n < len(s) && isLabelChar(s[n], n == 0) {
			n++
		}
		if n == 0 { // not a placeholder: keep it verbatim
			b.WriteString(labelPrefix)
			continue
		}
		b.WriteString(labels[s[:n]])
		s = s[n:]
	}
}

func isLabelChar(c byte, first bool) bool {
	return c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || !first && '0' <= c && c <= '9'
}

// TruncateMessage truncates a message to at most maxLen characters (runes), adding "..." if truncated.
// If maxLen is <= 3, it truncates without the "..." suffix. Multi-byte characters are never split.
func TruncateMessage(msg string, maxLen int) string {
	if len(msg) <= maxLen || utf8.RuneCountInString(msg) <= maxLen {
		return msg
	}
	if maxLen <= 3 {
		return msg[:runeOffset(msg, maxLen)]
	}
	return msg[:runeOffset(msg, maxLen-3)] + "..."
}

// runeOffset returns the byte offset of the n-th rune of s.
func runeOffset(s string, n int) int {
	for i := range s {
		if n == 0 {
			return i
		}
		n--
	}
	return len(s)
}
