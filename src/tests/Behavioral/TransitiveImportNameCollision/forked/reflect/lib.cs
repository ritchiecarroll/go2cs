namespace go.TransitiveImportNameCollision.forked;

using reflect = go.reflect_package;
using inner = go.TransitiveImportNameCollision.inner.reflect_package;
using go;

partial class reflect_package {

partial struct Equalities /*map[reflect.Type, reflect.Value]*/;

internal static Equalities Add⁔(/*this*/ Equalities e, any v) {
    e[reflect.TypeOf(v)] = reflect.ValueOf(v);
    return e;
}

internal static nint Len⁔(/*this*/ Equalities e) { return len(e); }

partial struct Eqs /*map[inner.ΔEquals, nint]*/;

internal static nint Sum⁔(/*this*/ Eqs e) {
    nint n = 0;
    foreach (var (k, v) in e) {
        n += (nint)k + v;
    }
    return n;
}

} // end reflect_package
