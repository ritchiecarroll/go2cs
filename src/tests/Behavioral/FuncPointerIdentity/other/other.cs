namespace go.FuncPointerIdentity;

partial class other_package {

public static @string Open() { return "other"; }

public static T Same<T>(T x) {
    x = x.ΔCopy();

    return x;
}

public static (Func<@string>, Func<nint, nint>) Taken() { return (Open, Same<nint>); }

} // end other_package
