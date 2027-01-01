global using StringFlag = go.AliasOverHiddenWitness.lib_package.FlagBase<go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.stringValue, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeOf<go.AliasOverHiddenWitness.lib_package.stringValue, go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig>>;
global using IntFlag = go.AliasOverHiddenWitness.lib_package.FlagBase<nint, go.AliasOverHiddenWitness.lib_package.IntegerConfig, go.AliasOverHiddenWitness.lib_package.intValue<nint>, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeDyn<go.AliasOverHiddenWitness.lib_package.intValue<nint>, nint, go.AliasOverHiddenWitness.lib_package.IntegerConfig>>;
global using Int8Flag = go.AliasOverHiddenWitness.lib_package.FlagBase<sbyte, go.AliasOverHiddenWitness.lib_package.IntegerConfig, go.AliasOverHiddenWitness.lib_package.intValue<sbyte>, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeDyn<go.AliasOverHiddenWitness.lib_package.intValue<sbyte>, sbyte, go.AliasOverHiddenWitness.lib_package.IntegerConfig>>;
global using StringSlice = go.AliasOverHiddenWitness.lib_package.SliceBase<go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.stringValue, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeOf<go.AliasOverHiddenWitness.lib_package.stringValue, go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig>>;
global using StringSliceFlag = go.AliasOverHiddenWitness.lib_package.FlagBase<go.slice<go.@string>, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.SliceBase<go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.stringValue, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeOf<go.AliasOverHiddenWitness.lib_package.stringValue, go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig>>, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeDyn<go.AliasOverHiddenWitness.lib_package.SliceBase<go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.stringValue, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeOf<go.AliasOverHiddenWitness.lib_package.stringValue, go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig>>, go.slice<go.@string>, go.AliasOverHiddenWitness.lib_package.StringConfig>>;
global using Gauge = go.AliasOverHiddenWitness.lib_package.gauge;
global using Levels = go.map<go.@string, go.AliasOverHiddenWitness.lib_package.level>;

namespace go.AliasOverHiddenWitness;

using fmt = fmt_package;
using strconv = strconv_package;
using strings = strings_package;

