namespace go;

using lib = WitnessConstraintForms.lib_package;
using fmt = fmt_package;
using WitnessConstraintForms;

partial class main_package {

partial struct tag {
    internal @string s;
}

internal static @string String(this ref tag t) { return t.s; }

internal static partial slice<T> labels<T, TΔStringish>(T x)
    where TΔStringish : struct, libꓸStringishΔshape<T>
{
    x = x.ΔCopy();

    fmt.Println(TΔStringish.String(x));
    return [x];
}

partial struct shelf<T, TΔStringish>
    where TΔStringish : struct, libꓸStringishΔshape<T>
{
    internal slice<T> all;
}

internal static partial @string last<T, TΔStringish>(this ref shelf<T, TΔStringish> s)
    where TΔStringish : struct, libꓸStringishΔshape<T>
{ return TΔStringish.String(s.all[len(s.all) - 1]); }

internal static void foreignConstraint() {
    var s = new shelf<ж<tag>, tagжlibꓸStringishΔshape>(all: labels<ж<tag>, tagжlibꓸStringishΔshape>(Ꮡ(new tag("q"))));
    fmt.Println(len(s.all), s.last(), lib.Ext<tagжStringishᴾ>(Ꮡ(new tag("e"))));
}

} // end main_package
