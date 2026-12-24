namespace go;

using fmt = fmt_package;
using embedded = SameNameWrapperHiddenMethod.embedded_package;
using trace = SameNameWrapperHiddenMethod.trace_package;
using wrap = SameNameWrapperHiddenMethod.wrap_package;
using SameNameWrapperHiddenMethod;

partial class main_package {

partial struct plain {
}

internal static @string span(this plain _) { return "plain"; }

partial struct plainPointer {
}

internal static @string span(this ref plainPointer _) { return "plain pointer"; }

partial struct below {
    /*embed*/ internal plain plain;
}
public partial struct below2 {
    /*embed*/ internal below below;
}
partial struct below3 {
    /*embed*/ internal below2 below2;
}

partial struct Shallower {
    /*embed*/ public Outer Outer;
    /*embed*/ internal below below;
}

// Go method set entry for the promoted 'Outer.End()' - selected through an interface embedded
// below a struct embed of Shallower; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static void End(this Shallower recvᴛ) => recvᴛ.Outer.End();

// Go method set entry for the promoted 'Outer.Name()' - selected through an interface embedded
// below a struct embed of Shallower; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Name(this Shallower recvᴛ) => recvᴛ.Outer.Name();
partial struct AsDeep {
    /*embed*/ public Outer Outer;
    /*embed*/ internal below2 below2;
}

// Go method set entry for the promoted 'Outer.End()' - selected through an interface embedded
// below a struct embed of AsDeep; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static void End(this AsDeep recvᴛ) => recvᴛ.Outer.End();

// Go method set entry for the promoted 'Outer.Name()' - selected through an interface embedded
// below a struct embed of AsDeep; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Name(this AsDeep recvᴛ) => recvᴛ.Outer.Name();
partial struct Deeper {
    /*embed*/ public Outer Outer;
    /*embed*/ internal below3 below3;
}

// Go method set entry for the promoted 'Outer.End()' - selected through an interface embedded
// below a struct embed of Deeper; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static void End(this Deeper recvᴛ) => recvᴛ.Outer.End();

// Go method set entry for the promoted 'Outer.Name()' - selected through an interface embedded
// below a struct embed of Deeper; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Name(this Deeper recvᴛ) => recvᴛ.Outer.Name();
partial struct BesidePointer {
    /*embed*/ public ж<Outer> Outer;
    /*embed*/ internal below2 below2;
}

// Go method set entry for the promoted 'Outer.Value.End()' - selected through an interface embedded
// below a struct embed of BesidePointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static void End(this BesidePointer recvᴛ) => recvᴛ.Outer.Value.End();

// Go method set entry for the promoted 'Outer.Value.Name()' - selected through an interface embedded
// below a struct embed of BesidePointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Name(this BesidePointer recvᴛ) => recvᴛ.Outer.Value.Name();
partial struct BesidePointers {
    /*embed*/ public OuterPointer OuterPointer;
    /*embed*/ internal ж<below3> below3;
}

// Go method set entry for the promoted 'OuterPointer.End()' - selected through an interface embedded
// below a struct embed of BesidePointers; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static void End(this BesidePointers recvᴛ) => recvᴛ.OuterPointer.End();

// Go method set entry for the promoted 'OuterPointer.Name()' - selected through an interface embedded
// below a struct embed of BesidePointers; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Name(this BesidePointers recvᴛ) => recvᴛ.OuterPointer.Name();
partial struct BesideForeign {
    /*embed*/ public Foreign Foreign;
    /*embed*/ internal below3 below3;
}

// Go method set entry for the promoted 'Foreign.End()' - selected through an interface embedded
// below a struct embed of BesideForeign; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static void End(this BesideForeign recvᴛ) => recvᴛ.Foreign.End();

// Go method set entry for the promoted 'Foreign.Name()' - selected through an interface embedded
// below a struct embed of BesideForeign; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Name(this BesideForeign recvᴛ) => recvᴛ.Foreign.Name();
partial struct BesideDefined {
    /*embed*/ internal defined defined;
    public below2 Span;
    /*embed*/ internal below3 below3;
}

// Go method set entry for the promoted 'defined.End()' - selected through an interface embedded
// below a struct embed of BesideDefined; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static void End(this BesideDefined recvᴛ) => recvᴛ.defined.End();

// Go method set entry for the promoted 'defined.Name()' - selected through an interface embedded
// below a struct embed of BesideDefined; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Name(this BesideDefined recvᴛ) => recvᴛ.defined.Name();
partial struct PointerMethod {
    /*embed*/ public Outer Outer;
    /*embed*/ internal plainPointer plainPointer;
}

// Go method set entry for the promoted 'Outer.End()' - selected through an interface embedded
// below a struct embed of PointerMethod; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static void End(this PointerMethod recvᴛ) => recvᴛ.Outer.End();

// Go method set entry for the promoted 'Outer.Name()' - selected through an interface embedded
// below a struct embed of PointerMethod; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Name(this PointerMethod recvᴛ) => recvᴛ.Outer.Name();
partial struct OverAsDeep {
    /*embed*/ public AsDeep AsDeep;
}

// Go method set entry for the promoted 'AsDeep.End()' - selected through an interface embedded
// below a struct embed of OverAsDeep; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 4)] public static void End(this OverAsDeep recvᴛ) => recvᴛ.AsDeep.End();

// Go method set entry for the promoted 'AsDeep.Name()' - selected through an interface embedded
// below a struct embed of OverAsDeep; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 4)] public static @string Name(this OverAsDeep recvᴛ) => recvᴛ.AsDeep.Name();
partial struct Nearer {
    /*embed*/ public Shallower Shallower;
    /*embed*/ public SameNameWrapperHiddenMethod.trace_package.Span Span;
}

partial struct field {
    /*embed*/ public Outer Outer;
    internal nint span;
}

// Go method set entry for the promoted 'Outer.End()' - selected through an interface embedded
// below a struct embed of field; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static void End(this field recvᴛ) => recvᴛ.Outer.End();

// Go method set entry for the promoted 'Outer.Name()' - selected through an interface embedded
// below a struct embed of field; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static @string Name(this field recvᴛ) => recvᴛ.Outer.Name();

// Go method set entry for the promoted 'Outer.Span.ΔSpan.span()' - selected through an interface embedded
// below a struct embed of field; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this field recvᴛ) => recvᴛ.Outer.Span.ΔSpan.span();
partial struct overField {
    /*embed*/ internal field field;
}

// Go method set entry for the promoted 'field.End()' - selected through an interface embedded
// below a struct embed of overField; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 4)] internal static void End(this overField recvᴛ) => recvᴛ.field.End();

// Go method set entry for the promoted 'field.Name()' - selected through an interface embedded
// below a struct embed of overField; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 4)] internal static @string Name(this overField recvᴛ) => recvᴛ.field.Name();

// Go method set entry for the promoted 'field.Outer.Span.ΔSpan.span()' - selected through an interface embedded
// below a struct embed of overField; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 4)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this overField recvᴛ) => recvᴛ.field.Outer.Span.ΔSpan.span();

partial interface spanner {
    @string span();
}

internal static partial void both(@string name, any value) {
    @string own = "no";

    var (s, ok) = value._<spanner>(ᐧ); if (ok) {
        own = s.span();
    }

    fmt.Printf("%s: %s | %s\n"u8, name, own, embedded.Read(value));
}

internal static void names() {
    ref var s = ref heap<Span>(new Span(trace.New("t")), out var Ꮡs);
    ref var o = ref heap<Outer>(new Outer(s), out var Ꮡo);
    ref var f = ref heap<Foreign>(new Foreign(new wrap.Span(ΔSpan: s.ΔSpan)), out var Ꮡf);
    ref var b = ref heap<below>(new below(), out var Ꮡb);
    ref var b2 = ref heap<below2>(new below2(b), out var Ꮡb2);
    ref var b3 = ref heap<below3>(new below3(b2), out var Ꮡb3);

    ref var pointerMethod = ref heap<PointerMethod>(new PointerMethod(o, new plainPointer()), out var ᏑpointerMethod);

    fmt.Println(new Shallower(o, b).span(), new AsDeep(o, b2).span(), new Deeper(o, b3).span(), new BesidePointer(Ꮡo, b2).span(), new BesidePointers(new OuterPointer(Ꮡs), Ꮡb3).span());
    fmt.Println(new BesideForeign(f, b3).span(), new BesideDefined(new defined(new mid(s.ΔSpan)), b2, b3).span(), ᏑpointerMethod.of(PointerMethod.ᏑplainPointer).span(), new OverAsDeep(new AsDeep(o, b2)).span());

    both("Shallower", new Shallower(o, b));
    both("*Shallower", Ꮡ(new Shallower(o, b)));
    both("AsDeep", new AsDeep(o, b2));
    both("*AsDeep", Ꮡ(new AsDeep(o, b2)));
    both("Deeper", new Deeper(o, b3));
    both("*Deeper", Ꮡ(new Deeper(o, b3)));
    both("BesidePointer", new BesidePointer(Ꮡo, b2));
    both("BesidePointers", new BesidePointers(new OuterPointer(Ꮡs), Ꮡb3));
    both("*BesidePointers", Ꮡ(new BesidePointers(new OuterPointer(Ꮡs), Ꮡb3)));
    both("BesideForeign", new BesideForeign(f, b3));
    both("*BesideForeign", Ꮡ(new BesideForeign(f, b3)));
    both("BesideDefined", new BesideDefined(new defined(new mid(s.ΔSpan)), b2, b3));
    both("PointerMethod", pointerMethod);
    both("*PointerMethod", ᏑpointerMethod);
    both("OverAsDeep", new OverAsDeep(new AsDeep(o, b2)));
    both("*OverAsDeep", Ꮡ(new OverAsDeep(new AsDeep(o, b2))));
    var evalᴛ1 = trace.New("near");
    both("Nearer", new Nearer(new Shallower(o, b), evalᴛ1));
    var evalᴛ2 = trace.New("near");
    both("*Nearer", Ꮡ(new Nearer(new Shallower(o, b), evalᴛ2)));
    both("field", new field(o, 1));
    both("*overField", Ꮡ(new overField(new field(o, 1))));

    var over = new overField(new field(o, 3));
    over.span++;
    fmt.Println(over.span, over.field.span, new overField(new field(o, 5)).span);
}

} // end main_package
