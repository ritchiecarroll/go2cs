# The hand-written parts of the pages of testify-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'assertions, mocks and test suites for Go tests'
    Source  = 'https://github.com/stretchr/testify'
    About   = '[stretchr/testify](https://github.com/stretchr/testify) is Go''s most used set of assertions, mocks and test suites. With it, converted Go tests keep their form. New C# tests have xUnit, NUnit or MSTest.

28 of the matched tests fail in Go too. testify means 26 of them to: they check what a failing suite reports. The other 2 write into the module''s own folder, which was read-only in the run, so they show nothing.'
    NewCode = 'New C# tests have xUnit, NUnit or MSTest.'
    Limits  = @(
        'One test differs, in its name alone: the name holds the time of the run.'
    )
    Tested  = @(
        '28 of the matched tests fail in Go too: 26 are made to, to check what a failing suite reports, and 2 write into a folder that was read-only in the run.'
    )
    Thanks  = 'The library is the work of Mat Ryer, Tyler Bunnell and contributors: [github.com/stretchr/testify](https://github.com/stretchr/testify). Thank you.'
}
