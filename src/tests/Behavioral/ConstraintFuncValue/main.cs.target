namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using lib = ConstraintFuncValue.lib_package;
using other = ConstraintFuncValue.other_package;
using ConstraintFuncValue;

partial class main_package {

partial struct item {
    internal @string n;
}

internal static @string Name(this ж<item> Ꮡi) {
    ref var i = ref Ꮡi.DerefOrNull();

    if (Ꮡi == nil) {
        return "<nil>";
    }
    return i.n;
}

internal static partial @string own<T>(T x)
    where T : lib.Namer
{ return "own:"u8 + x.Name(); }

internal static partial @string apply(Func<ж<item>, @string> f, ж<item> x) { return f(x); }

partial struct twin {
    internal @string n;
}

internal static @string Name(this ref twin t) { return t.n; }

internal static uintptr pc(any f) { return reflect.ValueOf(f).Pointer(); }

internal static void main() {
    var (x, y) = (Ꮡ(new item("x")), Ꮡ(new item("y")));
    var items = slice<ж<item>>([x, y]);

    var one = global::go.golib.GoFuncValue.Of<Func<ж<item>, @string>>("ConstraintFuncValue/lib.One[*ConstraintFuncValue.item]", [GoWrapper("One[...]", "ConstraintFuncValue/lib")] (ж<item> ᴛ0) => lib.One<itemжNamerᴾ>(ᴛ0));
    var pick = global::go.golib.GoFuncValue.Of<Func<ж<item>, ж<item>, ж<item>>>("ConstraintFuncValue/lib.Pick[*ConstraintFuncValue.item]", [GoWrapper("Pick[...]", "ConstraintFuncValue/lib")] (ж<item> ᴛ0, ж<item> ᴛ1) => ((ж<item>)(lib.Pick<itemжNamerᴾ>(ᴛ0, ᴛ1))));
    Funcꓸꓸꓸ<ж<item>, @string> names = global::go.golib.GoFuncValue.Of<Funcꓸꓸꓸ<ж<item>, @string>>("ConstraintFuncValue/lib.Names[*ConstraintFuncValue.item]", [GoWrapper("Names[...]", "ConstraintFuncValue/lib")] (variadic<ж<item>> ᴛ0) => lib.Names<itemжNamerᴾ>(builtin.widen<ж<item>, itemжNamerᴾ>(ᴛ0.slice(), elemᴛ0 => new itemжNamerᴾ(elemᴛ0)).ꓸꓸꓸ));
    Funcꓸꓸꓸ<ж<item>, ж<item>, @string> mix = global::go.golib.GoFuncValue.Of<Funcꓸꓸꓸ<ж<item>, ж<item>, @string>>("ConstraintFuncValue/lib.Mix[*ConstraintFuncValue.item]", [GoWrapper("Mix[...]", "ConstraintFuncValue/lib")] (ж<item> ᴛ0, variadic<ж<item>> ᴛ1) => lib.Mix<itemжNamerᴾ>(ᴛ0, builtin.widen<ж<item>, itemжNamerᴾ>(ᴛ1.slice(), elemᴛ1 => new itemжNamerᴾ(elemᴛ1)).ꓸꓸꓸ));
    var walk = global::go.golib.GoFuncValue.Of<Func<slice<ж<item>>, @string>>("ConstraintFuncValue/lib.Walk[*ConstraintFuncValue.item]", [GoWrapper("Walk[...]", "ConstraintFuncValue/lib")] (slice<ж<item>> ᴛ0) => lib.Walk<lib.Namer>(builtin.widen<ж<item>, lib.Namer>(ᴛ0, elemᴛ0 => new itemжNamer(elemᴛ0))));
    var mk = global::go.golib.GoFuncValue.Of<Func<Func<ж<item>>, @string>>("ConstraintFuncValue/lib.Make[*ConstraintFuncValue.item]", [GoWrapper("Make[...]", "ConstraintFuncValue/lib")] (Func<ж<item>> ᴛ0) => lib.Make<lib.Namer>(builtin.widen<ж<item>, lib.Namer>(ᴛ0, elemᴛ0 => new itemжNamer(elemᴛ0))));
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

    Func<ж<item>, @string> inferred = global::go.golib.GoFuncValue.Of<Func<ж<item>, @string>>("ConstraintFuncValue/lib.One[*ConstraintFuncValue.item]", [GoWrapper("One[...]", "ConstraintFuncValue/lib")] (ж<item> ᴛ0) => lib.One<itemжNamerᴾ>(ᴛ0));
    Funcꓸꓸꓸ<ж<item>, @string> variadic = global::go.golib.GoFuncValue.Of<Funcꓸꓸꓸ<ж<item>, @string>>("ConstraintFuncValue/lib.Names[*ConstraintFuncValue.item]", [GoWrapper("Names[...]", "ConstraintFuncValue/lib")] (variadic<ж<item>> ᴛ0) => lib.Names<itemжNamerᴾ>(builtin.widen<ж<item>, itemжNamerᴾ>(ᴛ0.slice(), elemᴛ0 => new itemжNamerᴾ(elemᴛ0)).ꓸꓸꓸ));
    fmt.Println(inferred(y), variadic(y, x), apply(global::go.golib.GoFuncValue.Of<Func<ж<item>, @string>>("ConstraintFuncValue/lib.One[*ConstraintFuncValue.item]", [GoWrapper("One[...]", "ConstraintFuncValue/lib")] (ж<item> ᴛ0) => lib.One<itemжNamerᴾ>(ᴛ0)), x), apply(global::go.golib.GoFuncValue.Of<Func<ж<item>, @string>>("ConstraintFuncValue.own[*ConstraintFuncValue.item]", [GoWrapper("own[...]")] (ж<item> ᴛ0) => own<itemжNamerᴾ>(ᴛ0)), y), apply(global::go.golib.GoFuncValue.Of<Func<ж<item>, @string>>("ConstraintFuncValue.own[*ConstraintFuncValue.item]", [GoWrapper("own[...]")] (ж<item> ᴛ0) => own<itemжNamerᴾ>(ᴛ0)), x));

    var evalᴛ7 = lib.One<itemжNamerᴾ>(x);
    var evalᴛ8 = ((ж<item>)(lib.Pick<itemжNamerᴾ>(y, x)));
    var evalᴛ9 = lib.Names<itemжNamerᴾ>(x, y);
    var evalᴛ10 = lib.Mix<itemжNamerᴾ>(x, y);
    var evalᴛ11 = lib.Walk(builtin.widen<ж<item>, lib.Namer>(items, elemᴛ0 => new itemжNamer(elemᴛ0)));
    var yʗ2 = y;
    var evalᴛ12 = lib.Make(builtin.widen<ж<item>, lib.Namer>([GoFunc("main.func2")] ж<item> () => yʗ2, elemᴛ0 => new itemжNamer(elemᴛ0)));
    fmt.Println(evalᴛ7, evalᴛ8.n, evalᴛ9, evalᴛ10, evalᴛ11, evalᴛ12);

    var again = global::go.golib.GoFuncValue.Of<Func<ж<item>, @string>>("ConstraintFuncValue/lib.One[*ConstraintFuncValue.item]", [GoWrapper("One[...]", "ConstraintFuncValue/lib")] (ж<item> ᴛ0) => lib.One<itemжNamerᴾ>(ᴛ0));
    fmt.Println(pc((one).OrTypedNilFunc()) == pc((again).OrTypedNilFunc()), pc((one).OrTypedNilFunc()) == pc((inferred).OrTypedNilFunc()), pc((one).OrTypedNilFunc()) == pc(global::go.golib.GoFuncValue.Of<Func<ж<twin>, @string>>("ConstraintFuncValue/lib.One[*ConstraintFuncValue.twin]", [GoWrapper("One[...]", "ConstraintFuncValue/lib")] (ж<twin> ᴛ0) => lib.One<twinжNamerᴾ>(ᴛ0))), pc(lib.Mk) == pc(lib.Mk));
    fmt.Println(runtime.FuncForPC(pc((one).OrTypedNilFunc())).Name(), runtime.FuncForPC(pc((walk).OrTypedNilFunc())).Name(), runtime.FuncForPC(pc(global::go.golib.GoFuncValue.Of<Func<ж<item>, @string>>("ConstraintFuncValue.own[*ConstraintFuncValue.item]", [GoWrapper("own[...]")] (ж<item> ᴛ0) => own<itemжNamerᴾ>(ᴛ0)))).Name());
    fmt.Println(pc(global::go.golib.GoFuncValue.Of<Func<ж<other.Item>, @string>>("ConstraintFuncValue/lib.One[*ConstraintFuncValue/other.Item]", [GoWrapper("One[...]", "ConstraintFuncValue/lib")] (ж<other.Item> ᴛ0) => lib.One<ItemжNamerᴾ>(ᴛ0))) == pc((other.Taken()).OrTypedNilFunc()), other.Taken()(Ꮡ(new other.Item(N: "o"))));

    var registry = new Func<ж<item>, @string>[]{[GoFunc("main.func3")] (ж<item> xΔ1) => xΔ1.n, global::go.golib.GoFuncValue.Of<Func<ж<item>, @string>>("ConstraintFuncValue/lib.One[*ConstraintFuncValue.item]", [GoWrapper("One[...]", "ConstraintFuncValue/lib")] (ж<item> ᴛ0) => lib.One<itemжNamerᴾ>(ᴛ0))}.slice();
    nint found = -1;
    foreach (var (i, f) in range(registry)) {
        if (pc((f).OrTypedNilFunc()) == pc((one).OrTypedNilFunc())) {
            found = i;
        }
    }
    fmt.Println(found);

    fmt.Println(lib.One<itemжNamerᴾ>(x), ((ж<item>)(lib.Pick<itemжNamerᴾ>(x, y))).n);
    fmt.Println(lib.One<itemжNamerᴾ>(y), lib.One<itemжNamerᴾ>((ж<item>)(nil)), one(nil));
}

} // end main_package