partial class lib_package {

partial interface Value :
    fmt.Stringer
{
    error Set(@string _);
}

partial interface ValueCreator<T, C> {
    Value Create(T _Δp0, ж<T> _Δp1, C _Δp2);
    @string ΔToString(T _);
}

partial interface Flag {
    slice<@string> Names();
    error Set(@string _);
    @string Show();
}

partial struct StringConfig {
    public bool TrimSpace;
}

partial struct IntegerConfig {
    public nint Base;
}

partial struct FlagBase<T, C, VC, VCΔValueCreator>
    where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C>
{
    public @string Name;
    public T Value;
    public C Config;
    internal VC creator;
    internal Value value;
    internal ж<T> target;
}

internal static slice<@string> Names⁔<T, C, VC, VCΔValueCreator>(/*this*/ ref FlagBase<T, C, VC, VCΔValueCreator> f)
    where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C>
{ return [f.Name]; }

internal static partial error Set⁔<T, C, VC, VCΔValueCreator>(/*this*/ ref FlagBase<T, C, VC, VCΔValueCreator> f, @string s)
    where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C>
{
    if (f.value == nil) {
        f.target = @new<T>();
        f.value = VCΔValueCreator.Create(f.creator, f.Value, f.target, f.Config);
    }
    return f.value.Set(s);
}

internal static T Get⁔<T, C, VC, VCΔValueCreator>(/*this*/ ref FlagBase<T, C, VC, VCΔValueCreator> f)
    where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C>
{
    if (f.target == nil) {
        return f.Value.ΔCopy();
    }
    return f.target.ValueSlot.ΔCopy();
}

internal static partial @string Show⁔<T, C, VC, VCΔValueCreator>(/*this*/ ref FlagBase<T, C, VC, VCΔValueCreator> f)
    where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C>
{
    var evalᴛ1 = f.Get();
    var evalᴛ2 = VCΔValueCreator.ΔToString(f.creator, evalᴛ1);
    return f.Name + "="u8 + evalᴛ2;
}

public partial struct stringValue {
    internal ж<@string> destination;
    internal bool trimSpace;
}

internal static Value Create⁔(/*this*/ stringValue s, @string val, ж<@string> Ꮡp, StringConfig c) {
    ref var p = ref Ꮡp.DerefOrNull();

    p = val;
    return new stringValueжValue(Ꮡ(new stringValue(destination: Ꮡp, trimSpace: c.TrimSpace)));
}

internal static @string ΔToString⁔(/*this*/ stringValue s, @string val) { return strconv.Quote(val); }

internal static error Set⁔(/*this*/ ref stringValue s, @string val) {
    if (s.trimSpace) {
        val = strings.TrimSpace(val);
    }
    s.destination.Value = val;
    return default;
}

internal static @string String⁔(/*this*/ ref stringValue s) { return s.destination.Value; }

public partial struct intValue<T>
    where T : /* int | int8 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    internal ж<T> val;
    internal nint @base;
}

internal static Value Create⁔<T>(/*this*/ intValue<T> i, T val, ж<T> Ꮡp, IntegerConfig c)
    where T : /* int | int8 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    ref var p = ref Ꮡp.DerefOrNull();

    p = val;
    return new intValueжValue<T>(Ꮡ(new intValue<T>(val: Ꮡp, @base: c.Base)));
}

internal static @string ΔToString⁔<T>(/*this*/ intValue<T> i, T val)
    where T : /* int | int8 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return strconv.FormatInt((int64)builtin.ConvertToUInt64<T>(val), 10); }

internal static error Set⁔<T>(/*this*/ ref intValue<T> i, @string s)
    where T : /* int | int8 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var (v, err) = strconv.ParseInt(s, i.@base, 64);
    if (err != nil) {
        return err;
    }
    if ((int64)builtin.ConvertToUInt64<T>(builtin.ConvertToType<T>(v)) != v) {
        return fmt.Errorf("%s does not fit"u8, s);
    }
    i.val.ValueSlot = builtin.ConvertToType<T>(v);
    return default;
}

internal static @string String⁔<T>(/*this*/ ref intValue<T> i)
    where T : /* int | int8 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return strconv.FormatInt((int64)builtin.ConvertToUInt64<T>(i.val.ValueSlot), 10); }

partial struct SliceBase<T, C, VC, VCΔValueCreator>
    where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C>
{
    internal ж<slice<T>> Δslice;
    internal Value value;
    internal ж<T> elem;
    internal bool set;
}

internal static partial Value Create⁔<T, C, VC, VCΔValueCreator>(/*this*/ SliceBase<T, C, VC, VCΔValueCreator> s, slice<T> val, ж<slice<T>> Ꮡp, C c)
    where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C>
{
    c = c.ΔCopy();
    ref var p = ref Ꮡp.DerefOrNull();

    p = appendꓸꓸꓸ(slice<T>([]), val);
    var elem = @new<T>();
    VC creator = builtin.GoZero<VC>();
    T zero = builtin.GoZero<T>();
    return new SliceBaseжValue<T, C, VC, VCΔValueCreator>(Ꮡ(new SliceBase<T, C, VC, VCΔValueCreator>(Δslice: Ꮡp, elem: elem, value: VCΔValueCreator.Create(creator, zero, elem, c))));
}

internal static partial @string ΔToString⁔<T, C, VC, VCΔValueCreator>(/*this*/ SliceBase<T, C, VC, VCΔValueCreator> s, slice<T> val)
    where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C>
{
    VC creator = builtin.GoZero<VC>();
    slice<@string> parts = default;
    foreach (var (_, v) in range(val)) {
        parts = append(parts, VCΔValueCreator.ΔToString(creator, v));
    }
    return "["u8 + strings.Join(parts, " ") + "]"u8;
}

internal static partial error Set⁔<T, C, VC, VCΔValueCreator>(/*this*/ ref SliceBase<T, C, VC, VCΔValueCreator> s, @string val)
    where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C>
{
    if (!s.set) {
        s.Δslice.ValueSlot = default;
        s.set = true;
    }
    var err = s.value.Set(val); if (err != nil) {
        return err;
    }
    s.Δslice.ValueSlot = append(s.Δslice.ValueSlot, s.elem.ValueSlot.ΔCopy());
    return default;
}

internal static @string String⁔<T, C, VC, VCΔValueCreator>(/*this*/ ref SliceBase<T, C, VC, VCΔValueCreator> s)
    where VCΔValueCreator : struct, ValueCreatorΔshape<VC, T, C>
{ return fmt.Sprint(s.Δslice.ValueSlot); }

public partial struct gauge {
    internal nint n;
}

internal static void Set⁔(/*this*/ ref gauge g, @string s) { (g.n, _) = strconv.Atoi(s); }

internal static @string Show⁔(/*this*/ gauge g) { return "gauge "u8 + strconv.Itoa(g.n); }

public static ж<gauge> NewGauge(nint n) { return Ꮡ(new gauge(n)); }

public partial struct level /*num:nint*/;

internal static @string Show⁔(/*this*/ level l) { return "level "u8 + strconv.Itoa((nint)l); }

public static Levels DefaultLevels() { return new Levels{["a"] = 3}; }

} // end lib_package
