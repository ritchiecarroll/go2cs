package sqlite3

// modernc.org/sqlite/lib's shape: a C struct typedef transpiled as an ALIAS of an anonymous struct type, in a package
// whose name (sqlite3) differs from its directory (lib).
type Tindex_constraint = struct {
	FiColumn int32
	Fop      uint8
}
