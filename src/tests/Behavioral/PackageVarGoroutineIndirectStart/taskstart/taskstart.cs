namespace go.PackageVarGoroutineIndirectStart;

using runner = go.PackageVarGoroutineIndirectStart.runner_package;
using go.PackageVarGoroutineIndirectStart;

partial class taskstart_package {

internal static nint @base = 3;

internal static nint two() { return @base * 2; }

public static readonly ж<nint> ᏑAnswer = new StaticBox<nint>(default(nint));
public static ref nint Answer => ref ((StaticBox<nint>)ᏑAnswer).ValueSlot;
internal static void initᴛAnswer() { Answer = runner.RunTask(new runner.Task(F: two)); }

} // end taskstart_package
