namespace go.ForeignDefinedEmbedNames;

using lib = go.ForeignDefinedEmbedNames.lib_package;
using go.ForeignDefinedEmbedNames;

partial class lib2_package {

partial struct D /*global::go.ForeignDefinedEmbedNames.lib_package.Base*/;
partial struct E /*global::go.ForeignDefinedEmbedNames.lib_package.MD*/;

partial struct F {
    /*embed*/ public go.ForeignDefinedEmbedNames.lib_package.MD MD;
}
partial struct G /*F*/;

// Go method set entry for 'G.Kind()', which F promotes from an embedded field; G is defined over it.
internal static @string Kind⁔(/*this*/ G recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<G, F>(ref recvᴛ).MD.Kind();

// Go method set entry for 'G.Kinds()', which F promotes from an embedded field; G is defined over it.
internal static nint Kinds⁔(/*this*/ G recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<G, F>(ref recvᴛ).MD.Kinds();

public static E NewE(nint n) { return (E)lib.NewMD(n); }

} // end lib2_package
