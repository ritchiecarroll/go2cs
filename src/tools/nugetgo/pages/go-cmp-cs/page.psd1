# The hand-written parts of the pages of go-cmp-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'Google''s package that compares two Go values in a test'
    Source  = 'https://github.com/google/go-cmp'
    About   = '[google/go-cmp](https://github.com/google/go-cmp) compares two values in a test and shows where they differ. Options say what counts as equal: numbers within a tolerance, slices in any order, fields to leave out. With it, converted Go tests keep their form.'
    NewCode = 'New C# tests have the assertions of xUnit, NUnit or MSTest.'
    Limits  = @(
        'Where the keys of a map are pointers, `cmp.Diff` can show them in another order than Go: an object in .NET has no address that stays. One test compares such a text, and it is disclosed.'
        'A build of the C# source in the conversion repository warns once, `CS8794`, in report_reflect.cs. It is a test of a number that is always true. The program is the same with it, and the NuGet package gives no warning.'
    )
    Tested  = @(
        'The 2 disclosed tests are that one and the test that holds it.'
    )
    Thanks  = 'The library is the work of The Go Authors: [github.com/google/go-cmp](https://github.com/google/go-cmp). Thank you.'
}
