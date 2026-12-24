namespace go.DynamicInterfaceKeywordMethod;

using lib = go.DynamicInterfaceKeywordMethod.lib_package;
using go.DynamicInterfaceKeywordMethod;

partial class far_package {

partial struct Far {
    /*embed*/ public ж<go.DynamicInterfaceKeywordMethod.lib_package.Holds> Holds;
}

partial struct FarValue {
    /*embed*/ public go.DynamicInterfaceKeywordMethod.lib_package.Holds Holds;
}

partial struct FarNamed {
    /*embed*/ public ж<go.DynamicInterfaceKeywordMethod.lib_package.Named> Named;
}

partial struct Farther {
    /*embed*/ public ж<Far> Far;
}

partial struct FarDefined /*Far*/;

// Go method set entry for 'FarDefined.Name()', which Far promotes from an embedded field; FarDefined is defined over it.
internal static @string Name⁔(/*this*/ FarDefined recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<FarDefined, Far>(ref recvᴛ).Holds.Value.Gate.Name();

// Go method set entry for 'FarDefined.lock()', which Far promotes from an embedded field; FarDefined is defined over it.
internal static @string lock⁔(/*this*/ FarDefined recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<FarDefined, Far>(ref recvᴛ).Holds.Value.Gate.@lock();

} // end far_package
