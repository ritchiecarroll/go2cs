# The hand-written parts of the pages of hashset-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a small generic set type for Go'
    Source  = 'https://github.com/ritchiecarroll/hashset'
    AboutHead = 'About hashset'
    About   = '[hashset](https://github.com/ritchiecarroll/hashset) is a small generic set type for Go from the go2cs authors. A set is a Go map from each element to an empty struct, so length, membership and range loops work as they do on any map, and its methods (Add, Remove, Contains, UnionWith, IntersectWith, ExceptWith, SetEquals and the rest) take the names of .NET''s generic HashSet, so the same set code reads alike in both languages. It needs nothing outside the Go standard library.'
    NewCode = 'New C# code has `HashSet<T>`.'
    Limits  = @()
    Thanks  = 'The Go original is [github.com/ritchiecarroll/hashset](https://github.com/ritchiecarroll/hashset).'
}
