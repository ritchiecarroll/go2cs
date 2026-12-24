namespace go.ConstraintFuncType;

partial class lib_package {

public static I Filter<T, I>(I seq, Func<T, bool> keep)
    where I : /* ~func(func(T) bool) */ global::System.Delegate
{
    return global::go.golib.GoFuncConversion.As<I>(new Action<Func<T, bool>>([GoFunc("Filter[...].func1")] (Func<T, bool> yield) => {
        foreach (var v in range(global::go.golib.GoFuncConversion.As<Action<Func<T, bool>>>(seq))) {
            if (keep(v) && !yield(v)) {
                return;
            }
        }
    }));
}

partial interface Option<T> {
    //  Type constraints: ~func(*T)
    // Derived operators: none
}

public static ж<T> Build<T, O>(params variadic<O> optionsʗp)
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
