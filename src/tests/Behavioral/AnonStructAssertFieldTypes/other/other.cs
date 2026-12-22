namespace go.AnonStructAssertFieldTypes;

partial class other_package {

internal partial interface Heft_type_V /*dyn*/ {
    nint Heft();
}

internal partial struct Heft_type /*dyn*/ {
    public Heft_type_V V;
}

public static partial (nint, bool) Heft(any x) {
    var (v, ok) = x._<Heft_type>(ᐧ);
    if (!ok || v.V == nil) {
        return (0, ok);
    }
    return (v.V.Heft(), ok);
}

internal partial interface Drop_type_V /*dyn*/ {
    void drop();
}

internal partial struct Drop_type /*dyn*/ {
    public Drop_type_V V;
}

public static bool Drop(any x) {
    var (_, ok) = x._<Drop_type>(ᐧ);
    return ok;
}

internal partial interface Signatures_type_V /*dyn*/ {
    [return: GoSigDims("func()([4])")] array<byte> Digest([GoArrayDims(2)] array<byte> _Δp0);
    void Notify(channel/*<-*/<nint> _Δp0);
}

internal partial struct Signatures_type /*dyn*/ {
    public Signatures_type_V V;
}

internal partial interface Signatures_typeᴛ1_V /*dyn*/ {
    [return: GoSigDims("func()([4])")] array<byte> Digest([GoArrayDims(3)] array<byte> _Δp0);
    void Notify(channel/*<-*/<nint> _Δp0);
}

internal partial struct Signatures_typeᴛ1 /*dyn*/ {
    public Signatures_typeᴛ1_V V;
}

internal partial interface Signatures_typeᴛ2_V /*dyn*/ {
    [return: GoSigDims("func()([5])")] array<byte> Digest([GoArrayDims(2)] array<byte> _Δp0);
    void Notify(channel/*<-*/<nint> _Δp0);
}

internal partial struct Signatures_typeᴛ2 /*dyn*/ {
    public Signatures_typeᴛ2_V V;
}

internal partial interface Signatures_typeᴛ3_V /*dyn*/ {
    [return: GoSigDims("func()([4])")] array<byte> Digest([GoArrayDims(2)] array<byte> _Δp0);
    void Notify(channel<nint> _Δp0);
}

internal partial struct Signatures_typeᴛ3 /*dyn*/ {
    public Signatures_typeᴛ3_V V;
}

public static (bool same, bool parameter, bool result, bool direction) Signatures(any x) {
    bool same = default;
    bool parameter = default;
    bool result = default;
    bool direction = default;

    (_, same) = x._<Signatures_type>(ᐧ);
    (_, parameter) = x._<Signatures_typeᴛ1>(ᐧ);
    (_, result) = x._<Signatures_typeᴛ2>(ᐧ);
    (_, direction) = x._<Signatures_typeᴛ3>(ᐧ);
    return (same, parameter, result, direction);
}

} // end other_package
