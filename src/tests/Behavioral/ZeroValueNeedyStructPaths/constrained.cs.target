namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface namer {
    @string Name();
}

partial struct rec {
    public array<nint> A = new(2);
    internal @string s;
}

internal static @string Name(this rec r) {
    r = r.ΔClone();

    return "rec";
}

partial struct cell<T>
    where T : namer
{
    internal nint n;
    internal T v;
}

partial struct level<T>
    where T : namer
{
    internal @string k;
    internal cell<T> c;
}

internal static void reset<T>(this ref cell<T> c)
    where T : namer
{
    cell<T> z = golib.GoTypeArgZero.Of<cell<T>>();
    c.AssignFrom(z);
}

internal static cell<T> cellVar<T>()
    where T : namer
{
    cell<T> c = golib.GoTypeArgZero.Of<cell<T>>();
    return c;
}

internal static (cell<T> c, error err) cellResult<T>()
    where T : namer
{
    cell<T> c = golib.GoTypeArgZero.Of<cell<T>>();
    error err = default;

    return (c, err);
}

internal static ж<cell<T>> cellNew<T>()
    where T : namer
{ return @new<cell<T>>(); }

internal static cell<T> cellMiss<T>(map<nint, cell<T>> m)
    where T : namer
{ return m[0].ΔClone(); }

internal static slice<cell<T>> cellMade<T>()
    where T : namer
{ return new slice<cell<T>>(1); }

internal static /*[2]*/ array<cell<T>> cellArray<T>()
    where T : namer
{
    array<cell<T>> a = new(2);
    return a.Clone();
}

internal static cell<T> cellClosed<T>()
    where T : namer
{
    var c = new channel<cell<T>>(0);
    close(c);
    return ᐸꟷ(c);
}

internal static cell<T> cellAddressed<T>()
    where T : namer
{
    ref var c = ref heap(golib.GoTypeArgZero.Of<cell<T>>(), out var Ꮡc);
    var p = Ꮡc;
    p.n++;
    return c.ΔClone();
}

internal static level<T> levelVar<T>()
    where T : namer
{
    level<T> l = golib.GoTypeArgZero.Of<level<T>>();
    return l;
}

internal partial struct localVar_loc<T> /*dyn*/ {
    internal T v;
}

internal static any localVar<T>() {
    localVar_loc<T> l = golib.GoTypeArgZero.Of<localVar_loc<T>>();
    return l;
}

internal partial struct unnamedVar_s<T> /*dyn*/ {
    public T V;
}

internal static any unnamedVar<T>() {
    unnamedVar_s<T> s = golib.GoTypeArgZero.Of<unnamedVar_s<T>>();
    return s;
}

internal static void constrainedArms() {
    var (r, _) = cellResult<rec>();
    var evalᴛ1 = cellVar<rec>();
    var evalᴛ2 = cellNew<rec>();
    var evalᴛ3 = cellMiss<rec>(new map<nint, cell<rec>>{});
    var evalᴛ4 = cellMade<rec>();
    var evalᴛ5 = cellArray<rec>();
    fmt.Println(evalᴛ1, r.ΔClone(), evalᴛ2.Value.ΔClone(), evalᴛ3, evalᴛ4, evalᴛ5);
    fmt.Println(cellClosed<rec>(), cellAddressed<rec>(), levelVar<rec>(), localVar<rec>(), unnamedVar<rec>());
    var c = new cell<rec>(n: 1, v: new rec(A: array<nint>([1, 2])));
    c.reset();
    c.v.A[1] = 5;
    var evalᴛ6 = cellVar<rec>();
    fmt.Println(c.ΔClone(), len(evalᴛ6.v.A));
}

} // end main_package
