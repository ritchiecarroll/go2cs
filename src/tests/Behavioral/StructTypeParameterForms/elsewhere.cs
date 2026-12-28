namespace go;

using fmt = fmt_package;
using time = time_package;
using lib = StructTypeParameterForms.lib_package;
using StructTypeParameterForms;

partial class main_package {

internal static T far<T>(nint x)
    where T : /* lib.XY */ new()
{ return builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(Y: x)); }
internal static T fromUnion<T>(nint x)
    where T : /* lib.Either = Pt | Vec */ new()
{ return builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(x, 1)); }
internal partial struct keyed_type<K> /*dyn*/ {
    public K ΔK;
}

internal static T keyed<K, T>(K k)
    where T : /* lib.Keyed[K] */ new()
{ return builtin.structcast<keyed_type<K>, T>(new keyed_type<K>(ΔK: k.ΔCopy())); }

internal partial struct when_type /*dyn*/ {
    public time.Duration T;
    public map<@string, lib.Grid> G;
    public StructTypeParameterForms.lib_package.Named_I I;
}

internal static T when<T>(time.Duration t)
    where T : /* lib.When */ new()
{
    return builtin.structcast<when_type, T>(new when_type(T: t, G: new map<@string, lib.Grid>{["g"] = new(array<nint>(3, [1]))}, I: ((nm)(@string)"i")));
}

internal static partial void elsewhere() {
    var e = when<lib.Event>(time.Second);
    fmt.Println(e.T, e.G, e.I.Name());
    fmt.Println(far<lib.Pt>(1), far<lib.Vec>(2), fromUnion<lib.Pt>(3), keyed<@string, lib.KeyOf<@string>>((@string)"k"));
}

} // end main_package
