global using Return = object;
global using Fn = System.Func<go.@string, go.@string>;
global using Any = object;
global using Num = nint;

namespace go.SameNamedImportAlias.other;

partial class ersatz_package {

partial struct List /*[]@string*/;

public static Return Of(nint v) { return -v; }

partial struct Token {
    public nint T;
}

partial struct ID /*@string*/;

partial struct Err {
    public @string Msg;
}

internal static @string Error⁔(/*this*/ ref Err e) { return "2:"u8 + e.Msg; }

partial interface Named {
    @string Name();
}

} // end ersatz_package
