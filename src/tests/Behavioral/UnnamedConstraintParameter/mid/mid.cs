namespace go.UnnamedConstraintParameter;

using @base = go.UnnamedConstraintParameter.base_package;
using go.UnnamedConstraintParameter;

partial class mid_package {

partial struct Far<E> {
    /*embed*/ public go.UnnamedConstraintParameter.base_package.Tag Tag;
    public E ΔE;
}
partial struct FarG<E> {
    /*embed*/ public go.UnnamedConstraintParameter.base_package.G<E> G;
}
partial struct FarN<E> {
    /*embed*/ public go.UnnamedConstraintParameter.base_package.Namer Namer;
    public E ΔE;
}

partial struct FarHid<E> {
    /*embed*/ public go.UnnamedConstraintParameter.base_package.Hid Hid;
    public E ΔE;
}

// Go method set entry for the promoted 'Hid.Name()'
internal static @string Name⁔<E>(/*this*/ FarHid<E> recvᴛ) => recvᴛ.Hid.Name();
partial struct FarLow<E> {
    /*embed*/ public go.UnnamedConstraintParameter.base_package.Low Low;
    public E ΔE;
}
partial struct FarFar<E> {
    /*embed*/ public FarHid<E> FarHid;
}

// Go method set entry for the promoted 'FarHid.Name()'
internal static @string Name⁔<E>(/*this*/ FarFar<E> recvᴛ) => recvᴛ.FarHid.Name();

} // end mid_package
