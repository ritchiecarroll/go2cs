namespace go.github.com.Masterminds.semver.v3;

partial class semver_package {

partial struct Collection /*[]ж<Version>*/;

internal static nint Len⁔(/*this*/ Collection c) {
    return len(c);
}

internal static bool Less⁔(/*this*/ Collection c, nint i, nint j) {
    return c[i].LessThan(c[j]);
}

internal static void Swap⁔(/*this*/ Collection c, nint i, nint j) {
    (c[i], c[j]) = (c[j], c[i]);
}

} // end semver_package
