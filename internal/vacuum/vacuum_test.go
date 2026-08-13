package vacuum

import (
	"errors"
	"testing"
)

type fakeRunner struct {
	autoVacuum string
	stats      []string
	statsErr   error
	execErr    error
	executed   []string
}

func (f *fakeRunner) Query(database, statement string) (string, error) {
	switch statement {
	case AutoVacuumQuery:
		return f.autoVacuum, nil
	case StatsQuery:
		if f.statsErr != nil {
			return "", f.statsErr
		}
		if len(f.stats) == 0 {
			return "", errors.New("no stats queued")
		}
		out := f.stats[0]
		f.stats = f.stats[1:]
		return out, nil
	}
	return "", errors.New("unexpected query: " + statement)
}

func (f *fakeRunner) Exec(database, statement string) error {
	f.executed = append(f.executed, statement)
	return f.execErr
}

func TestPlanValidate(t *testing.T) {
	if err := (Plan{Pages: 0}).Validate(); err == nil {
		t.Fatal("expected zero pages to be rejected")
	}
	if err := (Plan{Pages: 200}).Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := (Plan{Pages: 200}).Statement(); got != "PRAGMA incremental_vacuum(200);" {
		t.Fatalf("unexpected statement: %s", got)
	}
}

func TestParseStats(t *testing.T) {
	stats, err := ParseStats("4096|1200|300\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.PageSize != 4096 || stats.PageCount != 1200 || stats.FreelistCount != 300 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	if _, err := ParseStats("4096|1200"); err == nil {
		t.Fatal("expected a column count error")
	}
	if _, err := ParseStats(""); err == nil {
		t.Fatal("expected an empty output error")
	}
}

func TestRunReportsReclaimedPages(t *testing.T) {
	runner := &fakeRunner{autoVacuum: "2", stats: []string{"4096|1200|300\n", "4096|1140|240\n"}}
	service, err := NewService(runner, Plan{Pages: 200})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	report, err := service.Run("app.db")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if report.ReclaimedPages != 60 || report.ReclaimedBytes != 60*4096 {
		t.Fatalf("unexpected reclaim: %+v", report)
	}
	if len(runner.executed) != 1 || runner.executed[0] != "PRAGMA incremental_vacuum(200);" {
		t.Fatalf("unexpected statements: %v", runner.executed)
	}
}

func TestRunRejectsNonIncrementalDatabase(t *testing.T) {
	runner := &fakeRunner{autoVacuum: "0"}
	service, err := NewService(runner, Plan{Pages: 50})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := service.Run("app.db"); !errors.Is(err, ErrNotIncremental) {
		t.Fatalf("expected ErrNotIncremental, got %v", err)
	}
	if len(runner.executed) != 0 {
		t.Fatalf("vacuum ran on a non incremental database: %v", runner.executed)
	}
}

func TestRunStopsWhenVacuumFails(t *testing.T) {
	runner := &fakeRunner{autoVacuum: "2", stats: []string{"4096|1200|300\n"}, execErr: errors.New("disk full")}
	service, err := NewService(runner, Plan{Pages: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := service.Run("app.db"); err == nil {
		t.Fatal("expected the exec error to surface")
	}
}
