namespace go.ErrorConstraint;

using errors = errors_package;
using fmt = fmt_package;

partial class lib_package {

partial struct LibErr {
    public nint N;
}

internal static @string Error⁔(/*this*/ ж<LibErr> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    if (Ꮡe == nil) {
        return "nil lib error";
    }
    return fmt.Sprint("lib ", e.N);
}

partial struct Plain {
    public @string S;
}

internal static @string Error⁔(/*this*/ Plain p) { return "plain "u8 + p.S; }

public static partial @string Show<T>(T e)
    where T : error
{ return e.Error(); }

public static partial @string Zero<T, TΔerror>()
    where TΔerror : struct, errorΔshape<T>
{
    T e = builtin.GoZero<T>();
    return TΔerror.Error(e);
}

public static error Parse<T, TΔerror>(@string raw)
    where TΔerror : struct, errorΔshape<T>
{
    T e = builtin.GoZero<T>();
    if (raw == ""u8) {
        return errors.New("empty");
    }
    return ((any)(e).OrTypedNilOf())?._<error>();
}

partial struct Box<E, EΔerror>
    where EΔerror : struct, errorΔshape<E>
{
    public E Err;
    public slice<E> Seen;
}

internal static void Add⁔<E, EΔerror>(/*this*/ ref Box<E, EΔerror> b, E e)
    where EΔerror : struct, errorΔshape<E>
{
    e = e.ΔCopy();

    assign(ref b.Err, e);
    b.Seen = append(b.Seen, e.ΔCopy());
}

internal static partial @string Text⁔<E, EΔerror>(/*this*/ ref Box<E, EΔerror> b)
    where EΔerror : struct, errorΔshape<E>
{
    @string s = EΔerror.Error(b.Err);
    foreach (var (_, e) in range(b.Seen)) {
        s += ","u8 + EΔerror.Error(e);
    }
    return s;
}

public static ж<Box<E, EΔerror>> NewBox<E, EΔerror>(E e)
    where EΔerror : struct, errorΔshape<E>
{
    var b = Ꮡ(new Box<E, EΔerror>());
    b.Add(e);
    return b;
}

partial struct Pair<K, E> {
    public K Key;
    public E Err;
}

public static (Pair<K, E>, bool) Collect<K, E, EΔerror>(map<K, E> m, K k)
    where EΔerror : struct, errorΔshape<E>
{
    var (e, ok) = m[k, ꟷ];
    return (new Pair<K, E>(k.ΔCopy(), e.ΔCopy()), ok);
}

public static error Join<E, EΔerror>(params variadic<E> esʗp)
    where EΔerror : struct, errorΔshape<E>
{
    var es = esʗp.sslice();

    slice<error> all = default;
    foreach (var (_, e) in range(es)) {
        all = append(all, (error)(((any)(e.ΔCopy()).OrTypedNilOf())?._<error>()));
    }
    return errors.Join(all.ꓸꓸꓸ);
}

public static slice<E> Fill<E>(slice<E> es, E e) {
    e = e.ΔCopy();

    assign(ref es[0], e);
    return append(es, e.ΔCopy());
}

public static (T, bool) As<T>(error err) {
    ref var t = ref heap(builtin.GoZero<T>(), out var Ꮡt);
    var ok = errors.As(err, Ꮡt);
    return (t.ΔCopy(), ok);
}

} // end lib_package
