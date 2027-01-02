global using AP = go.ж<go.main_package.pair>;

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using lib = DefinedNamedPointer.lib_package;
using DefinedNamedPointer;
using System.Runtime.CompilerServices;

partial class main_package {

public partial struct pair {
    public nint A;
    internal @string b;
}

partial struct P /*ж<pair>*/;

partial struct P2 /*ж<pair>*/;

partial struct P3 /*ж<pair>*/;

partial struct X /*ж<pair>*/;

partial struct B /*ж<global::go.DefinedNamedPointer.lib_package.T>*/;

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

    @try("1 P2(nil) in any", [GoFunc("main.func1")] () => {
        P2 n2 = default;
        any v = n2;
        var (q, ok) = v._<P2>(ᐧ);
        return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", q == nil);
    });
    var ppʗ1 = pp;
    @try("2 P2 over a live pointer, field write", [GoFunc("main.func2")] () => {
        var q = new P2(ppʗ1);
        q.A = 4;
        return fmt.Sprint(q != nil, " ", (ж<pair>)(q) == ppʗ1, " ", Ꮡp.Value.A);
    });
    var ppʗ2 = pp;
    @try("3 conversions between P and P2", [GoFunc("main.func3")] () => {
        P np = ppʗ2;
        var q = new P2((ж<pair>)np);
        var back = new P((ж<pair>)q);
        return fmt.Sprint(back == np, " ", (ж<pair>)(back) == ppʗ2);
    });
    var ppʗ3 = pp;
    @try("4 P3 (depth 2) over a live pointer", [GoFunc("main.func4")] () => {
        var r = new P3((ж<pair>)new P2(ppʗ3));
        r.A = 5;
        any v = r;
        var (_, ok) = v._<P3>(ᐧ);
        return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", (ж<pair>)(r) == ppʗ3, " ", Ꮡp.Value.A);
    });
    @try("5 nil P2 and P3 compare nil", [GoFunc("main.func5")] () => {
        P2 n2 = default;
        P3 n3 = default;
        return fmt.Sprint(n2 == nil, " ", n3 == nil, " ", new P((ж<pair>)n2) == nil);
    });
    var ppʗ4 = pp;
    @try("6 reflect kind and elem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6")] () => {
        var t = reflect.TypeOf(new P2(ppʗ4));
        return fmt.Sprint(t.Kind(), " ", t.Elem().Name(), " ", reflect.ValueOf(new P2(ppʗ4)).Elem().Field(0).Int());
    });
    @try("7 nil P to P2 and back", [GoFunc("main.func7")] () => {
        P np = default;
        var q = new P2((ж<pair>)np);
        var back = new P((ж<pair>)q);
        return fmt.Sprint(q == nil, " ", back == nil, " ", (ж<pair>)(back) == nil, " ", (ж<pair>)(q) == nil);
    });
    var ppʗ5 = pp;
    @try("8 %T through an interface", [GoFunc("main.func8")] () => {
        P2 n2 = default;
        return fmt.Sprintf("%T %T %T %T %T"u8, (any)new P(ppʗ5), (any)new P2(ppʗ5), (any)new P3((ж<pair>)new P2(ppʗ5)), (any)n2, (any)new B((ж<lib.T>)lib.New(1)));
    });
    var ppʗ6 = pp;
    @try("9 depth 2 straight to and from P", [GoFunc("main.func9")] () => {
        P np = ppʗ6;
        var r = new P3((ж<pair>)np);
        var back = new P((ж<pair>)r);
        return fmt.Sprint(back == np, " ", (ж<pair>)(r) == ppʗ6);
    });
    @try("10 cross-package B over lib.P", [GoFunc("main.func10")] () => {
        var lp = lib.New(6);
        var b = new B((ж<lib.T>)lp);
        b.N = 7;
        var back = new lib.P((ж<lib.T>)b);
        B nb = default;
        any v = b;
        var (_, ok) = v._<B>(ᐧ);
        return fmt.Sprint(lp.N, " ", back == lp, " ", ok, " ", nb == nil, " ", new lib.P((ж<lib.T>)nb) == nil);
    });
    var ppʗ7 = pp;
    @try("11 P2 through the interface header", [GoFunc("main.func11")] () => {
        P2 n2 = default;
        @unsafe.Pointer word = unpackEFace(n2).rtype;
        var (q, ok) = packEFace(word, @unsafe.Pointer.FromPinnedBox(ppʗ7))._<P2>(ᐧ);
        q.A = 9;
        var evalᴛ1 = (ж<pair>)(q) == ppʗ7;
        var evalᴛ2 = unpackEFace(new P2(ppʗ7));
        return fmt.Sprint(ok, " ", evalᴛ1, " ", Ꮡp.Value.A, " ", evalᴛ2.data == @unsafe.Pointer.FromPinnedBox(ppʗ7));
    });
    var ppʗ8 = pp;
    @try("12 X over an alias of *pair", [GoFunc("main.func12")] () => {
        var x = new X(ppʗ8);
        x.A = 10;
        var back = (AP)x;
        X nx = default;
        return fmt.Sprint(back == ppʗ8, " ", Ꮡp.Value.A, " ", nx == nil, " ", ((AP)nx) == nil, " ", new X((AP)nx) == nil);
    });
    var ppʗ9 = pp;
    @try("13 nil P and P2 through unsafe.Pointer and uintptr", [GoFunc("main.func13")] () => {
        P np = default;
        P2 n2 = default;
        return fmt.Sprint((uintptr)np, " ", @unsafe.Pointer.FromPinnedBox<pair>(np) == nil, " ",
            (uintptr)n2, " ", @unsafe.Pointer.FromPinnedBox<pair>(n2) == nil, " ", @unsafe.Pointer.FromPinnedBox<pair>(new P2(ppʗ9)) == @unsafe.Pointer.FromPinnedBox(ppʗ9));
    });
    var ppʗ10 = pp;
    @try("14 the box of a P in any", [GoFunc("main.func14")] () => {
        var seen = new map<any, nint>{[((ж<pair>)(p1(ppʗ10))).OrTypedNil()] = 1};
        seen[((ж<pair>)(new P2(ppʗ10))).OrTypedNil()]++;
        var evalᴛ3 = p1(ppʗ10);
        var evalᴛ4 = p1(nil);
        return fmt.Sprintf("%d %T %T"u8, seen[ppʗ10.OrTypedNil()], ((ж<pair>)(evalᴛ3)).OrTypedNil(), ((ж<pair>)(evalᴛ4)).OrTypedNil());
    });
}

internal static P p1(P p) { return p; }

} // end main_package
