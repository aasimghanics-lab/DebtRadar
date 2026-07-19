package main

import (
	"errors"
	"sync"
	"time"
)

type Severity string

const (
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

type Status string

const (
	StatusOpen       Status = "open"
	StatusInProgress Status = "in_progress"
	StatusResolved   Status = "resolved"
)

// DebtItem represents a single unit of tracked technical debt: a flagged
// area of the codebase that needs modernization, refactoring, or cleanup.
type DebtItem struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Component   string     `json:"component"`
	Severity    Severity   `json:"severity"`
	Status      Status     `json:"status"`
	EstHours    float64    `json:"est_hours"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
}

var ErrNotFound = errors.New("debt item not found")

// Store is a thread-safe in-memory repository for DebtItems. In production
// this would be backed by PostgreSQL or Cloud SQL; the interface is kept
// narrow so swapping in a real database layer later is a drop-in change.
type Store struct {
	mu    sync.RWMutex
	items map[string]*DebtItem
	seq   int
}

func NewStore() *Store {
	s := &Store{items: make(map[string]*DebtItem)}
	s.seed()
	return s
}

func (s *Store) nextID() string {
	s.seq++
	return itoa(s.seq)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

func (s *Store) seed() {
	seed := []*DebtItem{
		{Title: "Replace deprecated auth middleware", Description: "Legacy session middleware predates our SSO rollout and bypasses centralized token validation.", Component: "auth-service", Severity: SeverityCritical, Status: StatusOpen, EstHours: 16},
		{Title: "Remove synchronous DB calls from request path", Description: "Several handlers block on synchronous queries, causing p99 latency spikes under load.", Component: "policy-api", Severity: SeverityHigh, Status: StatusInProgress, EstHours: 24},
		{Title: "Migrate from callback-based error handling", Description: "Older modules use callback error patterns instead of the standard error-wrapping convention adopted in 2025.", Component: "billing-worker", Severity: SeverityMedium, Status: StatusOpen, EstHours: 8},
		{Title: "Consolidate duplicate validation logic", Description: "Input validation is reimplemented in three services instead of using the shared validation package.", Component: "quote-service", Severity: SeverityLow, Status: StatusOpen, EstHours: 4},
		{Title: "Upgrade unpinned transitive dependency", Description: "A transitive dependency has no version pin, risking a breaking change on next deploy.", Component: "notification-service", Severity: SeverityMedium, Status: StatusResolved, EstHours: 2},
	}
	now := time.Now()
	for i, it := range seed {
		it.ID = s.nextID()
		it.CreatedAt = now.Add(-time.Duration(24-i*3) * time.Hour)
		it.UpdatedAt = it.CreatedAt
		if it.Status == StatusResolved {
			t := now.Add(-time.Hour)
			it.ResolvedAt = &t
		}
		s.items[it.ID] = it
	}
}

func (s *Store) List(severity, status string) []*DebtItem {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*DebtItem, 0, len(s.items))
	for _, it := range s.items {
		if severity != "" && string(it.Severity) != severity {
			continue
		}
		if status != "" && string(it.Status) != status {
			continue
		}
		out = append(out, it)
	}
	return out
}

func (s *Store) Get(id string) (*DebtItem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	it, ok := s.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	return it, nil
}

func (s *Store) Create(it *DebtItem) *DebtItem {
	s.mu.Lock()
	defer s.mu.Unlock()
	it.ID = s.nextID()
	it.CreatedAt = time.Now()
	it.UpdatedAt = it.CreatedAt
	if it.Status == "" {
		it.Status = StatusOpen
	}
	s.items[it.ID] = it
	return it
}

func (s *Store) Update(id string, patch func(*DebtItem)) (*DebtItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	patch(it)
	it.UpdatedAt = time.Now()
	if it.Status == StatusResolved && it.ResolvedAt == nil {
		t := time.Now()
		it.ResolvedAt = &t
	}
	return it, nil
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return ErrNotFound
	}
	delete(s.items, id)
	return nil
}

// Metrics summarizes portfolio-level technical debt for the dashboard.
type Metrics struct {
	TotalOpen       int            `json:"total_open"`
	TotalInProgress int            `json:"total_in_progress"`
	TotalResolved   int            `json:"total_resolved"`
	BySeverity      map[string]int `json:"by_severity"`
	EstHoursOpen    float64        `json:"est_hours_open"`
}

func (s *Store) Metrics() Metrics {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m := Metrics{BySeverity: map[string]int{}}
	for _, it := range s.items {
		switch it.Status {
		case StatusOpen:
			m.TotalOpen++
			m.EstHoursOpen += it.EstHours
		case StatusInProgress:
			m.TotalInProgress++
			m.EstHoursOpen += it.EstHours
		case StatusResolved:
			m.TotalResolved++
		}
		m.BySeverity[string(it.Severity)]++
	}
	return m
}
