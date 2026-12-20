namespace go;

using fmt = fmt_package;

partial class main_package {

internal partial interface inlineSet_PT<T> /*dyn*/ {
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string _);
}

internal static partial void inlineSet<T, PTΔinlineSet_PT>(ж<T> p, @string s)
    /* where PT : inlineSet_PT<T> (erased: PT renders as ж<T>) */
    where PTΔinlineSet_PT : struct, inlineSet_PTΔshape<ж<T>, T>
{
    PTΔinlineSet_PT.Set(p, s);
}

public partial interface InlineForward_PT<T> /*dyn*/ {
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string _);
}

public static T InlineForward<T, PTΔInlineForward_PT>(@string s)
    /* where PT : InlineForward_PT<T> (erased: PT renders as ж<T>) */
    where PTΔInlineForward_PT : struct, InlineForward_PTΔshape<ж<T>, T>
{
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    inlineSet<T, inlineSet_PTΔshapeViaInlineForward_PT<ж<T>, T, PTΔInlineForward_PT>>(Ꮡv, s);
    return v.ΔCopy();
}

public static partial @string CoverForward<T, PTΔSetGetter>(@string s)
    /* where PT : SetGetter[T] (erased: PT renders as ж<T>) */
    where PTΔSetGetter : struct, SetGetterΔshape<ж<T>, T>
{
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    setOne<T, SetterΔshapeViaSetGetter<ж<T>, T, PTΔSetGetter>>(Ꮡv, s);
    return PTΔSetGetter.Get(Ꮡv);
}

partial struct Stamp {
    internal nint n, keeps;
}

public static Stamp Keep(this ref Stamp s, Stamp o) {
    s.keeps++;
    s.n += o.n;
    return s;
}

public static void Set(this ref Stamp s, @string x) { s.n = len(x); }

partial interface Keeper<T> {
    //  Type constraints: *T
    // Derived operators: none
    T Keep(T _);
}

partial interface Stamper<T> {
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string _);
    T Keep(T _);
}

internal static partial T keepTwice<T, PTΔKeeper>(ж<T> p, T o)
    /* where PT : Keeper[T] (erased: PT renders as ж<T>) */
    where PTΔKeeper : struct, KeeperΔshape<ж<T>, T>
{
    o = o.ΔCopy();

    PTΔKeeper.Keep(p, o);
    return PTΔKeeper.Keep(p, o);
}

public static partial T StampForward<T, PTΔStamper>(@string s, T o)
    /* where PT : Stamper[T] (erased: PT renders as ж<T>) */
    where PTΔStamper : struct, StamperΔshape<ж<T>, T>
{
    o = o.ΔCopy();

    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    PTΔStamper.Set(Ꮡv, s);
    return keepTwice<T, KeeperΔshapeViaStamper<ж<T>, T, PTΔStamper>>(Ꮡv, o);
}

internal static void forwards() {
    fmt.Println(InlineForward<Label, LabelжInlineForward_PTΔshape>("forward"));
    fmt.Println(CoverForward<Tally, TallyжSetGetterΔshape>("cover"));
    fmt.Println(StampForward<Stamp, StampжStamperΔshape>("abc", new Stamp(n: 10)));
}

} // end main_package
