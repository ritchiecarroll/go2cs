global using Δint64 = byte;
global using Δfloat64 = go.slice<go.main_package.Δerror>;

namespace go;

using ꓸꓸꓸerror = variadic<main_package.Δerror>;

partial class main_package {

partial struct Δstring /*[]uint8*/;
partial interface Δerror {
    Δstring Fail();
}
partial struct Δbyte {
    internal nint n;
}

partial struct text {
    internal Δstring v;
}

internal static Δstring Fail(this text t) { return t.v; }
internal static uint8 Head(this Δstring s) { return s[0]; }

internal static Δbyte Inc(this ref Δbyte b) {
    b.n++;
    return b;
}

partial struct list /*[]Δstring*/;
partial struct errs /*[2]Δerror*/;
partial struct table /*map[nint, Δstring]*/;
partial struct back /*map[Δbyte, Δerror]*/;
partial struct pipe /*chan Δstring*/;
internal delegate (Δbyte, Δerror) fn(Δstring _Δp0, params ꓸꓸꓸerror _ʗp);
partial struct ptr /*ж<Δbyte>*/;
partial struct pair<A, B> {
    internal A a;
    internal B b;
}
partial struct both /*pair<Δstring, Δerror>*/;
partial struct rec_an /*dyn*/ {
    internal Δstring s;
}

partial struct rec {
    /*embed*/ internal Δstring @string;
    /*embed*/ internal ж<Δbyte> @byte;
    /*embed*/ internal Δerror error;
    internal slice<map<nint, ж<Δstring>>> next;
    internal Func<Δerror, Δstring> f;
    internal rec_an an;
    internal Δint64 al;
    internal Δfloat64 fl;
}
partial interface maker {
    (Δerror, Δbyte) Make(Δstring _);
}
partial struct mk {
}

internal static (Δerror, Δbyte) Make(this mk _, Δstring s) { return (new text(s), new Δbyte(len(s))); }
internal static nint sum<T, E>(T t)
    where T : /* ~[]E */ ISlice<E>, ISupportMake<T>, ISliceWrap<T, E>, new()
{ return len(t); }
internal static Δstring conv<T>(T t)
    where T : /* PredeclaredTypeNames.string | []uint8 */ ISlice<uint8>, ISupportMake<T>, ISliceWrap<T, uint8>, new()
{
    return (Δstring)new slice<uint8>(t);
}

} // end main_package
