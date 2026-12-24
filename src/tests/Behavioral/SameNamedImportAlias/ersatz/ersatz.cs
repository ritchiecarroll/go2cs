global using Return = object;
global using Fn = System.Func<nint, nint>;
global using Any = object;
global using Token = object;
global using Num = nint;

namespace go.SameNamedImportAlias;

partial class ersatz_package {

partial struct List /*[]nint*/;

public static Return Of(nint v) { return v; }

partial struct ID /*num:nint*/;

partial struct Err {
    public @string Msg;
}

internal static @string Error⁔(/*this*/ ref Err e) { return "1:"u8 + e.Msg; }

partial interface Named {
    @string Name();
}

} // end ersatz_package
