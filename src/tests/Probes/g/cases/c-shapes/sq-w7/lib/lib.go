package sqlite3

// modernc.org/sqlite/lib's shape (sqlite-cs W7): an exported alias declared ABOVE the anonymous struct its chain
// reaches, the middle link declared below both (sqlite.go:4702, :9300, :48415).
type Sqlite3_vtab_cursor = sqlite3_vtab_cursor

type Tsqlite3_vtab_cursor = struct {
	FpVtab uintptr
}

func Open() Sqlite3_vtab_cursor { return Sqlite3_vtab_cursor{FpVtab: 7} }

type sqlite3_vtab_cursor = Tsqlite3_vtab_cursor
