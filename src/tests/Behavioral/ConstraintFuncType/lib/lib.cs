namespace go.ConstraintFuncType;

using System.Runtime.CompilerServices;

partial class lib_package {

public static I Filter<T, I>(I seq, Func<T, bool> keep)
    where I : /* ~func(func(T) bool) */ global::System.Delegate
{
    return global::go.golib.GoFuncConversion.As<I>(new Action<Func<T, bool>>([MethodImpl(MethodImplOptions.NoInlining), GoFunc("Filter[...].func1")] (Func<T, bool> yield) => {
        var loopᴛ1 = new golib.RangeFuncLoop();
        try { foreach (var iᴛ1 in range(global::go.golib.GoFuncConversion.As<Action<Func<T, bool>>>(seq), loopᴛ1)) {
            var v = iᴛ1.ΔCopy();
            if (keep(v) && !yield(v)) {
                return;
            }
        } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    }));
}

partial interface Option<T> {
    //  Type constraints: ~func(*T)
    // Derived operators: none
}

public static partial ж<T> Build<T, O>(params variadic<O> optionsʗp)
    where O : /* Option[T] */ global::System.Delegate
{
    var options = optionsʗp.sslice();

    var t = @new<T>();
    foreach (var (_, option) in range(options)) {
        global::go.golib.GoFuncConversion.As<Action<ж<T>>>(option)(t);
    }
    return t;
}

} // end lib_package
