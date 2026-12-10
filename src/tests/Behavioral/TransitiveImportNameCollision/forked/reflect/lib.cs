namespace go.TransitiveImportNameCollision.forked;

using reflect = go.reflect_package;
using go;

partial class reflect_package {

partial struct Equalities /*map[reflect.Type, reflect.Value]*/;

internal static Equalities Add⁔(/*this*/ Equalities e, any v) {
    e[reflect.TypeOf(v)] = reflect.ValueOf(v);
    return e;
}

internal static nint Len⁔(/*this*/ Equalities e) { return len(e); }

} // end reflect_package
