namespace go.PackageVarInitOrderPackages;

using fmt = fmt_package;
using @base = go.PackageVarInitOrderPackages.base_package;
using go.PackageVarInitOrderPackages;

partial class mid_package {

public static readonly ж<nint> ᏑSum = new StaticBox<nint>(@base.Trace("mid.Sum", @base.First + @base.Second + @base.Third));
public static ref nint Sum => ref ((StaticBox<nint>)ᏑSum).ValueSlot;

[GoInit] internal static void init() { fmt.Println("init mid", Sum); }

} // end mid_package
