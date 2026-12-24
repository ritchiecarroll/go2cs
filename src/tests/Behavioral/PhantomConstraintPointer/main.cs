namespace go;

using fmt = fmt_package;
using lib = PhantomConstraintPointer.lib_package;
using PhantomConstraintPointer;

partial class main_package {

partial interface listParams {
    ж<@string> cursorPtr();
}

partial interface listResult<T> {
    ж<@string> nextCursorPtr();
}

partial struct @params {
    public @string Cursor;
}

internal static ж<@string> cursorPtr(this ж<@params> Ꮡp) { return Ꮡp.ᏑCursor; }

partial struct result {
    public slice<@string> Names;
    public @string Next;
}

internal static ж<@string> nextCursorPtr(this ж<result> Ꮡr) { return Ꮡr.ᏑNext; }

partial struct set<T> {
    internal slice<T> all;
}

internal static partial (R, error) paginateList<P, R, T, RΔlistResult>(ref set<T> s, nint size, P p, R res, Action<R, slice<T>> fill)
    where P : listParams
    where RΔlistResult : struct, listResultΔshape<R, T>
{
    p = p.ΔCopy();
    res = res.ΔCopy();

    nint from = len(p.cursorPtr().Value);
    nint to = min(from + size, len(s.all));
    if (from >= len(s.all)) {
        R zero = builtin.GoZero<R>();
        return (zero, fmt.Errorf("no page at %q"u8, p.cursorPtr().Value));
    }
    fill(res, s.all.slice(from, to));
    if (to < len(s.all)) {
        RΔlistResult.nextCursorPtr(res).Value = p.cursorPtr().Value + "xx"u8;
    }
    return (res, default);
}

partial struct own {
    internal nint size;
}

internal static ж<nint> Size(this ж<own> Ꮡo) { return Ꮡo.Ꮡsize; }

internal static nint grow<T>(ж<own> o, params variadic<T> allʗp) {
    var all = allʗp.slice();

    var (_, n) = lib.Grow<ж<own>, T, lib.SizedΔshapeDyn<ж<own>, T>>(Ꮡ(new lib.Holder<ж<own>, T, lib.SizedΔshapeDyn<ж<own>, T>>()), o, all);
    return n;
}

internal static void main() {
    var numbers = Ꮡ(new set<nint>([7, 8, 9]));
    var p = Ꮡ(new @params());
    for (;;) {
        var (resΔ1, errΔ1) = paginateList<paramsжlistParamsᴾ, ж<result>, nint, listResultΔshapeDyn<ж<result>, nint>>(ref (numbers).DerefOrNull(), 2, p, Ꮡ(new result()), [GoFunc("main.func1")] (ж<result> rΔ1, slice<nint> pageΔ1) => {
            foreach (var (_, v) in range(pageΔ1)) {
                var evalᴛ1 = fmt.Sprint("n", v);
                rΔ1.Names = append(rΔ1.Names, evalᴛ1);
            }
        });
        fmt.Println(resΔ1.Names, resΔ1.Next, errΔ1);
        p.Cursor = resΔ1.Next; if (p.Cursor == ""u8) {
            break;
        }
    }

    var words = Ꮡ(new set<@string>(["a", "b"]));
    var (res, err) = paginateList<paramsжlistParamsᴾ, ж<result>, @string, listResultΔshapeDyn<ж<result>, @string>>(ref (words).DerefOrNull(), 1, p, Ꮡ(new result()), [GoFunc("main.func2")] (ж<result> rΔ2, slice<@string> pageΔ2) => {
        rΔ2.Names = pageΔ2;
    });
    fmt.Println(res.Names, res.Next, err);
    (res, err) = paginateList<paramsжlistParamsᴾ, ж<result>, @string, listResultΔshapeDyn<ж<result>, @string>>(ref (words).DerefOrNull(), 1, Ꮡ(new @params("zzz")), Ꮡ(new result()), [GoFunc("main.func3")] (ж<result> rΔ3, slice<@string> pageΔ3) => {
        rΔ3.Names = pageΔ3;
    });
    fmt.Println(res == nil, err);

    var h = lib.NewHolder();
    fmt.Println(h.Add(4), h.Add(5), h.All, h.Item.N);
    ж<lib.Holder<ж<lib.Res>, nint, lib.SizedΔshapeDyn<ж<lib.Res>, nint>>> same = h;
    same.Add(6);
    var evalᴛ2 = fmt.Sprintf("%T"u8, (any)same.OrTypedNil());
    var evalᴛ3 = fmt.Sprintf("%T"u8, (any)h.OrTypedNil());
    fmt.Println(h.All, h.Item.N, evalᴛ2 == evalᴛ3);
    var other = Ꮡ(new lib.Holder<ж<own>, @string, lib.SizedΔshapeDyn<ж<own>, @string>>(Item: Ꮡ(new own(10))));
    fmt.Println(other.Add((@string)"s"), other.Item.size);

    var (r, n) = lib.Grow<ж<lib.Res>, bool, lib.SizedΔshapeDyn<ж<lib.Res>, bool>>(Ꮡ(new lib.Holder<ж<lib.Res>, bool, lib.SizedΔshapeDyn<ж<lib.Res>, bool>>()), Ꮡ(new lib.Res(N: 1)), slice<bool>([true, false]));
    var evalᴛ4 = grow(Ꮡ(new own(3)), 1.5D, 2.5D);
    var evalᴛ5 = grow(Ꮡ(new own()), (@string)"x");
    fmt.Println(r.N, n, evalᴛ4, evalᴛ5);

    (var page, err) = lib.Ints();
    fmt.Println(page.Names, page.Next, err);
    (page, err) = lib.Paginate<ж<lib.Page>, @string, lib.cursorΔshapeDyn<ж<lib.Page>, @string>>(Ꮡ(new lib.Set<@string>(All: ["q", "r"])), 1, Ꮡ(new lib.Page()), [GoFunc("main.func4")] (ж<lib.Page> pΔ1, slice<@string> all) => {
        pΔ1.Names = all;
    });
    fmt.Println(page.Names, page.Next, err);
    (page, err) = lib.Paginate<ж<lib.Page>, @string, lib.cursorΔshapeDyn<ж<lib.Page>, @string>>(Ꮡ(new lib.Set<@string>()), 1, page, default);
    fmt.Println(page == nil, err);
}

} // end main_package
