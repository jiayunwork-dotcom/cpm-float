package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPlanEndpoint(t *testing.T) {
	s := New(":0")
	body := bytes.NewReader([]byte(`{"network":{"activities":[{"id":"a","duration":2},{"id":"b","duration":3,"predecessors":["a"]}]}}`))
	req := httptest.NewRequest(http.MethodPost, "/api/plan", body)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out planResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Duration != 5 || len(out.Activities) != 2 {
		t.Fatalf("plan=%+v", out)
	}
	if s.Book().Len() != 1 {
		t.Fatalf("book len=%d", s.Book().Len())
	}
}

func TestPertEndpoint(t *testing.T) {
	s := New(":0")
	body := bytes.NewReader([]byte(`{"network":{"activities":[{"id":"a","a":2,"m":4,"b":6}]},"target":5}`))
	req := httptest.NewRequest(http.MethodPost, "/api/plan", body)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out planResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Mean == nil || *out.Mean != 4 {
		t.Fatalf("mean=%v", out.Mean)
	}
}

func TestHealthEndpoint(t *testing.T) {
	s := New(":0")
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
}
