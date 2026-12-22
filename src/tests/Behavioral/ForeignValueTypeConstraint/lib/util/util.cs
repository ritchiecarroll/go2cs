namespace go.ForeignValueTypeConstraint.lib;

partial class util_package {

public static bool Same<T>(T a, T b) { return AreEqual(a, b); }

public static T Ident<T>(T v) {
    v = v.ΔCopy();

    return v;
}

public static uintptr Size<T>(T v) { return size(v); }

} // end util_package
