# Compiler flags

clang-tidy, cppcheck and compiler warnings must see your code as your compiler does.
cci-lint reads the flags from `compile_commands.json`. It looks in the project directory, `build`, `out`, `cmake-build-*` and `builddir`.

```sh
cci-lint compdb detect
```

This names your build system and tells how to get the file.

| Build | Command |
|---|---|
| CMake | `cmake -B build -DCMAKE_EXPORT_COMPILE_COMMANDS=ON` |
| Make and others | `cci-lint compdb wrap -- make -j8`, from a clean build |
| clang `-MJ` files | `cci-lint compdb merge <dir>` |

## Without a build

Put the flags into the config:

```yaml
version: "1"
run:
  fallback:
    c-std: c99
    cxx-std: c++17
    include-dirs: [include]
    defines: [DEBUG=1]
```

`cci-lint compdb synth` writes a `compile_commands.json` from them. Add `--absolute` if an editor uses the file too.

## Cross compilers

This needs no setting. If the database names a gcc with a target in its name, such as `aarch64-linux-gnu-gcc`, cci-lint asks it for its target and system headers and passes them to clang-tidy and include-cleaner. Files built with `-nostdinc` get no system headers, as in your build.

- The compiler must run on the machine where you lint. Otherwise a warning says so, and the tools may read the headers of that machine.
- Calls with flags in a response file (`@file`) are not changed.

## Containers and other checkouts

A project often has one path on your machine and another in a container. `compdb wrap`, `merge` and `synth` therefore write paths below the project relative. Each run resolves them for the place where it runs, and does not change the file.

CMake and Meson write absolute paths. Convert their file on the machine that wrote it:

```sh
cci-lint compdb merge build/compile_commands.json
```

This writes `compile_commands.json` into the current directory, which cci-lint prefers to the one in `build`. Do it again after the build files change.

- The project is the directory of `.cci-lint.yml`, or the current directory if there is none.
- Paths outside the project, such as system headers, and paths in macros stay absolute.
- Only paths are converted, not flags. A database from macOS can have `-arch` or `-isysroot`, which a Linux compiler rejects or cannot use: create it in the container then. It works on both sides as far as the flags do.
- clangd does not understand the relative form. Use `--absolute` for it; that file works only at one path.
