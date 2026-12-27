# The hand-written parts of the pages of mysql-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a MySQL driver for Go''s database/sql'
    Source  = 'https://github.com/go-sql-driver/mysql'
    About   = '[go-sql-driver/mysql](https://github.com/go-sql-driver/mysql) connects Go''s database/sql to MySQL and MariaDB servers. It is written in Go alone and speaks the server''s own protocol, over TCP or a Unix socket, with TLS where the server has it.'
    NewCode = 'New C# code has MySqlConnector.'
    Limits  = @(
        '2 of the 397 matched tests fail in Go in the same way, so they show nothing: a test of `loc=Local` and its case. The comparison runs in the time zone UTC, where the module''s own test does not pass.'
        'The driver registers itself when the program first uses the package. A program that only names it, in `sql.Open("mysql", ...)`, gets the error `unknown driver "mysql" (forgotten import?)`. The line `_ = new mysql.MySQLDriver();` before it does what `import _ "github.com/go-sql-driver/mysql"` does in Go. The example needs no such line, because it uses the package itself.'
    )
    Tested  = @(
        'The tests that need a server ran beside MySQL 8.4, with Go and as C#.'
    )
    Thanks  = 'The C# files stay under the Mozilla Public License 2.0, as the Go files are, and their source is in the conversion repository. A program that uses the package keeps its own license. The library is the work of The Go-MySQL-Driver Authors: [github.com/go-sql-driver/mysql](https://github.com/go-sql-driver/mysql). Thank you.'
    Shown   = 'It needs a MySQL server at the address in `mysql.ParseDSN`, and prints the server''s version last. Without a server it prints:'
}
