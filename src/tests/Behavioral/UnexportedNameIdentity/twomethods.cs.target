namespace go;

using fmt = fmt_package;
using lib = UnexportedNameIdentity.lib_package;
using mid = UnexportedNameIdentity.mid_package;
using UnexportedNameIdentity;

partial class main_package {

partial interface sealedHere :
    lib.Sealed,
    sealer
{
    new @string seal();
}
partial interface sealerToo {
    @string seal();
    nint other();
}
partial interface severalTimes :
    sealer,
    sealerToo,
    lib.Sealed,
    lib.Only
{
    new @string seal();
}
partial interface threeSeals :
    mid.Sealing,
    sealer
{
    new @string seal();
}
partial interface oneMore :
    sealedHere
{
    nint extra();
    new @string seal();
}
partial interface genericSealed<T> :
    lib.Sealed,
    sealer
{
    T get();
    new @string seal();
}

partial struct all {
    /*embed*/ public UnexportedNameIdentity.lib_package.V V;
}

internal static @string seal(this all _) { return "here"; }
internal static nint other(this all _) { return 1; }
internal static nint extra(this all _) { return 2; }
internal static float64 get(this all _) { return 3.5D; }

partial struct byPointer {
    /*embed*/ public ж<UnexportedNameIdentity.lib_package.Counter> Counter;
    internal nint calls;
}

internal static @string seal(this ref byPointer b) {
    b.calls++;
    return "here by pointer";
}

partial struct overThree {
    /*embed*/ public UnexportedNameIdentity.mid_package.Own Own;
}

internal static @string seal(this overThree _) { return "here over mid"; }

partial struct holdsBoth {
    /*embed*/ internal sealedHere sealedHere;
}

internal static partial @string callBoth(sealedHere b) { return ((sealer)(b)).seal() + ", "u8 + lib.Seal(b); }

internal static partial @string callGeneric<T>(T b)
    where T : sealedHere
{
    b = b.ΔCopy();

    return b.seal() + ", "u8 + b.Dec();
}

internal static partial @string callFunc(Func<@string> f) { return f(); }
internal static partial @string callExpr(Func<sealedHere, @string> f) { return f(new all(new lib.V(Name: "expr"))); }

internal static partial void twoMethods() {
    ref var a = ref heap<all>(new all(new lib.V(Name: "a")), out var Ꮡa);
    sealedHere both = a;
    fmt.Println(((sealer)(both)).seal(), lib.Seal(both), callBoth(new allжsealedHere(Ꮡa)), callGeneric(both), callGeneric(a), callFunc(both.seal), callExpr(((Func<sealedHere, @string>)([GoWrapper("sealedHere.seal")] (p0) => builtin.wrapperRecv(p0).seal()))));

    severalTimes several = a;
    fmt.Println(((sealer)(several)).seal(), several.other(), lib.Seal(several), lib.SealOnly(several));

    var p = Ꮡ(new byPointer(Counter: Ꮡ(new lib.Counter())));
    both = new byPointerжsealedHere(p);
    fmt.Println(callBoth(both), p.calls, p.N);

    threeSeals three = new overThree(new mid.Own(Sealed: a));
    fmt.Println(((sealer)(three)).seal(), lib.Seal(three), mid.Seal(three), ((sealer)three).seal());

    oneMore more = a;
    fmt.Println(((sealer)(more)).seal(), more.extra(), lib.Seal(more));
    both = new holdsBoth(more);
    fmt.Println(callBoth(both));

    genericSealed<float64> generic = a;
    fmt.Println(((sealer)(generic)).seal(), generic.get(), lib.Seal(generic));

    foreach (var (_, value) in range(slice<any>([a, Ꮡa, p.OrTypedNil(), p.Value, three, new holdsBoth(a), new lib.V(), new plain(a), new value(), new own(a), new beside(Sealed: a)]))) {
        var (b, isBoth) = value._<sealedHere>(ᐧ);
        var (_, isThree) = value._<threeSeals>(ᐧ);
        fmt.Print(isBoth, isThree);
        if (isBoth) {
            fmt.Print(" ", callBoth(b));
        }
        fmt.Printf(" %T\n"u8, value);
    }
}

} // end main_package
