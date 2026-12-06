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

} // end upmlib_package
