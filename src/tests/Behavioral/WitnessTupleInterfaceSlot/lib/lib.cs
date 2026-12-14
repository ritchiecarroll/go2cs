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
    var (ᴛ1, ᴛ2) = s.List();
    (list, err) = (((any)(ᴛ1).OrTypedNilOf())?._<Object>(), ᴛ2);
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
    var (ᴛ3, ᴛ4) = s.List();
    return (((any)(ᴛ3).OrTypedNilOf())?._<Object>(), ᴛ4);
}

public static @string Failing<T, TΔObject>(Source<T> s)
    where TΔObject : struct, ObjectΔshape<T>
{
    Object list = default;
    error err = default;
    var (ᴛ5, ᴛ6) = s.List();
    (list, err) = (((any)(ᴛ5).OrTypedNilOf())?._<Object>(), ᴛ6);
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
