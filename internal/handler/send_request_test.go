package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestSendRequest(t *testing.T) {
	firingPayload := `{"status":"firing","alerts":[{"annotations":{"summary":"Test alert"},"startsAt":"2024-01-01T12:00:00Z"}]}`
	resolvedPayload := `{"status":"resolved","alerts":[{"annotations":{"summary":"Test alert"},"startsAt":"2024-01-15T10:30:00Z"}]}`

	tests := []struct {
		name          string
		cfg           Config
		mockErr       error
		payload       string
		url           string
		contentType   string
		wantStatus    int
		wantCallCount int
		wantSuccess   bool
		wantSent      int
		wantFailed    int
		wantErrCount  int
		checkCalls    func(t *testing.T, mock *MockTwilioClient)
	}{
		{
			name:        "invalid content type",
			cfg:         Config{Receivers: []string{"+1234567890"}, Sender: "+0987654321"},
			payload:     "{}",
			contentType: "text/plain",
			wantStatus:  http.StatusUnsupportedMediaType,
		},
		{
			name:          "content type with charset",
			cfg:           Config{Receivers: []string{"+1234567890"}, Sender: "+0987654321"},
			payload:       firingPayload,
			contentType:   "application/json; charset=utf-8",
			wantStatus:    http.StatusOK,
			wantCallCount: 1,
			wantSuccess:   true,
			wantSent:      1,
		},
		{
			name:          "content type case insensitive",
			cfg:           Config{Receivers: []string{"+1234567890"}, Sender: "+0987654321"},
			payload:       firingPayload,
			contentType:   "Application/JSON",
			wantStatus:    http.StatusOK,
			wantCallCount: 1,
			wantSuccess:   true,
			wantSent:      1,
		},
		{
			name:       "no receiver",
			cfg:        Config{Sender: "+0987654321"},
			payload:    "{}",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:          "success",
			cfg:           Config{Receivers: []string{"+1234567890"}, Sender: "+0987654321"},
			payload:       firingPayload,
			wantStatus:    http.StatusOK,
			wantCallCount: 1,
			wantSuccess:   true,
			wantSent:      1,
		},
		{
			name:          "multiple receivers",
			cfg:           Config{Receivers: []string{"+1111111111", "+2222222222", "+3333333333"}, Sender: "+0987654321"},
			payload:       firingPayload,
			wantStatus:    http.StatusOK,
			wantCallCount: 3,
			wantSuccess:   true,
			wantSent:      3,
		},
		{
			name:          "receiver query param overrides default",
			cfg:           Config{Receivers: []string{"+1111111111"}, Sender: "+0987654321"},
			payload:       firingPayload,
			url:           "/send?receiver=%2B9999999999",
			wantStatus:    http.StatusOK,
			wantCallCount: 1,
			wantSuccess:   true,
			wantSent:      1,
			checkCalls: func(t *testing.T, mock *MockTwilioClient) {
				if mock.GetCall(0).To != "+9999999999" {
					t.Errorf("expected receiver '+9999999999', got %q", mock.GetCall(0).To)
				}
			},
		},
		{
			name:          "twilio error",
			cfg:           Config{Receivers: []string{"+1234567890"}, Sender: "+0987654321"},
			mockErr:       errors.New("twilio error"),
			payload:       firingPayload,
			wantStatus:    http.StatusInternalServerError,
			wantCallCount: 1,
			wantFailed:    1,
			wantErrCount:  1,
		},
		{
			name:       "invalid alerts format",
			cfg:        Config{Receivers: []string{"+1234567890"}, Sender: "+0987654321"},
			payload:    `{"status":"firing","alerts":"not-an-array"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:        "resolved alert ignored when disabled",
			cfg:         Config{Receivers: []string{"+1234567890"}, Sender: "+0987654321", SendResolved: false},
			payload:     resolvedPayload,
			wantStatus:  http.StatusOK,
			wantSuccess: true,
		},
		{
			name:          "resolved alert sent when enabled",
			cfg:           Config{Receivers: []string{"+1234567890"}, Sender: "+0987654321", SendResolved: true},
			payload:       resolvedPayload,
			wantStatus:    http.StatusOK,
			wantCallCount: 1,
			wantSuccess:   true,
			wantSent:      1,
			checkCalls: func(t *testing.T, mock *MockTwilioClient) {
				body := mock.GetCall(0).Body
				expected := `RESOLVED: "Test alert" alert starts at Mon, 15 Jan 2024 10:30:00 UTC`
				if body != expected {
					t.Errorf("expected body %q, got %q", expected, body)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &MockTwilioClient{}
			if tt.mockErr != nil {
				mock.SendMessageFunc = func(to, from, body string) error {
					return tt.mockErr
				}
			}
			h := NewWithClient(&tt.cfg, mock, "test")

			reqURL := "/send"
			if tt.url != "" {
				reqURL = tt.url
			}
			ct := "application/json"
			if tt.contentType != "" {
				ct = tt.contentType
			}

			req := httptest.NewRequest(http.MethodPost, reqURL, bytes.NewBufferString(tt.payload))
			req.Header.Set("Content-Type", ct)
			w := httptest.NewRecorder()

			h.SendRequest(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("status: got %d, want %d", w.Code, tt.wantStatus)
			}
			if mock.CallCount() != tt.wantCallCount {
				t.Fatalf("call count: got %d, want %d", mock.CallCount(), tt.wantCallCount)
			}

			if tt.wantStatus == http.StatusOK || tt.wantStatus == http.StatusInternalServerError {
				var resp SendResponse
				if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				if resp.Success != tt.wantSuccess {
					t.Errorf("success: got %v, want %v", resp.Success, tt.wantSuccess)
				}
				if resp.Sent != tt.wantSent {
					t.Errorf("sent: got %d, want %d", resp.Sent, tt.wantSent)
				}
				if resp.Failed != tt.wantFailed {
					t.Errorf("failed count: got %d, want %d", resp.Failed, tt.wantFailed)
				}
				if len(resp.Errors) != tt.wantErrCount {
					t.Errorf("error count: got %d, want %d", len(resp.Errors), tt.wantErrCount)
				}
			}

			if tt.checkCalls != nil {
				tt.checkCalls(t, mock)
			}
		})
	}
}

func TestSendRequest_MixedStatus(t *testing.T) {
	// Alertmanager reports the group as firing while any member is firing.
	const mixed = `{
		"version":"4","groupKey":"{}:{alertname=TestAlert}","status":"firing",
		"alerts":[
			{"status":"firing","labels":{"alertname":"TestAlert","instance":"node-a"},"annotations":{"summary":"$labels.instance down"},"startsAt":"2024-01-15T10:30:00Z"},
			{"status":"resolved","labels":{"alertname":"TestAlert","instance":"node-b"},"annotations":{"summary":"$labels.instance recovered"},"startsAt":"2024-01-15T10:30:00Z"},
			{"annotations":{"summary":"Legacy group status"}},
			{"status":"unknown","annotations":{"summary":"Do not send"}}
		]}`
	const firing = `[TestAlert] "node-a down" alert starts at Mon, 15 Jan 2024 10:30:00 UTC`
	const resolved = `RESOLVED: [TestAlert] "node-b recovered" alert starts at Mon, 15 Jan 2024 10:30:00 UTC`

	tests := []struct {
		name         string
		payload      string
		sendResolved bool
		wantBodies   []string
		wantBatches  uint64
	}{
		{
			name: "mixed group with resolved disabled", payload: mixed,
			wantBodies: []string{firing, "Legacy group status"}, wantBatches: 1,
		},
		{
			name: "mixed group with resolved enabled", payload: mixed, sendResolved: true,
			wantBodies: []string{firing, resolved, "Legacy group status"}, wantBatches: 1,
		},
		{
			name:       "ignored resolved and invalid alerts need no annotations",
			payload:    `{"status":"firing","alerts":[{"status":"resolved"},{"status":"unknown"},{"status":"firing","annotations":{"summary":"Active"}}]}`,
			wantBodies: []string{"Active"}, wantBatches: 1,
		},
		{
			name: "invalid alert needs no annotations even with resolved enabled", sendResolved: true,
			payload:    `{"status":"firing","alerts":[{"status":"unknown"},{"status":"firing","annotations":{"summary":"Active"}}]}`,
			wantBodies: []string{"Active"}, wantBatches: 1,
		},
		{
			name: "missing and empty item statuses inherit resolved group", sendResolved: true,
			payload:    `{"status":"resolved","alerts":[{"annotations":{"summary":"Legacy"}},{"status":"","annotations":{"summary":"Empty status"}}]}`,
			wantBodies: []string{"RESOLVED: Legacy", "RESOLVED: Empty status"}, wantBatches: 1,
		},
		{
			name:    "resolved group gate stays disabled",
			payload: `{"status":"resolved","alerts":[{"status":"firing","annotations":{"summary":"Contradictory status"}}]}`,
		},
		{
			name: "invalid group gate stays disabled", sendResolved: true,
			payload: `{"status":"unknown","alerts":[{"status":"firing","annotations":{"summary":"Contradictory status"}}]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &MockTwilioClient{}
			cfg := Config{
				Receivers:    []string{"+1234567890", "+1111111111"},
				Sender:       "+0987654321",
				SendResolved: tt.sendResolved,
			}
			h := NewWithClient(&cfg, mock, "test")
			req := httptest.NewRequest(http.MethodPost, "/send", strings.NewReader(tt.payload))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			h.SendRequest(w, req)

			if w.Code != http.StatusOK {
				t.Errorf("status: got %d, want 200", w.Code)
			}
			var got SendResponse
			if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}
			wantSent := len(tt.wantBodies) * len(cfg.Receivers)
			if !got.Success || got.Sent != wantSent || got.Failed != 0 || got.Errors == nil || len(got.Errors) != 0 {
				t.Errorf("response: got %+v, want Success=true, Sent=%d, Failed=0, Errors=[]", got, wantSent)
			}

			// Sending is concurrent; compare the exact (recipient, body) multiset, not order.
			var gotCalls, wantCalls []string
			for i := range mock.CallCount() {
				call := mock.GetCall(i)
				if call.From != cfg.Sender {
					t.Errorf("sender: got %q, want %q", call.From, cfg.Sender)
				}
				gotCalls = append(gotCalls, call.To+":"+call.Body)
			}
			for _, receiver := range cfg.Receivers {
				for _, body := range tt.wantBodies {
					wantCalls = append(wantCalls, receiver+":"+body)
				}
			}
			slices.Sort(gotCalls)
			slices.Sort(wantCalls)
			if !slices.Equal(gotCalls, wantCalls) {
				t.Errorf("calls: got %q, want %q", gotCalls, wantCalls)
			}
			if h.alertsProcessed.Load() != tt.wantBatches || h.smsSent.Load() != uint64(wantSent) || h.smsFailed.Load() != 0 {
				t.Errorf("metrics: batches=%d sent=%d failed=%d, want %d/%d/0", h.alertsProcessed.Load(), h.smsSent.Load(), h.smsFailed.Load(), tt.wantBatches, wantSent)
			}
		})
	}
}

