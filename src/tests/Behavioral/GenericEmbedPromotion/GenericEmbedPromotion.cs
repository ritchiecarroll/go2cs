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

partial struct curve<Point, PointΔpoint>
    where PointΔpoint : struct, pointΔshape<Point, Point>
{
    internal @string name;
    internal Func<Point> newPoint;
    internal Point seed;
}

internal static @string Tag<Point, PointΔpoint>(this ref curve<Point, PointΔpoint> c)
    where PointΔpoint : struct, pointΔshape<Point, Point>
{ return c.name; }

internal static partial @string SeedLabel<Point, PointΔpoint>(this ref curve<Point, PointΔpoint> c)
    where PointΔpoint : struct, pointΔshape<Point, Point>
{ return PointΔpoint.label(c.seed); }

internal static partial @string LabelOf<Point, PointΔpoint>(this ref curve<Point, PointΔpoint> c, Point p)
    where PointΔpoint : struct, pointΔshape<Point, Point>
{ return PointΔpoint.label(p); }

internal static partial @string Fresh<Point, PointΔpoint>(this ref curve<Point, PointΔpoint> c)
    where PointΔpoint : struct, pointΔshape<Point, Point>
{
    var p = c.newPoint();
    var (r, _) = PointΔpoint.restore(p, slice<byte>([7]));
    return PointΔpoint.label(r);
}

partial interface Named {
    @string Tag();
    @string SeedLabel();
    @string Fresh();
}

partial struct p224Curve {
    /*embed*/ internal curve<ж<p224>, p224жpointΔshape> curve;
}

internal static partial void main() {
    var pc = Ꮡ(new p224Curve(new curve<ж<p224>, p224жpointΔshape>(name: "p224c", newPoint: newP224, seed: Ꮡ(new p224(v: 3)))));

    fmt.Println(pc.name);
    fmt.Println(pc.of(p224Curve.Ꮡcurve).LabelOf(pc.seed));

    Named n = new p224CurveжNamed(pc);
    fmt.Println(n.Tag());
    fmt.Println(n.SeedLabel());
    fmt.Println(n.Fresh());
}

} // end main_package
