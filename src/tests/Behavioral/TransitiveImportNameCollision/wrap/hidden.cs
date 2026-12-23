namespace go.TransitiveImportNameCollision;

using fmt = fmt_package;

partial class wrap_package {

partial struct next {
    internal nint n;
}

partial interface stepper {
    stepper Step();
}

internal static stepper Step⁔(/*this*/ ref wrap_package.next p) {
    var q = Ꮡ(new wrap_package.next(p.n + 1));
    q.n++;
    return new wrap_package.nextжstepper(q);
}

public static partial void Hidden() {
    fmt.Println("hidden:", (Ꮡ(new next(1))).Step().Step()._<stepper, ж<next>>().n);
}

} // end wrap_package
