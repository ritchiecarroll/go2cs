namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct eface {
    internal @unsafe.Pointer rtype;
    internal @unsafe.Pointer data;
}

internal static ж<eface> unpackEFace(any objʗp) {
    ref var obj = ref heap(objʗp, out var Ꮡobj);

    return Ꮡobj.Reinterpret<any, eface>();
}

internal static any /*i*/ packEFace(@unsafe.Pointer rtype, @unsafe.Pointer data) {
    ref var i = ref heap<any>(out var Ꮡi);

    global::go.golib.HeaderStore.Store(Ꮡi.Reinterpret<any, eface>(), new eface(rtype: rtype, data: data));
    return i;
}

public partial struct pair {
    public nint A;
    internal @string b;
}

partial struct P /*ж<pair>*/;

partial struct Q /*ж<nint>*/;

/*[4]*/ partial struct PA /*ж<array<nint>>*/;

internal static partial void @try(@string name, Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Printf("%s: panic: %v\n"u8, name, r);
        }
    }, ref ᒐ);
    fmt.Printf("%s: %s\n"u8, name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    ref var p = ref heap<pair>(new pair(A: 3, b: "x"), out var Ꮡp);
    var pp = Ꮡp;
    P np = default;
    @unsafe.Pointer pWord = unpackEFace(np).rtype;
    @unsafe.Pointer starWord = unpackEFace(pp.OrTypedNil()).rtype;

    var npʗ1 = np;
    @try("1 direct P(nil) in any", [GoFunc("main.func1")] () => {
        any v = npʗ1;
        var (q, ok) = v._<P>(ᐧ);
        return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", q == nil);
    });
    @try("2 P type word, nil Data", [GoFunc("main.func2")] () => {
        var v = packEFace(pWord, nil);
        var (q, ok) = v._<P>(ᐧ);
        return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", q == nil);
    });
    @try("3 P type word, nil Data, %T", [GoFunc("main.func3")] () => fmt.Sprintf("%T %v"u8, packEFace(pWord, nil), packEFace(pWord, nil) == nil));
    @try("4 P type word, nil Data, not *pair", [GoFunc("main.func4")] () => {
        var (_, ok) = packEFace(pWord, nil)._<ж<pair>>(ᐧ);
        return fmt.Sprint(ok);
    });
    var ppʗ1 = pp;
    @try("5 P type word, live Data", [GoFunc("main.func5")] () => {
        var v = packEFace(pWord, @unsafe.Pointer.FromPinnedBox(ppʗ1));
        var (q, ok) = v._<P>(ᐧ);
        return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", (ж<pair>)(q) == ppʗ1, " ", q.A);
    });
    var ppʗ2 = pp;
    @try("6 P type word, live Data, write", [GoFunc("main.func6")] () => {
        var q = packEFace(pWord, @unsafe.Pointer.FromPinnedBox(ppʗ2))._<P>();
        q.A = 8;
        return fmt.Sprint(Ꮡp.Value.A);
    });
    var ppʗ3 = pp;
    @try("7 P type word, live Data, reflect Elem", [GoFunc("main.func7")] () => {
        var v = reflect.ValueOf(packEFace(pWord, @unsafe.Pointer.FromPinnedBox(ppʗ3)));
        return fmt.Sprint(v.Kind(), " ", v.Type(), " ", v.Elem().Field(0).Int());
    });
    var ppʗ4 = pp;
    @try("8 *pair type word, live Data (control)", [GoFunc("main.func8")] () => {
        var v = packEFace(starWord, @unsafe.Pointer.FromPinnedBox(ppʗ4));
        var (q, ok) = v._<ж<pair>>(ᐧ);
        return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", q == ppʗ4);
    });
    var ppʗ5 = pp;
    @try("9 unpack P(pp) Data is pp", [GoFunc("main.func9")] () => fmt.Sprint(unpackEFace(new P(ppʗ5)).data == @unsafe.Pointer.FromPinnedBox(ppʗ5)));
    var npʗ2 = np;
    @try("10 unpack P(nil) Data is nil", [GoFunc("main.func10")] () => fmt.Sprint(unpackEFace(npʗ2).data == nil));

    ref var n = ref heap<nint>(5, out var Ꮡn);
    var ip = Ꮡn;
    Q nq = default;
    @unsafe.Pointer qWord = unpackEFace(nq).rtype;

    @try("11 Q type word, nil Data", [GoFunc("main.func11")] () => {
        var v = packEFace(qWord, nil);
        var (q, ok) = v._<Q>(ᐧ);
        return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", q == nil);
    });
    var ipʗ1 = ip;
    @try("12 Q type word, live Data", [GoFunc("main.func12")] () => {
        var v = packEFace(qWord, @unsafe.Pointer.FromPinnedBox(ipʗ1));
        var (q, ok) = v._<Q>(ᐧ);
        q.Value = 9;
        return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", (ж<nint>)(q) == ipʗ1, " ", Ꮡn.Value);
    });
    var ipʗ2 = ip;
    @try("13 unpack Q(ip) Data is ip", [GoFunc("main.func13")] () => fmt.Sprint(unpackEFace(new Q(ipʗ2)).data == @unsafe.Pointer.FromPinnedBox(ipʗ2)));

    ref var arr = ref heap<array<nint>>(array<nint>([1, 2, 3, 4]), out var Ꮡarr);
    PA na = default;
    @unsafe.Pointer paWord = unpackEFace(na).rtype;

    @try("14 PA type word, nil Data", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func14")] () => {
        var v = packEFace(paWord, nil);
        var (q, ok) = v._<PA>(ᐧ);
        return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", q == nil, " ", reflect.TypeOf(v).Elem().Len());
    });
    @try("15 PA type word, live Data", [GoFunc("main.func15")] () => {
        var (q, ok) = packEFace(paWord, @unsafe.Pointer.FromPinnedBox(Ꮡarr))._<PA>(ᐧ);
        q.Value[2] = 30;
        var evalᴛ1 = (ж<array<nint>>)(q) == Ꮡarr;
        var evalᴛ2 = unpackEFace(new PA(Ꮡarr));
        return fmt.Sprint(ok, " ", evalᴛ1, " ", Ꮡarr.Value[2], " ", evalᴛ2.data == @unsafe.Pointer.FromPinnedBox(Ꮡarr));
    });
}

} // end main_package
