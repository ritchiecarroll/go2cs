namespace go;

partial class main_package {

partial struct Data /*data*/;

// Go method set entry for 'Data.bump()', which data promotes from an embedded field; Data is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void bump(this Data recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Data, data>(ref recvᴛ).tally.Value.bump();

// Go method set entry for 'Data.count()', which data promotes from an embedded field; Data is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint count(this ж<Data> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<Data, data>().of(data.Ꮡbits).count();

// Go method set entry for 'Data.first()', which data promotes from an embedded field; Data is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static uint64 first(this Data recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Data, data>(ref recvᴛ).bits.first();

// Go method set entry for 'Data.set()', which data promotes from an embedded field; Data is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void set(this ref Data recvᴛ, nuint i) => global::System.Runtime.CompilerServices.Unsafe.As<Data, data>(ref recvᴛ).bits.set(i);

public static void Set(this ж<Data> Ꮡd, nuint i) { (Ꮡd.Reinterpret<Data, data>()).set(i); }

} // end main_package
