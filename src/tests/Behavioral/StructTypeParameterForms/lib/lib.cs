namespace go.StructTypeParameterForms;

using time = time_package;

partial class lib_package {

partial interface XY<ΔT> {
    //  Type constraints: ~struct{ X, Y int }
    // Derived operators: none
}
partial struct Pt {
    public nint X, Y;
}
partial struct Vec /*Pt*/;
partial interface Either<ΔT> {
    //  Type constraints: Pt | Vec
    // Derived operators: none
}
public partial interface Named_I /*dyn*/ {
    @string Name();
}

public partial struct Named_S /*dyn*/ {
    public nint N;
}


partial struct Named {
    public Named_I I;
    public Named_S S;
    public slice<Named_S> L;
}
partial struct Grid {
    public array<nint> Cells = new(3);
}

public partial struct Make_type /*dyn*/ {
    public nint X, Y;
}

public static T Make<T>(nint x)
    where T : /* ~struct{X int; Y int} */ new()
{ return builtin.structcast<Make_type, T>(new Make_type(Y: x)); }

public static T Copy<T>(T v)
    where T : /* ~struct{Cells [3]int} */ new()
{
    v = v.ΔCopy();

    var g = builtin.structcast<T, Grid>(v).ΔCopy();
    g.Cells[0]++;
    return builtin.structcast<Grid, T>(g).ΔCopy();
}

partial interface When<ΔT> {
    //  Type constraints: ~struct { T time.Duration G map[string]Grid I interface{ Name() string } }
    // Derived operators: none
}
partial struct Event {
    public time.Duration T;
    public map<@string, Grid> G;
    public Named_I I;
}
partial interface Keyed<K> {
    //  Type constraints: ~struct{ K K }
    // Derived operators: none
}
partial struct KeyOf<K> {
    public K ΔK;
}

} // end lib_package
