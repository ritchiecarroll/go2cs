namespace go;

using fmt = fmt_package;
using ctrl = WitnessGenericInterface.ctrl_package;
using lib = WitnessGenericInterface.lib_package;
using WitnessGenericInterface;

partial class main_package {

partial struct pod {
    internal @string name;
}

internal static @string Name(this ref pod p) { return p.name; }
internal static @string String(this ref pod p) { return "*"u8 + p.name; }

partial struct renaming {
    internal slice<ж<pod>> seen;
}

internal static void OnAdd(this ref renaming r, ж<pod> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    o.name += "!"u8;
    r.seen = append(r.seen, Ꮡo);
}
internal static slice<ж<pod>> List(this ref renaming r) { return r.seen; }

internal static @string Print(this ref renaming r, ж<pod> Ꮡv) {
    ref var v = ref Ꮡv.DerefOrNull();

    return "print "u8 + v.name;
}

internal static error Reconcile(this ref renaming r, ж<pod> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    o.name += "?"u8;
    return default;
}

partial interface named {
    @string Name();
}

partial interface local<T> 
    /* where T : named (not a C# clause: a pointer does not implement named) */{
    void OnAdd(T o);
}

partial struct localHolder<T, TΔnamed>
    where TΔnamed : struct, namedΔshape<T>
{
    internal local<T> l;
}

internal static partial @string add<T, TΔnamed>(this localHolder<T, TΔnamed> h, T o)
    where TΔnamed : struct, namedΔshape<T>
{
    o = o.ΔCopy();

    h.l.OnAdd(o);
    return TΔnamed.Name(o);
}

internal static partial void pointers() {
    var a = Ꮡ(new pod("a"));
    var r = Ꮡ(new renaming());

    var inf = Ꮡ(new lib.Informer<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>());
    inf.SetHandler(new renamingжHandler(r));
    inf.Add(a);
    lib.Notify<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(new renamingжHandler(r), a);
    var evalᴛ1 = lib.Names<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(new renamingжLister(r));
    fmt.Println(a.name, evalᴛ1, r.seen[0] == a);

    var held = new lib.Holder<ж<pod>>(H: new renamingжHandler(r));
    held.H.OnAdd(a);
    var evalᴛ2 = new lib.Printers<ж<pod>, lib.fmtꓸStringerΔshapeDyn<ж<pod>>>(All: [new renamingжPrinter(r)]).Print(a);
    fmt.Println(a.name, evalᴛ2);

    var store = lib.NewMem<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>();
    store.OnAdd(a);
    var (got, ok) = store.Get(a.name);
    fmt.Println(got == a, ok);

    var plain = ctrl.AsReconciler<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(new renamingжReconciler(r), a);
    fmt.Println(plain.Reconcile(new ctrl.Request(Name: a.name)), a.name);
    fmt.Println(new localHolder<ж<pod>, podжnamedΔshape>(new renamingжlocal(r)).add(a));
    fmt.Println(new localHolder<item, namedΔshapeOf<item>>(new printing("local")).add(new item("i")));
}

} // end main_package
