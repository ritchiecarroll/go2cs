# The hand-written parts of the pages of go-sqlite3-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'an SQLite driver for Go''s database/sql'
    Source  = 'https://github.com/mattn/go-sqlite3'
    Cgo     = $true
    About   = '[mattn/go-sqlite3](https://github.com/mattn/go-sqlite3) is an SQLite driver for Go''s database/sql. It calls SQLite''s own C code, and so does this package: the driver is converted to C#, and SQLite is compiled from the C source that the module carries. It is for converted Go code that uses it. New C# code has Microsoft.Data.Sqlite.

The package holds the native library for Windows (x64), Linux (x64 and arm64) and macOS (x64 and arm64). A program that uses it is built and run without a C compiler.'
    NewCode = 'New C# code has Microsoft.Data.Sqlite.'
    Limits  = @(
        'To convert a Go program that uses this package: one that only imports the driver, with `import _ "github.com/mattn/go-sqlite3"`, needs nothing more. One that names it, for example `sqlite3.Error` or `sqlite3.SQLiteDriver`, is converted with `go2cs -recurse=nuget -cgo`, and that conversion needs a C compiler. Without `-cgo` it stops with the error `GO2CS2001`, which names the Go file and ends with "convert with -cgo, or import the package for its registration alone, as _".'
        'The driver registers itself when the program first uses the package. A program that only names it, in `sql.Open("sqlite3", ...)`, gets the error `unknown driver "sqlite3" (forgotten import?)`. In the example, the line that makes an `SQLiteDriver` does what `import _ "github.com/mattn/go-sqlite3"` does in Go.'
        'It serves the five platforms above. A build for any other one stops with the error `NUGETGOCGO001`, which names the platform. Alpine Linux is one of the others.'
        'The options of SQLite are those that the module sets by itself. The module''s build tags, such as `sqlite_fts5`, are not set. A Go program converted with one of them does not take this package: go2cs converts the module from its source then, and says so. It refuses three of the tags, `sqlite_preupdate_hook`, `sqlite_vtable` and `sqlite_unlock_notify`.'
    )
    Tested  = @(
        'SQLite itself ran as C on both sides, compiled by the same compiler.'
    )
    Thanks  = 'The driver is the work of Yasuhiro Matsumoto and its contributors: [github.com/mattn/go-sqlite3](https://github.com/mattn/go-sqlite3). SQLite is in the public domain. Thank you.'
}
