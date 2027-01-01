namespace go.ForeignPairStructConversion;

using lib = go.ForeignPairStructConversion.lib_package;
using go.ForeignPairStructConversion;

partial class other_package {


partial struct Part {
    public ForeignPairStructConversion.lib_package.Holder_In In;
    public nint N;
}

public static nint Sum(lib.Holder h) {
    var v = h.In;
    v.B = 5;
    return v.A + v.B;
}

partial struct Watch {
    public channel<EmptyStruct> Done;
    public map<@string, EmptyStruct> Set;
    public array<nint> N = new(2);
}

} // end other_package
