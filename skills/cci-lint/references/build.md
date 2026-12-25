# Add cci-lint to the build

Goal: one `lint` target that everyone and CI can run. Adapt names and directories to the project, and follow its style.

## Contents

- CMake
- Make and Autotools
- Meson
- MSBuild
- Other build systems
- Lint in every build

## CMake

Put this into the top-level `CMakeLists.txt`. The first line must stand before `add_executable`, `add_library` and `add_subdirectory`.

```cmake
set(CMAKE_EXPORT_COMPILE_COMMANDS ON)
```

At the end of the file:

```cmake
find_program(CCI_LINT cci-lint HINTS "$ENV{HOME}/.local/bin")

if(CCI_LINT)
  add_custom_target(lint
    COMMAND ${CCI_LINT} run
    WORKING_DIRECTORY ${CMAKE_SOURCE_DIR}
    USES_TERMINAL VERBATIM)
  add_custom_target(lint-fix
    COMMAND ${CCI_LINT} run --fix
    WORKING_DIRECTORY ${CMAKE_SOURCE_DIR}
    USES_TERMINAL VERBATIM)
else()
  message(STATUS "cci-lint not found: no lint target. See https://harddie.github.io/cci-lint/install.html")
endif()
```

```sh
cmake -S . -B build
cmake --build build --target lint
```

- The Xcode and Visual Studio generators do not write `compile_commands.json`. Use Ninja for the build directory that cci-lint reads.
- If the build directory is not `build`, `out` or `cmake-build-*`, set `run.compile-commands` in `.cci-lint.yml`.
- If sources include generated headers, build once before linting, or add `add_dependencies(lint <target that generates them>)`.
- A library that others include with `add_subdirectory` should add the targets only if it is the top project: `if(CMAKE_SOURCE_DIR STREQUAL CMAKE_CURRENT_SOURCE_DIR)`.

## Make and Autotools

`compdb wrap` records the compiler calls of a real build. Replace `app` with the target that compiles all sources.

```make
CCI_LINT ?= cci-lint

compile_commands.json: Makefile
	$(CCI_LINT) compdb wrap -- $(MAKE) -B app

.PHONY: lint lint-fix
lint: compile_commands.json
	$(CCI_LINT) run

lint-fix: compile_commands.json
	$(CCI_LINT) run --fix
```

- Indent recipes with tabs.
- Only compiled files are recorded, so `-B` rebuilds everything.
- `wrap` must not build a target that depends on `lint`: that would never end.
- After adding or removing source files, delete `compile_commands.json` and run `make lint` again.
- A Makefile that calls the compiler by absolute path needs `compdb wrap --method=bear`, with Bear installed.
- Autotools: put the rules into `Makefile.am`, and run `configure` before, not inside `wrap`.

## Meson

Meson writes `compile_commands.json` into its build directory. In the top-level `meson.build`:

```meson
cci_lint = find_program('cci-lint', required: false)
if cci_lint.found()
  run_target('lint',
    command: ['sh', '-c', 'cd "$MESON_SOURCE_ROOT" && exec "$1" run', 'sh', cci_lint])
endif
```

```sh
meson setup builddir
meson compile -C builddir lint
```

For a build directory other than `builddir`, `build` or `out`, set `run.compile-commands`.

## MSBuild

Follow `cci-lint compdb detect` to get the database, or set `run.fallback`. Then add a target to `Directory.Build.targets` in the root of the solution:

```xml
<Project>
  <Target Name="CciLint">
    <Exec Command="cci-lint run" WorkingDirectory="$(MSBuildThisFileDirectory)" />
  </Target>
</Project>
```

```powershell
msbuild src\app.vcxproj -t:CciLint
```

Run it on one project, not on the solution: each run lints everything.

## Other build systems

`cci-lint compdb detect` also knows xmake, Bazel and Ninja. For any other build, record it:

```sh
cci-lint compdb wrap -- ./build.sh
```

Then add a task that calls `cci-lint run` to the runner that the project uses: just, mise, npm scripts or a shell script.

## Lint in every build

Issues then break the build. It is slower, and an old project will not build until its issues are fixed. Do it only if the user wants it, and keep a switch. Results are cached, so later runs check only what changed.

CMake, after the block above:

```cmake
option(CCI_LINT_ON_BUILD "Run cci-lint in every build" OFF)
if(CCI_LINT AND CCI_LINT_ON_BUILD)
  add_custom_target(lint-on-build ALL
    COMMAND ${CCI_LINT} run
    WORKING_DIRECTORY ${CMAKE_SOURCE_DIR}
    USES_TERMINAL VERBATIM)
endif()
```

```sh
cmake -S . -B build -DCCI_LINT_ON_BUILD=ON
cmake --build build
```

Make, as a target of its own:

```make
.PHONY: check-build
check-build: app
	$(MAKE) lint
```

To show issues without breaking the build, use `cci-lint run --issues-exit-code=0`.
