namespace go;

using fmt = fmt_package;
using ctrl = WitnessGenericInterface.ctrl_package;
using lib = WitnessGenericInterface.lib_package;
using WitnessGenericInterface;

partial class main_package {

partial struct item {
    internal @string name;
}

internal static @string Name(this item i) { return i.name; }
internal static @string String(this item i) { return "<"u8 + i.name + ">"u8; }

partial struct printing {
    internal @string prefix;
}

internal static void OnAdd(this printing p, item o) { fmt.Println(p.prefix, o.Name()); }
internal static @string Print(this printing p, item v) { return p.prefix + v.name; }
internal static slice<item> List(this ref printing p) { return [new(p.prefix), new("b")]; }

internal static nint Put(this printing p, item o) { return len(p.prefix); }

internal static error Reconcile(this printing p, item o) {
    fmt.Println(p.prefix, o.name);
    return default;
}

partial struct steps {
    internal ж<nint> left;
}

internal static item Value(this steps s) { return new item(fmt.Sprint("step", s.left.Value)); }

internal static bool Next(this steps s) {
    s.left.Value--;
    return s.left.Value >= 0;
}

partial struct @fixed {
    internal item v;
}

internal static item Value(this @fixed f) { return f.v; }
internal static bool Next(this @fixed f) { return true; }

internal static partial void main() {
    var inf = Ꮡ(new lib.Informer<item, lib.ObjectΔshapeDyn<item>>());
    inf.SetHandler(new printing("added"));
    inf.Add(new item("a"));

    var held = new lib.Holder<item>(H: new printing("held"));
    held.H.OnAdd(new item("h"));

    fmt.Println(lib.Names<item, lib.ObjectΔshapeDyn<item>>(new printingжLister(Ꮡ(new printing("p")))));
    lib.Notify<item, lib.ObjectΔshapeDyn<item>>(new printing("notified"), new item("x"), new item("y"));

    fmt.Println(new lib.Printers<item, lib.fmtꓸStringerΔshapeDyn<item>>(All: [new printing("1"), new printing("2")]).Print(new item("s")));
    ref var left = ref heap<nint>(2, out var Ꮡleft);
    fmt.Println(lib.Walk<item, steps, lib.ObjectΔshapeDyn<item>, lib.NodeΔshapeDyn<steps, item>>(new steps(Ꮡleft)));

    var store = lib.NewMem<item, lib.ObjectΔshapeDyn<item>>();
    store.OnAdd(new item("m"));
    var (got, ok) = store.Get("m");
    fmt.Println(got, ok, lib.Names<item, lib.ObjectΔshapeDyn<item>>(store));

    fmt.Println(new lib.Walker<item, @fixed, lib.ObjectΔshapeDyn<item>, lib.NodeΔshapeDyn<@fixed, item>>(Start: new @fixed(new item("fixed"))).First());
    fmt.Println((Ꮡ(new lib.Sinks<item, lib.Sink_TΔshapeDyn<item>>(All: [new printing("s")]))).Put(new item("sink")));

    fmt.Println(new ctrl.Controller<item, lib.ObjectΔshapeDyn<item>>(Handler: new printing("ctrl")).Run(new item("c")));

    var r = ctrl.AsReconciler<item, lib.ObjectΔshapeDyn<item>>(new printing("reconciled"), new item("known"));
    fmt.Println(r.Reconcile(new ctrl.Request(Name: "known")), r.Reconcile(new ctrl.Request(Name: "other")));

    pointers();
    setters();
    adapters();
    siblings();
}

} // end main_package
