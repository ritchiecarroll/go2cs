namespace go.github.com.itchyny;

using fmt = fmt_package;

partial class gojq_package {

public delegate void CompilerOption(ж<compiler> _);

public static CompilerOption WithModuleLoader(ModuleLoader moduleLoader) {
    return [GoFunc("WithModuleLoader.func1")] (ж<compiler> c) => {
        c.moduleLoader = moduleLoader;
    };
}

public static CompilerOption WithEnvironLoader(Func<slice<@string>> environLoader) {
    return [GoFunc("WithEnvironLoader.func1")] (ж<compiler> c) => {
        c.environLoader = environLoader;
    };
}

public static CompilerOption WithVariables(slice<@string> variables) {
    var variablesʗ1 = variables;
    return [GoFunc("WithVariables.func1")] (ж<compiler> c) => {
        c.variables = variablesʗ1;
    };
}

public static CompilerOption WithFunction(@string name, nint minarity, nint maxarity, Func<any, slice<any>, any> f) {
    return withFunction(name, minarity, maxarity, false, f);
}

public static CompilerOption WithIterFunction(@string name, nint minarity, nint maxarity, Func<any, slice<any>, Iter> f) {
    return withFunction(name, minarity, maxarity, true,
        [GoFunc("WithIterFunction.func1")] (any v, slice<any> args) => f(v, args));
}

internal static CompilerOption withFunction(@string name, nint minarity, nint maxarity, bool iter, Func<any, slice<any>, any> f) {
    if (!(0 <= minarity && minarity <= maxarity && maxarity <= 30)) {
        throw panic(fmt.Sprintf("invalid arity for %q: %d, %d"u8, name, minarity, maxarity));
    }
    nint argcount = ((nint)1).Lsh((int64)(maxarity + 1)) - ((nint)1).Lsh((int64)(minarity));
    return [GoFunc("withFunction.func1")] (ж<compiler> c) => {
        if (c.customFuncs == nil) {
            c.customFuncs = new map<@string, function>();
        }
        {
            ref var fn = ref heap<function>(out var Ꮡfn);
            (fn, var ok) = c.customFuncs[name, ꟷ]; if (ok) {
                if (fn.iter != iter) {
                    throw panic(fmt.Sprintf("cannot define both iterator and non-iterator functions for %q"u8, name));
                }
                    var fnʗ1 = fn;
                c.customFuncs[name] = new function(
                    argcount | fn.argcount, iter,
                    [GoFunc("withFunction.func1.1")] (any x, slice<any> xs) => {
                        if ((argcount & (((nint)1).Lsh((int64)(len(xs))))) != 0) {
                            return f(x, xs);
                        }
                        return fnʗ1.callback(x, xs);
                    }
                );
            } else {
                c.customFuncs[name] = new function(argcount, iter, f);
            }
        }
    };
}

public static CompilerOption WithInputIter(Iter inputIter) {
    return [GoFunc("WithInputIter.func1")] (ж<compiler> c) => {
        c.inputIter = inputIter;
    };
}

} // end gojq_package
