namespace go;

using fmt = fmt_package;
using os = os_package;

partial class main_package {

internal const nint infoLog = iota;
internal const nint warningLog = 1;
internal const nint errorLog = 2;
internal const nint fatalLog = 3;

internal static slice<@string> severityName = new golib.SparseArray<@string>{
    [(int)infoLog] = "INFO",
    [(int)warningLog] = "WARNING",
    [(int)errorLog] = "ERROR",
    [(int)fatalLog] = "FATAL"
}.slice();

internal const int64 k64 = 1;
internal const nuint kU = 2;
internal const uint32 kU32 = 3;
internal const uint64 kU64 = 4;
internal static uintptr kPtr => 5;
internal const int32 kI32 = 6;
internal static UntypedInt kUnt => 7;

[GoLazy] partial class lazyᴛbasicKinds { internal static array<@string> basicKinds = new golib.SparseArray<@string>{[(int)k64] = "int64", [(int)kU] = "uint", [(int)kU32] = "uint32", [(int)kU64] = "uint64", [(int)kPtr] = "uintptr", [kI32] = "int32", [kUnt] = "untyped", [0] = "zero"}.array(); }

internal static slice<@string> composite = new golib.SparseArray<@string>{[(int)(errorLog + 1)] = "past error", [(int)infoLog] = "info"}.slice();

internal static array<nint> lenSource = new(3);

[GoLazy] partial class lazyᴛshapedKeys { internal static slice<@string> shapedKeys = new golib.SparseArray<@string>{[(int)((nint)9)] = "conv", [(int)(len(lenSource) + 10)] = "builtin", [(int)os.O_RDWR] = "pkg", [(int)(warningLog + 3)] = "paren"}.slice(); }

internal static void typedKeysArm() {
    fmt.Println(severityName, len(severityName));
    fmt.Println(basicKinds, len(basicKinds));
    fmt.Println(composite, len(composite), composite[fatalLog]);
    foreach (var (i, name) in range(shapedKeys)) {
        if (name != ""u8) {
            fmt.Print(i, "=", name, " ");
        }
    }
    fmt.Println(len(shapedKeys));
}

} // end main_package
