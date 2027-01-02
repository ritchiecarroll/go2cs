# The hand-written parts of the pages of go-version-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'HashiCorp''s Go package for versions and ranges of them'
    Source  = 'https://github.com/hashicorp/go-version'
    About   = '[hashicorp/go-version](https://github.com/hashicorp/go-version) reads versions, compares and sorts them, and checks them against ranges such as `>= 1.2, < 2.0`. Terraform reads its versions with it.'
    NewCode = 'New C# code has NuGet.Versioning.'
    Limits  = @()
    Thanks  = 'The C# files stay under the Mozilla Public License 2.0, as the Go files are, and their source is in the conversion repository. A program that uses the package keeps its own license. The library is the work of HashiCorp, Inc., IBM Corp. and the contributors: [github.com/hashicorp/go-version](https://github.com/hashicorp/go-version). Thank you.'
}
