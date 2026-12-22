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

partial struct Third {
    /*embed*/ public go.PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public go.PromotedForeignDepth.lib_package.Direct Direct;
}
partial struct ThirdPointer {
    /*embed*/ public go.PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public ж<go.PromotedForeignDepth.lib_package.Direct> Direct;
}
partial struct ThirdFarPointer {
    /*embed*/ public ж<go.PromotedForeignDepth.lib_package.Far> Far;
    /*embed*/ public go.PromotedForeignDepth.lib_package.Direct Direct;
}
partial struct ThirdMethod {
    /*embed*/ public go.PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public go.PromotedForeignDepth.lib_package.PNear PNear;
}
partial struct ThirdBox {
    /*embed*/ public go.PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public go.PromotedForeignDepth.lib_package.BNear BNear;
}
partial struct ThirdInterface {
    /*embed*/ public go.PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public go.PromotedForeignDepth.lib_package.Decoder Decoder;
}
partial struct own {
    /*embed*/ public go.PromotedForeignDepth.lib_package.Direct Direct;
}
partial struct ThirdHidden {
    /*embed*/ public go.PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ internal own own;
}
partial struct ThirdFurther {
    /*embed*/ public Third Third;
}
partial struct ThirdDefined /*Third*/;

// Go method set entry for 'ThirdDefined.Decode()', which Third promotes from an embedded field; ThirdDefined is defined over it.
internal static @string Decode⁔(/*this*/ ThirdDefined recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<ThirdDefined, Third>(ref recvᴛ).Direct.Decode();
partial struct ThirdGeneric<T> {
    /*embed*/ public go.PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public go.PromotedForeignDepth.lib_package.Direct Direct;
    public T V;
}

} // end lib2_package
