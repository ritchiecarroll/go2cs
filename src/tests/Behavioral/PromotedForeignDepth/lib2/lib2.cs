namespace go.PromotedForeignDepth;

using lib = go.PromotedForeignDepth.lib_package;
using go.PromotedForeignDepth;

partial class lib2_package {

partial struct z0 {
    internal @string s;
}

internal static @string Decode⁔(/*this*/ z0 _) { return "z"; }

partial struct z1 {
    /*embed*/ internal z0 z0;
}
partial struct z2 {
    /*embed*/ internal z1 z1;
}
partial struct z3 {
    /*embed*/ internal z2 z2;
}

partial struct Z {
    /*embed*/ internal z3 z3;
}

partial struct Mid {
    /*embed*/ public go.PromotedForeignDepth.lib_package.Direct Direct;
}
partial struct MidFar {
    /*embed*/ public go.PromotedForeignDepth.lib_package.Far Far;
}
partial struct MidP {
    /*embed*/ public go.PromotedForeignDepth.lib_package.PNear PNear;
}

partial struct Over {
    /*embed*/ public go.PromotedForeignDepth.lib_package.HiddenTie HiddenTie;
}
partial struct Mixed {
    /*embed*/ public go.PromotedForeignDepth.lib_package.Direct Direct;
    /*embed*/ internal z0 z0;
}

} // end lib2_package
