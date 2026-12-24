package compdb

// FirstIncluders returns, for each of files, the index of the first entry whose main file
// includes it, directly or through other headers, or -1. Files are absolute paths.
//
// The entries need not come from a database. Includes are found as by Database.Includer.
// A file is scanned once per search path, and only until all of files are found.
func FirstIncluders(entries []Entry, files []string) []int {
	x := newIncludeIndex()
	res := make([]int, len(files))

	for n, file := range files {
		res[n] = -1
		if i, ok := x.find(entries, file); ok {
			res[n] = i
		}
	}

	return res
}
