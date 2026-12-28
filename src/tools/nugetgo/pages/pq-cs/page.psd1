# The hand-written parts of the pages of pq-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a PostgreSQL driver for Go''s database/sql'
    Source  = 'https://github.com/lib/pq'
    About   = '[lib/pq](https://github.com/lib/pq) is a PostgreSQL driver for Go''s database/sql: queries, arrays, bulk copies and notifications, in pure Go. It is for converted Go code that uses it. New C# code has Npgsql.

Its own tests ran beside a PostgreSQL 18.7 server, with Go and as C#: 935 of 936 are equal. The one that is not is disclosed: it compares a type that only the test declares.'
    NewCode = 'New C# code has Npgsql.'
    Limits  = @(
        'The driver registers itself when the program first uses the package. A program that only names it, in `sql.Open("postgres", ...)`, gets the error `unknown driver "postgres" (forgotten import?)`. In the example, the line that makes a `pq.Driver` does what `import _ "github.com/lib/pq"` does in Go.'
        'One test differs: it compares a type that only the test declares.'
    )
    Tested  = @(
        'The tests that need a server ran beside PostgreSQL 18.7, with Go and as C#.'
    )
    Thanks  = 'The library is the work of the pq contributors: [github.com/lib/pq](https://github.com/lib/pq). Thank you.'
    Shown   = 'It needs a PostgreSQL server at the address in `sql.Open`, and prints the server''s version last. Without a server it prints:'
}
