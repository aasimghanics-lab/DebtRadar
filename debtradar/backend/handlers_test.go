package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestAPI() *API {
	return NewAPI(NewStore())
}

func TestHealthz(t *testing.T) {
	api := newTestAPI()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	api.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestListDebtItems(t *testing.T) {
	api := newTestAPI()
	req := httptest.NewRequest(http.MethodGet, "/api/debt-items", nil)
	rec := httptest.NewRecorder()
	api.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var items []DebtItem
	if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(items) != 5 {
		t.Fatalf("expected 5 seeded items, got %d", len(items))
	}
}

func TestListDebtItemsFilteredBySeverity(t *testing.T) {
	api := newTestAPI()
	req := httptest.NewRequest(http.MethodGet, "/api/debt-items?severity=critical", nil)
	rec := httptest.NewRecorder()
	api.Routes().ServeHTTP(rec, req)

	var items []DebtItem
	json.Unmarshal(rec.Body.Bytes(), &items)
	for _, it := range items {
		if it.Severity != SeverityCritical {
			t.Fatalf("expected only critical items, got %s", it.Severity)
		}
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 critical item, got %d", len(items))
	}
}

func TestCreateDebtItemRequiresTitle(t *testing.T) {
	api := newTestAPI()
	body, _ := json.Marshal(map[string]string{"description": "missing a title"})
	req := httptest.NewRequest(http.MethodPost, "/api/debt-items", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	api.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing title, got %d", rec.Code)
	}
}

func TestCreateAndUpdateDebtItem(t *testing.T) {
	api := newTestAPI()

	createBody, _ := json.Marshal(DebtItem{
		Title:     "Replace polling with webhooks",
		Component: "integration-service",
		Severity:  SeverityHigh,
		EstHours:  12,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/debt-items", bytes.NewReader(createBody))
	rec := httptest.NewRecorder()
	api.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	var created DebtItem
	json.Unmarshal(rec.Body.Bytes(), &created)
	if created.Status != StatusOpen {
		t.Fatalf("expected default status 'open', got %s", created.Status)
	}

	// Update its status to resolved and confirm ResolvedAt gets set.
	patchBody, _ := json.Marshal(map[string]string{"status": "resolved"})
	req = httptest.NewRequest(http.MethodPatch, "/api/debt-items/"+created.ID, bytes.NewReader(patchBody))
	rec = httptest.NewRecorder()
	api.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on update, got %d", rec.Code)
	}
	var updated DebtItem
	json.Unmarshal(rec.Body.Bytes(), &updated)
	if updated.Status != StatusResolved {
		t.Fatalf("expected status resolved, got %s", updated.Status)
	}
	if updated.ResolvedAt == nil {
		t.Fatal("expected ResolvedAt to be set after resolving")
	}
}

func TestDeleteDebtItem(t *testing.T) {
	api := newTestAPI()
	req := httptest.NewRequest(http.MethodDelete, "/api/debt-items/1", nil)
	rec := httptest.NewRecorder()
	api.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}

	// Second delete should 404.
	rec = httptest.NewRecorder()
	api.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on repeat delete, got %d", rec.Code)
	}
}

func TestMetrics(t *testing.T) {
	api := newTestAPI()
	req := httptest.NewRequest(http.MethodGet, "/api/metrics", nil)
	rec := httptest.NewRecorder()
	api.Routes().ServeHTTP(rec, req)

	var m Metrics
	json.Unmarshal(rec.Body.Bytes(), &m)
	if m.TotalOpen+m.TotalInProgress+m.TotalResolved != 5 {
		t.Fatalf("metrics counts don't add up to seeded 5 items: %+v", m)
	}
}
