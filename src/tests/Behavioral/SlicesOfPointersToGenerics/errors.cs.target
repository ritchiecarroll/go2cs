namespace go;

using errors = errors_package;
using fmt = fmt_package;
using lib = SlicesOfPointersToGenerics.lib_package;
using SlicesOfPointersToGenerics;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct failure {
    internal @string s;
}

internal static @string Error(this ref failure f) { return f.s; }

partial struct code /*num:nint*/;

internal static @string Error(this code c) { return fmt.Sprint("code ", (nint)c); }

internal static partial @string /*r*/ each<E, EΔerror>(slice<E> es, Action<nint> f)
    where EΔerror : struct, errorΔshape<E>
{
    @string r = default;

    foreach (var i in range(len(es))) {
        f(i);
        r += EΔerror.Error(es[i]) + ";"u8;
    }
    return r;
}

internal static partial @string through<E, EΔerror, EΔlibꓸerror>(slice<E> es, Action f)
    where EΔerror : struct, errorΔshape<E>
    where EΔlibꓸerror : struct, lib.errorΔshape<E>
{ return lib.After<E, EΔlibꓸerror>(f, es.ꓸꓸꓸ); }

internal static (Func<@string>, error) first<E, EΔerror>(slice<E> es)
    where EΔerror : struct, errorΔshape<E>
{
    var esʗ1 = es;
    return ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("first[...].func1")] () => EΔerror.Error(esʗ1[0]), ((any)(es[0].ΔCopy()).OrTypedNilOf())?._<error>());
}

internal static partial @string turn<E, EΔerror>(slice<E> es)
    where EΔerror : struct, errorΔshape<E>
{
    swap(ref es[0], ref es[1]);
    return EΔerror.Error(es[0]);
}

partial struct group<E, EΔerror, EΔlibꓸerror>
    where EΔerror : struct, errorΔshape<E>
    where EΔlibꓸerror : struct, lib.errorΔshape<E>
{
    internal slice<E> all;
}

internal static partial @string text<E, EΔerror, EΔlibꓸerror>(this ref group<E, EΔerror, EΔlibꓸerror> g, Action f)
    where EΔerror : struct, errorΔshape<E>
    where EΔlibꓸerror : struct, lib.errorΔshape<E>
{
    f();
    return lib.Texts<E, EΔlibꓸerror>(g.all);
}

internal static partial void errorsToo() {
    var a = Ꮡ(new failure("a"));
    ref var b = ref heap<ж<failure>>(out var Ꮡb);
    b = Ꮡ(new failure("b"));
    var es = slice<ж<failure>>([a, b]);
    fmt.Println(lib.Texts<ж<failure>, lib.errorΔshapeDyn<ж<failure>>>(es), lib.Texts<code, lib.errorΔshapeDyn<code>>(slice<code>([1, 2])), lib.Texts<error, lib.errorΔshapeOf<error>>(slice<error>([new failureжerror(a), ((code)3)])), lib.Texts<ж<failure>, lib.errorΔshapeDyn<ж<failure>>>(default) == ""u8);
    var esʗ1 = es;
    fmt.Println(each<ж<failure>, failureжerrorΔshape>(es, [GoFunc("errorsToo.func1")] (nint i) => {
        esʗ1[1] = Ꮡ(new failure("during"));
    }));
    var esʗ2 = es;

    fmt.Println(lib.After<ж<failure>, lib.errorΔshapeDyn<ж<failure>>>([GoFunc("errorsToo.func2")] () => {
        esʗ2[0] = Ꮡb.ValueSlot;
    }, es.ꓸꓸꓸ), lib.After<ж<failure>, lib.errorΔshapeDyn<ж<failure>>>([GoFunc("errorsToo.func3")] () => {
        Ꮡb.ValueSlot = default;
    }, a, a));
    var aʗ1 = a;
    var esʗ3 = es;
    fmt.Println(through<ж<failure>, failureжerrorΔshape, lib.errorΔshapeDyn<ж<failure>>>(es, [GoFunc("errorsToo.func4")] () => {
        esʗ3[1] = aʗ1;
    }));
    var (read, e) = first<ж<failure>, failureжerrorΔshape>(es);
    es[0] = Ꮡ(new failure("later"));
    fmt.Println(read(), e, errors.Is(e, e));
    fmt.Println(turn<ж<failure>, failureжerrorΔshape>(es), es[0].OrTypedNil(), es[1].OrTypedNil());
    var g = Ꮡ(new group<ж<failure>, failureжerrorΔshape, lib.errorΔshapeDyn<ж<failure>>>(all: es));
    var esʗ4 = es;
    fmt.Println(g.text([GoFunc("errorsToo.func5")] () => {
        esʗ4[0] = Ꮡ(new failure("held"));
    }));
    var f = each<ж<failure>, failureжerrorΔshape>;
    var aʗ2 = a;
    var esʗ5 = es;
    fmt.Println(f(es, [GoFunc("errorsToo.func6")] (nint i) => {
        esʗ5[i] = aʗ2;
    }));
    var mixed = slice<error>([new failureжerror(a), ((code)4)]);
    var esʗ6 = es;
    var mixedʗ1 = mixed;
    fmt.Println(each<error, errorΔshapeOf<error>>(mixed, [GoFunc("errorsToo.func7")] (nint i) => {
        mixedʗ1[1] = new failureжerror(esʗ6[0]);
    }), turn<error, errorΔshapeOf<error>>(mixed) == "a"u8);
}

} // end main_package
