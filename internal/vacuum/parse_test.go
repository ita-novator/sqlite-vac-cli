package vacuum_test

import (
	"testing"

	"github.com/ita-novator/sqlite-vac-cli/internal/vacuum"
)

func TestParseStatsRejectsBadRows(t *testing.T) {
	cases := map[string]string{
		"two columns": "4096|1200",
		"non numeric": "4096|many|1",
		"negative":    "4096|-1|1",
		"blank":       "   ",
	}
	for name, row := range cases {
		if _, err := vacuum.ParseStats(row); err == nil {
			t.Errorf("%s: expected an error for %q", name, row)
		}
	}
}

func TestParseStatsTrimsWhitespace(t *testing.T) {
	stats, err := vacuum.ParseStats(" 8192 | 40 | 4 ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.PageSize != 8192 || stats.PageCount != 40 || stats.FreelistCount != 4 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}
