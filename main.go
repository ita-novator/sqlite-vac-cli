// Command vac runs an incremental vacuum against a SQLite database and prints
// the page counters before and after the run.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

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
	post := fs.String("post", "", "HTTP endpoint that receives the JSON report")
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

	if *post != "" {
		return send(*post, encoded)
	}
	return nil
}

// send posts the report to a collector and rejects non 2xx answers.
func send(endpoint string, body []byte) error {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(endpoint, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("post report: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("post report: unexpected status %s", resp.Status)
	}
	return nil
}
