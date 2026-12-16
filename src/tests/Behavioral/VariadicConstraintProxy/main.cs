namespace go;

using fmt = fmt_package;
using lib = VariadicConstraintProxy.lib_package;
using VariadicConstraintProxy;

partial class main_package {

partial struct item {
    internal @string n;
}

internal static @string Name(this ref item i) { return i.n; }

internal static slice<T> rename<T>(params variadic<T> xsʗp) {
    var xs = xsʗp.slice();

    return xs;
}

internal static void main() {
    var (x, y) = (Ꮡ(new item("x")), Ꮡ(new item("y")));

    fmt.Println(lib.Names<itemжNamerᴾ>(x, y));
    var items = slice<ж<item>>([x, y]);
    fmt.Println(lib.Names<itemжNamerᴾ>(builtin.widen<ж<item>, itemжNamerᴾ>(items, elemᴛ0 => new itemжNamerᴾ(elemᴛ0)).ꓸꓸꓸ));
    fmt.Println(lib.Names<itemжNamerᴾ>(builtin.widen<ж<item>, itemжNamerᴾ>(items[1..], elemᴛ0 => new itemжNamerᴾ(elemᴛ0)).ꓸꓸꓸ));
    fmt.Println(lib.Tagged<itemжNamerᴾ>("m", x, y));
    fmt.Println(lib.Mix<itemжNamerᴾ>(x, builtin.widen<ж<item>, itemжNamerᴾ>(items, elemᴛ1 => new itemжNamerᴾ(elemᴛ1)).ꓸꓸꓸ), lib.Mix<itemжNamerᴾ>(y));

    slice<ж<item>> none = default;
    fmt.Println(lib.Names<itemжNamerᴾ>(builtin.widen<ж<item>, itemжNamerᴾ>(none, elemᴛ0 => new itemжNamerᴾ(elemᴛ0)).ꓸꓸꓸ), lib.IsNil<itemжNamerᴾ>(builtin.widen<ж<item>, itemжNamerᴾ>(none, elemᴛ0 => new itemжNamerᴾ(elemᴛ0)).ꓸꓸꓸ), lib.IsNil<itemжNamerᴾ>(builtin.widen<ж<item>, itemжNamerᴾ>(items[..0], elemᴛ0 => new itemжNamerᴾ(elemᴛ0)).ꓸꓸꓸ), lib.IsNil<itemжNamerᴾ>());

    fmt.Println(lib.Count<ж<item>>(), lib.Count(x), lib.Count(items.ꓸꓸꓸ));

    fmt.Println(lib.Local());
    fmt.Println(lib.Names<OwnжNamerᴾ>(Ꮡ(new lib.Own(N: "o")), Ꮡ(new lib.Own(N: "p"))));

    var got = rename(x, y);
    got[0].n = "changed";
    fmt.Println(x.n, len(got));

    var shared = rename(items.ꓸꓸꓸ);
    shared[1] = x;
    fmt.Println(items[1].n, len(shared));
}

} // end main_package
