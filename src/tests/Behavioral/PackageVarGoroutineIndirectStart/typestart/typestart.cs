namespace go.PackageVarGoroutineIndirectStart;

using runner = go.PackageVarGoroutineIndirectStart.runner_package;
using go.PackageVarGoroutineIndirectStart;

partial class typestart_package {

internal static nint @base = 3;

partial struct job {
    internal nint n;
}

internal static nint Do⁔(/*this*/ job j) { return @base * 2 + j.n; }

public static readonly ж<nint> ᏑAnswer = new StaticBox<nint>(default(nint));
public static ref nint Answer => ref ((StaticBox<nint>)ᏑAnswer).ValueSlot;
internal static void initᴛAnswer() { Answer = runner.RunNew<job, runner.JobΔshapeDyn<job>>(); }

} // end typestart_package
