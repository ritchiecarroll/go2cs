namespace go.DelegateNames;

using Exception = errors_package;
using Action = fmt_package;
using System = strings_package;
using System.Runtime.CompilerServices;

partial class alias_package {

public static partial void Run() { GoFrame ᒐ = default; try {
    defer([GoFunc("Run.func1")] () => {
        Action.Println("alias", recover(), System.ToUpper("x"));
    }, ref ᒐ);
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func2")] void run(global::System.Action f) {
        f();
    }
    run([GoFunc("Run.func3")] () => {
        Action.Println(Exception.New("alias"));
    });
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func4")] nint length(Func<nint> f) => f();
    Action.Println(length([GoFunc("Run.func5")] () => len(System.Fields("a b"))));
    throw panic("aliased");
} catch (global::System.Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end alias_package
