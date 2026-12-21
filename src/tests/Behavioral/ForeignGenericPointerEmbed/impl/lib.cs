namespace go.ForeignGenericPointerEmbed;

partial class impl_package {

partial struct Box<T> {
    public T V;
}

internal static ж<Box<T>> Self⁔<T>(/*this*/ ж<Box<T>> Ꮡb) { return Ꮡb; }

internal static T Get⁔<T>(/*this*/ ref Box<T> b) { return b.V.ΔCopy(); }

partial struct Holder {
    /*embed*/ public ж<Box<ж<nint>>> Box;
}

public static Holder NewHolder(ж<nint> p) { return new Holder(Ꮡ(new Box<ж<nint>>(V: p))); }

} // end impl_package
