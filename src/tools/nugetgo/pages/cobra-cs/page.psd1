# The hand-written parts of the pages of cobra-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a Go library for command-line programs with commands, flags and help'
    Source  = 'https://github.com/spf13/cobra'
    About   = '[spf13/cobra](https://github.com/spf13/cobra) is a library for building command-line applications in Go. A program is a tree of commands, each with its own flags (parsed by pflag), arguments and help text, and Cobra writes the help and usage output, suggests a command when one is mistyped, and generates shell completion scripts for bash, zsh, fish and PowerShell.'
    Limits  = @(
        'The module''s package `doc`, which writes manual pages, is in this repository and not in the NuGet package.'
    )
    Thanks  = 'The library is the work of The Cobra Authors: [github.com/spf13/cobra](https://github.com/spf13/cobra). Thank you.'
}
