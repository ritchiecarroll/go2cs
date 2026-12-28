namespace go;

using fmt = fmt_package;
using lib = StructTypeParameterForms.lib_package;
using StructTypeParameterForms;

partial class main_package {

public partial struct pt {
    public nint X, Y;
}
partial struct mix {
    public @string A;
    public slice<nint> B;
    internal ж<nint> c;
    public any D;
    public Func<nint> F;
}
partial struct gen<K> {
    public K Key;
    public map<K, nint> M;
}
partial struct grid_N /*dyn*/ {
    public array<@string> In = new(2);
}

partial struct grid {
    public array<nint> Cells = new(3);
    public grid_N N;
}
partial struct named {
    public StructTypeParameterForms.lib_package.Named_I I;
    public StructTypeParameterForms.lib_package.Named_S S;
    public slice<StructTypeParameterForms.lib_package.Named_S> L;
}
partial struct named2 {
    public StructTypeParameterForms.lib_package.Named_I I;
    public StructTypeParameterForms.lib_package.Named_S S;
    public slice<StructTypeParameterForms.lib_package.Named_S> L;
}
partial struct nm /*@string*/;

internal static @string Name(this nm n) { return (@string)n; }

internal partial struct lits_type /*dyn*/ {
    public @string A;
    public slice<nint> B;
    internal ж<nint> c;
    public any D;
    public Func<nint> F;
}

internal static slice<T> lits<T>(nint nʗp)
    where T : /* ~struct{A string; B []int; c *int; D any; F func() int} */ new()
{
    ref var n = ref heap(nʗp, out var Ꮡn);

    var p = Ꮡ(builtin.structcast<lits_type, T>(new lits_type(A: "p"u8, c: Ꮡn)));
    var s = new T[]{builtin.structcast<lits_type, T>(new lits_type(A: "e"u8, B: [1])), builtin.structcast<lits_type, T>(new lits_type("f"u8, default, nil, (nint)5, default)), builtin.structcast<lits_type, T>(new lits_type(D: (@string)"d"u8, F: [GoFunc("lits[...].func1")] () => Ꮡn.Value))}.slice();
    var m = new map<@string, T>{["k"] = builtin.structcast<lits_type, T>(new lits_type(A: "mk"u8))};
    var ps = slice<ж<T>>([Ꮡ(builtin.structcast<lits_type, T>(new lits_type(A: "ptr"u8)))]);
    return append(s, p.ValueSlot.ΔCopy(), m["k"].ΔCopy(), ps[0].ValueSlot.ΔCopy(), new T{});
}
internal partial struct generic_type<K> /*dyn*/ {
    public K Key;
    public map<K, nint> M;
}

internal static T generic<K, T>(K k)
    where T : /* ~struct{Key K; M map[K]int} */ new()
{
    k = k.ΔCopy();

    return builtin.structcast<generic_type<K>, T>(new generic_type<K>(Key: k.ΔCopy(), M: new map<K, nint>{[k.ΔCopy()] = 1}));
}
internal static (nint, T) unnamed<T>(T v)
    where T : /* ~struct{X int; Y int} */ new()
{
    v = v.ΔCopy();

    var u = builtin.structcast<T, StructTypeParameterForms.lib_package.Make_type>(v);
    u.X = 10;
    var w = builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(u);
    return (builtin.structcast<T, StructTypeParameterForms.lib_package.Make_type>(w).X, builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(new StructTypeParameterForms.lib_package.Make_type(Y: 9)));
}

internal static T bound<T>(T v)
    where T : /* lib.XY */ new()
{
    v = v.ΔCopy();

    var p = builtin.structcast<T, StructTypeParameterForms.lib_package.Make_type>(v);
    p.Y++;
    return builtin.structcast<StructTypeParameterForms.lib_package.Make_type, T>(p);
}

internal static T either<T>(T v)
    where T : /* lib.Either = Pt | Vec */ new()
{
    v = v.ΔCopy();

    var p = builtin.structcast<T, lib.Pt>(v);
    p.X *= 2;
    return builtin.structcast<lib.Pt, T>(p);
}

internal partial struct grids_w /*dyn*/ {
    public array<nint> Cells = new(3);
    public grid_N N;
}

internal static (T, T, grid) grids<T>(T v)
    where T : /* ~struct{Cells [3]int; N struct{In [2]string}} */ new()
{
    v = v.ΔCopy();

    var t = ((T)v.ΔCopy()).ΔCopy();
    var g = builtin.structcast<T, grid>(v).ΔCopy();
    g.Cells[0] = 100;
    var u = builtin.structcast<grid, T>(g).ΔCopy();
    g.Cells[1] = 200;
    g.N.In[0] = "changed";
    var w = builtin.structcast<grids_w, T>(new grids_w(Cells: g.Cells.Clone()));
    g.Cells[2] = 300;
    _ = t;
    return (u, w, g.ΔClone());
}
internal static partial @string names<T>(T v)
    where T : /* ~struct{I interface{Name() string}; S struct{N int}; L []struct{N int}} */ new()
{
    v = v.ΔCopy();

    var n = builtin.structcast<T, named>(v);
    n.S.N++;
    n.L[0].N = 77;
    var back = builtin.structcast<named, T>(n);
    var n2 = builtin.structcast<T, named2>(back);
    return fmt.Sprint(n.I.Name(), n2.S.N, n2.I.Name(), builtin.structcast<T, named>(v).S.N, builtin.structcast<T, named>(v).L[0].N);
}

internal static void literals() {
    foreach (var (_, v) in range(lits<mix>(3))) {
        nint f = -1;
        if (v.F != nil) {
            f = v.F();
        }
        fmt.Println(v.A, v.B, v.c != nil, v.D, f);
    }
    fmt.Println(generic<@string, gen<@string>>((@string)"k"), generic<nint, gen<nint>>(4));
    var (ᴛ1, ᴛ2) = unnamed(new pt(1, 2));
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(bound(new pt(1, 2)), either(new lib.Vec(new lib.Pt(3, 4))), either(new lib.Pt(5, 6)));
    var g = new grid(Cells: array<nint>([1, 2, 3]));
    var (ᴛ3, ᴛ4, ᴛ5) = grids(g);
    fmt.Println(ᴛ3, ᴛ4, ᴛ5);
    fmt.Println(g);
    fmt.Println(names(new named2(I: ((nm)(@string)"n"), S: new StructTypeParameterForms.lib_package.Named_S(4), L: [new(1)])));
    fmt.Println(lib.Make<pt>(3), lib.Make<lib.Vec>(4), lib.Copy(new lib.Grid(array<nint>(3, [5]))));
    var evalᴛ1 = lits<mix>(1);
    var evalᴛ2 = generic<nint, gen<nint>>(4);
    fmt.Printf("%T %T\n"u8, evalᴛ1[0], evalᴛ2);
    fmt.Println(list<board>(new cells(array<nint>([1, 2, 3]))));
    var (ᴛ6, ᴛ7) = held<inner>(new inner(new cells(array<nint>([1, 2, 3]))));
    fmt.Println(ᴛ6, ᴛ7);
    fmt.Println(pairs<pair<array<nint>>, array<nint>>(new pair<array<nint>>(array<nint>([1, 2]))));
}

partial struct board /*cells*/;
partial struct inner {
    public cells In;
}
partial struct pair<E> {
    public E V;
}

internal static slice<T> list<T>(cells x)
    where T : /* ~struct{Cells [3]int} */ new()
{
    x = x.ΔClone();

    var t = builtin.structcast<cells, T>(x).ΔCopy();
    x.Cells[0] = 100;
    return [t.ΔCopy(), builtin.structcast<cells, T>(x).ΔCopy()];
}
internal static (slice<T>, inner) held<T>(inner x)
    where T : /* ~struct{In StructTypeParameterForms.cells} */ new()
{
    x = x.ΔClone();

    var t = builtin.structcast<inner, T>(x).ΔCopy();
    x.In.Cells[0] = 100;
    var u = builtin.structcast<T, inner>(t).ΔCopy();
    u.In.Cells[1] = 200;
    return (slice<T>([t.ΔCopy()]), x.ΔClone());
}
internal static P pairs<P, E>(pair<E> p)
    where P : /* StructTypeParameterForms.pair[E] */ new()
{
    p = p.ΔClone();

    var q = builtin.structcast<pair<E>, P>(p).ΔCopy();
    p = new pair<E>();
    return q;
}

} // end main_package
