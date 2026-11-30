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

internal static void main() {
    foreach (var (_, mΔ1) in range(slice<Mode>([(@string)"bridge", (@string)"host", (@string)"local", (@string)"none", (@string)"nat"]))) {
        fmt.Println(mΔ1, mΔ1.IsBridge(), mΔ1.IsHost(), mΔ1.IsLocal(), mΔ1.NotBridge(), mΔ1.BeforeHost(), mΔ1.IsNone());
    }

    Mode m = strconst.Bridge;
    fmt.Println(m, m == ((Mode)strconst.Bridge), m != ((Mode)(strconst.Host)));
}

} // end main_package
