namespace go;

using fmt = fmt_package;

partial class main_package {

internal static E derefOr<P, E>(P p, E d)
    where P : /* ~*E */ ICorePointer<P, E>
{
    d = d.ΔCopy();

    if (GoReflect.IsNilGoValue(p)) {
        return d;
    }
    return p.ValueSlot.ΔCopy();
}

internal static void setThrough<P, E>(P p, E v)
    where P : /* ~*E */ ICorePointer<P, E>
{ global::go.golib.GoValueAssign.CopyInto(ref p.ValueSlot, v); }

internal static void genericArm() {
    PT none = default;
    ref var n = ref heap<nint>(5, out var Ꮡn);
    setThrough<PT, nint>(new PT(Ꮡn), 9);
    fmt.Println("generic", derefOr<PT, nint>(none, -1), derefOr<PT, nint>(new PT(Ꮡn), -1), n);
}

} // end main_package
