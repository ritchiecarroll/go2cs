global using Action = nint;
global using Exception = go.error;

namespace go.SystemTypeNameShadows;

using errors = errors_package;

partial class aliased_package {

public static partial Exception /*err*/ Count(Action n, System.Action f) { Exception err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("Count.func1")] () => {
        if (recover() != nil) {
            err = errors.New("count recovered");
        }
    }, ref ᒐ);
    foreach (var _ᴛ1 in range(n)) {
        f();
    }
    err = default;
} catch (System.Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return err; }

public static partial Action Call<Action>(Action v, System.Action f, Func<Action, Action> g) { GoFrame ᒐ = default; try {
    v = v.ΔCopy();

    defer(f, ref ᒐ);
    return g(v);
} catch (System.Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

} // end aliased_package
