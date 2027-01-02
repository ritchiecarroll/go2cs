namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using option = ZeroSizeEmbedOfOtherPackage.option_package;
using adapter = ZeroSizeEmbedOfOtherPackage.option.adapter_package;
using System.Runtime.InteropServices;
using ZeroSizeEmbedOfOtherPackage;
using ZeroSizeEmbedOfOtherPackage.option;
using ꓸꓸꓸoptionꓸClientOption = variadic<ZeroSizeEmbedOfOtherPackage.option_package.ClientOption>;

partial class main_package {

partial struct config {
    internal bool useJSON;
    internal nint limit;
}

partial interface storageOption :
    option.ClientOption
{
    void ApplyStorage(ж<config> _);
}

[StructLayout(LayoutKind.Explicit, Size = 1)] partial struct withJSON {
    [FieldOffset(0)] /*embed*/ public readonly ZeroSizeEmbedOfOtherPackage.option.adapter_package.Embeddable Embeddable;
    [FieldOffset(0)] internal bool useJSON;
}

public static option.ClientOption WithJSON() { return new withJSONжClientOption(Ꮡ(new withJSON(useJSON: true))); }

internal static void ApplyStorage(this ref withJSON w, ж<config> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    c.useJSON = w.useJSON;
}

[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct withLimit {
    [FieldOffset(0)] /*embed*/ public readonly ZeroSizeEmbedOfOtherPackage.option_package.Marker Marker;
    [FieldOffset(0)] internal nint limit;
}

public static option.ClientOption WithLimit(nint limit) { return new withLimitжClientOption(Ꮡ(new withLimit(limit: limit))); }

internal static void ApplyStorage(this ref withLimit w, ж<config> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    c.limit = w.limit;
}

[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct plain {
    [FieldOffset(0)] internal int32 n;
    [FieldOffset(4)] /*embed*/ public readonly ZeroSizeEmbedOfOtherPackage.option.adapter_package.Embeddable Embeddable;
    [FieldOffset(4)] internal int32 m;
}

internal static partial config /*c*/ newConfig(ж<adapter.Settings> settings, params ꓸꓸꓸoptionꓸClientOption optionsʗp) {
    ref var c = ref heap(new config(), out var Ꮡc);
    var options = optionsʗp.sslice();

    foreach (var (_, o) in range(options)) {
        o.Apply(settings);

        var (s, ok) = o._<storageOption>(ᐧ); if (ok) {
            s.ApplyStorage(Ꮡc);
        }
    }

    return c;
}

internal static partial void main() {
    var settings = Ꮡ(new adapter.Settings());
    fmt.Printf("%+v\n"u8, newConfig(settings, WithJSON(), WithLimit(3), new plainжClientOption(Ꮡ(new plain(n: 1, m: 2)))));
    fmt.Println(settings.Applied);

    ref var value = ref heap(new withJSON(), out var Ꮡvalue);
    value.useJSON = true;
    Ꮡvalue.of(withJSON.ᏑEmbeddable).Apply(settings);
    var apply = Ꮡvalue.Apply;
    apply(settings);
    var evalᴛ1 = value.Embeddable.Kind();
    fmt.Println(value.useJSON, evalᴛ1, len(settings.Applied));

    ref var p = ref heap<plain>(new plain(n: 5, m: 6), out var Ꮡp);
    Ꮡp.of(plain.ᏑEmbeddable).Apply(settings);
    plain.ᏑEmbeddable(ref p).Apply(settings);
    plain.ᏑEmbeddable(ref p) = new adapter.Embeddable();
    var evalᴛ2 = p.Embeddable.Kind();
    fmt.Println(p.n, p.m, /* unsafe.Sizeof(p) */ (uintptr)8, evalᴛ2, len(settings.Applied));

    foreach (var (_, v) in range(slice<any>([value, Ꮡvalue, p, Ꮡp, new withLimit(), Ꮡ(new withLimit())]))) {
        var (_, isOption) = v._<option.ClientOption>(ᐧ);
        fmt.Println(reflect.TypeOf(v), reflect.TypeOf(v).NumMethod(), isOption);
    }

    heads();
    defined();
}

} // end main_package
