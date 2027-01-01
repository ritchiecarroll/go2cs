global using Reporter = global::System.Action<nint>;
global using Check = global::System.Func<go.@string, (bool, go.error)>;
global using Done = global::System.Action;

namespace go.SystemTypeNameShadows;

partial class rooted_package {

partial struct System {
    public Action Action;
}

partial struct Action {
    public global::System.Action Do;
}

public delegate nint Delegate(nint _);

partial struct Attribute /*map[@string, Func<nint>]*/;

partial struct Type /*[]Action<@string>*/;

partial struct Object {
    /*embed*/ public ж<System> System;
}

partial struct Array /*[2]Func<nint>*/;

partial struct String /*@string*/;

public static partial void Report(Reporter r) { r(7); }

internal static partial any /*recovered*/ Run⁔(/*this*/ ж<System> Ꮡs) { any recovered = default; GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    defer([GoFunc("(*System).Run.func1")] () => {
        recovered = recover();
    }, ref ᒐ);
    s.Action.Do();
    recovered = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return recovered; }

public static partial nint /*sum*/ Apply(Delegate d, Attribute attributes, Type t, Array a) {
    nint sum = default;
    a = a.Clone();

    foreach (var (_, name) in range(slice<@string>(["a", "b"]))) {
        var (f, ok) = attributes[name, ꟷ]; if (ok) {
            sum += f();
        }
    }
    foreach (var (_, f) in range<Action<@string>>(t)) {
        f("applied");
    }
    return d(sum) + a[0]() + a[1]();
}

partial struct ICloneable {
    public array<nint> Cells = new(3);
}

internal static ICloneable With⁔(/*this*/ ICloneable c, nint i, nint n) {
    c = c.ΔClone();

    c.Cells[i] = n;
    return c.ΔClone();
}

} // end rooted_package
