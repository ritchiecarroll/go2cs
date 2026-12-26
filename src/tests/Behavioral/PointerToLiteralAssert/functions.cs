namespace go;

using fmt = fmt_package;

partial class main_package {

internal partial struct askPtr_type /*dyn*/ {
    public array<nint> W = new(2);
}

internal static bool askPtr(any a) {
    var (_, ok) = a._<ж<askPtr_type>>(ᐧ);
    return ok;
}

internal static any makePtr() { return Ꮡ(new askPtr_type(array<nint>([1, 2]))); }

internal partial struct askVal_type /*dyn*/ {
    public array<nint> V = new(2);
}

internal static bool askVal(any a) {
    var (_, ok) = a._<askVal_type>(ᐧ);
    return ok;
}

internal partial struct makeVal_type /*dyn*/ {
    public array<nint> V = new(2);
}

internal static any makeVal() { return new makeVal_type(array<nint>([1, 2])); }

internal partial struct askPlain_type /*dyn*/ {
    public nint N;
}

internal static bool askPlain(any a) {
    var (_, ok) = a._<askPlain_type>(ᐧ);
    return ok;
}

internal static any makePlain() { return new askPlain_type(1); }

internal partial struct askPlainPtr_type /*dyn*/ {
    public nint P;
}

internal static bool askPlainPtr(any a) {
    var (_, ok) = a._<ж<askPlainPtr_type>>(ᐧ);
    return ok;
}

internal static any makePlainPtr() { return Ꮡ(new askPlainPtr_type(1)); }

internal partial struct askSwitch_type /*dyn*/ {
    public array<@string> S = new(2);
}

internal static @string askSwitch(any a) {
    switch (a.type()) {
    case {} ᴛ0 when ᴛ0._<askSwitch_type>(out var _): {
        return "val";
    }
    case {} ᴛ0 when ᴛ0._<ж<askSwitch_type>>(out var _): {
        return "ptr";
    }}

    return "none";
}
internal static any makeSwitch() { return new askSwitch_type(); }
internal static any makeSwitchPtr() { return Ꮡ(new askSwitch_type()); }

internal partial struct askSlice_type /*dyn*/ {
    public array<nint> L = new(2);
}

internal static bool askSlice(any a) {
    var (_, ok) = a._<slice<askSlice_type>>(ᐧ);
    return ok;
}

internal static any makeSlice() { return slice<askSlice_type>([new()]); }

internal partial struct askMap_type /*dyn*/ {
    public array<nint> M = new(3);
}

internal static bool askMap(any a) {
    var (_, ok) = a._<map<@string, askMap_type>>(ᐧ);
    return ok;
}

internal static any makeMap() { return new map<@string, askMap_type>{}; }

partial struct T {
}

public static void Do(this T _Δp0, /*[2]*/ array<nint> _Δp1) { }

internal partial interface askIface_type /*dyn*/ {
    void Do([GoArrayDims(2)] array<nint> _Δp0);
}

internal static bool askIface(any a) {
    var (_, ok) = a._<ж<askIface_type>>(ᐧ);
    return ok;
}

internal static any makeIface() {
    ref var x = ref heap<askIface_type>(out var Ꮡx);

    x = new T();
    return Ꮡx;
}

internal static bool askIfaceVal(any a) {
    var (_, ok) = a._<askIface_type>(ᐧ);
    return ok;
}

internal partial struct askPkg_type /*dyn*/ {
    public array<nint> G = new(2);
}

internal static bool askPkg(any a) {
    var (_, ok) = a._<askPkg_type>(ᐧ);
    return ok;
}


partial struct pkgVarᴛ1 /*dyn*/ {
    public array<nint> G = new(2);
}
internal static pkgVarᴛ1 pkgVar = new pkgVarᴛ1(array<nint>([4, 5]));

internal partial struct askPkgPtr_type /*dyn*/ {
    public array<nint> H = new(2);
}

internal static bool askPkgPtr(any a) {
    var (_, ok) = a._<ж<askPkgPtr_type>>(ᐧ);
    return ok;
}

internal static ж<askPkgPtr_type> pkgPtr = Ꮡ(new askPkgPtr_type());

internal partial struct askNested_type_In /*dyn*/ {
    public array<nint> Q = new(2);
}

internal partial struct askNested_type /*dyn*/ {
    public askNested_type_In In;
}

internal static bool askNested(any a) {
    var (_, ok) = a._<askNested_type>(ᐧ);
    return ok;
}

internal partial struct makeNested_type /*dyn*/ {
    public askNested_type_In In;
}

internal static any makeNested() { return new makeNested_type(); }

internal partial struct askOther_type /*dyn*/ {
    public array<nint> O = new(2);
}

internal static bool askOther(any a) {
    var (_, ok) = a._<ж<askOther_type>>(ᐧ);
    return ok;
}

internal partial struct askEmpty_type /*dyn*/ {
    public array<EmptyStruct> E = new(2);
}

internal static bool askEmpty(any a) {
    var (_, ok) = a._<askEmpty_type>(ᐧ);
    return ok;
}

internal partial struct makeEmpty_type /*dyn*/ {
    public array<EmptyStruct> E = new(2);
}

internal static any makeEmpty() { return new makeEmpty_type(); }

internal partial struct makeFirst_type /*dyn*/ {
    public array<nint> F = new(2);
}

internal static any makeFirst() { return Ꮡ(new makeFirst_type()); }

internal static bool askSecond(any a) {
    var (_, ok) = a._<ж<makeFirst_type>>(ᐧ);
    return ok;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object panicˢ = (@string)"panic"u8;

internal static void functions() {
    fmt.Println("ptr", askPtr(makePtr()), "val", askVal(makeVal()));
    fmt.Println("plain", askPlain(makePlain()), "plainptr", askPlainPtr(makePlainPtr()));
    fmt.Println("switch", askSwitch(makeSwitch()), askSwitch(makeSwitchPtr()));
    fmt.Println("slice", askSlice(makeSlice()), "map", askMap(makeMap()));
    fmt.Println("iface", askIface(makeIface()), "ifaceval", askIfaceVal(new T()));
    fmt.Println("pkg", askPkg(pkgVar.ΔClone()), "pkgptr", askPkgPtr(pkgPtr.OrTypedNil()));
    fmt.Println("nested", askNested(makeNested()), "other file", askOther(makeOther()), "empty", askEmpty(makeEmpty()));
    fmt.Println("make first", askSecond(makeFirst()), "other file first", askEarlier(makeEarlier()));
    fmt.Println(func([GoFunc("functions.func1")] any () => { any r = default; GoFrame ᒐ = default; try {
        defer([GoFunc("functions.func1.1")] () => {
            var e = recover(); if (e != nil) {
                r = panicˢ;
            }
        }, ref ᒐ);
        r = makePtr()._<ж<askPtr_type>>().Value.ΔClone(); goto ᒐdone;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return r; })());
}

internal static any makeEarlier() { return Ꮡ(new askEarlier_type()); }

} // end main_package
