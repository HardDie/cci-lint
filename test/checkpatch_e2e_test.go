//go:build e2e

package test

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeCheckpatch reports trailing spaces and, with --strict, tabs. Like the real script it gets
// the lines from a shell command and prints the name as it was given.
const fakeCheckpatch = `use strict;
use warnings;
use Getopt::Long qw(:config no_auto_abbrev);

my ($strict, $file, $ignore) = (0, 0, '');
my %other;
GetOptions(\%other, 'strict!' => \$strict, 'file!' => \$file, 'ignore=s' => \$ignore, 'tree!', 'git!', 'fix!',
	'fix-inplace!', 'showfile!', 'terse!', 'show-types!', 'summary!', 'no-color', 'max-line-length=i', 'types=s')
	or exit(1);
die "want --file\n" if (!$file);

my $clean = 1;
sub report {
	my ($name, $line, $level, $type, $msg) = @_;
	return if ($type eq $ignore);
	print "$name:$line: $level:$type: $msg\n";
	$clean = 0;
}

foreach my $name (@ARGV) {
	open(my $in, '-|', "diff -u /dev/null $name") or die;
	while (<$in>) {
		next if ($. <= 3);
		report($name, $. - 3, 'ERROR', 'TRAILING_WHITESPACE', 'trailing whitespace') if (/ $/);
		report($name, $. - 3, 'CHECK', 'TABS', 'a tab') if ($strict && /\t/);
	}
}
exit($clean ? 0 : 1);
`

func TestCheckpatch(t *testing.T) {
	if _, err := exec.LookPath("perl"); err != nil {
		t.Skip("no perl")
	}

	if _, err := exec.LookPath("diff"); err != nil || runtime.GOOS == "windows" {
		t.Skip("the script needs a Unix shell and diff")
	}

	dir := t.TempDir()
	conf := "version: \"1\"\nlinters:\n  default: none\n  enable: [checkpatch]\n"

	writeFile(t, filepath.Join(dir, ".cci-lint.yml"), conf)
	writeFile(t, filepath.Join(dir, "a.c"), "int a; \n\tint b;\n")
	writeFile(t, filepath.Join(dir, "$(touch hacked).c"), "int c;\nint d; \n")
	writeFile(t, filepath.Join(dir, "clean.cpp"), "int a; \n")

	r := cciLint(t, dir, "run")
	assert.NotEqual(t, 0, r.code)
	assert.Contains(t, r.stderr, "no checkpatch.pl")

	writeFile(t, filepath.Join(dir, "kernel.pl"), fakeCheckpatch)
	writeFile(t, filepath.Join(dir, ".cci-lint.yml"), conf+
		"  settings:\n    checkpatch: {path: kernel.pl, strict: true}\n")

	for range 2 { // the second time from the cache
		r = cciLint(t, dir, "run")
		assert.Equal(t, 1, r.code, r.stderr)
		assert.Contains(t, r.stdout, "$(touch hacked).c:2: trailing whitespace (TRAILING_WHITESPACE) (checkpatch)")
		assert.Contains(t, r.stdout, "a.c:1: trailing whitespace (TRAILING_WHITESPACE) (checkpatch)")
		assert.Contains(t, r.stdout, "a.c:2: a tab (TABS) (checkpatch)")
		assert.NotContains(t, r.stdout, "clean.cpp")
	}

	matches, err := filepath.Glob(filepath.Join(dir, "hacked*"))
	require.NoError(t, err)
	assert.Empty(t, matches, "the name of a file was run")

	writeFile(t, filepath.Join(dir, ".cci-lint.yml"), conf+
		"  settings:\n    checkpatch: {path: kernel.pl, ignore: [TRAILING_WHITESPACE]}\n")

	r = cciLint(t, dir, "run")
	assert.Equal(t, 0, r.code, r.stdout+r.stderr)
}
