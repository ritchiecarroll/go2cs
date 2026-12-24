namespace go;

using fmt = fmt_package;
using lib = SealedMarkerGenericPointer.lib_package;
using SealedMarkerGenericPointer;

partial class main_package {

partial struct value<E> {
    /*embed*/ public SealedMarkerGenericPointer.lib_package.T T;
}

partial struct pointer<E> {
    /*embed*/ public ж<SealedMarkerGenericPointer.lib_package.Q> Q;
}

partial struct inside<E> {
    /*embed*/ public SealedMarkerGenericPointer.lib_package.Q Q;
    public E V;
}

partial struct two<K, V> {
    /*embed*/ public SealedMarkerGenericPointer.lib_package.T T;
    public map<K, V> M;
}

partial struct below<E> {
    /*embed*/ internal value<E> value;
}

partial struct plain {
    /*embed*/ public SealedMarkerGenericPointer.lib_package.T T;
}

partial struct never<E> {
    /*embed*/ public SealedMarkerGenericPointer.lib_package.Never Never;
}

partial struct own<E> {
    public E V;
}

internal static void @sealed<E>(this ref own<E> _) { }

internal static void main() {
    var q = Ꮡ(new lib.Q(C: 3));
    fmt.Println(lib.IsSealed(Ꮡ(new value<nint>())), lib.IsSealed(new value<nint>()));
    fmt.Println(lib.IsSealed(Ꮡ(new pointer<nint>(q))), lib.IsSealed(new pointer<nint>(q)));
    fmt.Println(lib.IsSealed(Ꮡ(new inside<@string>())), lib.IsSealed(new inside<@string>()));
    fmt.Println(lib.IsSealed(Ꮡ(new two<@string, nint>())), lib.IsSealed(new two<@string, nint>()));
    fmt.Println(lib.IsSealed(Ꮡ(new below<bool>())), lib.IsSealed(new below<bool>()));
    fmt.Println(lib.IsSealed(Ꮡ(new plain())), lib.IsSealed(new plain()));
    fmt.Println(lib.IsSealed(Ꮡ(new never<nint>())), lib.IsSealed(new never<nint>()), lib.IsSealed(Ꮡ(new own<nint>())), lib.IsSealed(@new<nint>()));

    var @in = Ꮡ(new inside<@string>(Q: new lib.Q(C: 4), V: "v"));
    fmt.Println(lib.Kind(Ꮡ(new value<nint>())), lib.Kind(Ꮡ(new pointer<nint>(q))), lib.Kind(@in.OrTypedNil()), lib.Kind(@in.Value), lib.Kind(Ꮡ(new never<nint>())));
    @in.C = 5;
    fmt.Println(lib.Kind(@in.OrTypedNil()), lib.Same(@in.OrTypedNil(), @in.OrTypedNil()), lib.Same(@in.OrTypedNil(), Ꮡ(new inside<@string>(Q: new lib.Q(C: 5), V: "v"))));
}

} // end main_package
