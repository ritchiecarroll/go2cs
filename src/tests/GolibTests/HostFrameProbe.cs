using System;
using System.Runtime.CompilerServices;
using static go.builtin;

// Go-source frames for the guards of a C# program's own frames in a crash (HostFramesInACrashTests): a method counts as
// a Go frame when its top-level type is a `*_package` class in namespace go, so these print as `hostframeprobe.<Func>`.
namespace go;

internal static class hostframeprobe_package
{
    // Go's `func At(xs []int, i int) int { return xs[i] }`: the panic is raised in a Go frame that C# called.
    [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.NoOptimization)]
    internal static nint At(slice<nint> xs, nint i) => xs[i];

    // Go's `func Each(xs []int, f func(int)) { for _, x := range xs { f(x) } }`: Go calls back into C#.
    [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.NoOptimization)]
    internal static void Each(slice<nint> xs, Action<nint> f)
    {
        for (nint i = 0; i < len(xs); i++)
            f(xs[i]);
    }
}
