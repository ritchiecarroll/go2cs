namespace go.PackageVarInitOrderPackages;

using fmt = fmt_package;

partial class base_package {

public static readonly ж<nint> ᏑSecond = new StaticBox<nint>(Trace("base.Second", 10));
public static ref nint Second => ref ((StaticBox<nint>)ᏑSecond).ValueSlot;

public static readonly ж<nint> ᏑThird = new StaticBox<nint>(default(nint));
public static ref nint Third => ref ((StaticBox<nint>)ᏑThird).ValueSlot;
internal static void initᴛThird() { Third = Trace("base.Third", 30); }

internal static void initΔ1() { fmt.Println("init base b.go"); }

} // end base_package
