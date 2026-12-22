namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using lib = PromotedForeignDepth.lib_package;
using PromotedForeignDepth;

partial class main_package {

partial struct besideTie {
    /*embed*/ public PromotedForeignDepth.lib_package.Holder Holder;
    /*embed*/ public PromotedForeignDepth.lib_package.DefinedTie DefinedTie;
}
partial struct besideAgain {
    /*embed*/ public PromotedForeignDepth.lib_package.DefinedTieAgain DefinedTieAgain;
    /*embed*/ public PromotedForeignDepth.lib_package.Holder Holder;
}
partial struct besideIface {
    /*embed*/ public PromotedForeignDepth.lib_package.Holder Holder;
    /*embed*/ public PromotedForeignDepth.lib_package.DefinedIfaceTie DefinedIfaceTie;
}
partial struct besidePointers {
    /*embed*/ public PromotedForeignDepth.lib_package.Holder Holder;
    /*embed*/ public PromotedForeignDepth.lib_package.DefinedPointers DefinedPointers;
}
partial struct besideGeneric {
    /*embed*/ public PromotedForeignDepth.lib_package.Holder Holder;
    /*embed*/ public ж<PromotedForeignDepth.lib_package.DefinedGeneric> DefinedGeneric;
}

partial struct besideMethod {
    /*embed*/ public PromotedForeignDepth.lib_package.Holder Holder;
    /*embed*/ public PromotedForeignDepth.lib_package.DefinedMethod DefinedMethod;
}

partial struct besideOne {
    /*embed*/ public PromotedForeignDepth.lib_package.Holder Holder;
    /*embed*/ public PromotedForeignDepth.lib_package.DefinedOne DefinedOne;
}

partial struct below {
    /*embed*/ public PromotedForeignDepth.lib_package.Holder Holder;
}
partial struct hidden {
    /*embed*/ internal below below;
    /*embed*/ public PromotedForeignDepth.lib_package.DefinedTie DefinedTie;
}

partial struct under {
    /*embed*/ public PromotedForeignDepth.lib_package.DefinedTie DefinedTie;
}
partial struct shallower {
    /*embed*/ public PromotedForeignDepth.lib_package.Other Other;
    /*embed*/ internal under under;
}

partial struct own {
    internal nint n;
}

internal static @string Decode(this own _) { return "own"; }
internal static @string secret(this own _) { return "own secret"; }

partial struct mine {
    internal nint n;
}

internal static @string Decode(this mine _) { return "mine"; }
internal static @string secret(this mine _) { return "mine secret"; }

partial struct both {
    /*embed*/ internal own own;
    /*embed*/ internal mine mine;
}
partial struct definedBoth /*both*/;
partial struct definedLib /*global::go.PromotedForeignDepth.lib_package.Twin*/;

// Go method set entry for 'definedLib.Only()', which Twin promotes from an embedded field; definedLib is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Only(this definedLib recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<definedLib, lib.Twin>(ref recvᴛ).Other.Only();
partial struct holdsOwn {
    /*embed*/ internal own own;
}

partial struct localTie {
    /*embed*/ internal holdsOwn holdsOwn;
    /*embed*/ internal definedBoth definedBoth;
}
partial struct localLib {
    /*embed*/ public PromotedForeignDepth.lib_package.Holder Holder;
    /*embed*/ internal definedLib definedLib;
}
partial struct definedOwn /*holdsOwn*/;

// Go method set entry for 'definedOwn.Decode()', which holdsOwn promotes from an embedded field; definedOwn is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Decode(this definedOwn recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<definedOwn, holdsOwn>(ref recvᴛ).own.Decode();

// Go method set entry for 'definedOwn.secret()', which holdsOwn promotes from an embedded field; definedOwn is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string secret(this definedOwn recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<definedOwn, holdsOwn>(ref recvᴛ).own.secret();
partial struct localOne {
    /*embed*/ internal holdsOwn holdsOwn;
    /*embed*/ internal definedOwn definedOwn;
}
partial struct onlyOwn {
    /*embed*/ internal definedOwn definedOwn;
}

partial struct fieldTie {
    /*embed*/ public PromotedForeignDepth.lib_package.DefinedFields DefinedFields;
    /*embed*/ internal own own;
}
partial struct hiddenFieldTie {
    /*embed*/ public PromotedForeignDepth.lib_package.DefinedHidden DefinedHidden;
    /*embed*/ internal own own;
}
partial struct fieldTieBelow {
    /*embed*/ public PromotedForeignDepth.lib_package.DefinedBelow DefinedBelow;
    /*embed*/ internal holdsOwn holdsOwn;
}
partial struct fieldHides {
    /*embed*/ public PromotedForeignDepth.lib_package.DefinedFields DefinedFields;
    /*embed*/ internal holdsOwn holdsOwn;
}

partial struct methodWins {
    /*embed*/ public PromotedForeignDepth.lib_package.DefinedBelow DefinedBelow;
    /*embed*/ internal own own;
}

partial interface keeper {
    @string secret();
}

internal partial interface tied_type /*dyn*/ {
    @string Only();
}

internal static partial void tied(@string name, any v) {
    var (d, ok) = v._<lib.Decoder>(ᐧ);
    var (o, only) = v._<tied_type>(ᐧ);
    var (_, keeps) = v._<keeper>(ᐧ);
    fmt.Print(name, " ", ok, " ", only, " ", keeps, " ", reflect.TypeOf(v).NumMethod());
    if (ok) {
        fmt.Print(" ", d.Decode());
    }
    if (only) {
        fmt.Print(" ", o.Only());
    }
    fmt.Println();
}

internal partial struct definedTies_definedHere /*both*/;

internal partial struct definedTies_here /*dyn*/ {
    /*embed*/ internal holdsOwn holdsOwn;
    /*embed*/ internal definedTies_definedHere definedHere;
}

internal static void definedTies() {
    tied("DefinedTie", new lib.DefinedTie());
    tied("DefinedTieAgain", Ꮡ(new lib.DefinedTieAgain()));
    tied("DefinedIfaceTie", new lib.DefinedIfaceTie());
    tied("DefinedMethod", new lib.DefinedMethod());
    tied("besideTie", new besideTie());
    tied("&besideTie", Ꮡ(new besideTie()));
    tied("besideAgain", new besideAgain());
    tied("besideIface", new besideIface());
    tied("besidePointers", new besidePointers());
    tied("besideGeneric", new besideGeneric());
    tied("besideMethod", new besideMethod());
    tied("besideOne", new besideOne());
    tied("&besideOne", Ꮡ(new besideOne()));
    tied("hidden", new hidden());
    tied("shallower", new shallower());
    tied("definedBoth", new definedBoth(new both()));
    tied("definedLib", new definedLib(new lib.Twin()));
    tied("localTie", new localTie());
    tied("localLib", new localLib());
    tied("localOne", new localOne());
    tied("onlyOwn", new onlyOwn());

    tied("fieldTie", new fieldTie());
    tied("&fieldTie", Ꮡ(new fieldTie()));
    tied("hiddenFieldTie", new hiddenFieldTie());
    tied("fieldTieBelow", new fieldTieBelow());
    tied("fieldHides", new fieldHides());
    tied("methodWins", new methodWins());
    fmt.Println(new fieldTie().DefinedFields.Decode, new fieldHides(DefinedFields: new lib.DefinedFields(new lib.Named(Decode: 5))).Decode);
    tied("here", new definedTies_here());
}

} // end main_package
