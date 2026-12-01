namespace go.PackageVarGoroutineForeignStart;

using runner = go.PackageVarGoroutineForeignStart.runner_package;
using go.PackageVarGoroutineForeignStart;

partial class helperstart_package {

internal static nint @base = 3;

public static readonly ж<nint> ᏑDoubled = new StaticBox<nint>(runner.Run([GoFunc("init.func1")] () => @base * 2));
public static ref nint Doubled => ref ((StaticBox<nint>)ᏑDoubled).ValueSlot;

} // end helperstart_package
