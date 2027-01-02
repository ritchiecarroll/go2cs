namespace go;

using fmt = fmt_package;
using ctrl = WitnessGenericInterface.ctrl_package;
using lib = WitnessGenericInterface.lib_package;
using WitnessGenericInterface;

partial class main_package {

partial struct chained {
    internal slice<lib.Handler<ж<pod>>> hs;
}

internal static partial void OnAdd(this ref chained c, ж<pod> o) {
    foreach (var (_, h) in range(c.hs)) {
        h.OnAdd(o);
    }
}

internal static lib.Chain<ж<pod>> With(this ж<chained> Ꮡc, lib.Handler<ж<pod>> h) {
    ref var c = ref Ꮡc.DerefOrNull();

    c.hs = append(c.hs, h);
    return new chainedжChain(Ꮡc);
}

internal static partial void adapters() {
    var p = Ꮡ(new pod("p"));
    var mark = new lib.HandlerFunc<ж<pod>>([GoFunc("adapters.func1")] (ж<pod> o) => {
        o.name += "+"u8;
    });
    var show = new lib.HandlerFunc<item>([GoFunc("adapters.func2")] (item o) => {
        fmt.Println("show", o.name);
    });

    fmt.Println(new lib.Handlers<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(new map<@string, lib.Handler<ж<pod>>>{["a"] = new lib_HandlerFuncᴠHandler<ж<pod>>(mark), ["b"] = new lib_HandlerFuncᴠHandler<ж<pod>>(mark)}).All(p), p.name);
    lib.Both<ж<pod>, item, lib.ObjectΔshapeDyn<ж<pod>>, lib.ObjectΔshapeDyn<item>>(new lib_HandlerFuncᴠHandler<ж<pod>>(mark), new lib_HandlerFuncᴠHandler<item>(show), p, new item("both"));

    lib.Chain<ж<pod>> c = new chainedжChain(Ꮡ(new chained()));
    c.With(new lib_HandlerFuncᴠHandler<ж<pod>>(mark)).With(new lib_HandlerFuncᴠHandler<ж<pod>>(mark)).OnAdd(p);
    fmt.Println(p.name);

    fmt.Println(lib.Locally<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(p), lib.Locally<item, lib.ObjectΔshapeDyn<item>>(new item("i")));

    lib.Handler<ж<pod>> h = c;
    h.OnAdd(p);
    lib.Handler<item> v = new lib_HandlerFuncᴠHandler<item>(show);
    v.OnAdd(new item("alias"));

    fmt.Println(len(ctrl.Stored<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(p, p).List()), lib.Names<item, lib.ObjectΔshapeDyn<item>>(ctrl.Stored<item, lib.ObjectΔshapeDyn<item>>(new item("s"))));
    lib.Lister<ж<pod>> ps = new lib_MemжLister<ж<pod>, WitnessGenericInterface.lib_package.ObjectΔshapeDyn<ж<pod>>>(Ꮡ(new lib.Mem<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>()));
    lib.Lister<item> @is = new lib_MemжLister<item, WitnessGenericInterface.lib_package.ObjectΔshapeDyn<item>>(Ꮡ(new lib.Mem<item, lib.ObjectΔshapeDyn<item>>()));
    fmt.Println(len(ps.List()), len(@is.List()));

    var b = new lib.Tin<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(V: p);
    var m = new map<@string, lib.Tin<item, lib.ObjectΔshapeDyn<item>>>{["a"] = new(V: new item("a"))};
    var a = m["a"];
    fmt.Println(b.Name(), a.Name());
}

} // end main_package
