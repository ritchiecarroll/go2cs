# The hand-written parts of the pages of go-isatty-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a Go package that asks whether a file is a terminal'
    Source  = 'https://github.com/mattn/go-isatty'
    About   = '[mattn/go-isatty](https://github.com/mattn/go-isatty) says whether a file descriptor is a terminal, so that a program writes colors to a person and plain text to a file. Most Go loggers and color packages use it.'
    NewCode = 'New C# code has `Console.IsOutputRedirected`.'
    Shown   = 'It prints this when its output goes to a file or a pipe:'
    Limits  = @(
        'The module asks for an older `golang.org/x/sys` than v0.51.0. This package was made and tested with that version. A Go program that you convert with go2cs takes the package once it asks for it too; before that, go2cs converts the module from its source and says so.'
    )
    Thanks  = 'The library is the work of Yasuhiro Matsumoto and the contributors: [github.com/mattn/go-isatty](https://github.com/mattn/go-isatty). Thank you.'
}
