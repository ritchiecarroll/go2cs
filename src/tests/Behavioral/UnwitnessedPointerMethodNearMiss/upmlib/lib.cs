namespace go.UnwitnessedPointerMethodNearMiss;

partial class upmlib_package {

partial interface Positioner {
    nint Pos();
}

partial struct Item {
    public nint ID;
}

internal static nint Pos⁔(/*this*/ ref Item i) { return i.ID; }

public partial interface Load_N<S> /*dyn*/ :
    Positioner
{
    //  Type constraints: *S
    // Derived operators: none
}

public static S Load<S>(ж<S> n)
    /* where N : *S (erased: N renders as ж<S>) */
{
    ж<S> p = n;
    return p.ValueSlot.ΔCopy();
}

public partial interface AsAny_N<S> /*dyn*/ :
    Positioner
{
    //  Type constraints: *S
    // Derived operators: none
}

public static any AsAny<S>(ж<S> n)
    /* where N : *S (erased: N renders as ж<S>) */
{
    return n.OrTypedNil();
}

public partial interface AsPositioner_N<S> /*dyn*/ :
    Positioner
{
    //  Type constraints: *S
    // Derived operators: none
}

public static Positioner AsPositioner<S>(ж<S> n)
    /* where N : *S (erased: N renders as ж<S>) */
{
    return ((any)(n).OrTypedNilOf())?._<Positioner>();
}

public partial interface NilKind_N<S> /*dyn*/ :
    Positioner
{
    //  Type constraints: *S
    // Derived operators: none
}

public static @string NilKind<S>()
    /* where N : *S (erased: N renders as ж<S>) */
{
    return kind(((any)(((ж<S>)default)).OrTypedNilOf())?._<Positioner>());
}

internal static @string kind(Positioner p) {
    if (p == nil) {
        return "nil";
    }
    var (i, ok) = p._<ж<Item>>(ᐧ); if (ok) {
        if (i == nil) {
            return "item(nil)";
        }
        return "item";
    }
    return "other";
}

public partial interface Total_N<S> /*dyn*/ :
    Positioner
{
    //  Type constraints: *S
    // Derived operators: none
}

public static nint Total<S>(params variadic<ж<S>> nsʗp)
    /* where N : *S (erased: N renders as ж<S>) */
{
    var ns = nsʗp.sslice();

    nint total = 0;
    foreach (var (_, n) in range(ns)) {
        Positioner p = ((any)(n).OrTypedNilOf())?._<Positioner>();
        total += p.Pos();
    }
    return total;
}

public partial interface Pair_N<S> /*dyn*/ :
    Positioner
{
    //  Type constraints: *S
    // Derived operators: none
}

public static slice<Positioner> Pair<S>(ж<S> a, ж<S> b)
    /* where N : *S (erased: N renders as ж<S>) */
{
    return [((any)(a).OrTypedNilOf())?._<Positioner>(), ((Positioner)((any)(b).OrTypedNilOf())?._<Positioner>())];
}

} // end upmlib_package
