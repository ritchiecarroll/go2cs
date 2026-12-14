namespace go.WitnessTupleInterfaceSlot;

using errors = errors_package;

partial class lib_package {

partial interface Object {
    @string Kind();
}

partial struct Source<T> {
    public Func<(T, error)> List;
}

public static @string Check<T, TΔObject>(Source<T> s)
    where TΔObject : struct, ObjectΔshape<T>
{
    Object list = default;
    error err = default;
    (list, err) = s.List();
    if (err != nil) {
        return "err: "u8 + err.Error();
    }
    if (list == nil) {
        return "nil interface";
    }
    return "assigned "u8 + list.Kind();
}

public static (Object, error) Get<T, TΔObject>(Source<T> s)
    where TΔObject : struct, ObjectΔshape<T>
{
    return s.List();
}

public static @string Failing<T, TΔObject>(Source<T> s)
    where TΔObject : struct, ObjectΔshape<T>
{
    Object list = default;
    error err = default;
    (list, err) = s.List();
    return fmt2(list != nil, err);
}

internal static @string fmt2(bool nonNil, error err) {
    if (errors.Is(err, ErrGone)) {
        if (nonNil) {
            return "gone, non-nil interface";
        }
        return "gone, nil interface";
    }
    return "no error";
}

public static error ErrGone = errors.New("gone");

} // end lib_package
