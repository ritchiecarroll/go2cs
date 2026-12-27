# The hand-written parts of the pages of go-yaml-v3-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a Go library that reads and writes YAML'
    Source  = 'https://github.com/yaml/go-yaml'
    About   = '[go.yaml.in/yaml/v3](https://pkg.go.dev/go.yaml.in/yaml/v3) reads and writes YAML, and keeps comments and order when you work on the nodes of a document. It is the current home of the library that most Go programs know as gopkg.in/yaml.v3. The two are separate packages with separate types, and a program can use both.

The module is in part under the Apache License 2.0; its NOTICE file is in this package beside the license.'
    Limits  = @(
        'Most Go programs still import the library under its old address, converted in [gopkg-yaml-v3-cs](https://github.com/ritchiecarroll/gopkg-yaml-v3-cs). The two are separate packages with separate types.'
    )
    Thanks  = 'The library is the work of the go-yaml maintainers and the contributors: [go.yaml.in/yaml/v3](https://github.com/yaml/go-yaml). Thank you.'
}
