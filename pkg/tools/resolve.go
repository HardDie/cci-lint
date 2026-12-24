package tools

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"runtime"
	"slices"

	"github.com/HardDie/cci-lint/pkg/config"
)

// Status tells whether a program can be used.
type Status string

const (
	StatusOK Status = "ok"
	// StatusWarning is a program that runs, but has another version than the wanted one or an unknown one.
	StatusWarning Status = "warning"
	// StatusMissing is a managed tool that is not installed; Resolver.Install can change that.
	StatusMissing Status = "missing"
	// StatusUnsupported is a managed tool without a build for this platform.
	StatusUnsupported Status = "unsupported"
	StatusError       Status = "error"
)

// Program is what a tool name means with the config of the user on this machine.
type Program struct {
	Name string
	// Source is one of the config.Source* constants.
	Source string
	// Wanted is the pinned version of a managed tool. For the other sources it is the version from
	// the config, which may be a leading part, such as "23". It is "" if any version will do.
	Wanted string
	// Found is the version of the program, or "" if it is unknown.
	Found string
	// Path is absolute. It is "" if nothing was found.
	Path   string
	Status Status
	// Err is the reason for any status but StatusOK, with a hint for the user.
	Err error
}

// Usable tells whether linters may run the program.
func (p Program) Usable() bool {
	return p.Status == StatusOK || p.Status == StatusWarning
}

func (p Program) with(status Status, err error) Program {
	p.Status, p.Err = status, err
	return p
}

// Resolver finds the programs that the config asks for.
type Resolver struct {
	// OnDownload, if set, is called before each download.
	OnDownload func(p Program, f File)

	manifest *Manifest
	store    *Store
	cfg      *config.Config
	wd       string
	goos     string
	goarch   string
}

// NewResolver returns a resolver; wd is the working directory, see config.Config.ToolPath.
func NewResolver(m *Manifest, s *Store, cfg *config.Config, wd string) *Resolver {
	return &Resolver{manifest: m, store: s, cfg: cfg, wd: wd, goos: runtime.GOOS, goarch: runtime.GOARCH}
}

// Names returns all known tools, sorted.
func (r *Resolver) Names() []string {
	return slices.Sorted(maps.Keys(r.manifest.Tools))
}

// Resolve finds a tool. It downloads nothing.
//
// System and path tools are run to learn their version. Managed ones are not, which keeps
// every run cheap: their version is known. Use Check to make sure that they start.
// If ctx is done, the result means nothing.
func (r *Resolver) Resolve(ctx context.Context, name string) Program {
	tool := r.cfg.Tools.Tool(name)
	p := Program{Name: name, Source: tool.Source, Wanted: tool.Version}

	if _, err := r.manifest.Tool(name); err != nil {
		return p.with(StatusError, err)
	}

	switch tool.Source {
	case config.SourceSystem:
		return p.local(FindSystem(ctx, name, p.Wanted))
	case config.SourcePath:
		return p.local(FindPath(ctx, r.cfg.ToolPath(name, r.wd), p.Wanted))
	}

	p, release, b := r.managed(p)
	if p.Err != nil {
		return p
	}

	bin, ok := r.store.Lookup(name, release, b)
	if !ok {
		return p.with(StatusMissing, errors.New(`not installed; run "cci-lint doctor --install"`))
	}

	p.Path, p.Found = bin, p.Wanted

	return p.with(StatusOK, nil)
}

// Install is Resolve that also downloads a missing managed tool.
// A download that differs from the manifest gives a *MismatchError in Program.Err.
func (r *Resolver) Install(ctx context.Context, name string) Program {
	p := r.Resolve(ctx, name)
	if p.Status != StatusMissing {
		return p
	}

	_, release, b := r.managed(p)

	r.store.OnDownload = func(f File) {
		if r.OnDownload != nil {
			r.OnDownload(p, f)
		}
	}

	bin, err := r.store.Install(ctx, name, release, b)
	if err != nil {
		return p.with(StatusError, err)
	}

	p.Path, p.Found = bin, p.Wanted

	return p.with(StatusOK, nil)
}

// Check runs an installed managed tool to make sure that it starts on this machine.
func (r *Resolver) Check(ctx context.Context, p Program) Program {
	if p.Source != config.SourceManaged || p.Status != StatusOK {
		return p
	}

	return p.local(inspect(ctx, p.Path, p.Wanted))
}

// managed picks the pinned build for p. Program.Err is set if there is none.
func (r *Resolver) managed(p Program) (_ Program, release string, b Build) {
	if len(r.manifest.Tools[p.Name].Versions) == 0 {
		return p.unsupported(errors.New("no managed builds yet")), "", Build{}
	}

	v, err := r.manifest.Version(p.Name, r.cfg.Tools.Tool(p.Name).Version)
	if err != nil {
		return p.with(StatusError, err), "", Build{} // the config asks for a version that is not pinned
	}

	p.Wanted = v.Version

	b, err = v.Build(r.goos, r.goarch)
	if err != nil {
		return p.unsupported(err), "", Build{}
	}

	return p, v.Release, b
}

func (p Program) unsupported(err error) Program {
	return p.with(StatusUnsupported,
		fmt.Errorf("%w; install it yourself and set \"source: system\" in tools.%s of the config", err, p.Name))
}

// local fills p with what was learned by running the program.
func (p Program) local(l Local, err error) Program {
	p.Path, p.Found = l.Path, l.Version

	switch {
	case errors.Is(err, ErrNoVersion):
		// It runs. A vendor may print the version in its own way.
		return p.with(StatusWarning, err)
	case err != nil:
		return p.with(StatusError, err)
	case !l.Matches:
		return p.with(StatusWarning, fmt.Errorf("found version %s, want %s", l.Version, p.Wanted))
	default:
		return p.with(StatusOK, nil)
	}
}
