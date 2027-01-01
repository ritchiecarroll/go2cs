# The hand-written parts of the pages of logrus-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a structured logger for Go'
    Source  = 'https://github.com/sirupsen/logrus'
    About   = '[sirupsen/logrus](https://github.com/sirupsen/logrus) writes log lines with fields, as text or as JSON, and passes them to hooks. Many Go services still log with it; converted ones keep their log lines.'
    NewCode = 'New C# code has `ILogger` or Serilog.'
    Limits  = @(
        'Write a C# text that goes into a field as `(@string)"Dune"`, as the example does. A plain `"Dune"` is a .NET string, and the JSON form shows it as `<string Value>`.'
        'The module asks for an older `golang.org/x/sys` than v0.51.0. This package was made and tested with that version. A Go program that you convert with go2cs takes the package once it asks for it too; before that, go2cs converts the module from its source and says so.'
    )
    Thanks  = 'The library is the work of Simon Eskildsen and the contributors: [github.com/sirupsen/logrus](https://github.com/sirupsen/logrus). Thank you.'
}
