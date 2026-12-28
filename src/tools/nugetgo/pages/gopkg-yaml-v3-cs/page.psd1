# The hand-written parts of the pages of gopkg-yaml-v3-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a Go library that reads and writes YAML, under its old address'
    Source  = 'https://github.com/go-yaml/yaml'
    About   = '[gopkg.in/yaml.v3](https://pkg.go.dev/gopkg.in/yaml.v3) reads and writes YAML, and keeps comments and order when you work on the nodes of a document. This is the library under its old address, which most Go modules still import. It is now maintained as go.yaml.in/yaml/v3, a separate package with separate types.

The test count is 1, because one Go test runs a whole suite of 46.

The module is in part under the Apache License 2.0; its NOTICE file is in this package beside the license.'
    Limits  = @(
        'The library is now maintained as `go.yaml.in/yaml/v3`, converted in [go-yaml-v3-cs](https://github.com/ritchiecarroll/go-yaml-v3-cs). The two are separate packages with separate types.'
    )
    Tested  = @(
        'The count is 1 because one Go test runs a whole suite of 46.'
    )
    Thanks  = 'The library is the work of the go-yaml maintainers and the contributors: [gopkg.in/yaml.v3](https://github.com/go-yaml/yaml). Thank you.'
}
