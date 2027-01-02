namespace go;

using fmt = fmt_package;
using lib = GenericConstraintProxy.lib_package;
using GenericConstraintProxy;

partial class main_package {

partial struct holding {
    /*embed*/ public GenericConstraintProxy.lib_package.Holder<ж<own>, GenericConstraintProxy.lib_package.MarkedΔshapeDyn<ж<own>>> Holder;
    internal nint n;
}

partial struct boxed<E> {
    /*embed*/ public ж<GenericConstraintProxy.lib_package.Base> Base;
    internal E item;
}

partial struct value {
    /*embed*/ public ж<GenericConstraintProxy.lib_package.Base> Base;
}

internal static partial void holders() { GoFrame ᒐ = default; try {
    var b = new lib.Holder<ж<lib.Base>, lib.MarkedΔshapeDyn<ж<lib.Base>>>(V: two());
    var o = Ꮡ(new own(name: "o"));
    ref var h = ref heap<lib.Holder<ж<own>, lib.MarkedΔshapeDyn<ж<own>>>>(new lib.Holder<ж<own>, lib.MarkedΔshapeDyn<ж<own>>>(V: o), out var Ꮡh);
    var evalᴛ1 = b.Bump();
    var evalᴛ2 = h.Bump();
    var evalᴛ3 = b.Bump();
    var evalᴛ4 = lib.Own();
    fmt.Println(evalᴛ1, evalᴛ2, evalᴛ3, o.Sum, evalᴛ4);

    var mark = h.Mark();
    mark("kept");
    fmt.Println(o.Sum, b.V.Sum);

    ж<lib.Holder<ж<own>, lib.MarkedΔshapeDyn<ж<own>>>> made = lib.NewHolder<ж<own>, lib.MarkedΔshapeDyn<ж<own>>>(o);
    any kept = made.OrTypedNil();
    var (_, same) = kept._<ж<lib.Holder<ж<own>, lib.MarkedΔshapeDyn<ж<own>>>>>(ᐧ);
    fmt.Println(made.Twice(), same);

    var e = Ꮡ(new holding(Holder: h, n: 1));
    fmt.Println(e.Value.Holder.Bump(), e.of(holding.ᏑHolder).Twice(), o.Sum);

    fmt.Println(lib.NewHolder<value, lib.MarkedΔshapeDyn<value>>(new value(two())).Twice(), new lib.Holder<ж<value>, lib.MarkedΔshapeDyn<ж<value>>>(V: Ꮡ(new value(two()))).Bump());
    fmt.Println(lib.NewHolder<ж<boxed<@string>>, lib.MarkedΔshapeDyn<ж<boxed<@string>>>>(Ꮡ(new boxed<@string>(Base: two()))).Twice(), lib.NewHolder<boxed<nint>, lib.MarkedΔshapeDyn<boxed<nint>>>(new boxed<nint>(Base: two())).Bump());
    fmt.Println(new lib.Holder<lib.Marked, lib.MarkedΔshapeOf<lib.Marked>>(V: new ownжMarked(o)).Bump(), o.Sum);
    var (ᴛ1, ᴛ2) = new lib.Deck<nint, ж<own>, lib.SealedΔshapeDyn<ж<own>, nint>>(ΔS: o).Seal(100);
    fmt.Println(ᴛ1, ᴛ2);

    defer([GoFunc("holders.func1")] () => {
        fmt.Println(recover());
    }, ref ᒐ);
    ж<own> none = default;
    lib.NewHolder<ж<own>, lib.MarkedΔshapeDyn<ж<own>>>(none).Bump();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
