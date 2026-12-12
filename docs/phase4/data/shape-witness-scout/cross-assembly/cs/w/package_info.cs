using go;
using static go.WitnessCrossModule.w_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

namespace go.WitnessCrossModule;

[GoPackage("w")]
public static partial class w_package
{
    public partial struct Cache<T, TΔObject> {}
}

[GoMethodHost(typeof(w_package.Cache<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class wᴛCache;

partial class wᴛCache {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Put<T, TΔObject>(this ref w_package.Cache<T, TΔObject> c, T t) where TΔObject : struct, x_package.ObjectΔshape<T> => w_package.Put⁔<T, TΔObject>(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> Names<T, TΔObject>(this ref w_package.Cache<T, TΔObject> c) where TΔObject : struct, x_package.ObjectΔshape<T> => w_package.Names⁔<T, TΔObject>(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static any Store<T, TΔObject>(this ref w_package.Cache<T, TΔObject> c) where TΔObject : struct, x_package.ObjectΔshape<T> => w_package.Store⁔<T, TΔObject>(ref c);
}
