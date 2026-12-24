package config

import "time"

// Run holds the "run" section.
type Run struct {
	// Timeout stops the whole run; 0 disables it.
	Timeout time.Duration `mapstructure:"timeout"`
	// Concurrency is the number of linters run at once; 0 means the number of CPUs.
	Concurrency int `mapstructure:"concurrency"`
}
