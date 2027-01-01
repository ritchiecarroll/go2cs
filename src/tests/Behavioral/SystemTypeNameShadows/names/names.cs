namespace go.SystemTypeNameShadows;

using fmt = fmt_package;

partial class names_package {

partial struct Action {
    public @string Name;
}

internal static partial @string Run⁔(/*this*/ Action a, System.Action f) {
    f();
    return "ran "u8 + a.Name;
}

partial struct Exception {
    public @string Reason;
}

internal static @string Error⁔(/*this*/ ref Exception e) { return e.Reason; }

partial struct Func<T> {
    public T Value;
}

internal static System.Func<T> Get⁔<T>(/*this*/ Func<T> f) {
    f = f.ΔClone();

    var fʗ1 = f;
    return [GoFunc("Func[...].Get.func1")] () => fʗ1.Value.ΔCopy();
}

public static partial error /*err*/ Guard(System.Action f) { error err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("Guard.func1")] () => {
        var r = recover(); if (r != nil) {
            err = new Exceptionжerror(Ꮡ(new Exception(fmt.Sprint("guarded ", r))));
        }
    }, ref ᒐ);
    f();
    err = default;
} catch (System.Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return err; }

} // end names_package
