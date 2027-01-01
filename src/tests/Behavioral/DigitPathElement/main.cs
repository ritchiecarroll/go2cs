namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using mesh = DigitPathElement._3d_tiles.mesh_package;
using httpsig = DigitPathElement._42wim.httpsig_package;
using sevenz = DigitPathElement._7z.sevenz_package;
using acme = DigitPathElement._9fans.net.acme_package;
using DigitPathElement._3d_tiles;
using DigitPathElement._42wim;
using DigitPathElement._7z;
using DigitPathElement._9fans.net;

partial class main_package {

partial struct loud {
    /*embed*/ public DigitPathElement._42wim.httpsig_package.Signer Signer;
}

internal static partial @string Sign(this loud l, @string text) { return l.Signer.Sign(text) + "!"u8; }

partial struct triangle {
    internal slice<mesh.Point> corners;
}

internal static slice<mesh.Point> Points(this ref triangle t) { return t.corners; }

internal static partial @string path(any v) {
    var t = reflect.TypeOf(v);
    if (t.Kind() == reflect.Pointer) {
        t = t.Elem();
    }
    return t.String() + " in "u8 + t.PkgPath();
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string hmacˢ = "hmac"u8;

internal static partial void main() { GoFrame ᒐ = default; try {
    var signer = httpsig.New(hmacˢ);
    fmt.Println(signer.Sign("a"), new loud(signer).Sign("b"));
    fmt.Printf("%T %v %q\n"u8, signer, (httpsig.Algorithm)(@string)"x", (httpsig.Algorithm)(@string)"y");

    var window = acme.Open("tag");
    fmt.Println(window.OrTypedNil(), (~window).Signer.Sign("c"));

    var pair = new acme.Pair<httpsig.Algorithm, ж<sevenz.Reader>>(Key: (@string)"k", Value: Ꮡ(new sevenz.Reader(Entries: ["one", "two"])));
    fmt.Printf("%T %d %d\n"u8, pair, pair.Value.Len(), sevenz.Opened);

    mesh.Shape shape = new triangleжShape(Ꮡ(new triangle(GoReflect.WithElemDims(new mesh.Point[]{new float64[]{1D, 2D, 3D}.array(), new float64[]{4D, 5D, 6D}.array()}.slice(), 3))));
    fmt.Println(shape.Points());

    foreach (var (_, v) in range(slice<any>([signer, window.OrTypedNil(), new sevenz.Reader(), new mesh.Point(new float64[3].array())]))) {
        fmt.Println(path(v));
    }

    any value = window.OrTypedNil();
    var (_, isSigner) = value._<httpsig.Signer>(ᐧ);
    var (_, isShape) = value._<mesh.Shape>(ᐧ);
    fmt.Println(isSigner, isShape);

    defer([GoFunc("main.func1")] () => {
        fmt.Println("recovered:", recover());
    }, ref ᒐ);
    fmt.Println(value._<mesh.Shape>());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
