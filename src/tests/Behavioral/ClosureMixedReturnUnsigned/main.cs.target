namespace go;

using fmt = fmt_package;

partial class main_package {

internal static partial void run() {
    var pcs = slice<uintptr>([10, 20, 30]);
    var pcsʗ1 = pcs;
    [GoFunc("run.func1")] uintptr casePC(nint casi) {
        if (pcsʗ1 == nil) {
            return (uintptr)(0);
        }
        return pcsʗ1[casi];
    }
    fmt.Println(casePC(0), casePC(2));

    var vals = slice<uint64>([100, 200]);
    var valsʗ1 = vals;
    [GoFunc("run.func2")] uint64 getU64(nint i) {
        if (i < 0) {
            return (uint64)(0);
        }
        return valsʗ1[i];
    }
    fmt.Println(getU64(1), getU64(-1));

    var tab = slice<uint32>([7, 8, 9]);
    var tabʗ1 = tab;
    [GoFunc("run.func3")] uint32 getU32(nint i) {
        if (i >= len(tabʗ1)) {
            return (uint32)(0);
        }
        return tabʗ1[i];
    }
    fmt.Println(getU32(2), getU32(5));

    var sizes = slice<nuint>([4, 16, 64]);
    var sizesʗ1 = sizes;
    [GoFunc("run.func4")] nuint getU(nint i) {
        if (i < 0) {
            return (nuint)(0);
        }
        return sizesʗ1[i];
    }
    fmt.Println(getU(0), getU(-1));

    [GoFunc("run.func5")] nint pick(bool b) {
        if (b) {
            return -1;
        }
        return 42;
    }
    fmt.Println(pick(true), pick(false));
}

internal static partial void main() {
    run();
}

} // end main_package
