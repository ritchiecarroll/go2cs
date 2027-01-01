namespace go.WitnessTupleInterfaceSlot;

using errors = errors_package;
using System.Runtime.CompilerServices;

partial class lib_package {

partial interface Object {
    @string Kind();
}

partial struct Source<T> {
    public Func<(T, error)> List;
}

public static partial @string Check<T, TΔObject>(Source<T> s)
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

public static partial (Object, error) Get<T, TΔObject>(Source<T> s)
    where TΔObject : struct, ObjectΔshape<T>
{
    var (ᴛ3, ᴛ4) = s.List();
    return (((any)(ᴛ3).OrTypedNilOf())?._<Object>(), ᴛ4);
}

public static partial @string Failing<T, TΔObject>(Source<T> s)
    where TΔObject : struct, ObjectΔshape<T>
{
    Object list = default;
    error err = default;
    var (ᴛ5, ᴛ6) = s.List();
    (list, err) = (((any)(ᴛ5).OrTypedNilOf())?._<Object>(), ᴛ6);
    return fmt2(list != nil, err);
}

public static partial @string Define<T, TΔObject>(Source<T> s)
    where TΔObject : struct, ObjectΔshape<T>
{
    Object list = default;
    var (ᴛ7, ᴛ8) = s.List();
    (list, var err) = (((any)(ᴛ7).OrTypedNilOf())?._<Object>(), ᴛ8);
    if (err != nil) {
        return "err: "u8 + err.Error();
    }
    return "defined "u8 + list.Kind();
}

partial interface Reacher {
    @string Reach();
}

public static partial @string ReachAssign<T, TΔReacher>(Func<(T, error)> f)
    where TΔReacher : struct, ReacherΔshape<T>
{
    Reacher r = default;
    error err = default;
    var (ᴛ9, ᴛ10) = f();
    (r, err) = (((any)(ᴛ9).OrTypedNilOf())?._<Reacher>(), ᴛ10);
    if (err != nil) {
        return "err: "u8 + err.Error();
    }
    return "assigned "u8 + r.Reach();
}

public static partial @string ReachDefine<T, TΔReacher>(Func<(T, error)> f)
    where TΔReacher : struct, ReacherΔshape<T>
{
    Reacher r = default;
    var (ᴛ11, ᴛ12) = f();
    (r, var err) = (((any)(ᴛ11).OrTypedNilOf())?._<Reacher>(), ᴛ12);
    if (err != nil) {
        return "err: "u8 + err.Error();
    }
    return "defined "u8 + r.Reach();
}

public static partial (Reacher, error) ReachReturn<T, TΔReacher>(Func<(T, error)> f)
    where TΔReacher : struct, ReacherΔshape<T>
{
    var (ᴛ13, ᴛ14) = f();
    return (((any)(ᴛ13).OrTypedNilOf())?._<Reacher>(), ᴛ14);
}

public static partial @string ReachVar<T, TΔReacher>(Func<(T, T)> f)
    where TΔReacher : struct, ReacherΔshape<T>
{

    var (aᴛ1, bᴛ1) = f();
    Reacher a = ((any)(aᴛ1).OrTypedNilOf())?._<Reacher>();
    Reacher b = ((any)(bᴛ1).OrTypedNilOf())?._<Reacher>();
    return a.Reach() + "+"u8 + b.Reach();
}

public static partial @string ReachArg<T, TΔReacher>(Func<(T, error)> f)
    where TΔReacher : struct, ReacherΔshape<T>
{
    var (ᴛ15, ᴛ16) = f();
    return describe(((any)(ᴛ15).OrTypedNilOf())?._<Reacher>(), ᴛ16);
}

internal static partial @string describe(Reacher r, error err) {
    if (err != nil) {
        return "err: "u8 + err.Error();
    }
    return "argument "u8 + r.Reach();
}

public static partial @string ReachKept<T, TΔReacher>(Func<(T, error)> f, T t)
    where TΔReacher : struct, ReacherΔshape<T>
{
    t = t.ΔCopy();

    Reacher r = default;
    error err = default;
    var (ᴛ17, ᴛ18) = f();
    (r, err) = (((any)(ᴛ17).OrTypedNilOf())?._<Reacher>(), ᴛ18);
    if (err != nil) {
        return "err: "u8 + err.Error();
    }
    return "kept "u8 + TΔReacher.Reach(t) + " "u8 + r.Reach();
}

public static partial @string Poll<T, TΔObject>(Source<T> s)
    where TΔObject : struct, ObjectΔshape<T>
{
    ref var list = ref heap<Object>(out var Ꮡlist);
    ref var err = ref heap<error>(out var Ꮡerr);
    var sʗ1 = s;
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Poll[...].func1")] bool poll() {
        var (ᴛ19, ᴛ20) = sʗ1.List();
        (Ꮡlist.ValueSlot, Ꮡerr.ValueSlot) = (((any)(ᴛ19).OrTypedNilOf())?._<Object>(), ᴛ20);
        return Ꮡerr.ValueSlot == nil;
    }
    if (!poll()) {
        return "err: "u8 + err.Error();
    }
    return "polled "u8 + list.Kind();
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
