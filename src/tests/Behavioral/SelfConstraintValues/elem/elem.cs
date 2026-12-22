namespace go.SelfConstraintValues;

partial class elem_package {

partial struct Val {
    public nint N;
}

internal static nint Compare⁔(/*this*/ Val a, Val b) { return a.N - b.N; }

internal static Val Meet⁔(/*this*/ Val a, Val b) {
    if (b.N < a.N) {
        return b;
    }
    return a;
}

partial struct Num /*num:nint*/;

internal static nint Compare⁔(/*this*/ Num a, Num b) { return (nint)(a - b); }

} // end elem_package
