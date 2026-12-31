namespace go;

using fmt = fmt_package;
using genlib = PredeclaredNameShadows.genlib_package;
using PredeclaredNameShadows;

partial class main_package {

partial struct fieldRec {
    internal nint nil;
    /*embed*/ public PredeclaredNameShadows.genlib_package.Base Base;
}

partial struct fieldKey {
    internal nint nil;
}

partial struct ownRows<T> /*global::go.PredeclaredNameShadows.genlib_package.List<T>*/;

internal static void foreignKeys(nint Δnil) {
    var a = new genlib.List<fieldRec>(new fieldRec[]{new(nil: Δnil), new(nil: Δnil + 1, Base: new genlib.Base(N: 5))}.slice());
    var b = new genlib.List<ж<fieldRec>>(new ж<fieldRec>[]{Ꮡ(new fieldRec(nil: Δnil))}.slice());
    var c = new genlib.Dict<@string, fieldRec>(new map<@string, fieldRec>{["k"] = new(nil: Δnil)});
    var d = new genlib.Dict<fieldKey, nint>(new map<fieldKey, nint>{[new(nil: Δnil)] = Δnil});
    var e = new genlib.List<genlib.List<fieldRec>>(new genlib.List<fieldRec>[]{slice<fieldRec>([new(nil: Δnil)])}.slice());
    var f = new genlib.Grid<fieldRec>(GoReflect.WithElemDims(new array<fieldRec>[]{array<fieldRec>([new(nil: Δnil), new(nil: 9)])}.slice(), 2));
    var g = new ownRows<fieldRec>(new fieldRec[]{new(nil: Δnil)}.slice());
    var h = new genlib.List<map<nint, fieldRec>>(new map<nint, fieldRec>[]{new map<nint, fieldRec>{[Δnil] = new(nil: Δnil)}}.slice());
    var i = new genlib.Dict<nint, fieldRec>(new map<nint, fieldRec>{[Δnil] = new(nil: Δnil)});
    fmt.Println(a, b[0].Value, c, d, e, f, g, h, i);
}

internal static void foreignMapKeys() {
    any Δnil = (nint)5;
    var a = new genlib.AnyBuckets<fieldRec>(new map<any, fieldRec>[]{new map<any, fieldRec>{[Δnil] = new fieldRec(nil: 1)}}.slice());
    var (_, five) = a[0][(nint)5, ꟷ];
    fmt.Println(len(a[0]), five);

    {
        nint ΔnilΔ1 = 4;
        var b = new genlib.Buckets<fieldRec>(new map<nint, fieldRec>[]{new map<nint, fieldRec>{[ΔnilΔ1] = new fieldRec(nil: 1)}, new map<nint, fieldRec>{[ΔnilΔ1] = new(nil: ΔnilΔ1)}}.slice());
        var c = new genlib.Counts<fieldRec>(new map<nint, nint>[]{new map<nint, nint>{[ΔnilΔ1] = ΔnilΔ1}}.slice());
        fmt.Println(b, c);
    }
}

partial struct nilBase {
    public nint N;
}

internal static void Inc(this ref nilBase b) { b.N++; }

partial struct nilHold {
    /*embed*/ internal nilBase nilBase;
    internal array<nint> arr = new(3);
}

partial struct nilInt {
    internal nint nil;
    /*embed*/ internal nilBase nilBase;
    internal nilHold h;
    internal /*<-*/channel<nint> c = /*<-*/channel<nint>.RecvOnly;
}

partial struct nilPtr {
    internal ж<nilBase> nil;
    /*embed*/ internal nilBase nilBase;
}

partial struct nilText {
    internal @string nil;
    /*embed*/ internal nilHold nilHold;
}

partial struct nilPromoted {
    /*embed*/ internal fieldText fieldText;
    /*embed*/ internal nilBase nilBase;
}

partial struct fieldText {
    internal @string nil;
}

partial struct nilGeneric<T> {
    internal T nil;
    /*embed*/ internal nilBase nilBase;
}

partial struct nilNamed /*nilInt*/;

// Go method set entry for 'nilNamed.Inc()', which nilInt promotes from an embedded field; nilNamed is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Inc(this ref nilNamed recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<nilNamed, nilInt>(ref recvᴛ).nilBase.Inc();

partial struct nilArray {
    internal nint nil;
    internal array<nilHold> h = new(1, () => new(builtin.nil));
}

partial struct nilArrayBelow {
    /*embed*/ internal fieldText fieldText;
    internal array<nilHold> h = new(2, () => new(builtin.nil));
}

internal static void nilFields() {
    var r = new nilInt(nil: 3);
    r.nilBase.Inc();
    fmt.Println(r.nil, r.nilBase, r.h, r.c == nil, (Ꮡ(new nilInt(nil: 4))).nilBase);
    fmt.Println(new nilPtr(nil: Ꮡ(new nilBase(N: 7))).nilBase, new nilText(nil: "x"), new nilPromoted(fieldText: new fieldText("p")));
    fmt.Println(new nilGeneric<nint>(nil: 5), new nilGeneric<@string>(nil: "g"), new nilNamed(new nilInt(nil: 6)).nilBase, @new<nilText>().Value);
    var (x, y) = (new nilArray(nil: 8), new nilArrayBelow(fieldText: new fieldText("q")));
    x.h[0].nilBase.Inc();
    fmt.Println(x, new nilArray(), y, len(new nilArrayBelow().h[1].arr));
}

} // end main_package
