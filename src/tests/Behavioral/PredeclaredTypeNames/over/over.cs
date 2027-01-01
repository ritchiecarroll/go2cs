global using Δerror = object;
global using Δint = object;
global using Δrecord = object;
global using Δuint = go.fmt_package.Stringer;
global using ΔSystem = object;
global using Token = object;
global using plain = object;
global using Δmath = object;
global using Δinternal = go.fmt_package.Stringer;
global using Δimage = go.slice<byte>;
global using Δhash = go.PredeclaredTypeNames.over_package.Δhashᴛ1;

namespace go.PredeclaredTypeNames;

using fmt = fmt_package;

partial class over_package {

public partial struct Δhashᴛ1 /*dyn*/ {
    public uint32 N;
}

public static Δimage Image(uint8 n) { return [n, (uint8)(n + 1)]; }
public static Δhash Sum(Δimage Δimage) { return new Δhash((uint32)Δimage[0] + (uint32)Δimage[1]); }

partial struct dec {
}

internal static Token Token⁔(/*this*/ dec _) { return (nint)1; }

partial struct Holder {
    public Δerror E;
    public slice<Δint> I;
    public map<Δrecord, Δuint> R;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object twoˢ = (@string)"two"u8;

public static /*[3]*/ array<Δint> Ints() { return array<Δint>([(nint)1, twoˢ, default]); }
public static slice<Δerror> Errors() { return [(nint)1]; }
public static Δrecord /*r*/ Record() { return (@string)"r"; }
public static map<Δint, ж<Δrecord>> Records() { return new map<Δint, ж<Δrecord>>{[(nint)1] = default}; }
public static any Each(Func<Δint, Δuint> f) { return global::go.golib.DeclaredType.Of<Func<Δint, Δuint>>(f, typeof(Func<Δintᴅ, Δuintᴅ>)); }

public static void Show() {
    var ints = Ints();
    var evalᴛ1 = ints[..];
    var evalᴛ2 = Errors();
    var evalᴛ3 = Records();
    fmt.Printf("%T %T %T %T\n"u8, global::go.golib.DeclaredType.Of(ints.Clone(), typeof(array<Δintᴅ>)), global::go.golib.DeclaredType.Of(evalᴛ1, typeof(slice<Δintᴅ>)), global::go.golib.DeclaredType.Of(evalᴛ2, typeof(slice<Δerrorᴅ>)), global::go.golib.DeclaredType.Of(evalᴛ3, typeof(map<Δintᴅ, ж<Δrecordᴅ>>)));
    fmt.Printf("%T %T %T %T\n"u8, global::go.golib.DeclaredType.Of(slice<ΔSystem>([(nint)1]), typeof(slice<ΔSystemᴅ>)), global::go.golib.DeclaredType.Of(slice<Token>([new dec().Token()]), typeof(slice<Tokenᴅ>)), global::go.golib.DeclaredType.Of(slice<plain>([(nint)2]), typeof(slice<plainᴅ>)), global::go.golib.DeclaredType.Of(new Δuint[]{}.array(2), typeof(array<Δuintᴅ>)));
    fmt.Printf("%T %T %T\n"u8, Each(default), global::go.golib.DeclaredType.Of(new channel<Δerror>(0), typeof(channel<Δerrorᴅ>)), global::go.golib.DeclaredType.Of(@new<Δint>(), typeof(ж<Δintᴅ>)));
    var (_, isInts) = ((any)global::go.golib.DeclaredType.Of(ints.Clone(), typeof(array<Δintᴅ>))).AsGoType(typeof(array<Δintᴅ>))._<array<Δint>>(ᐧ, 3);
    var (_, isErrors) = ((any)global::go.golib.DeclaredType.Of(ints.Clone(), typeof(array<Δintᴅ>))).AsGoType(typeof(array<Δerrorᴅ>))._<array<Δerror>>(ᐧ, 3);
    var (_, isAnys) = ((any)global::go.golib.DeclaredType.Of(ints.Clone(), typeof(array<Δintᴅ>))).AsGoType(typeof(array<any>))._<array<any>>(ᐧ, 3);
    var (_, isInt) = ((any)(nint)7)._<Δint>(ᐧ);
    var (_, isUint) = ((any)(nint)7)._<Δuint>(ᐧ);
    fmt.Println(isInts, isErrors, isAnys, isInt, isUint);

    fmt.Printf("%T %T %T %v\n"u8, global::go.golib.DeclaredType.Of(slice<Δmath>([(nint)1]), typeof(slice<Δmathᴅ>)), global::go.golib.DeclaredType.Of(new Δinternal[]{}.array(1), typeof(array<Δinternalᴅ>)), new map<uint8, Δimage>{}, new Δhash(4));

    switch (((any)global::go.golib.DeclaredType.Of(Errors(), typeof(slice<Δerrorᴅ>))).type()) {
    case {} ᴛ0 when ᴛ0.AsGoType(typeof(slice<Δintᴅ>))._<slice<Δint>>(out var _):
    case {} ᴛ1 when ᴛ1.AsGoType(typeof(slice<Δrecordᴅ>))._<slice<Δrecord>>(out var _):
    case slice<any> _: {
        fmt.Println("another type");
        break;
    }
    case {} ᴛ0 when ᴛ0.AsGoType(typeof(slice<Δerrorᴅ>))._<slice<Δerror>>(out var _): {
        fmt.Println("[]error");
        break;
    }}

}

} // end over_package
