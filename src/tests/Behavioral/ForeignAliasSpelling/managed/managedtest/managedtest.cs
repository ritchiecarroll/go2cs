namespace go.ForeignAliasSpelling.managed;

using managed = go.ForeignAliasSpelling.managed_package;
using deep = go.ForeignAliasSpelling.managed.@internal.deep_package;
using go.ForeignAliasSpelling;
using go.ForeignAliasSpelling.managed;
using go.ForeignAliasSpelling.managed.@internal;
using Δinternal = go.ForeignAliasSpelling.managed.internal_package;
using ꓸꓸꓸstring = variadic<@string>;

partial class managedtest_package {

public static (@string, nint) Run(Δinternal.Converter c, params ꓸꓸꓸstring wordsʗp) {
    var words = wordsʗp.sslice();

    var m = deep.New(c);
    @string @out = "";
    foreach (var (_, w) in range(words)) {
        @out += m.Apply(w);
    }
    return (@out, m.Calls);
}

} // end managedtest_package
