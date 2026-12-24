package main

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/HardDie/cci-lint/pkg/tools"
)

const sumsName = "SHA512SUMS"

var (
	versionRe = regexp.MustCompile(`^(\d+(?:\.\d+)+)(?:-(\d+))?$`)
	sumRe     = regexp.MustCompile(`^([0-9a-f]{128}) [ *](\S+)$`)
)

type updater struct {
	gh     *github
	attest attestFunc // nil when provenance cannot be verified
	log    io.Writer
}

// manifest pins the newest release of each of the newest major versions of every tool.
func (u *updater) manifest(ctx context.Context, sources []source) (*tools.Manifest, error) {
	m := &tools.Manifest{Tools: map[string]tools.Tool{}}

	for _, src := range sources {
		if err := u.addSource(ctx, m, src); err != nil {
			return nil, fmt.Errorf("%s: %w", src.repo, err)
		}
	}

	return m, nil
}

func (u *updater) addSource(ctx context.Context, m *tools.Manifest, src source) error {
	rels, err := u.gh.releases(ctx, src.repo)
	if err != nil {
		return err
	}

	picked := newestPerMajor(rels, src.tagPrefix)
	if len(picked) == 0 {
		return fmt.Errorf("no releases tagged %s<version>", src.tagPrefix)
	}

	for _, spec := range src.tools {
		m.Tools[spec.name] = tools.Tool{Versions: []tools.Version{}}
	}

	for _, rel := range picked {
		fmt.Fprintf(u.log, "%s: %s\n", src.repo, rel.Tag)

		if err := u.addRelease(ctx, m, src, rel); err != nil {
			return fmt.Errorf("%s: %w", rel.Tag, err)
		}
	}

	return nil
}

func (u *updater) addRelease(ctx context.Context, m *tools.Manifest, src source, rel taggedRelease) error {
	assets := map[string]asset{}
	for _, a := range rel.Assets {
		assets[a.Name] = a
	}

	sums, err := u.sums(ctx, src.repo, rel.Tag, assets[sumsName])
	if err != nil {
		return err
	}

	for _, spec := range src.tools {
		v := tools.Version{Version: rel.version, Release: rel.name, Builds: map[string]tools.Build{}}

		for _, p := range platforms {
			b := tools.Build{Bin: binPath(spec.name, p)}

			for _, f := range spec.files(rel.version, p) {
				a, ok := assets[f.asset]
				if !ok {
					fmt.Fprintf(u.log, "  %s: no build for %s, %s is missing\n", spec.name, p, f.asset)
					break
				}

				if sums[f.asset] == "" || a.Size <= 0 {
					return fmt.Errorf("%s has no SHA-512 or no size", f.asset)
				}

				b.Files = append(b.Files, tools.File{
					URL:     assetURL(src.repo, rel.Tag, f.asset),
					SHA512:  sums[f.asset],
					Size:    a.Size,
					Archive: f.archive,
					Path:    f.path,
				})
			}

			if len(b.Files) == len(spec.files(rel.version, p)) {
				v.Builds[p.String()] = b
			}
		}

		// More likely the assets were renamed than every platform dropped.
		if len(v.Builds) == 0 {
			return fmt.Errorf("no builds of %s", spec.name)
		}

		t := m.Tools[spec.name]
		t.Versions = append(t.Versions, v)
		m.Tools[spec.name] = t
	}

	return nil
}

// sums downloads and verifies SHA512SUMS, and returns the hashes by file name.
func (u *updater) sums(ctx context.Context, repo, tag string, a asset) (map[string]string, error) {
	if a.Name == "" {
		return nil, fmt.Errorf("no %s", sumsName)
	}

	data, err := u.gh.get(ctx, assetURL(repo, tag, a.Name), "")
	if err != nil {
		return nil, err
	}

	hash := sha256.Sum256(data)
	if got := "sha256:" + hex.EncodeToString(hash[:]); got != a.Digest {
		return nil, fmt.Errorf("%s has digest %s, the API says %q", sumsName, got, a.Digest)
	}

	if u.attest != nil {
		bundles, err := u.gh.provenance(ctx, repo, a.Digest)
		if err != nil {
			return nil, fmt.Errorf("provenance of %s: %w", sumsName, err)
		}

		if err := u.attest(ctx, repo, data, bundles); err != nil {
			return nil, fmt.Errorf("provenance of %s: %w", sumsName, err)
		}
	}

	return parseSums(string(data))
}

// parseSums reads the output of sha512sum.
func parseSums(data string) (map[string]string, error) {
	sums := map[string]string{}

	for line := range strings.Lines(data) {
		m := sumRe.FindStringSubmatch(strings.TrimRight(line, "\r\n"))
		if m == nil {
			return nil, fmt.Errorf("%s: bad line %q", sumsName, line)
		}

		if _, dup := sums[m[2]]; dup {
			return nil, fmt.Errorf("%s: %s is listed twice", sumsName, m[2])
		}

		sums[m[2]] = m[1]
	}

	return sums, nil
}

type taggedRelease struct {
	release
	name    string // "22.1.8-6"
	version string // "22.1.8"
	numbers []int  // 22, 1, 8
	rebuild int    // 6
}

// newestPerMajor returns the highest release of each of the maxMajors highest major versions, newest first.
// It goes by version: old majors are rebuilt after new ones come out.
func newestPerMajor(rels []release, tagPrefix string) []taggedRelease {
	var tagged []taggedRelease

	for _, r := range rels {
		name, ok := strings.CutPrefix(r.Tag, tagPrefix)
		m := versionRe.FindStringSubmatch(name)

		if !ok || m == nil || r.Draft || r.Prerelease {
			continue
		}

		t := taggedRelease{release: r, name: name, version: m[1]}
		t.rebuild, _ = strconv.Atoi(m[2])

		for s := range strings.SplitSeq(m[1], ".") {
			n, _ := strconv.Atoi(s)
			t.numbers = append(t.numbers, n)
		}

		tagged = append(tagged, t)
	}

	slices.SortFunc(tagged, func(a, b taggedRelease) int {
		return cmp.Or(slices.Compare(b.numbers, a.numbers), cmp.Compare(b.rebuild, a.rebuild))
	})

	tagged = slices.CompactFunc(tagged, func(a, b taggedRelease) bool { return a.numbers[0] == b.numbers[0] })

	return tagged[:min(len(tagged), maxMajors)]
}
