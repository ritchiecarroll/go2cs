global using ownTypes_litres = go.main_package.Δtypeᴛ3;

namespace go;

using fmt = fmt_package;

partial class main_package {


partial struct Δtype /*dyn*/ {
    public nint Amount;
}
internal static any amountPointer = Ꮡ(new Δtype(1));

partial struct Δtypeᴛ1 /*dyn*/ {
    public nint Grams;
}
internal static any gramsSlice = slice<Δtypeᴛ1>([new(1)]);

partial struct Δtypeᴛ2 /*dyn*/ {
    public nint Units;
}
internal static any unitsMap = new map<@string, Δtypeᴛ2>{["a"] = new(1)};

partial struct Δtypeᴛ3 /*dyn*/ {
    public nint Litres;
}
internal static any litresPointer = Ꮡ(new Δtypeᴛ3(1));

internal static bool isAmount(any v) {
    var (_, ok) = v._<Δtype>(ᐧ);
    return ok;
}

internal static bool isAmountPointer(any v) {
    var (_, ok) = v._<ж<Δtype>>(ᐧ);
    return ok;
}

internal static bool isGrams(any v) {
    var (_, ok) = v._<slice<Δtypeᴛ1>>(ᐧ);
    return ok;
}

internal static bool isUnits(any v) {
    var (_, ok) = v._<map<@string, Δtypeᴛ2>>(ᐧ);
    return ok;
}

internal static bool isLitres(any v) {
    var (_, ok) = v._<ж<Δtypeᴛ3>>(ᐧ);
    return ok;
}

internal partial struct ownTypes_amount /*dyn*/ {
    public nint Amount;
}

internal partial struct ownTypes_grams /*dyn*/ {
    public nint Grams;
}

internal partial struct ownTypes_units /*dyn*/ {
    public nint Units;
}

internal static void ownTypes() {
    fmt.Printf("%T %T %T %T\n"u8, new ownTypes_amount(1), slice<ownTypes_grams>([new(1)]), new map<@string, ownTypes_units>{["a"] = new(1)}, Ꮡ(new ownTypes_litres(1)));
    fmt.Println(isAmount(new ownTypes_amount(1)), isAmountPointer(Ꮡ(new ownTypes_amount(1))), isGrams(slice<ownTypes_grams>([new(1)])), isUnits(new map<@string, ownTypes_units>{["a"] = new(1)}), isLitres(Ꮡ(new ownTypes_litres(1))));
}

partial struct scale {
}

internal partial struct ownType_weight /*dyn*/ {
    public nint Amount;
}

internal static @string ownType(this scale _) {
    return fmt.Sprintf("%T"u8, new ownType_weight(1));
}

internal partial struct unnamedAfterOwnTypes_own /*dyn*/ {
    public nint Amount;
}

internal static partial void unnamedAfterOwnTypes() {
    ref var a = ref heap<Δtype>(out var Ꮡa);
    a = new Δtype(2);
    var g = new Δtypeᴛ1(2);
    var u = new Δtypeᴛ2(2);
    ref var l = ref heap<Δtypeᴛ3>(out var Ꮡl);
    l = new Δtypeᴛ3(2);
    fmt.Printf("%T %T %T %T\n"u8, a, g, u, l);
    fmt.Println(isAmount(a), isAmountPointer(Ꮡa), isGrams(slice<Δtypeᴛ1>([g])), isUnits(new map<@string, Δtypeᴛ2>{["b"] = u}), isLitres(Ꮡl));
    fmt.Println(isAmountPointer(amountPointer), isGrams(gramsSlice), isUnits(unitsMap), isLitres(litresPointer));
    [GoFunc("unnamedAfterOwnTypes.func1")] @string literal() {
        return fmt.Sprintf("%T %T"u8, new unnamedAfterOwnTypes_own(1), new Δtype(3));
    }
    fmt.Println(literal(), new scale().ownType());
}

} // end main_package
