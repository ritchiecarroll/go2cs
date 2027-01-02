namespace go;

using fmt = fmt_package;
using lib = GenericConstraintProxy.lib_package;
using GenericConstraintProxy;

partial class main_package {

partial struct item {
    internal nint n;
}

partial struct steps {
    internal nint by;
}

internal static item Move(this ref steps s, item i) {
    i.n += s.by;
    return i;
}

partial interface mover<T> {
    T Move(T _);
}

internal static partial T walk<T, M>(M m, T v)
    where M : mover<T>
{ return m.Move(v); }

partial struct sized {
    internal nint n;
}

internal static nint Len(this ref sized s) { return s.n; }

partial interface lener {
    nint Len();
}

internal static partial nint size<T>(T v)
    where T : lener
{ return v.Len(); }

internal partial interface inner_T /*dyn*/ {
    nint Len();
}

internal static partial nint inner<T>(T v)
    where T : inner_T
{ return v.Len(); }

internal partial interface innerMove_M<T> /*dyn*/ {
    T Move(T _);
}

internal static partial T innerMove<T, M>(M m, T v)
    where M : innerMove_M<T>
{ return m.Move(v); }

internal static void main() {
    fmt.Println(size<sizedжlenerᴾ>(Ꮡ(new sized(1))), lib.Size<sizedжLenerᴾ>(Ꮡ(new sized(2))), inner<sizedжinner_Tᴾ>(Ꮡ(new sized(3))), lib.Inner<sizedжInner_Tᴾ>(Ꮡ(new sized(4))));
    fmt.Println(walk<item, stepsжmoverᴾ>(Ꮡ(new steps(2)), new item(5)), lib.Walk<item, stepsжMoverᴾ>(Ꮡ(new steps(2)), new item(6)), innerMove<item, stepsжinnerMove_Mᴾ>(Ꮡ(new steps(2)), new item(7)));
    elements();
    selfNaming();
    nestedArguments();
    closed();
    holders();
    asserted();
    numeric();
}

} // end main_package
