namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct point {
    public nint X, Y;
}
partial struct celsius /*point*/;
partial struct named {
    public nint X, Y;
}

internal static nint Sum(this named p) { return p.X + p.Y; }

internal partial struct keyed_type /*dyn*/ {
    public nint X;
    public nint Y;
}

internal static T keyed<T>(nint x)
    where T : /* ~struct{X int; Y int} */ new()
{ return builtin.structcast<keyed_type, T>(new keyed_type(X: x)); }
internal partial struct both_type /*dyn*/ {
    public nint X;
    public nint Y;
}

internal static T both<T>(nint x, nint y)
    where T : /* ~struct{X int; Y int} */ new()
{ return builtin.structcast<both_type, T>(new both_type(x, y)); }
internal static T empty<T>()
    where T : /* ~struct{X int; Y int} */ new()
{ return new T{}; }

internal static point toPoint<T>(T v)
    where T : /* ~struct{X int; Y int} */ new()
{
    v = v.ΔCopy();

    return builtin.structcast<T, point>(v);
}

internal static T fromPoint<T>(point p)
    where T : /* ~struct{X int; Y int} */ new()
{ return builtin.structcast<point, T>(p); }
internal partial struct toLiteral_s /*dyn*/ {
    public nint X, Y;
}

internal static nint toLiteral<T>(T v)
    where T : /* ~struct{X int; Y int} */ new()
{
    v = v.ΔCopy();

    var s = builtin.structcast<T, toLiteral_s>(v);
    return s.X * 10 + s.Y;
}
internal static (nint, T) assigned<T>(T v)
    where T : /* ~struct{X int; Y int} */ new()
{
    v = v.ΔCopy();

    var s = builtin.structcast<T, toLiteral_s>(v);
    s.X++;
    var back = builtin.structcast<toLiteral_s, T>(s);
    return (s.X, back);
}
internal static T swapped<T>(T v)
    where T : /* ~struct{X int; Y int} */ new()
{
    v = v.ΔCopy();

    var p = builtin.structcast<T, point>(v);
    return builtin.structcast<toLiteral_s, T>(new toLiteral_s(Y: p.X, X: p.Y));
}

internal static B across<A, B>(A a)
    where A : /* ~struct{X int; Y int} */ new()
    where B : /* ~struct{X int; Y int} */ new()
{
    a = a.ΔCopy();

    return builtin.structcast<A, B>(a).ΔCopy();
}

partial interface summer<ΔT> {
    //  Type constraints: ~struct{ X, Y int }
    // Derived operators: none
    nint Sum();
}

internal static partial nint sum<T>(nint x, nint y)
    where T : summer<T>, new()
{ return builtin.structcast<toLiteral_s, T>(new toLiteral_s(Y: y, X: x)).Sum(); }

public partial struct Δrecord<E> {
    public @string Name;
    public slice<E> Items;
    public array<E> Quad = new(2);
    public ж<Δrecord<E>> Next;
    public any Any;
    public Func<E, @string> F;
}

internal partial struct build_type<E> /*dyn*/ {
    public @string Name;
    public slice<E> Items;
    public array<E> Quad = new(2);
    public ж<Δrecord<E>> Next;
    public any Any;
    public Func<E, @string> F;
}

internal static R build<E, R>(@string name, E e)
    where R : /* ~struct{Name string; Items []E; Quad [2]E; Next *go2cs/TypeParamStructLiteral.record[E]; Any any; F func(E) string} */ new()
{
    e = e.ΔCopy();

    var q = array<E>([e.ΔCopy(), e.ΔCopy()]);
    var r = builtin.structcast<build_type<E>, R>(new build_type<E>(Name: name, Items: [e.ΔCopy()], Quad: q.Clone(), Any: (e.ΔCopy()).OrTypedNilOf(), F: [GoFunc("build[...].func1")] (E v) => {
        v = v.ΔCopy();
        return fmt.Sprint("<", (v).OrTypedNilOf(), ">");
    }));
    return r;
}

partial struct holder<E> {
    public E V;
}

internal partial struct hold_type<E> /*dyn*/ {
    public E V;
}

