namespace go.ForeignUnexportedPromotion;

using lib = go.ForeignUnexportedPromotion.lib_package;
using go.ForeignUnexportedPromotion;

partial class mid_package {

partial struct Option {
    /*embed*/ public go.ForeignUnexportedPromotion.lib_package.NamedOption NamedOption;
    public nint Level;
}

partial struct Counted {
    /*embed*/ public ж<go.ForeignUnexportedPromotion.lib_package.CountingOption> CountingOption;
}

partial struct Deep {
    /*embed*/ public Option Option;
}

} // end mid_package
