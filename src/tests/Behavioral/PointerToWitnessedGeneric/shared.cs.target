namespace go;

using fmt = fmt_package;
using lib = PointerToWitnessedGeneric.lib_package;
using PointerToWitnessedGeneric;

partial class main_package {

partial struct leaf /*num:nint*/;

internal static nint Size(this leaf l) { return (nint)l; }

internal static @string kind(any v) {
    switch (v.type()) {
    case ж<lib.Store<ж<num>, ж<lib.Equal<ж<num>, lib.ItemΔshapeDyn<ж<num>, ж<num>>>>, lib.ComparatorΔshapeDyn<ж<lib.Equal<ж<num>, lib.ItemΔshapeDyn<ж<num>, ж<num>>>>, ж<num>>>>: {
        return "store of *num";
    }
    case ж<lib.Store<ж<lib.Word>, ж<lib.Equal<ж<lib.Word>, lib.WordжItemΔshape>>, lib.ComparatorΔshapeDyn<ж<lib.Equal<ж<lib.Word>, lib.WordжItemΔshape>>, ж<lib.Word>>>>: {
        return "store of *Word";
    }}

    return "another type";
}

internal static void shared() {
    fmt.Println(kind(lib.Made()), "/", kind(lib.Generic<ж<num>, lib.ItemΔshapeDyn<ж<num>, ж<num>>>(Ꮡ(new num(1)))), "/", kind(lib.Generic<ж<lib.Word>, lib.WordжItemΔshape>(Ꮡ(new lib.Word(S: "w")))));

    var s = lib.Made()._<ж<lib.Store<ж<lib.Word>, ж<lib.Equal<ж<lib.Word>, lib.WordжItemΔshape>>, lib.ComparatorΔshapeDyn<ж<lib.Equal<ж<lib.Word>, lib.WordжItemΔshape>>, ж<lib.Word>>>>>();
    s.Put(Ꮡ(new lib.Word(S: "x")));
    fmt.Println(s.Comparator().Calls);

    var o = lib.NewOuter<ж<num>, lib.ItemΔshapeDyn<ж<num>, ж<num>>>();
    o.Store.Put(Ꮡ(new num(7)));
    var (_, there) = o.Store.Put(Ꮡ(new num(7)));
    ж<lib.Store<ж<num>, ж<lib.Equal<ж<num>, lib.ItemΔshapeDyn<ж<num>, ж<num>>>>, lib.ComparatorΔshapeDyn<ж<lib.Equal<ж<num>, lib.ItemΔshapeDyn<ж<num>, ж<num>>>>, ж<num>>>> same = o.Store;
    var evalᴛ1 = same.Comparator();
    fmt.Println(there, o.Own.Calls, evalᴛ1 == o.ᏑOwn);

    var x = Ꮡ(new lib.Box<leaf, lib.SizerΔshapeDyn<leaf>>(In: 2));
    var y = Ꮡ(new lib.Box<ж<lib.Box<leaf, lib.SizerΔshapeDyn<leaf>>>, lib.SizerΔshapeDyn<ж<lib.Box<leaf, lib.SizerΔshapeDyn<leaf>>>>>(In: x));
    var z = Ꮡ(new lib.Box<ж<lib.Box<ж<lib.Box<leaf, lib.SizerΔshapeDyn<leaf>>>, lib.SizerΔshapeDyn<ж<lib.Box<leaf, lib.SizerΔshapeDyn<leaf>>>>>>, lib.SizerΔshapeDyn<ж<lib.Box<ж<lib.Box<leaf, lib.SizerΔshapeDyn<leaf>>>, lib.SizerΔshapeDyn<ж<lib.Box<leaf, lib.SizerΔshapeDyn<leaf>>>>>>>>(In: y));
    var n = new lib.Nest<leaf, lib.SizerΔshapeDyn<leaf>>(H: y.Value);
    n.H.In.In = 40;
    fmt.Println(x.Size(), y.Size(), z.Size(), n.H.Size());
    fmt.Printf("%T\n%T\n"u8, z.OrTypedNil(), lib.Made());
}

} // end main_package
