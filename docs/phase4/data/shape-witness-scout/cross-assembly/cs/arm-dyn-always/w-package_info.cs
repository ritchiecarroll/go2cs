using go;
using static go.WitnessCrossModule.w_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

namespace go.WitnessCrossModule;

[GoPackage("w")]
public static partial class w_package
{
    public partial struct Cache<T> {}
}

[GoMethodHost(typeof(w_package.Cache<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class wᴛCache;

partial class wᴛCache {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Put<T>(this ref w_package.Cache<T> c, T t) => w_package.Put⁔<T>(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> Names<T>(this ref w_package.Cache<T> c) => w_package.Names⁔<T>(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static any Store<T>(this ref w_package.Cache<T> c) => w_package.Store⁔<T>(ref c);
}
