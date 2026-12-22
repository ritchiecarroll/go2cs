global using Converter = go.ForeignAliasSpelling.managed.internal_package.Converter;

namespace go.ForeignAliasSpelling;

using @internal = go.ForeignAliasSpelling.managed.internal_package;
using go.ForeignAliasSpelling.managed;

partial class managed_package {

partial struct upper {
}

internal static @string Convert⁔(/*this*/ upper _, @string s) { return "["u8 + s + "]"u8; }

public static Converter Default() { return new upper(); }

} // end managed_package
