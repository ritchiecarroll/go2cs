namespace go.PackageVarPanicImportInit;

using fmt = fmt_package;

partial class lib_package {

public static readonly ж<slice<nint>> ᏑTable = new StaticBox<slice<nint>>(build());
public static ref slice<nint> Table => ref ((StaticBox<slice<nint>>)ᏑTable).ValueSlot;

internal static slice<nint> build() {
    fmt.Println("lib build start");
    throw panic("lib: bad table");
}

[GoInit] internal static void init() { fmt.Println("init lib must not run"); }

} // end lib_package
