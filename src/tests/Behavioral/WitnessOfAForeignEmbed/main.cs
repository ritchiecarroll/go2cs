namespace go;

using fmt = fmt_package;
using deep = WitnessOfAForeignEmbed.deep_package;
using lib = WitnessOfAForeignEmbed.lib_package;
using WitnessOfAForeignEmbed;

partial class main_package {

partial struct user {
    internal nint id;
}

internal static @string String(this ref user u) { return fmt.Sprint("u", u.id); }
internal static nint ID(this ref user u) { return u.id; }

partial struct val /*num:nint*/;

internal static @string String(this val v) { return "v"; }
internal static nint ID(this val v) { return (nint)v; }

partial struct fail {
    internal nint n;
}

internal static @string Error(this ref fail f) { return fmt.Sprint("f", f.n); }
internal static nint Code(this ref fail f) { return f.n; }
internal static bool Timeout(this ref fail f) { return f.n > 1; }
internal static bool Temporary(this ref fail f) { return false; }

partial struct item {
    /*embed*/ internal user user;
    internal @string name;
}

internal static @string Title(this ref item i) { return "T"u8 + i.name; }
internal static @string Show(this ref item i) { return "S"u8 + i.name; }
internal static nint Held(this ref item i) { return len(i.name); }

internal static partial @string titles<T, TΔTitled, TΔlibꓸStringer>(slice<T> xs)
    where TΔTitled : struct, deepꓸTitledΔshape<T>
    where TΔlibꓸStringer : struct, lib.fmtꓸStringerΔshape<T>
{ return TΔTitled.Title(xs[0]) + lib.Join<T, TΔlibꓸStringer>(xs, "/") + own<T, TΔTitled>(xs); }
internal static partial @string own<S, SΔStringer>(slice<S> xs)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{ return fmt.Sprint(len(xs), SΔStringer.String(xs[0])); }

partial interface both :
    lib.Entity,
    deep.Shower
{
}

internal static partial @string shows<B, BΔboth, BΔdeepꓸShower, BΔlibꓸEntity>(slice<B> xs)
    where BΔboth : struct, bothΔshape<B>
    where BΔdeepꓸShower : struct, deep.ShowerΔshape<B>
    where BΔlibꓸEntity : struct, lib.EntityΔshape<B>
{ return BΔboth.Show(xs[0]) + own<B, BΔboth>(xs) + lib.List<B, BΔlibꓸEntity>(xs) + deep.Show<B, BΔdeepꓸShower>(xs); }

partial interface entity :
    fmt.Stringer
{
    nint ID();
}
partial interface failure :
    error
{
    nint Code();
}
partial interface named {
    @string Name();
}
partial interface person :
    named
{
    nint ID();
}

internal static @string Name(this ref user u) { return fmt.Sprint("n", u.id); }

internal static partial @string /*r*/ strs<S, SΔStringer>(slice<S> xs)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    @string r = default;

    foreach (var (_, x) in range(xs)) {
        r += SΔStringer.String(x) + " "u8;
    }
    return r;
}
internal static partial @string one<S, SΔStringer>(S x)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{ return SΔStringer.String(x); }

internal static partial @string many<S, SΔStringer>(params variadic<S> xsʗp)
    where SΔStringer : struct, fmtꓸStringerΔshape<S>
{
    var xs = xsʗp.slice();

    return strs<S, SΔStringer>(xs);
}

