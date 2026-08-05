// Command vac runs an incremental vacuum against a SQLite database and prints
// the page counters before and after the run.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/ita-novator/sqlite-vac-cli/internal/sqlite"
	"github.com/ita-novator/sqlite-vac-cli/internal/vacuum"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "vac:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("vac", flag.ContinueOnError)
	fs.SetOutput(stdout)
	pages := fs.Int("pages", 200, "maximum number of free pages to release")
	binary := fs.String("sqlite", "sqlite3", "path to the sqlite3 shell")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: vac <database> [--pages N]")
	}

	runner := sqlite.New(*binary)
	service, err := vacuum.NewService(runner, vacuum.Plan{Pages: *pages})
	if err != nil {
		return err
	}
	if err := runner.Available(); err != nil {
		return err
	}

	report, err := service.Run(fs.Arg(0))
	if err != nil {
		return err
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%s\n", encoded)
	return nil
}
