module example.com/nogoto

go 1.27.5

// "cci-lint custom" adds the rest, so this file has no list of indirect modules to keep up to date.
require github.com/HardDie/cci-lint v0.0.0

replace github.com/HardDie/cci-lint => ../../../..
