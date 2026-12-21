namespace go.GenericConstraintProxy;

partial class lib_package {

partial interface Mover<T> {
    T Move(T _);
}

public static partial T Walk<T, M>(M m, T v)
    where M : Mover<T>
{ return m.Move(v); }

partial interface Lener {
    nint Len();
}

public static partial nint Size<T>(T v)
    where T : Lener
{ return v.Len(); }

public partial interface Inner_T /*dyn*/ {
    nint Len();
}

public static partial nint Inner<T>(T v)
    where T : Inner_T
{ return v.Len(); }

} // end lib_package
