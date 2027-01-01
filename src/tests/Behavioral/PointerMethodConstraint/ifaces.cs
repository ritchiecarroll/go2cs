namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Cell {
    internal nint n;
}

public static void Set(this ref Cell c, nint n) { c.n = n; }

partial interface IntSetter<T> {
    //  Type constraints: *T
    // Derived operators: none
    void Set(nint _);
}

internal static @string kinds(any a, any b) { return fmt.Sprintf("%T %v %T"u8, a, a == nil, b); }

public static partial void IntoInterfaces<T, PTΔIntSetter>(@string label, ж<T> p)
    /* where PT : IntSetter[T] (erased: PT renders as ж<T>) */
    where PTΔIntSetter : struct, IntSetterΔshape<ж<T>, T> { GoFrame ᒐ = default; try
{
    defer((ᴛ1, ᴛ2) => fmt.Println(ᴛ1, "deferred", ᴛ2), label, kinds(p.OrTypedNil(), (nint)0), ref ᒐ);
    if (p != nil) {
        PTΔIntSetter.Set(p, 1);
    }
    var xs = slice<any>([p.OrTypedNil(), (nint)0]);
    fmt.Println(label, "slice", kinds(xs[0], xs[1]));
    fmt.Println(label, "explicit", kinds((any)p.OrTypedNil(), (nint)0));
    fmt.Printf("%s variadic %T\n"u8, label, p.OrTypedNil());
    fmt.Println(label, "two", kinds(p.OrTypedNil(), (nint)0));
    var (s, ok) = xs[0]._<ж<T>>(ᐧ); if (ok && s != nil) {
        PTΔIntSetter.Set(s, 7);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void ifaces() {
    ref var c = ref heap(new Cell(), out var Ꮡc);
    IntoInterfaces<Cell, CellжIntSetterΔshape>("set", Ꮡc);
    fmt.Println("written through the interface:", c.n);
    IntoInterfaces<Cell, CellжIntSetterΔshape>("nil", nil);
}

} // end main_package
