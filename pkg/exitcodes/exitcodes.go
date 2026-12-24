// Package exitcodes defines the process exit codes of cci-lint.
package exitcodes

import "fmt"

// Exit codes follow golangci-lint where the meaning is the same.
const (
	Success              = 0
	IssuesFound          = 1
	Failure              = 3
	Timeout              = 4
	NoSourceFiles        = 5
	NoConfigFileDetected = 6
)

// ExitError carries an exit code through the command layer.
// Err may be nil when the code speaks for itself (for example IssuesFound).
type ExitError struct {
	Code int
	Err  error
}

// New returns an ExitError with the given code and cause.
func New(code int, err error) *ExitError {
	return &ExitError{Code: code, Err: err}
}

func (e *ExitError) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("exit code %d", e.Code)
	}

	return e.Err.Error()
}

func (e *ExitError) Unwrap() error {
	return e.Err
}
