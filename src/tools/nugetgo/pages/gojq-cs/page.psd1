# The hand-written parts of the pages of gojq-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'the jq query language as a Go library'
    Source  = 'https://github.com/itchyny/gojq'
    About   = '[itchyny/gojq](https://github.com/itchyny/gojq) is an implementation of the jq query language in pure Go, usable as a library: `Parse` reads a jq query, `Compile` turns it into code, and `Run` applies it to a JSON value and yields each result through an iterator. This package carries the library only; the module''s command-line front end (`cli` and `cmd/gojq`) is not part of it.'
    Limits  = @(
        'The package holds the library. The command `gojq` is in this repository and not in the NuGet package.'
    )
    Thanks  = 'The library is the work of itchyny and the contributors: [github.com/itchyny/gojq](https://github.com/itchyny/gojq). Thank you.'
}
