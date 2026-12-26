namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct kept2<E> {
    public E V;
    internal nint n;
}

internal static E declaredBoxed<E>(E a) {
    a = a.ΔCopy();

    ref var v = ref heap<E>(a, out var Ꮡv);
    var p = Ꮡv;
    return p.ValueSlot.ΔCopy();
}

internal static kept2<E> declaredBoxedStruct<E>(E a) {
    ref var v = ref heap<kept2<E>>(new kept2<E>(V: a.ΔCopy(), n: 1), out var Ꮡv);
    var p = Ꮡv;
    p.n++;
    return p.Value.ΔClone();
}

internal static slice<E> /*out*/ declaredCaptured<E>(E a, E b) {
    slice<E> @out = default;
    a = a.ΔCopy();
    b = b.ΔCopy();

    ref var v = ref heap<E>(a, out var Ꮡv);
    func([GoFunc("declaredCaptured[...].func1")] () => {
        global::go.golib.GoValueAssign.CopyInto(ref Ꮡv.ValueSlot, b);
    })();
    return append(@out, v.ΔCopy());
}

internal static E declaredInferred<E>(E a) {
    a = a.ΔCopy();

    ref var v = ref heap<E>(a, out var Ꮡv);
    var p = Ꮡv;
    return p.ValueSlot.ΔCopy();
}

internal static slice<E> declaredTwo<E>(E a, E b) {
    a = a.ΔCopy();
    b = b.ΔCopy();

    ref var v = ref heap<E>(a, out var Ꮡv);
    ref var w = ref heap<E>(b, out var Ꮡw);
    var (p, q) = (Ꮡv, Ꮡw);
    global::go.golib.GoValueAssign.Swap(ref p.ValueSlot, ref q.ValueSlot);
    return [v.ΔCopy(), w.ΔCopy()];
}

internal static (E, E) declaredCore<E>(E a)
    where E : /* ~[2]int */ IArray<nint>, new()
{
    a = a.ΔCopy();

    ref var v = ref heap<E>(a.ΔCopy(), out var Ꮡv);
    var p = Ꮡv.at<nint>(1);
    p.Value = 9;
    return (v.ΔCopy(), a);
}

partial struct cellBox<E> {
    internal E v;
}

internal static E copied<E>(this cellBox<E> b) {
    b = b.ΔClone();

    ref var v = ref heap<E>(b.v.ΔCopy(), out var Ꮡv);
    var p = Ꮡv;
    return p.ValueSlot.ΔCopy();
}

internal static partial void declaredValues() {
    var (a, b) = (array<nint>([1, 2]), array<nint>([8, 9]));
    var boxed = declaredBoxed<array<nint>>;
    var boxedStruct = declaredBoxedStruct<array<nint>>;
    var captured = declaredCaptured<array<nint>>;
    var inferred = declaredInferred<array<nint>>;
    var two = declaredTwo<array<nint>>;
    fmt.Println("declared with a value, func values:", boxed(a), boxedStruct(a), (captured(a, b)).OrTypedNil(2L), inferred(a), (two(a, b)).OrTypedNil(2L));
    fmt.Println("declared with a value, calls:", declaredBoxed(a), declaredBoxedStruct<array<nint>>(a), (declaredCaptured(a, b)).OrTypedNil(2L), declaredInferred(a), (declaredTwo(a, b)).OrTypedNil(2L));
    var (ᴛ1, ᴛ2) = declaredCore(a);
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println("in a method:", new cellBox<array<nint>>(a.Clone()).copied(), declaredBoxed((@string)"s"), declaredBoxedStruct<nint>(7), declaredTwo((nint)1, (nint)2));
}

} // end main_package
