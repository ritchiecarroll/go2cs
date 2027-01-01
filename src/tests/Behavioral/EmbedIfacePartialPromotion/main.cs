namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Shape {
    nint Area();
    @string Name();
    Shape Scale(nint k);
}

partial struct square {
    internal nint s;
}

internal static nint Area(this square q) { return q.s * q.s; }
internal static @string Name(this square q) { return "square"; }
internal static Shape Scale(this square q, nint k) { return new square(q.s * k); }

partial interface Areaer {
    nint Area();
}

partial interface Namer {
    @string Name();
}

partial interface Sizer {
    nint Scale(nint k);
}

partial interface NameCode {
    nint Name();
}

partial struct shadowSig {
    /*embed*/ public Shape Shape;
    internal nint k;
}

// Go method set entry for the promoted 'Shape.Area()' - provided ONLY by the embedded
// interface field in *shadowSig's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static nint Area(this shadowSig recvᴛ) => recvᴛ.Shape.Area();

// Go method set entry for the promoted 'Shape.Name()' - provided ONLY by the embedded
// interface field in *shadowSig's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static @string Name(this shadowSig recvᴛ) => recvᴛ.Shape.Name();

internal static partial nint Scale(this ref shadowSig s, nint k) { return s.Shape.Area() * k * s.k; }

partial struct shadowVal {
    /*embed*/ public Shape Shape;
}

// Go method set entry for the promoted 'Shape.Area()' - provided ONLY by the embedded
// interface field in *shadowVal's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static nint Area(this shadowVal recvᴛ) => recvᴛ.Shape.Area();

// Go method set entry for the promoted 'Shape.Scale()' - provided ONLY by the embedded
// interface field in *shadowVal's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static Shape Scale(this shadowVal recvᴛ, nint k) => recvᴛ.Shape.Scale(k);

internal static nint Name(this shadowVal s) { return 7; }

partial struct shadowPtr {
    /*embed*/ public Shape Shape;
}

// Go method set entry for the promoted 'Shape.Area()' - provided ONLY by the embedded
// interface field in *shadowPtr's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static nint Area(this shadowPtr recvᴛ) => recvᴛ.Shape.Area();

// Go method set entry for the promoted 'Shape.Scale()' - provided ONLY by the embedded
// interface field in *shadowPtr's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static Shape Scale(this shadowPtr recvᴛ, nint k) => recvᴛ.Shape.Scale(k);

internal static partial @string Name(this ref shadowPtr s) { return "ptr-"u8 + s.Shape.Name(); }

partial struct plain {
    /*embed*/ public Shape Shape;
}

public partial struct layer {
    /*embed*/ public Shape Shape;
    internal nint depth;
}

// Go method set entry for the promoted 'Shape.Area()' - provided ONLY by the embedded
// interface field in *layer's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static nint Area(this layer recvᴛ) => recvᴛ.Shape.Area();

// Go method set entry for the promoted 'Shape.Name()' - provided ONLY by the embedded
// interface field in *layer's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static @string Name(this layer recvᴛ) => recvᴛ.Shape.Name();

public static nint Scale(this ref layer l, nint k) { return l.depth * k; }

internal partial struct OrderLayers_Dependency /*dyn*/ {
    /*embed*/ internal ж<layer> layer;
    internal slice<nint> deps;
}

// Go method set entry for the promoted 'Shape.Area()' - selected through an interface embedded
// below a struct embed of OrderLayers_Dependency; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static nint Area(this OrderLayers_Dependency recvᴛ) => recvᴛ.Shape.Area();

// Go method set entry for the promoted 'Shape.Name()' - selected through an interface embedded
// below a struct embed of OrderLayers_Dependency; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Name(this OrderLayers_Dependency recvᴛ) => recvᴛ.Shape.Name();

public static partial void OrderLayers(ж<layer> l) {
    ref var d = ref heap<OrderLayers_Dependency>(new OrderLayers_Dependency(l, [1, 2]), out var Ꮡd);

    Areaer a = d;
    Namer n = new OrderLayers_DependencyжNamer(Ꮡd);

    fmt.Println("local:", d.Area(), d.Name(), d.Scale(2), a.Area(), n.Name(), len(d.deps));
}

internal static partial void main() {
    ref var g = ref heap<shadowSig>(new shadowSig(new square(3), 2), out var Ꮡg);

    Areaer a = g, ap = new shadowSigжAreaer(Ꮡg);
    Namer n = g, np = new shadowSigжNamer(Ꮡg);
    Sizer z = new shadowSigжSizer(Ꮡg);

    fmt.Println("sig promoted:", a.Area(), ap.Area(), n.Name(), np.Name(), g.Shape.Area(), g.Shape.Name());
    fmt.Println("sig shadowed:", g.Scale(5), (Ꮡg).Scale(5), z.Scale(5), g.Shape.Scale(5).Area());

    ref var v = ref heap<shadowVal>(new shadowVal(new square(4)), out var Ꮡv);

    Areaer va = v, vap = new shadowValжAreaer(Ꮡv);
    NameCode vc = v, vcp = new shadowValжNameCode(Ꮡv);

    fmt.Println("val promoted:", va.Area(), vap.Area(), v.Shape.Scale(2).Area());
    fmt.Println("val shadowed:", v.Name(), vc.Name(), vcp.Name(), v.Shape.Name());

    ref var p = ref heap<shadowPtr>(new shadowPtr(new square(5)), out var Ꮡp);

    Shape ps = new shadowPtrжShape(Ꮡp);
    Areaer pa = p;

    fmt.Println("ptr:", p.Name(), ps.Name(), ps.Area(), pa.Area(), ps.Scale(2).Name());

    ref var q = ref heap<plain>(new plain(new square(6)), out var Ꮡq);

    Shape qs = q, qsp = new plainжShape(Ꮡq);

    fmt.Println("plain:", qs.Name(), qsp.Area(), qs.Scale(3).Area());

    slice<any> boxes = slice<any>([g, Ꮡg, v, Ꮡv, p, Ꮡp, q, Ꮡq]);

    foreach (var (i, b) in range(boxes)) {
        var (_, isShape) = b._<Shape>(ᐧ);
        var (_, isAreaer) = b._<Areaer>(ᐧ);
        var (_, isSizer) = b._<Sizer>(ᐧ);
        var (_, isNameCode) = b._<NameCode>(ᐧ);
        fmt.Println("assert", i, isShape, isAreaer, isSizer, isNameCode);
    }

    OrderLayers(Ꮡ(new layer(new square(7), 3)));
}

} // end main_package
