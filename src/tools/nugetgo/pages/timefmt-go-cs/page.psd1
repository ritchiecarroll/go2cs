# The hand-written parts of the pages of timefmt-go-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a Go package that formats and parses times with directives such as %Y-%m-%d'
    Source  = 'https://github.com/itchyny/timefmt-go'
    About   = '[itchyny/timefmt-go](https://github.com/itchyny/timefmt-go) formats and parses dates and times with the C `strftime` and `strptime` directives (`%Y-%m-%d %H:%M:%S`, `%a`, `%b`, `%z` and the rest) rather than Go''s reference-time layouts. `Format` writes a `time.Time` through a directive string, `Parse` and `ParseInLocation` read one back, and `AppendFormat` appends to a byte slice without allocating a new string.'
    Limits  = @()
    Thanks  = 'The library is the work of itchyny and the contributors: [github.com/itchyny/timefmt-go](https://github.com/itchyny/timefmt-go). Thank you.'
}
