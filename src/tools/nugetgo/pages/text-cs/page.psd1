# The hand-written parts of the pages of text-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'the Go project''s packages for text in many languages'
    Source  = 'https://github.com/golang/text'
    About   = '[golang.org/x/text](https://pkg.go.dev/golang.org/x/text) has the rules of languages: upper and lower case, the order of words, the form of numbers and dates in a message, Unicode normal forms, text written from right to left, and the encodings that came before UTF-8.

The module''s commands, and `message/pipeline`, the library of its `gotext` command, are not in this package.'
    NewCode = 'New C# code has `CultureInfo`, `CompareInfo` and `Encoding`.'
    Limits  = @(
        '`message/pipeline` and the `gotext` command are not in the NuGet package: they read Go source, and need golang.org/x/tools.'
        '18 tests count the objects that a function allocates, and the number is higher in C#. Each text they make is Go''s.'
    )
    Tested  = @(
        'The disclosed tests are those 18 and the two tests that hold some of them.'
    )
    Thanks  = 'The library is the work of The Go Authors: [golang.org/x/text](https://github.com/golang/text). Thank you.'
}
