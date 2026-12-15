package handler

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// The reference implementations below are the previous regexp / []rune
// versions; the fuzz tests check the current code still matches them.

var refLabelReg = regexp.MustCompile(`\$labels\.[a-zA-Z_][a-zA-Z0-9_]*`)

func refReplaceLabels(body string, labels map[string]string) string {
	return refLabelReg.ReplaceAllStringFunc(body, func(m string) string {
		return labels[strings.TrimPrefix(m, "$labels.")]
	})
}

func refTruncate(msg string, maxLen int) string {
	runes := []rune(msg)
	if len(runes) <= maxLen {
		return msg
	}
	if maxLen <= 3 {
		return string(runes[:maxLen])
	}
	return string(runes[:maxLen-3]) + "..."
}

func FuzzFindAndReplaceLabels(f *testing.F) {
	for _, s := range []string{
		"", "$labels.", "$labels.$labels.job", "a $labels.instance b", "$labels.9x",
		"$labels._a1 $labels.A-b", "$$labels.jobx$labels.job", "é$labels.jobé",
	} {
		f.Add(s)
	}
	alert := &Alert{Labels: map[string]string{"job": "J", "instance": "I", "_a1": "U", "A": "a", "jobx": "JX"}}
	f.Fuzz(func(t *testing.T, s string) {
		if got, want := FindAndReplaceLabels(s, alert), refReplaceLabels(s, alert.Labels); got != want {
			t.Fatalf("FindAndReplaceLabels(%q) = %q, want %q", s, got, want)
		}
	})
}

func FuzzTruncateMessage(f *testing.F) {
	f.Add("héllo wörld", 8)
	f.Add("abc", 0)
	f.Add("abcdef", 3)
	f.Add("ééééé", 2)
	f.Fuzz(func(t *testing.T, s string, n int) {
		if !utf8.ValidString(s) || n < 0 || n > 400 {
			// JSON-decoded text is valid UTF-8; only an env MESSAGE_PREFIX with invalid
			// bytes differs (kept raw instead of turned into U+FFFD). MaxMessageLength >= 1.
			t.Skip()
		}
		if got, want := TruncateMessage(s, n), refTruncate(s, n); got != want {
			t.Fatalf("TruncateMessage(%q, %d) = %q, want %q", s, n, got, want)
		}
	})
}

func TestAnnotationsDecoding(t *testing.T) {
	var a Alert
	in := `{"annotations":{"Summary":"wrong case","summary":"ok","description":"d","runbook_url":"x"},"generatorURL":"x"}`
	if err := json.Unmarshal([]byte(in), &a); err != nil {
		t.Fatal(err)
	}
	if a.Annotations.Summary != "ok" || a.Annotations.Description != "d" {
		t.Fatalf("got %+v", a.Annotations)
	}
	var b Alert
	if err := json.Unmarshal([]byte(`{"annotations":{"SUMMARY":"x"}}`), &b); err != nil {
		t.Fatal(err)
	}
	if b.Annotations.Summary != "" {
		t.Fatalf("annotation keys must be case-sensitive, got %+v", b.Annotations)
	}
}
