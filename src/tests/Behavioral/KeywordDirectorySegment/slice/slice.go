// Package sl lives in a directory named slice, which is not a C# keyword but is a name go2cs reserves for golib, so
// the declared namespace segment is renamed (KeywordDirectorySegment.Δslice). Every importer must spell the segment
// the same way, or it names a namespace that does not exist.
package sl

// Count counts its arguments.
func Count(items ...string) int { return len(items) }
