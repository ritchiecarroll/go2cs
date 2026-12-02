namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using src = global::go.go.genericifacesrc_package;
using global::go.go;

partial class main_package {

partial interface Source<T> {
    T Next();
    @string Name();
}

partial interface Namer {
    @string Name();
}

partial interface Pair<T> :
    Source<T>
{
    T Other();
}

partial struct pairImpl {
    /*embed*/ internal direct direct;
}

internal static nint Other(this pairImpl _) { return 7; }

partial struct direct {
}

internal static nint Next(this direct _) { return 1; }
internal static @string Name(this direct _) { return "direct"; }

partial struct nameOwn {
}

internal static @string Name(this nameOwn _) { return "own name"; }

partial struct nextOwn {
}

internal static nint Next(this nextOwn _) { return 9; }

partial struct plainG {
    /*embed*/ internal nameOwn nameOwn;
    /*embed*/ internal nextOwn nextOwn;
}

partial struct hidden {
}

internal static nint Next(this hidden _) { return 3; }
internal static @string Name(this hidden _) { return "hidden"; }

partial struct ptrSrc {
    internal nint n;
}

internal static nint Next(this ref ptrSrc p) {
    p.n++;
    return p.n;
}

internal static @string Name(this ref ptrSrc p) { return "ptr"; }

partial struct wrongNext {
}

internal static @string Next(this wrongNext _) { return "no"; }
internal static @string Name(this wrongNext _) { return "wrong"; }

partial struct key {
}

internal static @string Key(this key _) { return "k"; }

internal static partial any box(nint i) {
    switch (i) {
    case 0: {
        return new direct();
    }
    case 1: {
        return new plainG();
    }
    case 2: {
        return new hidden();
    }
    case 3: {
        return Ꮡ(new ptrSrc(n: 40));
    }
    case 4: {
        return src.NewTicker(5);
    }
    case 5: {
        return new ptrSrc();
    }
    default: {
        return new wrongNext();
    }}

}

internal static @string kind(any v) {
    switch (v.type()) {
    case {} Δs when Δs._<Source<float64>>(out var s): {
        return "Source[float64]";
    }
    case {} Δs when Δs._<Source<nint>>(out var s): {
        return fmt.Sprint("Source[int] ", s.Next(), " ", s.Name());
    }
    case {} Δs when Δs._<Namer>(out var s): {
        return "Namer "u8 + s.Name();
    }
    default: {
        var s = v;
        return "none";
    }}
}

internal static @string /*r*/ one(any v) {
    @string r = default;
    GoFrame ᒐ = default;
    try {
        defer([GoFunc("one.func1")] () => {
            if (recover() != nil) {
                r = "panic";
            }
        }, ref ᒐ);
        r = v._<Source<nint>>().Name();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return r;
}

internal static void main() {
    var (_, ok1) = ((any)new direct())._<Source<nint>>(ᐧ);
    var (_, ok2) = ((any)new plainG())._<Source<nint>>(ᐧ);
    fmt.Println("literals", ok1, ok2);

    for (nint i = 0; i < 7; i++) {
        var v = box(i);
        var (s, okS) = v._<Source<nint>>(ᐧ);
        var (_, okF) = v._<Source<float64>>(ᐧ);
        var (_, okN) = v._<Namer>(ᐧ);
        @string got = "-";
        if (okS) {
            got = fmt.Sprint(s.Next(), " ", s.Name());
        }
        fmt.Println(i, "Source[int]", okS, got, "Source[float64]", okF, "Namer", okN, "|", kind(v));
    }

    fmt.Println("one-result", one(box(2)), one(box(4)), one(box(6)));

    var (_, okP) = box(0)._<Pair<nint>>(ᐧ);
    var (p, okP2) = ((any)new pairImpl())._<Pair<nint>>(ᐧ);
    fmt.Println("Pair[int]", okP, okP2, p.Other(), p.Next(), p.Name());

    var st = reflect.TypeOf((ж<Source<nint>>)nil).Elem();
    var pt = reflect.TypeOf((ж<Pair<nint>>)nil).Elem();
    fmt.Println("reflect", st, st.NumMethod(), st.Method(0).Name, st.Method(1).Name);
    fmt.Println("reflect", pt, pt.NumMethod(), pt.Method(0).Name, pt.Method(1).Name, pt.Method(2).Name);
    Source<nint> s0 = new pairImpl();
    fmt.Printf("%T %v %+v\n"u8, s0, s0, s0);

    var (k, okK) = ((any)new key())._<src.Keyed<@string>>(ᐧ);
    var (_, okKi) = ((any)new key())._<src.Keyed<nint>>(ᐧ);
    fmt.Println("Keyed[string]", okK, "Keyed[int]", okKi);
    if (okK) {
        fmt.Println("key", k.Key());
    }
}

} // end main_package
