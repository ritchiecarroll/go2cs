namespace go.ForeignConstraintProxy;

using elem = go.ForeignConstraintProxy.elem_package;
using lib = go.ForeignConstraintProxy.lib_package;
using go.ForeignConstraintProxy;

partial class b1_package {

public static lib.Ord2<ж<elem.Node>, lib.LesserΔshapeDyn<ж<elem.Node>, ж<elem.Node>>> Make(nint k) { return new lib.Ord2<ж<elem.Node>, lib.LesserΔshapeDyn<ж<elem.Node>, ж<elem.Node>>>(V: Ꮡ(new elem.Node(K: k))); }

public static lib.Ord<ж<elem.Node>, lib.Ord_TΔshapeDyn<ж<elem.Node>, ж<elem.Node>>> MakeInline(nint k) { return new lib.Ord<ж<elem.Node>, lib.Ord_TΔshapeDyn<ж<elem.Node>, ж<elem.Node>>>(V: Ꮡ(new elem.Node(K: k))); }

public static lib.Make2<lib.жLesser<elem.Node>> Maker(nint k) {
    return new lib.Make2<lib.жLesser<elem.Node>>(New: [GoFunc("Maker.func1")] () => Ꮡ(new elem.Node(K: k)));
}

public static lib.Make<lib.жMake_T<elem.Node>> MakerInline(nint k) {
    return new lib.Make<lib.жMake_T<elem.Node>>(New: [GoFunc("MakerInline.func1")] () => Ꮡ(new elem.Node(K: k)));
}

} // end b1_package
