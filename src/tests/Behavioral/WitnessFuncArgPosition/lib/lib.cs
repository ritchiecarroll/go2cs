namespace go.WitnessFuncArgPosition;

partial class lib_package {

partial interface Object {
    @string Kind();
}

public delegate (T, error) ListFunc<T>();

public static @string First<T, TΔObject>(ListFunc<T> fn)
    where TΔObject : struct, ObjectΔshape<T>
{
    var (v, err) = fn();
    if (err != nil) {
        return "err: "u8 + err.Error();
    }
    return "first "u8 + TΔObject.Kind(v);
}

public static @string Named<T, TΔObject>(@string name, ListFunc<T> fn)
    where TΔObject : struct, ObjectΔshape<T>
{
    var (v, _) = fn();
    return name + " "u8 + TΔObject.Kind(v);
}

public static @string Twice<T, TΔObject>(ListFunc<T> fn)
    where TΔObject : struct, ObjectΔshape<T>
{
    return First<T, TΔObject>(fn) + ", "u8 + First<T, TΔObject>(fn);
}

} // end lib_package
