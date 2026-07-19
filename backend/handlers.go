package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

type API struct {
	store *Store
}

func NewAPI(store *Store) *API {
	return &API{store: store}
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("error encoding response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// healthz supports Kubernetes liveness/readiness probes.
func (a *API) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) listDebtItems(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	items := a.store.List(q.Get("severity"), q.Get("status"))
	writeJSON(w, http.StatusOK, items)
}

func (a *API) createDebtItem(w http.ResponseWriter, r *http.Request) {
	var in DebtItem
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(in.Title) == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	if in.Severity == "" {
		in.Severity = SeverityMedium
	}
	created := a.store.Create(&in)
	writeJSON(w, http.StatusCreated, created)
}

func (a *API) getDebtItem(w http.ResponseWriter, r *http.Request, id string) {
	item, err := a.store.Get(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (a *API) updateDebtItem(w http.ResponseWriter, r *http.Request, id string) {
	var patch struct {
		Status   *Status   `json:"status"`
		Severity *Severity `json:"severity"`
		EstHours *float64  `json:"est_hours"`
	}
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	updated, err := a.store.Update(id, func(it *DebtItem) {
		if patch.Status != nil {
			it.Status = *patch.Status
		}
		if patch.Severity != nil {
			it.Severity = *patch.Severity
		}
		if patch.EstHours != nil {
			it.EstHours = *patch.EstHours
		}
	})
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (a *API) deleteDebtItem(w http.ResponseWriter, r *http.Request, id string) {
	if err := a.store.Delete(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) debtItemRouter(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/debt-items/")
	if id == "" || id == r.URL.Path {
		writeError(w, http.StatusBadRequest, "missing item id")
		return
	}
	switch r.Method {
	case http.MethodGet:
		a.getDebtItem(w, r, id)
	case http.MethodPatch:
		a.updateDebtItem(w, r, id)
	case http.MethodDelete:
		a.deleteDebtItem(w, r, id)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (a *API) metrics(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.store.Metrics())
}

// corsMiddleware allows the static frontend (served separately, e.g. from
// Cloud Storage or nginx) to call this API cross-origin in local/dev setups.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// loggingMiddleware gives basic structured request logging, standing in for
// what would be a Prometheus/OpenTelemetry middleware in production.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", a.healthz)
	mux.HandleFunc("/api/metrics", a.metrics)
	mux.HandleFunc("/api/debt-items", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			a.listDebtItems(w, r)
		case http.MethodPost:
			a.createDebtItem(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	})
	mux.HandleFunc("/api/debt-items/", a.debtItemRouter)
	return loggingMiddleware(corsMiddleware(mux))
}
