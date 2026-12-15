package handler

import (
	"fmt"
	"net/http"
)

const metricsFormat = `# HELP promtotwilio_alerts_processed_total Total number of alert batches processed via POST /send.
# TYPE promtotwilio_alerts_processed_total counter
promtotwilio_alerts_processed_total %d
# HELP promtotwilio_sms_sent_total Total SMS messages sent successfully.
# TYPE promtotwilio_sms_sent_total counter
promtotwilio_sms_sent_total %d
# HELP promtotwilio_sms_failed_total Total SMS messages that failed to send.
# TYPE promtotwilio_sms_failed_total counter
promtotwilio_sms_failed_total %d
`

// Metrics serves GET /metrics in Prometheus text exposition format.
func (h *Handler) Metrics(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	_, _ = fmt.Fprintf(w, metricsFormat, h.alertsProcessed.Load(), h.smsSent.Load(), h.smsFailed.Load())
}
