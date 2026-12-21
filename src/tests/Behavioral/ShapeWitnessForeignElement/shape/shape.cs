namespace go.ShapeWitnessForeignElement;

partial class shape_package {

partial interface Named {
    @string Name();
    Named Rename(@string s);
}

partial struct Box<T, TΔNamed>
    where TΔNamed : struct, NamedΔshape<T>
{
    public T V;
}

public static Box<T, TΔNamed> Wrap<T, TΔNamed>(T v)
    where TΔNamed : struct, NamedΔshape<T>
{ return new Box<T, TΔNamed>(V: v.ΔCopy()); }

internal static partial @string Label⁔<T, TΔNamed>(/*this*/ Box<T, TΔNamed> b)
    where TΔNamed : struct, NamedΔshape<T>
{ return "box("u8 + TΔNamed.Name(b.V) + ")"u8; }

public static partial @string Describe<T>(T v)
    where T : Named
{ return describe(v); }

internal static partial @string describe<T>(T v)
    where T : Named
{ return "describe "u8 + v.Rename("~").Name(); }

public partial interface IdentInline_P<S> /*dyn*/ {
    //  Type constraints: *S
    // Derived operators: none
    @string Name();
}

public static partial @string IdentInline<S, PΔIdentInline_P>(S sʗp)
    /* where P : IdentInline_P<S> (erased: P renders as ж<S>) */
    where PΔIdentInline_P : struct, IdentInline_PΔshape<ж<S>, S>
{
    ref var s = ref heap(sʗp.ΔCopy(), out var Ꮡs);

    return "inline "u8 + PΔIdentInline_P.Name(Ꮡs);
}

partial interface PtrTo<S> {
    //  Type constraints: *S
    // Derived operators: none
    @string Name();
}

public static partial @string Ident<S, PΔPtrTo>(S sʗp)
    /* where P : PtrTo[S] (erased: P renders as ж<S>) */
    where PΔPtrTo : struct, PtrToΔshape<ж<S>, S>
{
    ref var s = ref heap(sʗp.ΔCopy(), out var Ꮡs);

    return "ident "u8 + PΔPtrTo.Name(Ꮡs);
}

partial struct Own {
    public @string N;
}

internal static @string Name⁔(/*this*/ ref Own o) { return "own:"u8 + o.N; }

internal static Named Rename⁔(/*this*/ ж<Own> Ꮡo, @string s) {
    ref var o = ref Ꮡo.DerefOrNull();

    o.N += s;
    return new OwnжNamed(Ꮡo);
}

partial struct OwnVal /*@string*/;

internal static @string Name⁔(/*this*/ OwnVal v) { return "ownval:"u8 + ((@string)v); }

internal static Named Rename⁔(/*this*/ OwnVal v, @string s) { return v + ((OwnVal)s); }

public static any OwnValBox(OwnVal v) { return Wrap<OwnVal, NamedΔshapeOf<OwnVal>>(v); }

partial interface Getter<U> {
    U Get();
}

partial struct Holder<T, U, TΔGetter>
    where TΔGetter : struct, GetterΔshape<T, U>
{
    public T V;
}

internal static partial U Got⁔<T, U, TΔGetter>(/*this*/ Holder<T, U, TΔGetter> h)
    where TΔGetter : struct, GetterΔshape<T, U>
{ return TΔGetter.Get(h.V); }

public partial interface Slot_P<S> /*dyn*/ {
    //  Type constraints: *S
    // Derived operators: none
    @string Name();
}

partial struct Slot<S, P> {
    public S V;
}

internal static nint Size⁔<S, P>(/*this*/ Slot<S, P> s) { return 1; }

internal static P Ptr⁔<S, P>(/*this*/ ж<Slot<S, P>> Ꮡs) { return (P)(object)(Ꮡs.ᏑV); }

partial interface Namer {
    @string Name();
}

internal static Namer Via⁔<S, P>(/*this*/ ж<Slot<S, P>> Ꮡs) { return ((any)(((P)(object)(Ꮡs.ᏑV))).OrTypedNilOf())?._<Namer>(); }

public partial interface Slots_P<S> /*dyn*/ {
    //  Type constraints: *S
    // Derived operators: none
    @string Name();
    Named Rename(@string s);
}

partial struct Slots<S, P> /*[]S*/;

internal static nint Len⁔<S, P>(/*this*/ Slots<S, P> v) { return len(v); }

internal static P At⁔<S, P>(/*this*/ Slots<S, P> v, nint i) { return (P)(object)(Ꮡ(v, i)); }

} // end shape_package
