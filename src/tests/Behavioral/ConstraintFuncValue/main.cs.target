namespace go;

using fmt = fmt_package;
using lib = ConstraintFuncValue.lib_package;
using ConstraintFuncValue;

partial class main_package {

partial struct item {
    internal @string n;
}

internal static @string Name(this ref item i) { return i.n; }

internal static @string own<T>(T x)
    where T : lib.Namer
{ return "own:"u8 + x.Name(); }

internal static @string apply(Func<ж<item>, @string> f, ж<item> x) { return f(x); }

internal static void main() {
    var (x, y) = (Ꮡ(new item("x")), Ꮡ(new item("y")));
    var items = slice<ж<item>>([x, y]);

    var one = (ж<item> ᴛ0) => lib.One<itemжNamerᴾ>(ᴛ0);
    var pick = (ж<item> ᴛ0, ж<item> ᴛ1) => ((ж<item>)(lib.Pick<itemжNamerᴾ>(ᴛ0, ᴛ1)));
    Funcꓸꓸꓸ<ж<item>, @string> names = (variadic<ж<item>> ᴛ0) => lib.Names<itemжNamerᴾ>(builtin.widen<ж<item>, itemжNamerᴾ>(ᴛ0.slice(), elemᴛ0 => new itemжNamerᴾ(elemᴛ0)).ꓸꓸꓸ);
    Funcꓸꓸꓸ<ж<item>, ж<item>, @string> mix = (ж<item> ᴛ0, variadic<ж<item>> ᴛ1) => lib.Mix<itemжNamerᴾ>(ᴛ0, builtin.widen<ж<item>, itemжNamerᴾ>(ᴛ1.slice(), elemᴛ1 => new itemжNamerᴾ(elemᴛ1)).ꓸꓸꓸ);
    var walk = (slice<ж<item>> ᴛ0) => lib.Walk<lib.Namer>(builtin.widen<ж<item>, lib.Namer>(ᴛ0, elemᴛ0 => new itemжNamer(elemᴛ0)));
    var mk = (Func<ж<item>> ᴛ0) => lib.Make<lib.Namer>(builtin.widen<ж<item>, lib.Namer>(ᴛ0, elemᴛ0 => new itemжNamer(elemᴛ0)));
    var evalᴛ1 = one(x);
    var evalᴛ2 = pick(y, x);
    var evalᴛ3 = names(x, y);
    var evalᴛ4 = mix(x, y);
    var evalᴛ5 = walk(items);
    var yʗ1 = y;
    var evalᴛ6 = mk([GoFunc("main.func1")] () => yʗ1);
    fmt.Println(evalᴛ1, evalᴛ2.n, evalᴛ3, evalᴛ4, evalᴛ5, evalᴛ6);

    slice<ж<item>> none = default;
    fmt.Printf("%q %q %q %q\n"u8, names(items.ꓸꓸꓸ), names(), names(none.ꓸꓸꓸ), mix(y));

    Func<ж<item>, @string> inferred = (ж<item> ᴛ0) => lib.One<itemжNamerᴾ>(ᴛ0);
    Funcꓸꓸꓸ<ж<item>, @string> variadic = (variadic<ж<item>> ᴛ0) => lib.Names<itemжNamerᴾ>(builtin.widen<ж<item>, itemжNamerᴾ>(ᴛ0.slice(), elemᴛ0 => new itemжNamerᴾ(elemᴛ0)).ꓸꓸꓸ);
    fmt.Println(inferred(y), variadic(y, x), apply((ж<item> ᴛ0) => lib.One<itemжNamerᴾ>(ᴛ0), x), apply((ж<item> ᴛ0) => own<itemжNamerᴾ>(ᴛ0), y), apply((ж<item> ᴛ0) => own<itemжNamerᴾ>(ᴛ0), x));

    var evalᴛ7 = lib.One<itemжNamerᴾ>(x);
    var evalᴛ8 = ((ж<item>)(lib.Pick<itemжNamerᴾ>(y, x)));
    var evalᴛ9 = lib.Names<itemжNamerᴾ>(x, y);
    var evalᴛ10 = lib.Mix<itemжNamerᴾ>(x, y);
    var evalᴛ11 = lib.Walk(builtin.widen<ж<item>, lib.Namer>(items, elemᴛ0 => new itemжNamer(elemᴛ0)));
    var yʗ2 = y;
    var evalᴛ12 = lib.Make(builtin.widen<ж<item>, lib.Namer>([GoFunc("main.func2")] ж<item> () => yʗ2, elemᴛ0 => new itemжNamer(elemᴛ0)));
    fmt.Println(evalᴛ7, evalᴛ8.n, evalᴛ9, evalᴛ10, evalᴛ11, evalᴛ12);
}

} // end main_package