func TestSendRequest_BodySizeLimitEnforced(t *testing.T) {
	mockClient := &MockTwilioClient{}
	h := NewWithClient(&Config{
		Receivers: []string{"+1234567890"},
		Sender:    "+0987654321",
	}, mockClient, "test")

	largePayload := make([]byte, maxBodySize+1000)
	for i := range largePayload {
		largePayload[i] = 'x'
	}

	req := httptest.NewRequest(http.MethodPost, "/send", bytes.NewReader(largePayload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.SendRequest(w, req)

	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status: got %d, want %d", w.Code, http.StatusRequestEntityTooLarge)
	}
	if mockClient.CallCount() != 0 {
		t.Errorf("call count: got %d, want 0", mockClient.CallCount())
	}
}

func TestSendRequest_WebhookAuth(t *testing.T) {
	firingPayload := `{"status":"firing","alerts":[{"annotations":{"summary":"Test"},"startsAt":"2024-01-01T12:00:00Z"}]}`
	cfg := Config{
		Receivers:     []string{"+1234567890"},
		Sender:        "+0987654321",
		WebhookSecret: "secret123",
	}
	mock := &MockTwilioClient{}
	h := NewWithClient(&cfg, mock, "test")
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	t.Run("no auth header returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/send", bytes.NewBufferString(firingPayload))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("status: got %d, want 401", w.Code)
		}
		if mock.CallCount() != 0 {
			t.Errorf("mock should not be called, got %d", mock.CallCount())
		}
	})

	t.Run("wrong bearer returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/send", bytes.NewBufferString(firingPayload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer wrong")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("status: got %d, want 401", w.Code)
		}
	})

	t.Run("correct bearer succeeds", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/send", bytes.NewBufferString(firingPayload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer secret123")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("status: got %d, want 200", w.Code)
		}
		var resp SendResponse
		if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !resp.Success || resp.Sent != 1 {
			t.Errorf("success=%v sent=%d", resp.Success, resp.Sent)
		}
		if mock.CallCount() != 1 {
			t.Errorf("mock call count: got %d, want 1", mock.CallCount())
		}
	})
}

