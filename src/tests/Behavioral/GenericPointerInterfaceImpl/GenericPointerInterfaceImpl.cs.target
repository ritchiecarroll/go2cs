namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface point<T> {
    @string label();
    T combine(T _);
    (T, error) restore(slice<byte> _);
}

partial struct p224 {
    internal nint v;
}

internal static @string label(this ref p224 p) { return "p224"; }

internal static ж<p224> combine(this ref p224 p, ж<p224> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    return Ꮡ(new p224(v: p.v + o.v));
}

internal static (ж<p224>, error) restore(this ref p224 p, slice<byte> b) { return (Ꮡ(new p224(v: (nint)b[0])), default); }

internal static ж<p224> newP224() { return Ꮡ(new p224(v: 1)); }

partial struct p384 {
    internal nint v;
}

internal static @string label(this ref p384 p) { return "p384"; }

internal static ж<p384> combine(this ref p384 p, ж<p384> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    return Ꮡ(new p384(v: p.v * o.v));
}

internal static (ж<p384>, error) restore(this ref p384 p, slice<byte> b) { return (Ꮡ(new p384(v: (nint)b[0])), default); }

internal static ж<p384> newP384() { return Ꮡ(new p384(v: 2)); }

partial struct curve<Point, PointΔpoint>
    where PointΔpoint : struct, pointΔshape<Point, Point>
{
    internal @string name;
    internal Func<Point> newPoint;
    internal Point @base;
}

partial interface Curve {
    @string Name();
    @string BaseLabel();
    @string Combined();
    @string Fresh();
}

internal static @string Name<Point, PointΔpoint>(this ref curve<Point, PointΔpoint> c)
    where PointΔpoint : struct, pointΔshape<Point, Point>
{ return c.name; }

internal static partial @string BaseLabel<Point, PointΔpoint>(this ref curve<Point, PointΔpoint> c)
    where PointΔpoint : struct, pointΔshape<Point, Point>
{ return PointΔpoint.label(c.@base); }

internal static partial @string Combined<Point, PointΔpoint>(this ref curve<Point, PointΔpoint> c)
    where PointΔpoint : struct, pointΔshape<Point, Point>
{
    return PointΔpoint.label(PointΔpoint.combine(c.@base, c.@base));
}

internal static partial @string Fresh<Point, PointΔpoint>(this ref curve<Point, PointΔpoint> c)
    where PointΔpoint : struct, pointΔshape<Point, Point>
{
    var p = c.newPoint();
    var (r, _) = PointΔpoint.restore(p, slice<byte>([7]));
    return PointΔpoint.label(r);
}

internal static partial @string describe<P>(P p)
    where P : point<P>
{
    p = p.ΔCopy();

    return p.label() + "/"u8 + p.combine(p).label();
}

internal static partial @string build<P, PΔpoint>(Func<P> newPoint, @string tag)
    where PΔpoint : struct, pointΔshape<P, P>
{
    var p = newPoint();
    var (r, _) = PΔpoint.restore(p, slice<byte>([9]));
    return tag + ":"u8 + PΔpoint.label(r);
}

internal static partial void main() {
    Curve c1 = new curveжCurve<ж<p224>, p224жpointΔshape>(Ꮡ(new curve<ж<p224>, p224жpointΔshape>(name: "c224", newPoint: newP224, @base: Ꮡ(new p224(v: 3)))));
    Curve c2 = new curveжCurve<ж<p384>, p384жpointΔshape>(Ꮡ(new curve<ж<p384>, p384жpointΔshape>(name: "c384", newPoint: newP384, @base: Ꮡ(new p384(v: 5)))));

    fmt.Println(describe<p224жpoint>(Ꮡ(new p224(v: 4))), describe<p384жpoint>(Ꮡ(new p384(v: 6))));
    fmt.Println(build<ж<p224>, p224жpointΔshape>(newP224, "b224"), build<ж<p384>, p384жpointΔshape>(newP384, "b384"));

    fmt.Println(c1.Name(), c1.BaseLabel(), c1.Combined(), c1.Fresh());
    fmt.Println(c2.Name(), c2.BaseLabel(), c2.Combined(), c2.Fresh());

    foreach (var (_, c) in range(slice<Curve>([c1, c2]))) {
        fmt.Println(c.Name(), "->", c.BaseLabel(), "->", c.Combined(), "->", c.Fresh());
    }
}

} // end main_package
