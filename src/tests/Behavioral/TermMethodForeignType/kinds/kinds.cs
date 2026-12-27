namespace go.TermMethodForeignType;

using fmt = fmt_package;

partial class kinds_package {

partial struct Date32 /*num:int32*/;

internal static @string Text⁔(/*this*/ Date32 d) { return fmt.Sprintf("d32:%d"u8, (int32)d); }

partial struct Date64 /*num:int64*/;

internal static @string Text⁔(/*this*/ Date64 d) { return fmt.Sprintf("d64:%d"u8, (int64)d); }

partial struct Dec32 /*num:int32*/;

internal static Dec32 Add⁔(/*this*/ Dec32 a, Dec32 b) { return a + b; }

internal static bool Less⁔(/*this*/ Dec32 a, Dec32 b) { return a < b; }

internal static @string String⁔(/*this*/ Dec32 a) { return fmt.Sprintf("dec32(%d)"u8, (int32)a); }

partial struct Dec128 {
    internal int64 hi, lo;
}

public static Dec128 NewDec128(int64 lo) { return new Dec128(0, lo); }

internal static Dec128 Add⁔(/*this*/ Dec128 a, Dec128 b) { return new Dec128(a.hi + b.hi, a.lo + b.lo); }

internal static bool Less⁔(/*this*/ Dec128 a, Dec128 b) { return a.hi < b.hi || a.hi == b.hi && a.lo < b.lo; }

internal static @string String⁔(/*this*/ Dec128 a) { return fmt.Sprintf("dec128(%d,%d)"u8, a.hi, a.lo); }

partial interface Decimals<ΔT> {
    //  Type constraints: Dec32 | Dec128
    // Derived operators: none
}

partial interface Num<T> :
    fmt.Stringer

    /* where T : Decimals = Dec32 | Dec128 (not a C# clause) */{
    T Add(T _);
    bool Less(T _);
}

partial struct Tag /*@string*/;

internal static @string Name⁔(/*this*/ Tag t) { return "tag "u8 + ((@string)t); }

partial struct List /*[]nint*/;

internal static @string Name⁔(/*this*/ List l) { return fmt.Sprint("list", len(l)); }

partial struct Set /*map[@string, nint]*/;

internal static @string Name⁔(/*this*/ Set s) { return fmt.Sprint("set", len(s)); }

partial struct Vec /*[3]nint*/;

internal static @string Name⁔(/*this*/ Vec v) {
    v = v.Clone();

    return fmt.Sprint("vec", v[1]);
}

partial struct K /*num:nint*/;

internal static @string Name⁔(/*this*/ K k) { return fmt.Sprint("k", (nint)k); }

internal static nint Count⁔(/*this*/ K k) { return (nint)k + 1; }

internal static K Next⁔(/*this*/ K k, K o) { return k * 10 + o; }

} // end kinds_package
