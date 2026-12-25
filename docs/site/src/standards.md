# Coding standards

These presets turn on the checks for a coding standard:

| Preset | Standard | What runs |
|---|---|---|
| `cert-c` | SEI CERT C, rules | clang-tidy with the clang static analyzer, cppcheck and compiler warnings |
| `cert-c-recommendations` | SEI CERT C, recommendations | More checks of clang-tidy; use it with `cert-c` |
| `misra-c-2012` | MISRA C:2012 | cppcheck with its MISRA addon, and strict compiler warnings |
| `linux-kernel` | Linux kernel coding style | clang-format, naming, native linters |

```yaml
version: "1"
presets: [cert-c, cert-c-recommendations]
```

Issues then name the rules that they are about:

```text
src/a.c:12:5: the value returned by this function should not be disregarded (cert-err33-c) [CERT ERR33-C] (clang-tidy)
```

`json` output has them in `Rules`, and `sarif` output has them as taxa too.

## What is checked

No tool finds every violation, and some rules need a person.
A run without issues says that the checks found nothing. **It does not say that the code complies with the standard.**

```sh
cci-lint standards list
cci-lint standards coverage cert-c
cci-lint standards coverage cert-c --status none                         # rules for manual review
cci-lint standards coverage misra-c-2012 --format markdown > coverage.md # for your audit documents
```

| Coverage | Meaning |
|---|---|
| `full` | The checks find all violations that a tool can decide |
| `partial` | The checks find some violations; review the rest by hand |
| `none` | No check; review by hand |

`--status` and `--category` choose rules, and `--format json` is for scripts.
The same tables are on the page with all [rules](standards-coverage.md).
They are about the presets as they are: a check that your config turns off finds nothing.

## MISRA C

The MISRA addon of cppcheck is a Python program, so Python 3 must be installed.

The texts of the rules are not free, and cci-lint does not have them: issues show only the number of the rule.
If you have a license, put the texts in a file in the format of cppcheck and name it in the config:

```yaml
version: "1"
presets: [misra-c-2012]
linters:
  settings:
    cppcheck:
      misra:
        rule-texts: misra-rules.txt
```

Don't publish that file or reports with its texts.
