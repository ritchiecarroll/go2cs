namespace go.WitnessEveryParameter;

using fmt = fmt_package;
using lib = go.WitnessEveryParameter.library.lib_package;
using go.WitnessEveryParameter.library;

partial class library_package {

partial struct item {
    internal @string n;
}

internal static @string Name⁔(/*this*/ ref item i) { return "item "u8 + i.n; }

public static void Run() {
    ref var b = ref heap<lib.Box<item, lib.Box_PΔshapeDyn<ж<item>, item>>>(lib.New<item, lib.Box_PΔshapeDyn<ж<item>, item>>(new item("a")), out var Ꮡb);
    fmt.Println(b.Do(), b.Twice(), Ꮡb.Get().Name());
}

} // end library_package