internal static (H, slice<H>, ж<H>, map<@string, H>) hold<E, H>(E v)
    where H : /* ~struct{V E} */ new()
{
    return (builtin.structcast<hold_type<E>, H>(new hold_type<E>(V: v.ΔCopy())), slice<H>([builtin.structcast<hold_type<E>, H>(new hold_type<E>(V: v.ΔCopy())), new()]), Ꮡ(builtin.structcast<hold_type<E>, H>(new hold_type<E>(V: v.ΔCopy()))), new map<@string, H>{["k"] = builtin.structcast<hold_type<E>, H>(new hold_type<E>(v.ΔCopy()))});
}

partial interface valued<E> {
    //  Type constraints: ~struct{ V E }
    // Derived operators: none
    E Get();
}

internal static E Get<E>(this holder<E> h) { return h.V.ΔCopy(); }

internal partial struct get_type<E> /*dyn*/ {
    public E V;
}

internal static partial E get<E, H>(E v)
    where H : valued<E>, new()
{
    var h = builtin.structcast<get_type<E>, H>(new get_type<E>(V: v.ΔCopy()));
    return h.Get();
}

internal static E open<E>(E v) { return get<E, holder<E>>(v); }

internal partial struct quads_s /*dyn*/ {
    public array<nint> A = new(2);
}

internal static (/*[2]*/ array<nint>, /*[2]*/ array<nint>) quads<T>(T v)
    where T : /* ~struct{A [2]int} */ new()
{
    v = v.ΔCopy();

    var s = builtin.structcast<T, quads_s>(v).ΔClone();
    s.A[0] = 100;
    var t = builtin.structcast<T, quads_s>(v).ΔClone();
    return (s.A.Clone(), t.A.Clone());
}

partial struct arr {
    public array<nint> A = new(2);
}

partial struct mixed {
    public nint N;
    public array<@string> A = new(2);
    public array<array<nint>> B = new(2, () => new(3));
}

internal partial struct partly_type /*dyn*/ {
    public nint N;
    public array<@string> A = new(2);
    public array<array<nint>> B = new(2, () => new(3));
}

internal static T partly<T>(nint n)
    where T : /* ~struct{N int; A [2]string; B [2][3]int} */ new()
{
    return builtin.structcast<partly_type, T>(new partly_type(N: n));
}

internal static partial void main() {
    fmt.Println(keyed<point>(5), keyed<celsius>(6), keyed<toLiteral_s>(7));
    fmt.Println(both<point>(1, 2), both<named>(3, 4), empty<celsius>());
    fmt.Println(toPoint(new celsius(new point(1, 2))), toPoint(new named(3, 4)), fromPoint<named>(new point(5, 6)));
    fmt.Println(toLiteral(new celsius(new point(1, 2))), toLiteral(new toLiteral_s(3, 4)));
    var (ᴛ1, ᴛ2) = assigned(new celsius(new point(1, 2)));
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(swapped(new named(1, 2)), across<celsius, named>(new celsius(new point(8, 9))).Sum(), sum<named>(20, 22));
    fmt.Printf("%T %T %T\n"u8, keyed<celsius>(1), both<named>(1, 2), fromPoint<celsius>(new point()));

    var r = build<nint, Δrecord<nint>>("r", 3);
    fmt.Println(r.Name, r.Items, r.Quad.Clone(), r.Next == nil, r.Any, r.F(4));
    var s = build<@string, Δrecord<@string>>("s", (@string)"x");
    fmt.Println(s.Name, s.Items, s.Quad.Clone(), s.Any, s.F("y"));

    var (h, list, ptr, m) = hold<@string, holder<@string>>((@string)"v");
    fmt.Println(h.V, list, ptr.V, m["k"].V, h == list[0], list[1].V == ""u8);
    fmt.Println(get<nint, holder<nint>>(11), get<slice<nint>, holder<slice<nint>>>(slice<nint>([1])), open((@string)"o"), open(1.5D));

    var a = new arr(array<nint>([1, 2]));
    var (ᴛ3, ᴛ4) = quads(a);
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(a);
    var p = partly<mixed>(1);
    (p.A[1], p.B[1][2]) = ("a", 5);
    fmt.Println(p.ΔClone(), len(p.A), partly<mixed>(2));
}

} // end main_package
