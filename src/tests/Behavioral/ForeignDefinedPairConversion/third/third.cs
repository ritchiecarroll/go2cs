namespace go.ForeignDefinedPairConversion;

partial class third_package {

partial struct Base {
    public nint N;
    public array<nint> Cells = new(3);
    internal @string note;
}

public static Base New(nint n) { return new Base(N: n, Cells: array<nint>([n, n + 1, n + 2]), note: "made"); }

internal static @string Note⁔(/*this*/ Base b) {
    b = b.ΔClone();

    return b.note;
}

} // end third_package
