namespace go.WitnessNamedPointerMethod;

partial class lib_package {

partial interface Marker {
    @string Mark();
}

partial interface MarkerPtr<T> :
    Marker
{
    //  Type constraints: *T
    // Derived operators: none
}

public static partial slice<@string> Values<T, PΔMarkerPtr>(slice<T> xs)
    /* where P : MarkerPtr[T] (erased: P renders as ж<T>) */
    where PΔMarkerPtr : struct, MarkerPtrΔshape<ж<T>, T>
{
    var @out = new slice<@string>(0, len(xs));
    foreach (var i in range(len(xs))) {
        ж<T> p = Ꮡ(xs, i);
        Marker m = ((any)(p).OrTypedNilOf())?._<Marker>();
        @out = append(@out, m.Mark());
    }
    return @out;
}

partial struct values<T, PΔMarkerPtr> /*[]T*/
    /* where P : MarkerPtr[T] (erased: P renders as ж<T>) */
    where PΔMarkerPtr : struct, MarkerPtrΔshape<ж<T>, T>;

internal static partial slice<@string> /*out*/ marks⁔<T, PΔMarkerPtr>(/*this*/ values<T, PΔMarkerPtr> vs)
    /* where P : MarkerPtr[T] (erased: P renders as ж<T>) */
    where PΔMarkerPtr : struct, MarkerPtrΔshape<ж<T>, T>
{
    slice<@string> @out = default;

    foreach (var i in range(len(vs))) {
        ж<T> p = Ꮡ(vs, i);
        @out = append(@out, PΔMarkerPtr.Mark(p));
    }
    return @out;
}

public static slice<@string> Marks<T, PΔMarkerPtr>(slice<T> xs)
    /* where P : MarkerPtr[T] (erased: P renders as ж<T>) */
    where PΔMarkerPtr : struct, MarkerPtrΔshape<ж<T>, T>
{ return ((values<T, PΔMarkerPtr>)xs).marks(); }

public partial interface First_P<T> /*dyn*/ :
    Marker
{
    //  Type constraints: *T
    // Derived operators: none
}

public static partial @string First<T>(slice<T> xs)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ж<T> p = Ꮡ(xs, 0);
    Marker m = ((any)(p).OrTypedNilOf())?._<Marker>();
    return m.Mark();
}

} // end lib_package
