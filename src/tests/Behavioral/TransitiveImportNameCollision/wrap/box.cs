namespace go.TransitiveImportNameCollision;

using fmt = fmt_package;
using image = image_package;
using color = go.image.color_package;
using go.image;

partial class wrap_package {

public static partial void Boxes() {
    var img = image.NewRGBA(image.Rect(0, 0, 2, 2));
    ref var c = ref heap<go.image.color_package.RGBA>(img.RGBAAt(0, 0), out var Ꮡc);
    var red = Ꮡc;
    red.R = 7;
    img.SetRGBA(1, 1, c);

    ref var model = ref heap<go.image.color_package.Model>(img.ColorModel(), out var Ꮡmodel);
    var m = Ꮡmodel;
    fmt.Println("model box:", AreEqual((m.ValueSlot).Convert(new color_RGBAᴠColor(c)), c));

    ref var d = ref heap<go.image.color_package.RGBA>(img.RGBAAt(1, 1), out var Ꮡd);
    var green = Ꮡd.ᏑG;
    green.Value = 9;
    fmt.Println("struct box:", c, d);

    ref var palette = ref heap<go.image.color_package.Palette>(image.NewPaletted(img.Rect, default).Palette, out var Ꮡpalette);
    var p = Ꮡpalette;
    p.ValueSlot = append(p.ValueSlot, (color.Color)(new color_RGBAᴠColor(d)));
    fmt.Println("slice box:", len(palette), AreEqual(palette[0], d));
}

} // end wrap_package
