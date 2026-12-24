package bannedapi

import "github.com/HardDie/cci-lint/pkg/config"

// DefaultFunctions is the built-in list. It has only functions that can't be used safely, or that
// have a clearly better one next to them. strncpy, strtok and scanf are not here on purpose:
// they have correct uses, and no replacement in every C library.
var DefaultFunctions = []config.BannedFunction{
	{Name: "gets", Message: "use fgets"},
	{Name: "mktemp", Message: "use mkstemp"},
	{Name: "sprintf", Message: "use snprintf"},
	{Name: "strcat", Message: "use snprintf, or memcpy with a length check"},
	{Name: "strcpy", Message: "use snprintf, or memcpy with a length check"},
	{Name: "tempnam", Message: "use mkstemp or tmpfile"},
	{Name: "tmpnam", Message: "use mkstemp or tmpfile"},
	{Name: "vsprintf", Message: "use vsnprintf"},
	{Name: "wcscat", Message: "use swprintf, or wmemcpy with a length check"},
	{Name: "wcscpy", Message: "use swprintf, or wmemcpy with a length check"},
}
