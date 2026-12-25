# Process Plugins

A process plugin is any executable that reads one JSON request from stdin and writes one JSON response to stdout. The code is in `pkg/cclinters/processplugin`; the protocol types are in `protocol.go`.

## Config

```yaml
version: "1"
linters:
  enable: [no-printf]
  custom:
    no-printf:
      type: process
      path: python3
      args: [tools/no_printf.py]
      description: Reports calls of printf.
      settings:
        replacement: log_info
```

* `path` without a slash is searched on `PATH`. With a slash it is relative to the directory of the config file.
* The working directory is the directory of the config file, so relative `args` work too.
* A script can be the `path` itself if it is executable and has a `#!` line. On Windows only `.exe` and the other extensions of `PATHEXT` can start, so name the interpreter in `path` and the script in `args` if the project is built there too.

`timeout: 1m` kills the program after that time; there is no limit by default, and `tools.timeout` does not apply. Results of programs are not cached.

## Life of a plugin

The program is started once per run, with all files, and counts for `run.concurrency` as one process. It should read all of stdin, write the response and exit with 0. It must not change the files.

* Exit code 0 means that the check is complete, with or without issues. **Do not exit with 1 because there are issues.**
* Any other exit code is a failure of the linter: cci-lint prints the end of stderr and exits with 3. Issues in a valid response are still printed.
* stderr is for messages to people. They are shown with `-v`, and when the plugin fails.
* stdout is only for the response. Anything else there is an error.
* When the run times out the process is killed.

The environment is that of cci-lint, with `LC_ALL=C`. Read stdin and the files as bytes and decode JSON as UTF-8, whatever the locale says.

## Request

```json
{
  "version": 1,
  "linter": "no-printf",
  "base_dir": "/home/me/project",
  "fix": false,
  "settings": {"replacement": "log_info"},
  "files": [
    {"path": "/home/me/project/src/main.c", "language": "c"},
    {"path": "/home/me/project/src/util.h", "language": "c"}
  ],
  "main_files": [
    {
      "path": "/home/me/project/src/main.c",
      "language": "c",
      "compile_commands": [
        {"directory": "/home/me/project/build", "arguments": ["cc", "-I../include", "-DNDEBUG", "../src/main.c"]}
      ]
    }
  ]
}
```

| Field | Meaning |
|---|---|
| `version` | Version of the protocol, 1. |
| `linter` | The name in `linters.custom`. |
| `base_dir` | Absolute directory of the config file. |
| `fix` | True with `--fix`. Fixes may always be sent; if they are costly, skip them when it is false. |
| `settings` | `settings` of the config as they are; `{}` if there are none. |
| `files` | The files to check, headers included. Only issues in them are reported. |
| `files[].path` | Absolute, with the separators of the OS. |
| `files[].language` | `c` or `c++`. For `.h` it follows `run.headers`. |
| `main_files` | Only with `compiler-flags: true`: the files to run a compiler front end on. |
| `main_files[].compile_commands` | At least one call. Several mean that the build compiles the file in several ways. |

### Compiler calls

* Headers are normally not in `main_files`: check them through the sources that include them. With headers only, each header is a main file.
* A main file may be missing in `files`. With `--new` and the like, `files` has the changed files, and `main_files` the sources that include a changed header.
* The calls are cleaned for checking. Flags that write files (`-c`, `-o`, `-MD`), `-Werror` and precompiled headers are removed. The rest is as in the build, the compiler in `arguments[0]` included.
* To run the compiler, add `-fsyntax-only` (`/Zs` for `cl` and `clang-cl`) and use `directory` as the working directory. Without it the compiler would write files.
* Without a compilation database the calls come from `run.fallback`.

## Response

```json
{
  "version": 1,
  "issues": [
    {
      "text": "do not call printf",
      "file": "src/main.c",
      "line": 12,
      "column": 3,
      "severity": "warning",
      "fix": {"edits": [{"start": 240, "end": 246, "new_text": "log_info"}]}
    }
  ],
  "error": ""
}
```

| Field | Meaning |
|---|---|
| `version` | Required, 1. |
| `issues` | May be missing if there are none. |
| `issues[].text` | Required. Several lines are joined into one. |
| `issues[].file` | Required. Absolute, or relative to `base_dir`; `/` works on every OS. |
| `issues[].line` | Required, from 1. Use 1 for an issue about the whole file. |
| `issues[].column` | From 1, in bytes. Missing or 0 means unknown. |
| `issues[].severity` | Any word, usually `error`, `warning` or `info`. `severity` in the config wins. |
| `issues[].fix.edits` | A change that is right in all cases: `--fix` makes it without asking. All edits are made, or none. |
| `edits[].start`, `end` | Required. Byte offsets from 0 in the file of the issue, as it is on disk; `end` is not included. |
| `edits[].new_text` | Required; `""` deletes. |
| `error` | The check is not complete. The issues are printed, and the run fails with this message. |

* The edits of one issue must be in order, must not overlap and must be inside of the file. They can only change the file of the issue.
* A response that breaks a rule is an error as a whole; none of its issues is used.
* Repeated issues and issues outside of `files` are dropped silently (`-v` has their number).
* The linter name is always the name in the config; a plugin can't report for another one.

## Versions

New optional fields may come without a new version, so ignore the ones you do not know; cci-lint does the same. The version changes only when old plugins would break. A plugin should fail on a version that it does not know.

## Example

`tools/no_printf.py`:

```python
#!/usr/bin/env python3
import json
import re
import sys

request = json.load(sys.stdin.buffer)
if request["version"] != 1:
    sys.exit("unknown protocol version")

replacement = request["settings"].get("replacement")
issues = []

for file in request["files"]:
    with open(file["path"], "rb") as f:
        source = f.read()  # bytes: offsets and columns count them
    for match in re.finditer(rb"\bprintf\b(?=\s*\()", source):
        start, end = match.span()
        issue = {
            "text": "do not call printf",
            "file": file["path"],
            "line": source.count(b"\n", 0, start) + 1,
            "column": start - source.rfind(b"\n", 0, start),
        }
        if replacement:
            issue["fix"] = {"edits": [{"start": start, "end": end, "new_text": replacement}]}
        issues.append(issue)

json.dump({"version": 1, "issues": issues}, sys.stdout)
```

It also finds `printf` in comments and strings; a real rule needs a parser, such as tree-sitter or libclang.

To try a plugin without cci-lint, pipe a request into it:

```sh
echo '{"version": 1, "settings": {}, "files": [{"path": "src/main.c", "language": "c"}]}' | python3 tools/no_printf.py
```
