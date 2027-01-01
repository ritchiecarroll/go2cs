# The hand-written parts of the pages of golang-lru-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a Go cache of a fixed size'
    Source  = 'https://github.com/hashicorp/golang-lru'
    AboutHead = 'About hashicorp/golang-lru'
    About   = '[hashicorp/golang-lru](https://github.com/hashicorp/golang-lru) is a cache for a fixed number of entries that drops the one not used for the longest time. Several goroutines can use it at once. `expirable` also drops entries by their age, and the 2Q form keeps what is used often.'
    NewCode = 'New C# code has `MemoryCache`.'
    Limits  = @()
    Thanks  = 'The C# files stay under the Mozilla Public License 2.0, as the Go files are, and their source is in the conversion repository. A program that uses the package keeps its own license. The library is the work of HashiCorp, Inc. and the contributors: [github.com/hashicorp/golang-lru](https://github.com/hashicorp/golang-lru). Thank you.'
}
