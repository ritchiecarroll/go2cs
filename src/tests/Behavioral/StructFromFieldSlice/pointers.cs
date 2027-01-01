namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 40, Align = 8), StructLayout(LayoutKind.Explicit, Size = 40)] partial struct M {
    [FieldOffset(0)] [GoInlineArrayNamed<D>] internal array4<nint> d;
    [FieldOffset(32)] internal nint n;
}

internal static slice<nint> all(this ж<D> Ꮡd) { return Ꮡd.inItsPlace().Value[..]; }

internal static slice<nint> sliceOf(/*[4]*/ ж<array<nint>> p) { return p.inItsPlace().slice(); }

internal static slice<nint> sliceOfStar(/*[4]*/ ж<array<nint>> p) { return ((p.nilcheck()).inItsPlace()).slice(1, 3); }

internal static slice<nint> addressOf(/*[4]*/ ж<array<nint>> p) {
    var s = p.inItsPlace().slice();
    return s;
}

internal static slice<nint> typed(ж<array<nint>> p)
    /* where P : *[4]int (erased: P renders as ж<array<nint>>) */
{ return p.inItsPlace().slice(); }

internal static void pointers() {
    var t = Ꮡ(new T(n: 7));
    var p = t.Ꮡarr;
    var s = p.inItsPlace().slice();
    fmt.Println("variable", first(s) == t, first(s).n);
    t = Ꮡ(new T(n: 7));
    fmt.Println("parameter", first(sliceOf(t.Ꮡarr)) == t, first(sliceOf(t.Ꮡarr)).n);
    t = Ꮡ(new T(n: 7));
    s = sliceOfStar(t.Ꮡarr);
    fmt.Println("star", @unsafe.Pointer.To<T>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0)), -8)) == t);
    t = Ꮡ(new T(n: 7));
    fmt.Println("address", first(addressOf(t.Ꮡarr)) == t, first(addressOf(t.Ꮡarr)).n);
    var x = Ꮡ(new M(n: 8));
    fmt.Println("method", Ꮡ(x.Ꮡd.ΔInlineArray<nint>().Reinterpret<array<nint>, D>().all(), 0).Reinterpret<nint, M>() == x, (Ꮡ(x.Ꮡd.ΔInlineArray<nint>().Reinterpret<array<nint>, D>().all(), 0).Reinterpret<nint, M>()).n);
    t = Ꮡ(new T(n: 7));
    fmt.Println("typed", first(typed(t.Ꮡarr)) == t);
    t = Ꮡ(new T(n: 7));
    var q = t.Ꮡarr;
    var r = q.inItsPlace().slice();
    fmt.Println("dereferenced", first(r) == t);
    var ps = GoReflect.WithElemDims(slice<ж<array<nint>>>([(Ꮡ(new T(n: 9))).Ꮡarr]), 4);
    fmt.Println("element", first(ps[0].inItsPlace().slice()).n);
    foreach (var i in range(len(p.inItsPlace().slice()))) {
        fmt.Print(i);
    }
    fmt.Println();
    nilPointer();
    pointerTypes();
    typeParameters();
    literals();
}

internal static void nilPointer() { GoFrame ᒐ = default; try {
    defer([GoFunc("nilPointer.func1")] () => {
        fmt.Println("nil", recover());
    }, ref ᒐ);
    ж<array<nint>> p = ж<array<nint>>.NilBoxOfDims(4L);
    fmt.Println(len(p.inItsPlace().slice()));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

/*[4]*/ partial struct P /*ж<array<nint>>*/;

internal static slice<nint> rest(this ж<M> Ꮡx) { return Ꮡx.Ꮡd.ΔInlineArray<nint>().Reinterpret<array<nint>, D>().all()[1..]; }

internal static void pointerTypes() {
    var t = Ꮡ(new T(n: 11));
    P p = t.Ꮡarr;
    fmt.Println("defined pointer", first((((ж<array<nint>>)p).inItsPlace()).slice()).n);
    t = Ꮡ(new T(n: 21));
    var r = @unsafe.Pointer.ToArray<nint>(@unsafe.Pointer.FromPinnedBox(t), 4);
    fmt.Println("converted, kept", first(r.inItsPlace().slice()).n);
    t = Ꮡ(new T(n: 22));
    fmt.Println("converted", first(@unsafe.Pointer.View<nint>(@unsafe.Pointer.FromPinnedBox(t), 0, 4)).n);
    t = Ꮡ(new T(n: 24));
    fmt.Println("converted from an element", first(array<nint>.AliasPointer(t.at(T.Ꮡarr, 0), 2).inItsPlace().slice()).n);
    t = Ꮡ(new T(n: 23));
    fmt.Println("converted to its own type", first(((t.Ꮡarr).inItsPlace()).slice(0, 2)).n);
    ref var a = ref heap<array<nint>>(array<nint>(4, [1, 2]), out var Ꮡa);
    fmt.Println("alone", len(sliceOf(Ꮡa)), sliceOf(Ꮡa)[1]);
    var x = Ꮡ(new M(n: 12));
    var s = x.rest();
    fmt.Println("rest", (@unsafe.Pointer.To<M>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0)), -8))).n);
}

internal static slice<E> every<E>(/*[4]*/ ж<array<E>> p) { return p.inItsPlace().slice(); }

internal static slice<E> tilde<Q, E>(Q q)
    where Q : /* ~*[4]E */ ICorePointer<Q, array<E>>
{ return ((q?.Box).inItsPlace()).slice(0, 3); }

internal static ж<T> temp() { return Ꮡ(new T(n: 15)); }

internal static void typeParameters() {
    var t = Ꮡ(new T(n: 13));
    fmt.Println("every", first(every(t.Ꮡarr)).n);
    t = Ꮡ(new T(n: 14));
    var evalᴛ1 = tilde<P, nint>(t.Ꮡarr);
    var evalᴛ2 = first(evalᴛ1);
    var evalᴛ3 = tilde<ж<array<nint>>, nint>(t.Ꮡarr);
    var evalᴛ4 = first(evalᴛ3);
    fmt.Println("tilde", evalᴛ2.n, evalᴛ4.n);
    var p = temp().Ꮡarr;
    fmt.Println("temp", first(p.inItsPlace().slice()).n);
    p = (Ꮡ(new T(n: 16))).Ꮡarr;
    fmt.Println("literal", first(p.inItsPlace().slice()).n);
}

internal static void literals() {
    ref var v = ref heap<T>(new T(n: 17), out var Ꮡv);
    var q = Ꮡv.Ꮡarr;
    q.Value[2] = 5;
    var m = (Ꮡ(new T(arr: array<nint>(4, [1, 2]), n: 18))).Ꮡn;
    var u = @unsafe.Pointer.To<T>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(m), -32));
    u.of(T.Ꮡarr).ElementRef(1)++;
    var evalᴛ1 = q.inItsPlace().slice();
    var evalᴛ2 = first(evalᴛ1);
    fmt.Println("through an address", v.arr.Clone(), evalᴛ2.n, m.Value, u.arr.Clone());
}

} // end main_package
