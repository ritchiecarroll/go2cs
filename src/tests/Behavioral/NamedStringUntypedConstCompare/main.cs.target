namespace go;

using fmt = fmt_package;
using strconst = NamedStringUntypedConstCompare.strconst_package;
using NamedStringUntypedConstCompare;

partial class main_package {

partial struct Mode /*@string*/;

internal static readonly @string local = "local"u8;

public static bool IsBridge(this Mode m) { return m == ((Mode)strconst.Bridge); }

public static bool IsHost(this Mode m) { return ((Mode)strconst.Host) == m; }

public static bool IsLocal(this Mode m) { return m == ((Mode)local); }

public static bool NotBridge(this Mode m) { return m != ((Mode)strconst.Bridge); }

public static bool BeforeHost(this Mode m) { return m < ((Mode)strconst.Host); }

public static bool IsNone(this Mode m) { return ((@string)m) == strconst.None; }

public static @string Kind(this Mode m) {
    switch (ᐧ) {
    case {} when m == ((Mode)strconst.Bridge): {
        return "bridge";
    }
    case {} when m == ((Mode)local) || m == ((Mode)strconst.Host): {
        return "local or host";
    }}

    return "other";
}

internal static readonly @string bridgeX = "bridgex";

public static bool IsBridgeX(this Mode m) { return m == ((Mode)(strconst.Bridge + "x")) && m == ((Mode)bridgeX); }

public static bool NotBH(this Mode m) { return ((Mode)(strconst.Bridge + strconst.Host)) != m; }

internal static void main() {
    foreach (var (_, mΔ1) in range(slice<Mode>([(@string)"bridge", (@string)"host", (@string)"local", (@string)"none", (@string)"nat", (@string)"bridgex"]))) {
        fmt.Println(mΔ1, mΔ1.IsBridge(), mΔ1.IsHost(), mΔ1.IsLocal(), mΔ1.NotBridge(), mΔ1.BeforeHost(), mΔ1.IsNone(), mΔ1.Kind(), mΔ1.IsBridgeX(), mΔ1.NotBH());
    }

    Mode m = strconst.Bridge;
    fmt.Println(m, m == ((Mode)strconst.Bridge), m != ((Mode)(strconst.Host)));
}

} // end main_package