internal static partial @string /*r*/ errs<E, EΔerror>(slice<E> es)
    where EΔerror : struct, errorΔshape<E>
{
    @string r = default;

    foreach (var (_, e) in range(es)) {
        r += EΔerror.Error(e) + " "u8;
    }
    return r;
}
internal static partial @string /*r*/ names<N, NΔnamed>(slice<N> ns)
    where NΔnamed : struct, namedΔshape<N>
{
    @string r = default;

    foreach (var (_, n) in range(ns)) {
        r += NΔnamed.Name(n) + " "u8;
    }
    return r;
}
internal static partial @string list<E, EΔentity>(slice<E> xs)
    where EΔentity : struct, entityΔshape<E>
{
    return fmt.Sprint(EΔentity.ID(xs[0]), " ", strs<E, EΔentity>(xs), many<E, EΔentity>(xs.ꓸꓸꓸ), one<E, EΔentity>(xs[1]), many<E, EΔentity>(xs[1].ΔCopy(), xs[0].ΔCopy()));
}
internal static partial @string fails<F, FΔfailure>(slice<F> fs)
    where FΔfailure : struct, failureΔshape<F>
{ return fmt.Sprint(FΔfailure.Code(fs[0]), " ", errs<F, FΔfailure>(fs)); }
internal static partial @string people<P, PΔperson>(slice<P> ps)
    where PΔperson : struct, personΔshape<P>
{ return fmt.Sprint(PΔperson.ID(ps[0]), " ", names<P, PΔperson>(ps)); }

internal static void onePackage() {
    var us = slice<ж<user>>([Ꮡ(new user(1)), Ꮡ(new user(2))]);
    fmt.Println(list<ж<user>, userжentityΔshape>(us));
    fmt.Println(fails<ж<fail>, failжfailureΔshape>(slice<ж<fail>>([Ꮡ(new fail(1)), Ꮡ(new fail(2))])));
    fmt.Println(people<ж<user>, userжpersonΔshape>(us));
    fmt.Println(list<val, entityΔshapeOf<val>>(slice<val>([3, 4])), list<entity, entityΔshapeOf<entity>>(slice<entity>([((val)5), new userжentity(us[0])])));
}

internal static partial void main() {
    onePackage();
    var us = slice<ж<user>>([Ꮡ(new user(1)), Ꮡ(new user(2))]);
    fmt.Println(lib.List<ж<user>, lib.EntityΔshapeDyn<ж<user>>>(us), lib.List<val, lib.EntityΔshapeDyn<val>>(slice<val>([3])), lib.List<lib.Entity, lib.EntityΔshapeOf<lib.Entity>>(slice<lib.Entity>([((val)4), new userжEntity(us[0])])));
    fmt.Println((Ꮡ(new lib.Store<ж<user>, lib.EntityΔshapeDyn<ж<user>>>())).Add(us.ꓸꓸꓸ).OrTypedNil(), (Ꮡ(new lib.Store<val, lib.EntityΔshapeDyn<val>>())).Add((val)5, (val)6).OrTypedNil());
    var fs = slice<ж<fail>>([Ꮡ(new fail(2)), Ꮡ(new fail(1))]);
    var evalᴛ1 = lib.Failures<ж<fail>, lib.FailureΔshapeDyn<ж<fail>>>(fs);
    var evalᴛ2 = lib.Net<ж<fail>, lib.netꓸErrorΔshapeDyn<ж<fail>>>(fs);
    fmt.Println(evalᴛ1, fs[0].n, evalᴛ2);
    var @is = slice<ж<item>>([Ꮡ(new item(new user(7), "a")), Ꮡ(new item(new user(8), "bb")), Ꮡ(new item(new user(9), "c"))]);
    fmt.Println(lib.Items<ж<item>, lib.ItemΔshapeDyn<ж<item>>, deep.ShowerΔshapeDyn<ж<item>>>(@is), @is[2] == @is[0]);
    fmt.Println(titles<ж<item>, itemжdeepꓸTitledΔshape, lib.fmtꓸStringerΔshapeDyn<ж<item>>>(@is), shows<ж<item>, itemжbothΔshape, deep.ShowerΔshapeDyn<ж<item>>, lib.EntityΔshapeDyn<ж<item>>>(@is));
    var f = lib.List<ж<user>, lib.EntityΔshapeDyn<ж<user>>>;
    fmt.Println(f(us));
}

} // end main_package
