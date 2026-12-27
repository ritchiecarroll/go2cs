# The hand-written parts of the pages of multierr-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a Go package that joins several errors into one'
    Source  = 'https://github.com/uber-go/multierr'
    AboutHead = 'About uber-go/multierr'
    About   = '[go.uber.org/multierr](https://pkg.go.dev/go.uber.org/multierr) joins several errors into one, appends to it as a function goes on, and gives the single errors back. It is for converted Go code that returns errors so; the logger zap uses it. Go has had errors.Join of its own since Go 1.20.'
    NewCode = 'New C# code has `AggregateException`.'
    Limits  = @()
    Thanks  = 'The library is the work of Uber Technologies, Inc. and the contributors: [go.uber.org/multierr](https://github.com/uber-go/multierr). Thank you.'
}
