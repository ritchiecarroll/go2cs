namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using embedded = SameNameWrapperHiddenMethod.embedded_package;
using noop = SameNameWrapperHiddenMethod.noop_package;
using trace = SameNameWrapperHiddenMethod.trace_package;
using wrap = SameNameWrapperHiddenMethod.wrap_package;
using SameNameWrapperHiddenMethod;

partial class main_package {

partial struct Span {
    /*embed*/ public SameNameWrapperHiddenMethod.trace_package.Span ΔSpan;
}

partial struct Outer {
    /*embed*/ public Span Span;
}

// Go method set entry for the promoted 'Span.End()' - selected through an interface embedded
// below a struct embed of Outer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static void End(this Outer recvᴛ) => recvᴛ.Span.End();

// Go method set entry for the promoted 'Span.Name()' - selected through an interface embedded
// below a struct embed of Outer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Name(this Outer recvᴛ) => recvᴛ.Span.Name();

// Go method set entry for the promoted 'Span.ΔSpan.span()' - selected through an interface embedded
// below a struct embed of Outer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this Outer recvᴛ) => recvᴛ.Span.ΔSpan.span();
partial struct OuterPointer {
    /*embed*/ public ж<Span> Span;
}

// Go method set entry for the promoted 'Span.Value.End()' - selected through an interface embedded
// below a struct embed of OuterPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static void End(this OuterPointer recvᴛ) => recvᴛ.Span.Value.End();

// Go method set entry for the promoted 'Span.Value.Name()' - selected through an interface embedded
// below a struct embed of OuterPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Name(this OuterPointer recvᴛ) => recvᴛ.Span.Value.Name();

// Go method set entry for the promoted 'Span.Value.ΔSpan.span()' - selected through an interface embedded
// below a struct embed of OuterPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this OuterPointer recvᴛ) => recvᴛ.Span.Value.ΔSpan.span();
partial struct Third {
    /*embed*/ public Outer Outer;
}

// Go method set entry for the promoted 'Outer.End()' - selected through an interface embedded
// below a struct embed of Third; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static void End(this Third recvᴛ) => recvᴛ.Outer.End();

// Go method set entry for the promoted 'Outer.Name()' - selected through an interface embedded
// below a struct embed of Third; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Name(this Third recvᴛ) => recvᴛ.Outer.Name();

// Go method set entry for the promoted 'Outer.Span.ΔSpan.span()' - selected through an interface embedded
// below a struct embed of Third; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this Third recvᴛ) => recvᴛ.Outer.Span.ΔSpan.span();
partial struct ThirdPointer {
    /*embed*/ public ж<Outer> Outer;
}

// Go method set entry for the promoted 'Outer.Value.End()' - selected through an interface embedded
// below a struct embed of ThirdPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static void End(this ThirdPointer recvᴛ) => recvᴛ.Outer.Value.End();

// Go method set entry for the promoted 'Outer.Value.Name()' - selected through an interface embedded
// below a struct embed of ThirdPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Name(this ThirdPointer recvᴛ) => recvᴛ.Outer.Value.Name();

// Go method set entry for the promoted 'Outer.Value.Span.ΔSpan.span()' - selected through an interface embedded
// below a struct embed of ThirdPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this ThirdPointer recvᴛ) => recvᴛ.Outer.Value.Span.ΔSpan.span();

partial struct Mark {
    /*embed*/ public SameNameWrapperHiddenMethod.trace_package.Mark ΔMark;
}
partial struct OuterMark {
    /*embed*/ public Mark Mark;
}

// Go method set entry for the promoted 'Mark.Text()' - selected through an interface embedded
// below a struct embed of OuterMark; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Text(this OuterMark recvᴛ) => recvᴛ.Mark.Text();

// Go method set entry for the promoted 'Mark.ΔMark.mark()' - selected through an interface embedded
// below a struct embed of OuterMark; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.trace_package.Mark))] internal static @string mark(this OuterMark recvᴛ) => recvᴛ.Mark.ΔMark.mark();
partial struct OuterMarkPointer {
    /*embed*/ public ж<Mark> Mark;
}

// Go method set entry for the promoted 'Mark.Value.Text()' - selected through an interface embedded
// below a struct embed of OuterMarkPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Text(this OuterMarkPointer recvᴛ) => recvᴛ.Mark.Value.Text();

// Go method set entry for the promoted 'Mark.Value.ΔMark.mark()' - selected through an interface embedded
// below a struct embed of OuterMarkPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.trace_package.Mark))] internal static @string mark(this OuterMarkPointer recvᴛ) => recvᴛ.Mark.Value.ΔMark.mark();

partial struct Foreign {
    /*embed*/ public SameNameWrapperHiddenMethod.wrap_package.Span Span;
}

// Go method set entry for the promoted 'Span.End()' - selected through an interface embedded
// below a struct embed of Foreign; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static void End(this Foreign recvᴛ) => recvᴛ.Span.End();

// Go method set entry for the promoted 'Span.Name()' - selected through an interface embedded
// below a struct embed of Foreign; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Name(this Foreign recvᴛ) => recvᴛ.Span.Name();

// Go method set entry for the promoted 'Span.ΔSpan.span()' - selected through an interface embedded
// below a struct embed of Foreign; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this Foreign recvᴛ) => recvᴛ.Span.ΔSpan.span();
partial struct ForeignPointer {
    /*embed*/ public ж<SameNameWrapperHiddenMethod.wrap_package.Span> Span;
}

// Go method set entry for the promoted 'Span.Value.End()' - selected through an interface embedded
// below a struct embed of ForeignPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static void End(this ForeignPointer recvᴛ) => recvᴛ.Span.Value.End();

// Go method set entry for the promoted 'Span.Value.Name()' - selected through an interface embedded
// below a struct embed of ForeignPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Name(this ForeignPointer recvᴛ) => recvᴛ.Span.Value.Name();

// Go method set entry for the promoted 'Span.Value.ΔSpan.span()' - selected through an interface embedded
// below a struct embed of ForeignPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this ForeignPointer recvᴛ) => recvᴛ.Span.Value.ΔSpan.span();
partial struct ForeignDeep {
    /*embed*/ public SameNameWrapperHiddenMethod.wrap_package.Deep Deep;
}

// Go method set entry for the promoted 'Deep.End()' - selected through an interface embedded
// below a struct embed of ForeignDeep; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static void End(this ForeignDeep recvᴛ) => recvᴛ.Deep.End();

// Go method set entry for the promoted 'Deep.Name()' - selected through an interface embedded
// below a struct embed of ForeignDeep; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Name(this ForeignDeep recvᴛ) => recvᴛ.Deep.Name();

// Go method set entry for the promoted 'Deep.Span.ΔSpan.span()' - selected through an interface embedded
// below a struct embed of ForeignDeep; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this ForeignDeep recvᴛ) => recvᴛ.Deep.Span.ΔSpan.span();
partial struct ForeignPointerDeep {
    /*embed*/ public SameNameWrapperHiddenMethod.wrap_package.PointerDeep PointerDeep;
}

// Go method set entry for the promoted 'PointerDeep.End()' - selected through an interface embedded
// below a struct embed of ForeignPointerDeep; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static void End(this ForeignPointerDeep recvᴛ) => recvᴛ.PointerDeep.End();

// Go method set entry for the promoted 'PointerDeep.Name()' - selected through an interface embedded
// below a struct embed of ForeignPointerDeep; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Name(this ForeignPointerDeep recvᴛ) => recvᴛ.PointerDeep.Name();

// Go method set entry for the promoted 'PointerDeep.Span.Value.ΔSpan.span()' - selected through an interface embedded
// below a struct embed of ForeignPointerDeep; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this ForeignPointerDeep recvᴛ) => recvᴛ.PointerDeep.Span.Value.ΔSpan.span();
partial struct ForeignDefined {
    /*embed*/ public SameNameWrapperHiddenMethod.wrap_package.Defined Defined;
}

// Go method set entry for the promoted 'Defined.End()' - selected through an interface embedded
// below a struct embed of ForeignDefined; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static void End(this ForeignDefined recvᴛ) => recvᴛ.Defined.End();

// Go method set entry for the promoted 'Defined.Name()' - selected through an interface embedded
// below a struct embed of ForeignDefined; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Name(this ForeignDefined recvᴛ) => recvᴛ.Defined.Name();

// Go method set entry for the promoted 'Defined.Span.ΔSpan.span()' - selected through an interface embedded
// below a struct embed of ForeignDefined; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this ForeignDefined recvᴛ) => recvᴛ.Defined.Span.ΔSpan.span();

partial struct NoopSpan {
    /*embed*/ public SameNameWrapperHiddenMethod.noop_package.Span Span;
    public nint N;
}
partial struct NoopPointer {
    /*embed*/ public ж<SameNameWrapperHiddenMethod.noop_package.Span> Span;
}

// Go method set entry for the promoted 'Span.Value.ΔSpan.span()' - selected through an interface embedded
// below a struct embed of NoopPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this NoopPointer recvᴛ) => recvᴛ.Span.Value.ΔSpan.span();
partial struct OuterNoop {
    /*embed*/ public NoopSpan NoopSpan;
}
partial struct OuterNoopPointer {
    /*embed*/ public NoopPointer NoopPointer;
}

// Go method set entry for the promoted 'NoopPointer.Span.Value.ΔSpan.span()' - selected through an interface embedded
// below a struct embed of OuterNoopPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this OuterNoopPointer recvᴛ) => recvᴛ.NoopPointer.Span.Value.ΔSpan.span();

partial struct mid {
    /*embed*/ public SameNameWrapperHiddenMethod.trace_package.Span Span;
}
partial struct FieldHides {
    /*embed*/ internal mid mid;
    public nint Span;
}

// Go method set entry for the promoted 'mid.End()' - selected through an interface embedded
// below a struct embed of FieldHides; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static void End(this FieldHides recvᴛ) => recvᴛ.mid.End();

// Go method set entry for the promoted 'mid.Name()' - selected through an interface embedded
// below a struct embed of FieldHides; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Name(this FieldHides recvᴛ) => recvᴛ.mid.Name();

// Go method set entry for the promoted 'mid.Span.span()' - selected through an interface embedded
// below a struct embed of FieldHides; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this FieldHides recvᴛ) => recvᴛ.mid.Span.span();

partial struct Own {
    /*embed*/ public Span Span;
}

// Go method set entry for the promoted 'Span.End()' - selected through an interface embedded
// below a struct embed of Own; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static void End(this Own recvᴛ) => recvᴛ.Span.End();

// Go method set entry for the promoted 'Span.ΔSpan.span()' - selected through an interface embedded
// below a struct embed of Own; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this Own recvᴛ) => recvᴛ.Span.ΔSpan.span();

public static @string Name(this Own _) { return "own"; }

partial struct OwnPointer {
    /*embed*/ public Span Span;
}

// Go method set entry for the promoted 'Span.End()' - selected through an interface embedded
// below a struct embed of OwnPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static void End(this OwnPointer recvᴛ) => recvᴛ.Span.End();

// Go method set entry for the promoted 'Span.ΔSpan.span()' - selected through an interface embedded
// below a struct embed of OwnPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this OwnPointer recvᴛ) => recvᴛ.Span.ΔSpan.span();

public static @string Name(this ref OwnPointer _) { return "own pointer"; }

partial struct OwnDirect {
    /*embed*/ public SameNameWrapperHiddenMethod.trace_package.Span Span;
}

public static @string Name(this OwnDirect _) { return "own direct"; }

partial struct OverOwnDirect {
    /*embed*/ public OwnDirect OwnDirect;
    public nint Span;
}

// Go method set entry for the promoted 'OwnDirect.End()' - selected through an interface embedded
// below a struct embed of OverOwnDirect; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static void End(this OverOwnDirect recvᴛ) => recvᴛ.OwnDirect.End();

// Go method set entry for the promoted 'OwnDirect.Span.span()' - selected through an interface embedded
// below a struct embed of OverOwnDirect; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this OverOwnDirect recvᴛ) => recvᴛ.OwnDirect.Span.span();

partial struct OwnDirectPointer {
    /*embed*/ public SameNameWrapperHiddenMethod.trace_package.Span Span;
}

// Go method set entry for the promoted 'Span.End()' - provided ONLY by the embedded
// interface field in *OwnDirectPointer's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] public static void End(this OwnDirectPointer recvᴛ) => recvᴛ.Span.End();

// Go method set entry for the promoted 'Span.span()' - provided ONLY by the embedded
// interface field in *OwnDirectPointer's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this OwnDirectPointer recvᴛ) => recvᴛ.Span.span();

public static @string Name(this ref OwnDirectPointer _) { return "own direct pointer"; }

partial struct OverOwnDirectPointer {
    /*embed*/ public ж<OwnDirectPointer> OwnDirectPointer;
    public nint Span;
}

// Go method set entry for the promoted 'OwnDirectPointer.Value.End()' - selected through an interface embedded
// below a struct embed of OverOwnDirectPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static void End(this OverOwnDirectPointer recvᴛ) => recvᴛ.OwnDirectPointer.Value.End();

// Go method set entry for the promoted 'OwnDirectPointer.Value.Span.span()' - selected through an interface embedded
// below a struct embed of OverOwnDirectPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this OverOwnDirectPointer recvᴛ) => recvᴛ.OwnDirectPointer.Value.Span.span();

partial struct Partial {
    /*embed*/ public SameNameWrapperHiddenMethod.trace_package.Span Span;
}

// Go method set entry for the promoted 'Span.End()' - provided ONLY by the embedded
// interface field in *Partial's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] public static void End(this Partial recvᴛ) => recvᴛ.Span.End();

// Go method set entry for the promoted 'Span.span()' - provided ONLY by the embedded
// interface field in *Partial's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this Partial recvᴛ) => recvᴛ.Span.span();

public static nint Name(this Partial _) { return 1; }

partial struct OverPartial {
    /*embed*/ public Partial Partial;
    public nint Span;
}

// Go method set entry for the promoted 'Partial.End()' - selected through an interface embedded
// below a struct embed of OverPartial; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static void End(this OverPartial recvᴛ) => recvᴛ.Partial.End();

// Go method set entry for the promoted 'Partial.Span.span()' - selected through an interface embedded
// below a struct embed of OverPartial; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this OverPartial recvᴛ) => recvᴛ.Partial.Span.span();

public static @string Name(this OverPartial _) { return "over partial"; }

partial struct box<T> {
    /*embed*/ public SameNameWrapperHiddenMethod.trace_package.Span Span;
    internal T value;
}
partial struct OverBox {
    /*embed*/ internal box<nint> box;
    public @string Span;
}

// Go method set entry for the promoted 'box.End()' - selected through an interface embedded
// below a struct embed of OverBox; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static void End(this OverBox recvᴛ) => recvᴛ.box.End();

// Go method set entry for the promoted 'box.Name()' - selected through an interface embedded
// below a struct embed of OverBox; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Name(this OverBox recvᴛ) => recvᴛ.box.Name();

// Go method set entry for the promoted 'box.Span.span()' - selected through an interface embedded
// below a struct embed of OverBox; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this OverBox recvᴛ) => recvᴛ.box.Span.span();

partial struct defined /*mid*/;

// Go method set entry for 'defined.End()', which mid promotes from an embedded field; defined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void End(this defined recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<defined, mid>(ref recvᴛ).Span.End();

// Go method set entry for 'defined.Name()', which mid promotes from an embedded field; defined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Name(this defined recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<defined, mid>(ref recvᴛ).Span.Name();

// Go method set entry for 'defined.span()', which mid promotes from an embedded field; defined is defined over it.
[global::go.GoPromoted(Depth = 1)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this defined recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<defined, mid>(ref recvᴛ).Span.span();
partial struct OverDefined {
    /*embed*/ internal defined defined;
    public nint Span;
}

// Go method set entry for the promoted 'defined.End()' - selected through an interface embedded
// below a struct embed of OverDefined; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static void End(this OverDefined recvᴛ) => recvᴛ.defined.End();

// Go method set entry for the promoted 'defined.Name()' - selected through an interface embedded
// below a struct embed of OverDefined; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Name(this OverDefined recvᴛ) => recvᴛ.defined.Name();

// Go method set entry for the promoted 'defined.Span.span()' - selected through an interface embedded
// below a struct embed of OverDefined; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SameNameWrapperHiddenMethod.embedded_package.Span))] internal static @string span(this OverDefined recvᴛ) => recvᴛ.defined.Span.span();

partial struct Rival {
    /*embed*/ public Span Span;
}

// Go method set entry for the promoted 'Span.End()' - selected through an interface embedded
// below a struct embed of Rival; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static void End(this Rival recvᴛ) => recvᴛ.Span.End();

// Go method set entry for the promoted 'Span.Name()' - selected through an interface embedded
// below a struct embed of Rival; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Name(this Rival recvᴛ) => recvᴛ.Span.Name();

internal static @string span(this Rival _) { return "rival"; }

partial struct sibling {
    /*embed*/ public SameNameWrapperHiddenMethod.trace_package.Span Span;
}
partial struct Tied {
    /*embed*/ public Span Span;
    /*embed*/ internal sibling sibling;
}

internal static partial void show(@string name, any value) {
    var (s, ok) = value._<trace.Span>(ᐧ);
    @string text = "no";

    if (ok) {
        text = s.Name();
    }

    fmt.Printf("%s: %t %s | %s | %s\n"u8, name, ok, text, embedded.Read(value), trace.ReadMark(value));
}

internal static partial void main() {
    var t = trace.New("t");
    ref var s = ref heap<Span>(new Span(t), out var Ꮡs);
    ref var w = ref heap<wrap.Span>(new wrap.Span(ΔSpan: t), out var Ꮡw);
    ref var m = ref heap<Mark>(new Mark(trace.NewMark("m")), out var Ꮡm);
    var n = Ꮡ(new noop.Span(ΔSpan: embedded.New("sealed noop")));

    show("Span", s);
    show("*Span", Ꮡs);
    show("Outer", new Outer(s));
    show("*Outer", Ꮡ(new Outer(s)));
    show("OuterPointer", new OuterPointer(Ꮡs));
    show("*OuterPointer", Ꮡ(new OuterPointer(Ꮡs)));
    show("Third", new Third(new Outer(s)));
    show("*Third", Ꮡ(new Third(new Outer(s))));
    show("ThirdPointer", new ThirdPointer(Ꮡ(new Outer(s))));
    show("*ThirdPointer", Ꮡ(new ThirdPointer(Ꮡ(new Outer(s)))));

    show("Mark", m);
    show("OuterMark", new OuterMark(m));
    show("*OuterMark", Ꮡ(new OuterMark(m)));
    show("OuterMarkPointer", new OuterMarkPointer(Ꮡm));
    show("*OuterMarkPointer", Ꮡ(new OuterMarkPointer(Ꮡm)));

    show("Foreign", new Foreign(w));
    show("*Foreign", Ꮡ(new Foreign(w)));
    show("ForeignPointer", new ForeignPointer(Ꮡw));
    show("*ForeignPointer", Ꮡ(new ForeignPointer(Ꮡw)));
    show("ForeignDeep", new ForeignDeep(new wrap.Deep(Span: w)));
    show("*ForeignDeep", Ꮡ(new ForeignDeep(new wrap.Deep(Span: w))));
    show("ForeignPointerDeep", new ForeignPointerDeep(new wrap.PointerDeep(Span: Ꮡw)));
    show("*ForeignPointerDeep", Ꮡ(new ForeignPointerDeep(new wrap.PointerDeep(Span: Ꮡw))));
    show("ForeignDefined", new ForeignDefined(new wrap.Defined(new wrap.Deep(Span: w))));
    show("*ForeignDefined", Ꮡ(new ForeignDefined(new wrap.Defined(new wrap.Deep(Span: w)))));

    show("NoopSpan", new NoopSpan(n.Value, 1));
    show("*NoopSpan", Ꮡ(new NoopSpan(n.Value, 1)));
    show("NoopPointer", new NoopPointer(n));
    show("*NoopPointer", Ꮡ(new NoopPointer(n)));
    show("OuterNoop", new OuterNoop(new NoopSpan(n.Value, 1)));
    show("*OuterNoop", Ꮡ(new OuterNoop(new NoopSpan(n.Value, 1))));
    show("OuterNoopPointer", new OuterNoopPointer(new NoopPointer(n)));
    show("*OuterNoopPointer", Ꮡ(new OuterNoopPointer(new NoopPointer(n))));

    show("FieldHides", new FieldHides(new mid(t), 1));
    show("*FieldHides", Ꮡ(new FieldHides(new mid(t), 1)));
    show("Own", new Own(s));
    show("*Own", Ꮡ(new Own(s)));
    show("OwnPointer", new OwnPointer(s));
    show("*OwnPointer", Ꮡ(new OwnPointer(s)));
    show("OwnDirect", new OwnDirect(t));
    show("OverOwnDirect", new OverOwnDirect(new OwnDirect(t), 1));
    show("*OverOwnDirect", Ꮡ(new OverOwnDirect(new OwnDirect(t), 1)));
    show("OwnDirectPointer", new OwnDirectPointer(t));
    show("*OwnDirectPointer", Ꮡ(new OwnDirectPointer(t)));
    show("OverOwnDirectPointer", new OverOwnDirectPointer(Ꮡ(new OwnDirectPointer(t)), 1));
    show("*OverOwnDirectPointer", Ꮡ(new OverOwnDirectPointer(Ꮡ(new OwnDirectPointer(t)), 1)));
    show("Partial", new Partial(t));
    show("*Partial", Ꮡ(new Partial(t)));
    show("OverPartial", new OverPartial(new Partial(t), 1));
    show("*OverPartial", Ꮡ(new OverPartial(new Partial(t), 1)));
    show("OverBox", new OverBox(new box<nint>(t, 1), ""));
    show("*OverBox", Ꮡ(new OverBox(new box<nint>(t, 1), "")));
    show("defined", new defined(new mid(t)));
    show("*defined", Ꮡ(new defined(new mid(t))));
    show("OverDefined", new OverDefined(new defined(new mid(t)), 1));
    show("*OverDefined", Ꮡ(new OverDefined(new defined(new mid(t)), 1)));
    show("Tied", new Tied(s, new sibling(t)));
    show("*Tied", Ꮡ(new Tied(s, new sibling(t))));

    fmt.Println(new Rival(s).span(), new Outer(s).Span.ΔSpan.Name(), new Outer(s).Name());

    var span = reflect.TypeOf((ж<trace.Span>)nil).Elem();

    foreach (var (_, v) in range(slice<any>([new Outer(s), Ꮡ(new Outer(s)), new OuterPointer(Ꮡs), new ForeignDeep(new wrap.Deep(Span: w)), new NoopPointer(n), new Partial(t), Ꮡ(new OwnDirectPointer(t)), new defined(new mid(t)), new Tied(s, new sibling(t))]))) {
        var vt = reflect.TypeOf(v);
        fmt.Println(vt, vt.Implements(span), vt.NumMethod());
    }

    names();
}

} // end main_package
