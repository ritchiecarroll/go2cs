namespace go.GenericConstraintProxy;

partial class lib_package {

public static partial nint LenOf<T, TΔLener>(any v)
    where TΔLener : struct, LenerΔshape<T>
{
    var (found, ok) = v._<T>(ᐧ); if (ok) {
        return TΔLener.Len(found);
    }
    return -1;
}

} // end lib_package
