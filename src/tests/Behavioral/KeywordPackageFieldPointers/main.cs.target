namespace go;

using fmt = fmt_package;
using @params = KeywordPackageFieldPointers.params_package;
using KeywordPackageFieldPointers;

partial class main_package {

internal static readonly ж<@params.ClientConfig> Ꮡglobal = new StaticBox<@params.ClientConfig>(new @params.ClientConfig(nil));
internal static ref @params.ClientConfig global => ref ((StaticBox<@params.ClientConfig>)Ꮡglobal).ValueSlot;

partial struct holder {
    internal @params.ClientConfig cfg;
}

internal static nint embeddedOfCopy(@params.ClientConfig cʗp) {
    ref var c = ref heap(cʗp.ΔClone(), out var Ꮡc);

    var p = Ꮡc.ᏑChainConfig;
    p.ID++;
    return c.ID;
}

internal static nint promotedOnCopy(@params.ClientConfig c) {
    c = c.ΔClone();

    return c.ChainConfig.Add("x");
}

internal static nint embedded(ж<@params.ClientConfig> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    var p = Ꮡc.ᏑChainConfig;
    p.ID++;
    return c.ID;
}

internal static nint promoted(ж<@params.ClientConfig> c) { return c.of(@params.ClientConfig.ᏑChainConfig).Add("x"); }

internal static nint embeddedOfGlobal() {
    var p = Ꮡglobal.ᏑChainConfig;
    p.ID++;
    return global.ID;
}

internal static nint promotedOnGlobal() { return Ꮡglobal.of(@params.ClientConfig.ᏑChainConfig).Add("x"); }
internal static nint promotedThroughField(ж<holder> h) { return h.Ꮡcfg.of(@params.ClientConfig.ᏑChainConfig).Add("x"); }
internal static ж<@params.ChainConfig> embeddedThroughField(ж<holder> h) { return h.Ꮡcfg.ᏑChainConfig; }

internal static ж<nint> fieldOfCopy(@params.ClientConfig cʗp) {
    ref var c = ref heap(cʗp.ΔClone(), out var Ꮡc);

    return Ꮡc.ᏑThreshold;
}

internal static ж<nint> field(ж<@params.ClientConfig> c) { return c.ᏑThreshold; }
internal static ж<nint> promotedField(ж<@params.ClientConfig> c) { return c.of(@params.ClientConfig.ᏑID); }

internal static ж<slice<@string>> promotedFieldOfCopy(@params.ClientConfig cʗp) {
    ref var c = ref heap(cʗp.ΔClone(), out var Ꮡc);

    return Ꮡc.of(@params.ClientConfig.ᏑForks);
}

internal static ж<nint> fieldOfElement(slice<@params.ClientConfig> c) { return Ꮡ(c, 0).ᏑThreshold; }
internal static nint promotedOnElement(slice<@params.ClientConfig> c) { return c[0].ChainConfig.Add("x"); }

internal static Func<nint> methodValue(@params.ClientConfig cʗp) {
    ref var c = ref heap(cʗp.ΔClone(), out var Ꮡc);

    return Ꮡc.Total;
}

internal static Func<@string, nint> promotedValue(@params.ClientConfig cʗp) {
    ref var c = ref heap(cʗp.ΔClone(), out var Ꮡc);

    return Ꮡc.Add;
}
internal static slice<byte> arrayField(ref @params.ClientConfig c) { return c.Hash[..]; }

internal static partial void main() {
    ref var c = ref heap(new @params.ClientConfig(), out var Ꮡc);
    var h = Ꮡ(new holder());
    var s = slice<@params.ClientConfig>([c.ΔClone()]);

    fmt.Println(embeddedOfCopy(c), promotedOnCopy(c), c.ID, c.Forks);
    fmt.Println(embedded(Ꮡc), promoted(Ꮡc), c.ID, c.Forks);
    fmt.Println(embeddedOfGlobal(), promotedOnGlobal(), global.ID, global.Forks);

    embeddedThroughField(h).ID = 7;
    fmt.Println(promotedThroughField(h), h.cfg.ID, h.cfg.Forks);

    fieldOfCopy(c).Value = 5;
    fmt.Println(c.Threshold);
    field(Ꮡc).Value = 6;
    promotedField(Ꮡc).Value = 8;
    fmt.Println(c.Threshold, c.ID);

    fmt.Println(len(promotedFieldOfCopy(c).ValueSlot));
    fieldOfElement(s).Value = 9;
    fmt.Println(promotedOnElement(s), s[0].Threshold, s[0].Forks);

    fmt.Println(methodValue(c)(), promotedValue(c)("y"), c.Forks);
    arrayField(ref c)[1] = 3;
    fmt.Println(c.Hash);
}

} // end main_package
