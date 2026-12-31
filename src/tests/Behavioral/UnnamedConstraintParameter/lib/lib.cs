namespace go.UnnamedConstraintParameter;

using fmt = fmt_package;

partial class lib_package {

partial interface Marker<U> {
    @string Name();
}

partial struct Box<E> {
    public E V;
}

internal static @string Name⁔<E>(/*this*/ Box<E> b) {
    b = b.ΔClone();

    return fmt.Sprintf("box %v"u8, (b.V.ΔCopy()).OrTypedNilOf());
}

public static partial @string NameOf<T, U, TΔMarker>(T t, U u)
    where TΔMarker : struct, MarkerΔshape<T, U>
{
    u = u.ΔCopy();

    return TΔMarker.Name(t) + fmt.Sprintf(" %T"u8, (u).OrTypedNilOf());
}

partial struct Holder<T, U, TΔMarker>
    where TΔMarker : struct, MarkerΔshape<T, U>
{
    public T ΔT;
    public U ΔU;
}

internal static partial @string Say⁔<T, U, TΔMarker>(/*this*/ Holder<T, U, TΔMarker> h)
    where TΔMarker : struct, MarkerΔshape<T, U>
{ return TΔMarker.Name(h.ΔT) + "!"u8; }
public static ж<Holder<T, U, TΔMarker>> New<T, U, TΔMarker>(T t, U u)
    where TΔMarker : struct, MarkerΔshape<T, U>
{ return Ꮡ(new Holder<T, U, TΔMarker>(t.ΔCopy(), u.ΔCopy())); }

} // end lib_package
