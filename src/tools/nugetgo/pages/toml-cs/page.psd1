# The hand-written parts of the pages of toml-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a Go library that reads and writes TOML'
    Source  = 'https://github.com/BurntSushi/toml'
    About   = '[BurntSushi/toml](https://github.com/BurntSushi/toml) reads TOML into structs and maps and writes it back, and its errors name the line and the place in the file.

The module''s command-line tools are not in this package.

1 of the 1,175 tests is disclosed for its name alone: Go names it after a type that C# reflection names differently. It passes in both.'
    Limits  = @(
        'One test differs in its name alone: Go names it after a type that reflection in C# names differently. It passes in both.'
        'The module''s command-line tools are in this repository and not in the NuGet package.'
    )
    Thanks  = 'The library is the work of TOML authors and the contributors: [github.com/BurntSushi/toml](https://github.com/BurntSushi/toml). Thank you.'
}
