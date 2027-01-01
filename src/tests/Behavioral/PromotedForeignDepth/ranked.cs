namespace go;

using lib = PromotedForeignDepth.lib_package;
using fmt = fmt_package;
using PromotedForeignDepth;

partial class main_package {

partial struct caseBelow {
    /*embed*/ public PromotedForeignDepth.lib_package.Case Case;
}

partial struct caseBelowPointer {
    /*embed*/ public ж<PromotedForeignDepth.lib_package.Case> Case;
}

partial struct stamped {
    /*embed*/ internal caseBelow caseBelow;
    /*embed*/ public PromotedForeignDepth.lib_package.Case Case;
    /*embed*/ public PromotedForeignDepth.lib_package.Stamp Stamp;
}

partial struct stampedPointer {
    /*embed*/ internal ж<caseBelowPointer> caseBelowPointer;
    /*embed*/ public PromotedForeignDepth.lib_package.Case Case;
    /*embed*/ public PromotedForeignDepth.lib_package.Stamp Stamp;
}

partial struct waxed {
    /*embed*/ internal caseBelow caseBelow;
    /*embed*/ public PromotedForeignDepth.lib_package.Case Case;
    /*embed*/ public ж<PromotedForeignDepth.lib_package.Wax> Wax;
}

partial struct twoCases {
    /*embed*/ internal caseBelow caseBelow;
    /*embed*/ public PromotedForeignDepth.lib_package.Case Case;
}

// Go method set entry for the promoted 'Sealed.Open()' - selected through an interface embedded
// below a struct embed of twoCases; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static @string Open(this twoCases recvᴛ) => recvᴛ.Sealed.Open();

// Go method set entry for the promoted 'Sealed.seal()' - selected through an interface embedded
// below a struct embed of twoCases; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] [global::go.golib.GoPromotedFrom(typeof(global::go.PromotedForeignDepth.lib_package.Sealed))] internal static @string seal(this twoCases recvᴛ) => recvᴛ.Sealed.seal();

internal static partial void recorded() {
    var near = new lib.Case(Box: new lib.Box(Sealed: new lib.Stamp()), Label: "near");
    ref var s = ref heap<stamped>(new stamped(Case: near, Stamp: new lib.Stamp(N: 1)), out var Ꮡs);
    ref var p = ref heap<stampedPointer>(new stampedPointer(Case: near), out var Ꮡp);
    ref var w = ref heap<waxed>(new waxed(Case: near, Wax: Ꮡ(new lib.Wax(N: 2))), out var Ꮡw);
    ref var t = ref heap<twoCases>(new twoCases(caseBelow: new caseBelow(new lib.Case(Box: new lib.Box(Sealed: new lib.WaxжSealed(Ꮡ(new lib.Wax()))))), Case: near), out var Ꮡt);

    fmt.Println("ranked:", lib.SealOf(s), "|", lib.SealOf(new stampedжSealed(Ꮡs)), "|", lib.SealOf(p), "|", lib.SealOf(new stampedPointerжSealed(Ꮡp)));
    var evalᴛ1 = lib.SealOf(w);
    var evalᴛ2 = lib.SealOf(new waxedжSealed(Ꮡw));
    var evalᴛ3 = lib.SealOf(t);
    var evalᴛ4 = lib.SealOf(new twoCasesжSealed(Ꮡt));
    fmt.Println(evalᴛ1, "|", evalᴛ2, "|", w.N, "|", evalᴛ3, "|", evalᴛ4);
    fmt.Println(lib.SealIn(s), "|", lib.SealIn(Ꮡp), "|", lib.SealIn(w), "|", lib.SealIn(t), "|", lib.SealAs(s), "|", lib.SealAs<waxedжSealedᴾ>(Ꮡw));
    var evalᴛ5 = s.Stamp.Open();
    var evalᴛ6 = t.Open();
    fmt.Println(s.Label, evalᴛ5, evalᴛ6);
}

} // end main_package
