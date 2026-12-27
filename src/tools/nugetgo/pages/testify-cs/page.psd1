# The hand-written parts of the pages of testify-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'assertions, mocks and test suites for Go tests'
    Source  = 'https://github.com/stretchr/testify'
    About   = '[stretchr/testify](https://github.com/stretchr/testify) is Go''s most used set of assertions, mocks and test suites. With it, converted Go tests keep their form. New C# tests have xUnit, NUnit or MSTest.

One limit of this version: two \*testing.T compare equal by ObjectsAreEqual with the go.\* 1.26.12.1 packages, so assert.NotEqual on two of them reports a failure that Go does not. The fault is in the package go.testing, so a later go.\* release cures it for programs that use this package. The 4 tests it touches are disclosed.

28 of the matched tests fail in Go too. testify means 26 of them to: they check what a failing suite reports. The other 2 write into the module''s own folder, which was read-only in the run, so they show nothing.'
    NewCode = 'New C# tests have xUnit, NUnit or MSTest.'
    Limits  = @(
        'With the `go.*` packages of 1.26.12.1, `assert.NotEqual` on two `*testing.T` reports a failure that Go does not. The cause is in the package `go.testing`; four of the tests that differ come from it.'
        'The fifth test differs in its name alone: the name holds the time of the run.'
    )
    Tested  = @(
        '28 of the matched tests fail in Go too: 26 are made to, to check what a failing suite reports, and 2 write into a folder that was read-only in the run.'
    )
    Thanks  = 'The library is the work of Mat Ryer, Tyler Bunnell and contributors: [github.com/stretchr/testify](https://github.com/stretchr/testify). Thank you.'
}
