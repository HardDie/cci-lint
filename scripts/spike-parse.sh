#!/usr/bin/env bash
# Parses the Stage 2 corpus with `cci-lint debug parse` (ADR 002).
#
# Four setups, reports in docs/spikes/:
#   raw:      every file; `.h` as C, then `.h` as C++.
#   real:     vendored and generated files skipped; `.h` grammar per path.
#   real-mac: real, plus known calling-convention and inline macros expanded.
#   product:  real, plus what native linters do: built-in macro sets, split conditionals.
# The filters below are spike settings, not product defaults.
# Writes JSON and CSV per run, plus summary.txt, into the results dir.
# Run `mise run spike:corpus` first.
# The macros_* arrays are read by name.
# shellcheck disable=SC2034,SC2154

set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
corpus="${CCI_LINT_CORPUS_DIR:-$root/.cache/spike/corpus}"
results="${CCI_LINT_SPIKE_RESULTS:-$root/.cache/spike/results}"
bin="$root/bin/cci-lint"

if [ ! -x "$bin" ]; then
	bin="$bin.exe"
fi

names=(doom quake quake3 doom3bfg)

# Vendored code: SDKs, libraries, a compiler with its test suite.
vendored=(
	'/(dxsdk|scitech|jpeg-6|jpeg6|zlib)/'
	'^quake3/lcc/'
	'^doom3bfg/doomclassic/timidity/'
	'^quake3/code/qcommon/unzip\.c$'
	'^quake/WinQuake/mpdosock\.h$'
	'^doom3bfg/neo/renderer/OpenGL/w?glext\.h$'
)

# Generated or non-C files: data tables included mid-initializer,
# assembler headers, MSVC resource headers.
generated=(
	'/(adivtab|anorm_dots|anorms|gl_warp_sin|block8|block16)\.h$'
	'/(quakeasm|qasm|opstrings)\.h$'
	'/resource\.h$'
)

# `.h` grammar per path; the rest use C.
header_cpp=(
	'^doom3bfg/'
	'^quake3/(q3radiant|code/splines)/'
	'^quake3/libs/str\.h$'
)

# Known macros per corpus, as a project config would list them:
# calling conventions, linkage, inline and alignment keywords.
# Picked from the error lines of the "real" run, so an upper bound for such a list.
macros_doom=(far interrupt)
macros_quake=(APIENTRY WINAPI PASCAL FAR)
macros_quake3=(
	APIENTRY WINAPI CALLBACK QDECL FAR GLOBAL MAC_STATIC
	CONST=const ID_INLINE=inline
)
macros_doom3bfg=(
	APIENTRY WINAPI CALLBACK VPCALL ALIGNTYPE16 'ALIGN16(x)=x' VERIFY_FORMAT_STRING
	ID_INLINE=inline ID_FORCE_INLINE=inline ID_FORCEINLINE=inline
	ID_INLINE_EXTERN=inline ID_FORCE_INLINE_EXTERN=inline
)

real_flags=()
for re in "${vendored[@]}" "${generated[@]}"; do
	real_flags+=(--exclude "$re")
done
for re in "${header_cpp[@]}"; do
	real_flags+=(--h-lang-path "$re=c++")
done

mkdir -p "$results"
summary="$results/summary.txt"
: >"$summary"

# run TAG TITLE ARGS... writes TAG.json and TAG.csv and appends to summary.txt.
run() {
	local tag="$1" title="$2"
	shift 2

	echo "== $title" | tee -a "$summary"
	"$bin" debug parse --live --top 10 -o "$results/$tag.json" "$@" | tee -a "$summary"
	"$bin" debug parse --live -o "$results/$tag.csv" "$@" >/dev/null
}

# Paths in the output start with the corpus name, e.g. "quake/WinQuake/r_main.c".
cd "$corpus"

for name in "${names[@]}"; do
	run "$name.h-c" "$name, raw, .h as c" --h-lang c "$name"
	run "$name.h-cpp" "$name, raw, .h as c++" --h-lang c++ "$name"
	run "$name.real" "$name, real" "${real_flags[@]}" "$name"

	mac_flags=()
	eval 'list=("${macros_'"$name"'[@]}")'
	for m in "${list[@]}"; do
		mac_flags+=(--macro "$m")
	done

	run "$name.real-mac" "$name, real + macros" "${real_flags[@]}" "${mac_flags[@]}" "$name"
	run "$name.product" "$name, product" "${real_flags[@]}" \
		--macro-set windows --macro-set idtech --split-conditionals "$name"
done

run "id-c.h-c" "id-c (doom quake quake3), raw, .h as c" --h-lang c doom quake quake3
run "id-c.h-cpp" "id-c (doom quake quake3), raw, .h as c++" --h-lang c++ doom quake quake3
run "id-c.real" "id-c (doom quake quake3), real" "${real_flags[@]}" doom quake quake3

echo "results: $results"
