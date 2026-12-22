namespace go.AnonStructAssertFieldTypes;

partial class lib_package {

internal partial struct Exported_type /*dyn*/ {
    public nint X, Y;
}

public static any Exported() { return new Exported_type(1, 2); }

internal partial struct Unexported_type /*dyn*/ {
    internal nint x;
    public nint Y;
}

public static any Unexported() { return new Unexported_type(1, 2); }

internal partial struct NilPointer_type_Next /*dyn*/ {
    public nint Val;
}

internal partial struct NilPointer_type /*dyn*/ {
    public nint Val;
    public ж<NilPointer_type_Next> Next;
}

public static any NilPointer() {
    return new NilPointer_type(Val: 3);
}

internal partial struct NilPointerUnexported_type_Next /*dyn*/ {
    internal nint val;
}

internal partial struct NilPointerUnexported_type /*dyn*/ {
    public nint Val;
    public ж<NilPointerUnexported_type_Next> Next;
}

public static any NilPointerUnexported() {
    return new NilPointerUnexported_type(Val: 4);
}

internal partial struct IsUnexported_type /*dyn*/ {
    internal nint x;
    public nint Y;
}

public static (nint, bool) IsUnexported(any x) {
    var (v, ok) = x._<IsUnexported_type>(ᐧ);
    return (v.x + v.Y, ok);
}

partial struct Stone {
    public nint Weight;
}

internal static nint Heft⁔(/*this*/ Stone s) { return s.Weight; }

public partial interface Interface_v /*dyn*/ {
    nint Heft();
}

internal partial struct Interface_type /*dyn*/ {
    public Interface_v V;
}

public static any Interface(Interface_v v) { return new Interface_type(v); }

internal partial interface UnexportedMethod_type_V /*dyn*/ {
    void drop();
}

internal partial struct UnexportedMethod_type /*dyn*/ {
    public UnexportedMethod_type_V V;
}

public static any UnexportedMethod() { return new UnexportedMethod_type(); }

internal partial struct Drop_type /*dyn*/ {
    public UnexportedMethod_type_V V;
}

public static bool Drop(any x) {
    var (_, ok) = x._<Drop_type>(ᐧ);
    return ok;
}

internal partial interface Signatures_type_V /*dyn*/ {
    [return: GoSigDims("func()([4])")] array<byte> Digest([GoArrayDims(2)] array<byte> _);
    void Notify(channel/*<-*/<nint> _);
}

internal partial struct Signatures_type /*dyn*/ {
    public Signatures_type_V V;
}

public static any Signatures() {
    return new Signatures_type();
}

} // end lib_package
