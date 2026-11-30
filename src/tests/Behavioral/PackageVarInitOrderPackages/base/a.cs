namespace go.PackageVarInitOrderPackages;

using fmt = fmt_package;

partial class base_package {

public static readonly ж<nint> ᏑFirst = new StaticBox<nint>(default(nint));
public static ref nint First => ref ((StaticBox<nint>)ᏑFirst).ValueSlot;
internal static void initᴛFirst() { First = Trace("base.First", Second + 1); }

public static nint Trace(@string name, nint v) {
    fmt.Println("init var", name, v);
    return v;
}

[GoInit] internal static void init() { fmt.Println("init base a.go"); }

} // end base_package
