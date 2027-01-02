# The hand-written parts of the pages of go-colorable-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a Go package for colored text in the Windows console'
    Source  = 'https://github.com/mattn/go-colorable'
    About   = '[mattn/go-colorable](https://github.com/mattn/go-colorable) makes the color codes of a text work in older Windows consoles, which do not know them, and takes them out of a text that goes to a file. On Linux and macOS it passes the text on.'
    Limits  = @(
        'The module asks for an older `golang.org/x/sys` than v0.51.0 and an older `go-isatty` than v0.0.24. This package was made and tested with those versions. A Go program that you convert with go2cs takes the package once it asks for them too; before that, go2cs converts the module from its source and says so.'
    )
    Thanks  = 'The library is the work of Yasuhiro Matsumoto and the contributors: [github.com/mattn/go-colorable](https://github.com/mattn/go-colorable). Thank you.'
}
