namespace go;

using fmt = fmt_package;
using static MethodHolderAlias.geom_package;
using part = MethodHolderAlias.geom.part_package;
using html = MethodHolderAlias.html.plate_package;
using tone = MethodHolderAlias.tone_package;
using MethodHolderAlias;
using MethodHolderAlias.geom;
using MethodHolderAlias.html;
using geom = MethodHolderAlias.geom_package;
using plate = MethodHolderAlias.html.plate_package;

partial class main_package {

partial struct field {
    internal geom.Shape s;
}

internal static nint Area⁔(/*this*/ field f) { return Area(f.s.W.Len, f.s.H.Len) + (nint)Unit; }

internal static nint 量 = 5;

internal static nint Weight⁔(/*this*/ field f) { return 量 * 2; }

partial struct 尺 {
    internal nint n;
}

internal static nint Ruler⁔(/*this*/ field f, main_package.尺 r) { return r.n + 量; }

internal static partial void main() {
    ref var s = ref heap<geom.Shape>(new Shape(W: new part.Side(Len: 4), H: new part.Side(Len: 5)), out var Ꮡs);
    fmt.Println("child namespace", s.Area(), s.Unit(), Area(2, 3), (nint)(Unit));

    var area = ((Func<geom.Shape, nint>)(global::go.MethodHolderAlias.geomᴛShape.Area));
    var unit = ((Func<ж<geom.Shape>, nint>)(global::go.MethodHolderAlias.geomᴛShape.Unit));
    fmt.Println("expressions", area(s), unit(Ꮡs), ((Func<part.Side, nint>)(global::go.MethodHolderAlias.geom.partᴛSide.Double))(new part.Side(Len: 7)));

    fmt.Println("dot import", new field(s).Area());
    fmt.Println("caseless name", new field(s).Weight());
    fmt.Println("caseless type", new field(s).Ruler(new 尺(n: 2)));

    var (pitch, @base) = tone.Play(2);
    fmt.Println("type named like its package", pitch, @base, tone.Pitch(1), (nint)(tone.Base));

    fmt.Println("import of the same name", html.New("page").Render(), html.Render("x"));
}

} // end main_package
