namespace go.SealedInterfaceBesideOwnMethod;

using emb = go.SealedInterfaceBesideOwnMethod.emb_package;
using wide = go.SealedInterfaceBesideOwnMethod.wide_package;
using go.SealedInterfaceBesideOwnMethod;

partial class ask_package {

public static partial (nint, bool) Count(any v) {
    var (c, ok) = v._<wide.Counter>(ᐧ); if (ok) {
        return (c.Count(), true);
    }

    return (0, false);
}

public static bool IsOther(any v) {
    var (_, ok) = v._<wide.Other>(ᐧ);
    return ok;
}

public static @string CallCounter(any v) {
    var (c, ok) = v._<wide.Counter>(ᐧ); if (ok) {
        return emb.Call(c);
    }

    return "no Counter";
}

} // end ask_package
