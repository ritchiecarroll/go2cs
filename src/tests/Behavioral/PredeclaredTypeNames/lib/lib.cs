global using Δbyte = go.PredeclaredTypeNames.lib_package.Δint64;

namespace go.PredeclaredTypeNames;

partial class lib_package {

public partial interface Δerror {
    nint Fail();
}
public partial struct Δstring /*[]uint8*/;
public partial struct Δint64 {
    public nint N;
}
public partial struct Δfloat64<T> {
    public T V;
}

partial struct Bad {
    /*embed*/ internal Δint64 int64;
}

internal static nint Fail⁔(/*this*/ Bad b) { return b.N; }

internal static uint8 Name⁔(/*this*/ Δint64 i) { return (uint8)'n'; }
internal static T Get⁔<T>(/*this*/ Δfloat64<T> f) { return f.V.ΔCopy(); }

public static Δerror New(nint n) { return new Bad(new Δint64(n)); }
public static Δstring Text(slice<uint8> s) { return (Δstring)s; }
public static (slice<Δerror>, map<nint, Δstring>, ж<Δint64>) Many() {
    return (slice<Δerror>([New(1)]), new map<nint, Δstring>{[1] = ((Δstring)slice<uint8>((@string)"abc"u8))}, Ꮡ(new Δint64(5)));
}
public static Δfloat64<nint> Gen() { return new Δfloat64<nint>(4); }
public static partial Δerror Do(Func<Δstring, Δerror> f) { return f((Δstring)slice<uint8>((@string)"do"u8)); }
public static Δbyte Byte() { return new Δbyte(6); }

partial struct Holder {
    public Δerror E;
    public Δstring S;
    public Δfloat64<Δstring> F;
    /*embed*/ internal Δint64 int64;
}

public static Δerror Zero;

} // end lib_package
