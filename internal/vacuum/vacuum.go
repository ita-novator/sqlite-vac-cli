// Package vacuum plans incremental vacuum runs against SQLite databases and
// reports the page counters observed before and after each run.
package vacuum

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrNotIncremental reports a database whose auto_vacuum mode is not
// incremental. SQLite silently ignores incremental_vacuum in that case.
var ErrNotIncremental = errors.New("vacuum: auto_vacuum is not INCREMENTAL")

// StatsQuery reads page size, page count and freelist count in one row.
const StatsQuery = "SELECT page_size, page_count, freelist_count FROM pragma_page_size, pragma_page_count, pragma_freelist_count;"

// AutoVacuumQuery reads the auto_vacuum mode; 2 means incremental.
const AutoVacuumQuery = "PRAGMA auto_vacuum;"

// PageStats mirrors the page counters SQLite exposes as pragmas.
type PageStats struct {
	PageSize      int64 `json:"page_size"`
	PageCount     int64 `json:"page_count"`
	FreelistCount int64 `json:"freelist_count"`
}

// Runner executes SQL against a single database file and returns raw output.
type Runner interface {
	Query(database, statement string) (string, error)
	Exec(database, statement string) error
}

// Plan is one incremental vacuum request.
type Plan struct {
	Pages int
}

// Validate rejects page budgets that SQLite would treat as unbounded.
func (p Plan) Validate() error {
	if p.Pages < 1 {
		return fmt.Errorf("vacuum: pages must be positive, got %d", p.Pages)
	}
	if p.Pages > 1000000 {
		return fmt.Errorf("vacuum: pages above 1000000 are not supported, got %d", p.Pages)
	}
	return nil
}

// Statement renders the incremental vacuum call for the plan.
func (p Plan) Statement() string {
	return fmt.Sprintf("PRAGMA incremental_vacuum(%d);", p.Pages)
}

// Report summarises a completed run.
type Report struct {
	Database       string    `json:"database"`
	PagesRequested int       `json:"pages_requested"`
	Before         PageStats `json:"before"`
	After          PageStats `json:"after"`
	ReclaimedPages int64     `json:"reclaimed_pages"`
	ReclaimedBytes int64     `json:"reclaimed_bytes"`
}

// Service couples a runner with a plan.
type Service struct {
	runner Runner
	plan   Plan
}

// NewService validates the plan before any SQL is sent.
func NewService(runner Runner, plan Plan) (*Service, error) {
	if runner == nil {
		return nil, errors.New("vacuum: runner is required")
	}
	if err := plan.Validate(); err != nil {
		return nil, err
	}
	return &Service{runner: runner, plan: plan}, nil
}

// Stats reads the current page counters for the database.
func (s *Service) Stats(database string) (PageStats, error) {
	out, err := s.runner.Query(database, StatsQuery)
	if err != nil {
		return PageStats{}, err
	}
	return ParseStats(out)
}

// Run performs the vacuum and returns the before and after report.
func (s *Service) Run(database string) (Report, error) {
	mode, err := s.runner.Query(database, AutoVacuumQuery)
	if err != nil {
		return Report{}, err
	}
	if strings.TrimSpace(mode) != "2" {
		return Report{}, ErrNotIncremental
	}
	before, err := s.Stats(database)
	if err != nil {
		return Report{}, err
	}
	if err := s.runner.Exec(database, s.plan.Statement()); err != nil {
		return Report{}, err
	}
	after, err := s.Stats(database)
	if err != nil {
		return Report{}, err
	}
	reclaimed := before.PageCount - after.PageCount
	return Report{
		Database:       database,
		PagesRequested: s.plan.Pages,
		Before:         before,
		After:          after,
		ReclaimedPages: reclaimed,
		ReclaimedBytes: reclaimed * before.PageSize,
	}, nil
}

// ParseStats decodes one pipe separated row of pragma output.
func ParseStats(out string) (PageStats, error) {
	line := strings.TrimSpace(out)
	if line == "" {
		return PageStats{}, errors.New("vacuum: empty pragma output")
	}
	fields := strings.Split(line, "|")
	if len(fields) != 3 {
		return PageStats{}, fmt.Errorf("vacuum: expected 3 columns, got %d", len(fields))
	}
	values := make([]int64, 3)
	for i, field := range fields {
		n, err := strconv.ParseInt(strings.TrimSpace(field), 10, 64)
		if err != nil {
			return PageStats{}, fmt.Errorf("vacuum: column %d is not an integer: %q", i+1, field)
		}
		if n < 0 {
			return PageStats{}, fmt.Errorf("vacuum: column %d is negative: %d", i+1, n)
		}
		values[i] = n
	}
	return PageStats{PageSize: values[0], PageCount: values[1], FreelistCount: values[2]}, nil
}
