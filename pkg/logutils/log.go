// Package logutils provides the leveled logger used across cci-lint.
package logutils

import (
	"fmt"
	"io"
	"sync"
)

// Log is the logger interface passed to every subsystem.
type Log interface {
	Debugf(format string, args ...any)
	Infof(format string, args ...any)
	Warnf(format string, args ...any)
	Errorf(format string, args ...any)
	// Child returns a logger that prefixes messages with name.
	Child(name string) Log
}

// StderrLog writes log lines to a writer, normally stderr.
type StderrLog struct {
	name    string
	verbose bool
	w       io.Writer
	mu      *sync.Mutex
}

// NewStderrLog returns a logger; debug and info lines are printed only when verbose is set.
func NewStderrLog(w io.Writer, verbose bool) *StderrLog {
	return &StderrLog{w: w, verbose: verbose, mu: &sync.Mutex{}}
}

func (l *StderrLog) Debugf(format string, args ...any) {
	if l.verbose {
		l.print("DEBUG", format, args...)
	}
}

func (l *StderrLog) Infof(format string, args ...any) {
	if l.verbose {
		l.print("INFO", format, args...)
	}
}

func (l *StderrLog) Warnf(format string, args ...any) {
	l.print("WARN", format, args...)
}

func (l *StderrLog) Errorf(format string, args ...any) {
	l.print("ERRO", format, args...)
}

func (l *StderrLog) Child(name string) Log {
	child := *l
	if l.name != "" {
		name = l.name + "/" + name
	}
	child.name = name

	return &child
}

func (l *StderrLog) print(level, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if l.name != "" {
		msg = "[" + l.name + "] " + msg
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	_, _ = fmt.Fprintf(l.w, "%s %s\n", level, msg)
}
