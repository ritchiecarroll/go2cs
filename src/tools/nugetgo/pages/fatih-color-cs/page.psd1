# The hand-written parts of the pages of fatih-color-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a Go package that writes colored text to a terminal'
    Source  = 'https://github.com/fatih/color'
    About   = '[fatih/color](https://github.com/fatih/color) writes text in color, bold or underlined, and leaves the color out when the output is no terminal or `NO_COLOR` is set.'
    NewCode = 'New C# code has Spectre.Console.'
    Shown   = 'It prints, in a terminal the first line in red and the second in green:'
    Limits  = @(
        'The module asks for an older `golang.org/x/sys` than v0.51.0, an older `go-isatty` than v0.0.24 and an older `go-colorable` than v0.1.16. This package was made and tested with those versions. A Go program that you convert with go2cs takes the package once it asks for them too; before that, go2cs converts the module from its source and says so.'
    )
    Thanks  = 'The library is the work of Fatih Arslan and the contributors: [github.com/fatih/color](https://github.com/fatih/color). Thank you.'
}