func TestSendRequest_DryRun(t *testing.T) {
	firingPayload := `{"status":"firing","alerts":[{"annotations":{"summary":"Dry run test"},"startsAt":"2024-01-01T12:00:00Z"}]}`
	mock := &MockTwilioClient{}
	cfg := Config{
		Receivers: []string{"+1234567890"},
		Sender:    "+0987654321",
		DryRun:    true,
	}
	h := NewWithClient(&cfg, mock, "test")

	req := httptest.NewRequest(http.MethodPost, "/send", bytes.NewBufferString(firingPayload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.SendRequest(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", w.Code)
	}
	var resp SendResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Sent != 1 {
		t.Errorf("success=%v sent=%d", resp.Success, resp.Sent)
	}
	if mock.CallCount() != 0 {
		t.Errorf("dry-run: mock should not be called, got %d", mock.CallCount())
	}
}

func TestSendRequest_SuccessReturnsEmptyErrorsArray(t *testing.T) {
	h := NewWithClient(&Config{Receivers: []string{"+1234567890"}, Sender: "+0987654321"}, &MockTwilioClient{}, "test")
	req := httptest.NewRequest(http.MethodPost, "/send",
		strings.NewReader(`{"status":"firing","alerts":[{"annotations":{"summary":"x"}}]}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.SendRequest(w, req)

	if !strings.Contains(w.Body.String(), `"errors":[]`) {
		t.Errorf(`expected "errors":[] in response, got %s`, w.Body.String())
	}
}

func TestSendRequest_BoundsConcurrentSends(t *testing.T) {
	var mu sync.Mutex
	var inFlight, peak int
	mock := &MockTwilioClient{SendMessageFunc: func(_, _, _ string) error {
		mu.Lock()
		inFlight++
		peak = max(peak, inFlight)
		mu.Unlock()
		time.Sleep(5 * time.Millisecond)
		mu.Lock()
		inFlight--
		mu.Unlock()
		return nil
	}}
	receivers := make([]string, 3*maxConcurrentSends)
	for i := range receivers {
		receivers[i] = fmt.Sprintf("+1555000%04d", i)
	}
	h := NewWithClient(&Config{Receivers: receivers, Sender: "+0987654321"}, mock, "test")
	req := httptest.NewRequest(http.MethodPost, "/send",
		strings.NewReader(`{"status":"firing","alerts":[{"annotations":{"summary":"x"}}]}`))
	req.Header.Set("Content-Type", "application/json")

	h.SendRequest(httptest.NewRecorder(), req)

	if mock.CallCount() != len(receivers) {
		t.Fatalf("call count: got %d, want %d", mock.CallCount(), len(receivers))
	}
	if peak > maxConcurrentSends {
		t.Errorf("peak concurrent sends: got %d, want <= %d", peak, maxConcurrentSends)
	}
}
