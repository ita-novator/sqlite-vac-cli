// Package sqlite runs SQL statements through the sqlite3 command line shell,
// which keeps the tool free of cgo and of Go driver dependencies.
package sqlite

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Runner shells out to sqlite3.
type Runner struct {
	Binary string
}

// New returns a runner for the given binary, defaulting to "sqlite3".
func New(binary string) *Runner {
	if binary == "" {
		binary = "sqlite3"
	}
	return &Runner{Binary: binary}
}

// Available reports whether the sqlite3 binary can be found on PATH.
func (r *Runner) Available() error {
	if _, err := exec.LookPath(r.Binary); err != nil {
		return fmt.Errorf("sqlite: binary %q not found: %w", r.Binary, err)
	}
	return nil
}

// Query runs a statement in list mode with a pipe separator.
func (r *Runner) Query(database, statement string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(r.Binary, "-batch", "-noheader", "-separator", "|", database)
	cmd.Stdin = strings.NewReader(statement + "\n")
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("sqlite: %s: %w: %s", statement, err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// Exec runs a statement and discards any rows it returns.
func (r *Runner) Exec(database, statement string) error {
	_, err := r.Query(database, statement)
	return err
}
