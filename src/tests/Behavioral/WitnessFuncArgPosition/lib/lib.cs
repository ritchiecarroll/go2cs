namespace go.WitnessFuncArgPosition;

partial class lib_package {

partial interface Object {
    @string Kind();
}

public delegate (T, error) ListFunc<T>();

public static partial @string First<T, TΔObject>(ListFunc<T> fn)
    where TΔObject : struct, ObjectΔshape<T>
{
    var (v, err) = fn();
    if (err != nil) {
        return "err: "u8 + err.Error();
    }
    return "first "u8 + TΔObject.Kind(v);
}

public static partial @string Named<T, TΔObject>(@string name, ListFunc<T> fn)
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

public delegate (T, error) LookupFunc<T>(@string name);

public static partial @string Lookup<T, TΔObject>(LookupFunc<T> fn)
    where TΔObject : struct, ObjectΔshape<T>
{
    var (v, err) = fn("b");
    if (err != nil) {
        return "err: "u8 + err.Error();
    }
    return "lookup "u8 + TΔObject.Kind(v);
}

public delegate (T, error) QueryFunc<T>(@string name, nint limit);

public static partial @string Query<T, TΔObject>(QueryFunc<T> fn)
    where TΔObject : struct, ObjectΔshape<T>
{
    var (v, err) = fn("c", 2);
    if (err != nil) {
        return "err: "u8 + err.Error();
    }
    return "query "u8 + TΔObject.Kind(v);
}

} // end lib_package
