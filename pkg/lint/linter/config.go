package linter

import "slices"

// Config is a registry entry: a linter plus its metadata.
// Build it with NewConfig and the With* methods.
type Config struct {
	Linter Linter
	Groups []string
	// Since is the cci-lint version that added the linter.
	Since string
	// URL points to the linter's documentation.
	URL string
}

// NewConfig starts a registry entry for l.
func NewConfig(l Linter) *Config {
	return &Config{Linter: l}
}

// Name returns the linter name.
func (c *Config) Name() string {
	return c.Linter.Name()
}

// WithSince sets the cci-lint version that added the linter.
func (c *Config) WithSince(version string) *Config {
	c.Since = version
	return c
}

// WithURL sets the documentation URL.
func (c *Config) WithURL(url string) *Config {
	c.URL = url
	return c
}

// WithGroups adds the groups (config.GroupStandard, config.GroupFast) the linter belongs to.
func (c *Config) WithGroups(groups ...string) *Config {
	c.Groups = append(c.Groups, groups...)
	return c
}

// InGroup reports whether the linter belongs to group.
func (c *Config) InGroup(group string) bool {
	return slices.Contains(c.Groups, group)
}
