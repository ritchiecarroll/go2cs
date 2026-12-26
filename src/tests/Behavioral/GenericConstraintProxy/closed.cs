namespace go;

using fmt = fmt_package;
using lib = GenericConstraintProxy.lib_package;
using GenericConstraintProxy;

partial class main_package {

partial interface moverBy<T> {
    void MoveBy(T _);
}

internal static void MoveBy(this ref item i, nint d) { i.n += d; }

internal static M firstOf<T, M>(slice<M> ms, T d)
    where M : moverBy<T>
{
    d = d.ΔCopy();

    foreach (var (_, m) in range(ms)) {
        m.MoveBy(d);
    }
    return ms[0].ΔCopy();
}

partial interface setter<T> {
    void Set(T _);
}

partial struct cell<E> {
    internal E e;
}

internal static void Set<E>(this ref cell<E> c, E v) { global::go.golib.GoValueAssign.CopyInto(ref c.e, v); }

internal static partial S fill<T, S>(S s, T v)
    where S : setter<T>
{
    s = s.ΔCopy();

    s.Set(v);
    return s;
}

public partial struct own {
    /*embed*/ public GenericConstraintProxy.lib_package.Base Base;
    internal @string name;
}

public static bool Before(this ref own o, ж<own> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    return o.name < p.name;
}

partial struct held {
    /*embed*/ public ж<GenericConstraintProxy.lib_package.Base> Base;
}

partial struct marked {
    /*embed*/ internal own own;
}

internal static void closed() {
    var (a, b) = (Ꮡ(new item(1)), Ꮡ(new item(2)));
    fmt.Println(((ж<item>)(firstOf<nint, itemжmoverByᴾ>(builtin.widen<ж<item>, itemжmoverByᴾ>(slice<ж<item>>([a, b]), elemᴛ0 => new itemжmoverByᴾ(elemᴛ0)), 1000))) == a, a.n, b.n);
    var evalᴛ1 = ((ж<cell<nint>>)(fill<nint, cellжsetterᴾ<nint>>(Ꮡ(new cell<nint>()), 5)));
    var evalᴛ2 = ((ж<cell<@string>>)(fill<@string, cellжsetterᴾ<@string>>(Ꮡ(new cell<@string>()), (@string)"x")));
    fmt.Println(evalᴛ1.e, evalᴛ2.e);

    var o = Ꮡ(new own(name: "o"));
    var (ᴛ1, ᴛ2) = lib.Use<nint, ownжSealedᴾ>(o, 5);
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(lib.Last<nint, ownжSealedᴾ>(o, 6), o.Sum);
    var h = Ꮡ(new held(Ꮡ(new lib.Base(Sum: 10))));
    var evalᴛ3 = lib.Last<nint, heldжSealedᴾ>(h, 1);
    var evalᴛ4 = lib.Last<nint, held>(h.Value, 1);
    fmt.Println(evalᴛ3, h.Sum, evalᴛ4, h.Sum);
    var m = Ꮡ(new marked());
    var evalᴛ5 = lib.Mark<markedжMarkedᴾ>(m);
    var evalᴛ6 = lib.Mark<markedжMarkedᴾ>(m);
    var evalᴛ7 = two();
    var evalᴛ8 = lib.Mark<heldжMarkedᴾ>(Ꮡ(new held(evalᴛ7)));
    fmt.Println(evalᴛ5, evalᴛ6, m.Sum, evalᴛ8);
    fmt.Println(lib.Mark<BaseжMarkedᴾ>(two()), lib.Last<nint, BaseжSealedᴾ>(two(), 7));
    var (ᴛ3, ᴛ4) = lib.Zeroed<ж<own>, lib.MarkedΔshapeDyn<ж<own>>>(o);
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = lib.Zeroed<held, lib.MarkedΔshapeDyn<held>>(new held(two()));
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = lib.Zeroed<ж<lib.Base>, lib.MarkedΔshapeDyn<ж<lib.Base>>>(two());
    fmt.Println(ᴛ7, ᴛ8);
    var (ᴛ9, ᴛ10) = lib.ZeroedOf<nint, ж<marked>, lib.SealedΔshapeDyn<ж<marked>, nint>>(m, 3);
    fmt.Println(ᴛ9, ᴛ10);
    fmt.Println(lib.First<ж<own>, lib.OrderedΔshapeDyn<ж<own>, ж<own>>>(o, Ꮡ(new own(name: "a"))).name, o.Sum);
}

internal static ж<lib.Base> two() { return Ꮡ(new lib.Base(Sum: 2)); }

} // end main_package
