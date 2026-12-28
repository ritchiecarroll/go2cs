# The hand-written parts of the pages of pkg-errors-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'Go errors that keep their cause and a stack trace'
    Source  = 'https://github.com/pkg/errors'
    NoGoMod = $true
    About   = '[pkg/errors](https://github.com/pkg/errors) makes errors that keep their cause and the stack trace of the place they were made. Many older Go modules still return them. Go has had errors.Is, errors.As and wrapping with %w of its own since Go 1.13, and this package works with them.

13 of the 44 matched tests fail in Go in the same way, so they show nothing: twelve look for the module in a folder of its own name, and one for a function name that Go 1.26 writes in another form.'
    NewCode = 'New C# code has exceptions, with their `InnerException`.'
    Limits  = @(
        '13 of the 44 tests fail in Go in the same way, so they show nothing: twelve look for the module in a folder of its own name, and one looks for a function name that Go 1.26 writes in another form.'
    )
    Thanks  = 'The library is the work of Dave Cheney and the contributors: [github.com/pkg/errors](https://github.com/pkg/errors). Thank you.'
}
