namespace go.StructTermConstraintForeign;

using fmt = fmt_package;

partial class lib_package {

partial struct Holder<E> {
    public E V;
}

internal static E Get⁔<E>(/*this*/ Holder<E> h) { return h.V.ΔCopy(); }

partial interface Valued<E> {
    //  Type constraints: ~struct{ V E }
    // Derived operators: none
    E Get();
}

public static @string Show<E, H>(H h)
    where H : /* Valued[E] */ new()
{
    h = h.ΔCopy();

    return fmt.Sprintf("%T %v"u8, h.ΔCopy(), h);
}

} // end lib_package
