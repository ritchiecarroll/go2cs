namespace go.PhantomConstraintPointer;

using errors = errors_package;

partial class lib_package {

partial interface Sized<T> {
    ж<nint> Size();
}

partial struct Res {
    public nint N;
}

internal static ж<nint> Size⁔(/*this*/ ж<Res> Ꮡr) { return Ꮡr.ᏑN; }

partial struct Holder<R, T, RΔSized>
    where RΔSized : struct, SizedΔshape<R, T>
{
    public R Item;
    public slice<T> All;
}

internal static partial nint Add⁔<R, T, RΔSized>(/*this*/ ref Holder<R, T, RΔSized> h, T v)
    where RΔSized : struct, SizedΔshape<R, T>
{
    h.All = append(h.All, v.ΔCopy());
    RΔSized.Size(h.Item).Value += len(h.All);
    return RΔSized.Size(h.Item).Value;
}

public static ж<Holder<ж<Res>, nint, SizedΔshapeDyn<ж<Res>, nint>>> NewHolder() { return Ꮡ(new Holder<ж<Res>, nint, SizedΔshapeDyn<ж<Res>, nint>>(Item: Ꮡ(new Res()))); }

public static partial (R, nint) Grow<R, T, RΔSized>(ж<Holder<R, T, RΔSized>> Ꮡh, R r, slice<T> all)
    where RΔSized : struct, SizedΔshape<R, T>
{
    r = r.ΔCopy();
    ref var h = ref Ꮡh.DerefOrNull();

    assign(ref h.Item, r);
    RΔSized.Size(r).Value += len(all);
    var evalᴛ1 = RΔSized.Size(h.Item);
    return (h.Item.ΔCopy(), evalᴛ1.Value);
}

public partial interface cursor<T> {
    ж<@string> next();
}

partial struct Page {
    public slice<@string> Names;
    public @string Next;
}

internal static ж<@string> next⁔(/*this*/ ж<Page> Ꮡp) { return Ꮡp.ᏑNext; }

partial struct Set<T> {
    public slice<T> All;
}

public static partial (R, error) Paginate<R, T, RΔcursor>(ж<Set<T>> Ꮡs, nint size, R res, Action<R, slice<T>> set)
    where RΔcursor : struct, cursorΔshape<R, T>
{
    res = res.ΔCopy();
    ref var s = ref Ꮡs.DerefOrNull();

    if (size > len(s.All)) {
        R zero = builtin.GoZero<R>();
        return (zero, errors.New("too few"));
    }
    set(res, s.All.slice(0, size));
    RΔcursor.next(res).Value = "after "u8 + ((@string)(rune)('0' + size));
    return (res, default);
}

public static partial (ж<Page>, error) Ints() {
    return Paginate<ж<Page>, nint, cursorΔshapeDyn<ж<Page>, nint>>(Ꮡ(new Set<nint>([7, 8, 9])), 2, Ꮡ(new Page()), [GoFunc("Ints.func1")] (ж<Page> p, slice<nint> page) => {
        foreach (var (_, v) in range(page)) {
            p.Names = append(p.Names, (@string)(rune)('0' + v));
        }
    });
}

} // end lib_package
