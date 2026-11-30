namespace go.PackageVarInitOrderPackages;

using fmt = fmt_package;

partial class base_package {

public static readonly ж<nint> ᏑSecond = new StaticBox<nint>(Trace("base.Second", 10));
public static ref nint Second => ref ((StaticBox<nint>)ᏑSecond).ValueSlot;

public static readonly ж<nint> ᏑThird = new StaticBox<nint>(Trace("base.Third", 30));
public static ref nint Third => ref ((StaticBox<nint>)ᏑThird).ValueSlot;

[GoInit] internal static void initΔ1() { fmt.Println("init base b.go"); }

} // end base_package
