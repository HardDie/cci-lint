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

`cci-lint compdb synth` writes a `compile_commands.json` from them, for editors and other tools.
