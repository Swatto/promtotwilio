package handler

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// benchPayload is a realistic Alertmanager v4 webhook: 3 firing alerts with
// the full set of fields Alertmanager sends, most of which we ignore.
const benchPayload = `{
  "receiver": "sms",
  "status": "firing",
  "alerts": [
    {
      "status": "firing",
      "labels": {"alertname": "HostDown", "instance": "pve:9100", "job": "node", "severity": "critical"},
      "annotations": {"summary": "Host $labels.instance ($labels.job) is down", "description": "$labels.instance has been unreachable for 5 minutes."},
      "startsAt": "2026-12-15T10:30:00.123456789Z",
      "endsAt": "0001-01-01T00:00:00Z",
      "generatorURL": "http://prometheus:9090/graph?g0.expr=up+%3D%3D+0&g0.tab=1",
      "fingerprint": "a1b2c3d4e5f60718"
    },
    {
      "status": "firing",
      "labels": {"alertname": "DiskFull", "instance": "nas:9100", "job": "node", "severity": "warning", "mountpoint": "/mnt/data"},
      "annotations": {"summary": "Disk $labels.mountpoint on $labels.instance is above 90%"},
      "startsAt": "2026-12-15T10:31:00Z",
      "endsAt": "0001-01-01T00:00:00Z",
      "generatorURL": "http://prometheus:9090/graph?g0.expr=disk&g0.tab=1",
      "fingerprint": "b1b2c3d4e5f60718"
    },
    {
      "status": "firing",
      "labels": {"alertname": "HighLatency", "instance": "ha:8123", "job": "homeassistant", "severity": "warning"},
      "annotations": {"description": "p99 latency on $labels.instance is too high"},
      "startsAt": "2026-12-15T10:32:00Z",
      "endsAt": "0001-01-01T00:00:00Z",
      "generatorURL": "http://prometheus:9090/graph?g0.expr=latency&g0.tab=1",
      "fingerprint": "c1b2c3d4e5f60718"
    }
  ],
  "groupLabels": {"alertname": "HostDown"},
  "commonLabels": {"job": "node"},
  "commonAnnotations": {},
  "externalURL": "http://alertmanager:9093",
  "version": "4",
  "groupKey": "{}:{alertname=\"HostDown\"}",
  "truncatedAlerts": 0
}`

type nopClient struct{}

func (nopClient) SendMessage(context.Context, string, string, string) error { return nil }

func BenchmarkSendRequest(b *testing.B) {
	defer slog.SetDefault(slog.Default())
	slog.SetDefault(slog.New(slog.DiscardHandler))
	cfg := &Config{Receivers: []string{"+32470000001", "+32470000002"}, Sender: "+32470000000", MessagePrefix: "[homelab]"}
	h := NewWithClient(cfg, nopClient{}, "bench")
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	b.ReportAllocs()
	for b.Loop() {
		req := httptest.NewRequest(http.MethodPost, "/send", strings.NewReader(benchPayload))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("status %d: %s", rec.Code, rec.Body)
		}
	}
}

func BenchmarkFormatMessage(b *testing.B) {
	alert := &Alert{
		Labels:      map[string]string{"alertname": "HostDown", "instance": "pve:9100", "job": "node"},
		Annotations: Annotations{Summary: "Host $labels.instance ($labels.job) is down"},
		StartsAt:    "2026-12-15T10:30:00.123456789Z",
	}
	cfg := &Config{MessagePrefix: "[homelab]"}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := FormatMessage(alert, "firing", cfg); err != nil {
			b.Fatal(err)
		}
	}
}

// twilioOKBody mimics the size of a real Twilio 201 response (~900 bytes).
var twilioOKBody = `{"sid":"SM` + strings.Repeat("0", 32) + `","body":"` + strings.Repeat("x", 150) + `"` + strings.Repeat(`,"field":"`+strings.Repeat("y", 40)+`"`, 14) + `}`

// BenchmarkTwilioSendMessage sends SMS sequentially to a TLS server and reports
// how many TCP+TLS connections were opened per message.
func BenchmarkTwilioSendMessage(b *testing.B) {
	var conns atomic.Int64
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(twilioOKBody))
	}))
	srv.Config.ConnState = func(_ net.Conn, s http.ConnState) {
		if s == http.StateNew {
			conns.Add(1)
		}
	}
	srv.StartTLS()
	defer srv.Close()

	c := NewTwilioClient("AC123", "AC123", "token", srv.URL)
	c.httpClient.Transport = srv.Client().Transport.(*http.Transport).Clone()
	tr := c.httpClient.Transport.(*http.Transport)
	tr.MaxIdleConnsPerHost = maxConcurrentSends
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		if err := c.SendMessage(ctx, "+32470000001", "+32470000000", "hello"); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(conns.Load())/float64(b.N), "conns/op")
}
