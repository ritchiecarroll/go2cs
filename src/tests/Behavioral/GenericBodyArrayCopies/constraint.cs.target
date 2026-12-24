namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface labeled {
    @string Label();
}

partial interface sized :
    labeled
{
    nint Size();
}

partial interface narrow :
    sized,
    labeled
{
}

partial interface sizedKey :
    sized
{
}

partial interface keyed :
    sizedKey,
    labeled
{
}

partial interface integers<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~int8
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

partial interface integersTwice<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: integers
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    //  Type constraints: interface{ integers }
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

partial struct coords /*[2]nint*/;

internal static @string Label(this coords c) {
    c = c.Clone();

    return fmt.Sprint("at", c[0], c[1]);
}

internal static nint Size(this coords c) {
    c = c.Clone();

    return len(c);
}

partial struct slot<S>
    where S : narrow
{
    internal S v;
}

partial struct keyedSlot<S>
    where S : keyed
{
    internal S v;
    internal slice<S> past;
}

internal static partial slot<S> with<S>(this slot<S> sʗp, Action<ж<S>> change)
    where S : narrow
{
    ref var s = ref heap(sʗp.ΔClone(), out var Ꮡs);

    change(Ꮡs.Ꮡv);
    return s.ΔClone();
}

internal static partial @string keepLocal<S>(S v, Action<ж<S>> change)
    where S : narrow
{
    v = v.ΔCopy();

    ref var w = ref heap<S>(v.ΔCopy(), out var Ꮡw);
    change(Ꮡw);
    return v.Label() + " "u8 + w.Label();
}

internal static partial @string keepElement<S>(slice<S> s, Action<ж<S>> change)
    where S : keyed
{
    var w = s[0].ΔCopy();
    var m = new map<S, S>{[w.ΔCopy()] = s[0].ΔCopy()};
    change(Ꮡ(s, 0));
    return s[0].Label() + " "u8 + w.Label() + " "u8 + m[w].Label();
}

internal static partial @string keepSlot<S>(S v, Action<ж<S>> change)
    where S : narrow
{
    var a = new slot<S>(v.ΔCopy());
    ref var b = ref heap<slot<S>>(a.ΔClone(), out var Ꮡb);
    change(Ꮡb.Ꮡv);
    var c = b.with(change);
    return a.v.Label() + " "u8 + b.v.Label() + " "u8 + c.v.Label();
}

internal static partial @string keepKeyed<S>(S v, Action<ж<S>> change)
    where S : keyed
{
    ref var a = ref heap<keyedSlot<S>>(new keyedSlot<S>(v: v.ΔCopy()), out var Ꮡa);
    a.past = append(a.past, a.v.ΔCopy());
    change(Ꮡa.Ꮡv);
    any held = a.ΔClone();
    var b = held._<keyedSlot<S>>();
    change(Ꮡa.Ꮡv);
    return a.v.Label() + " "u8 + a.past[0].Label() + " "u8 + b.v.Label();
}

partial struct sharing<S>
    where S : narrow
{
    internal slice<S> list;
    internal map<@string, S> m;
    internal ж<S> p;
}

internal static partial @string keepShared<S>(S vʗp, Action<ж<S>> change)
    where S : narrow
{
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    var a = new sharing<S>([v.ΔCopy()], new map<@string, S>{["k"] = v.ΔCopy()}, Ꮡv);
    ref var b = ref heap<sharing<S>>(a, out var Ꮡb);
    change(Ꮡ(b.list, 0));
    b.m["k"] = b.list[0].ΔCopy();
    change(b.p);
    var list = a.list;
    change(Ꮡ(list, 0));
    return a.list[0].Label() + " "u8 + a.m["k"].Label() + " "u8 + (a.p.ValueSlot).Label() + " "u8 + v.Label();
}

internal static N add<N>(N a, N b)
    where N : /* integersTwice */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IModulusOperators<N, N, N>, IBitwiseOperators<N, N, N>, IShiftOperators<N, int, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{
    var c = a;
    c += b;
    return c;
}

internal static void constraintCopies() {
    var inc = [GoFunc("constraintCopies.func1")] (ж<coords> cΔ1) => {
        cΔ1.Value[0]++;
    };
    var c = new coords(new nint[]{1, 2}.array());
    fmt.Println("constraint reached twice, local:", keepLocal(c, inc), c.Clone());
    fmt.Println("constraint reached twice, element:", keepElement(GoReflect.WithElemDims(new coords[]{c.Clone()}.slice(), 2), inc), c.Clone());
    fmt.Println("constraint reached twice, struct:", keepSlot(c, inc), c.Clone());
    fmt.Println("constraint reached twice, comparable:", keepKeyed(c, inc), c.Clone());
    fmt.Println("constraint reached twice, shared:", keepShared(c, inc), c.Clone());
    var s = new slot<coords>(c.Clone());
    var t = s.ΔClone();
    t.v[1] = 9;
    fmt.Println("constraint reached twice, outside:", s.ΔClone(), t.ΔClone(), add<nint>(3, 4), add((int8)120, (int8)10));
}

} // end main_package
