# The hand-written parts of the pages of mousetrap-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a Go package that tells whether a Windows program was started from File Explorer'
    Source  = 'https://github.com/inconshreveable/mousetrap'
    About   = '[inconshreveable/mousetrap](https://github.com/inconshreveable/mousetrap) answers one question for a command-line program on Windows: was it started by double-clicking it in File Explorer rather than from a console? A tool can use the answer to show instructions and wait, instead of printing its help into a window that closes before anyone reads it. On every other operating system the answer is always no.'
    Limits  = @(
        'On every other system than Windows the answer is always `false`, as in Go.'
    )
    Thanks  = 'The library is the work of Alan Shreve and the contributors: [github.com/inconshreveable/mousetrap](https://github.com/inconshreveable/mousetrap). Thank you.'
}
