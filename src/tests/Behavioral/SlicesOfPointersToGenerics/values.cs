namespace go;

using bytes = bytes_package;
using fmt = fmt_package;
using netip = net.netip_package;
using time = time_package;
using lib = SlicesOfPointersToGenerics.lib_package;
using SlicesOfPointersToGenerics;
using net;

partial class main_package {

partial struct own /*num:nint*/;

internal static @string String(this own o) { return fmt.Sprint("own", (nint)o); }

partial struct pt {
    internal nint n;
}

internal static @string String(this ref pt p) { return fmt.Sprint("pt", p.n); }

internal static partial void values() {
    fmt.Println(lib.Has<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(slice<time.Duration>([1, 2]), (time.Duration)2), lib.At<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(slice<time.Duration>([1, 2]), (time.Duration)2), lib.At<time.Month, lib.KeyedΔshapeDyn<time.Month>>(slice<time.Month>([1]), (time.Month)2));
    fmt.Println(lib.Join<time.Month, lib.fmtꓸStringerΔshapeDyn<time.Month>>(slice<time.Month>([1, 2])), lib.Strings<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>(time.Second, time.Hour), lib.Upper<time.Weekday, lib.fmtꓸStringerΔshapeDyn<time.Weekday>>(slice<time.Weekday>([0])));
    fmt.Println(lib.Join<own, lib.fmtꓸStringerΔshapeDyn<own>>(slice<own>([1])), lib.Strings<own, lib.fmtꓸStringerΔshapeDyn<own>>((own)2), lib.Has<own, lib.KeyedΔshapeDyn<own>>(slice<own>([1]), (own)1));
    var (a, b) = (Ꮡ(new pt(1)), Ꮡ(new pt(2)));
    fmt.Println(lib.Join<ж<pt>, lib.fmtꓸStringerΔshapeDyn<ж<pt>>>(slice<ж<pt>>([a, b])), lib.Strings<ж<pt>, lib.fmtꓸStringerΔshapeDyn<ж<pt>>>(a), lib.At<ж<pt>, lib.KeyedΔshapeDyn<ж<pt>>>(slice<ж<pt>>([a, b]), b), lib.Upper<ж<pt>, lib.fmtꓸStringerΔshapeDyn<ж<pt>>>(slice<ж<pt>>([b])));
    fmt.Println(lib.Join<fmt.Stringer, lib.fmtꓸStringerΔshapeOf<fmt.Stringer>>(slice<fmt.Stringer>([new ptжStringer(a), ((own)3), new time_DurationᴠStringer(time.Second)])), lib.Strings<fmt.Stringer, lib.fmtꓸStringerΔshapeOf<fmt.Stringer>>(new ptжStringer(a), (own)4));
    var x = netip.MustParseAddr("1.2.3.4");
    fmt.Println(lib.Join<netip.Addr, lib.fmtꓸStringerΔshapeDyn<netip.Addr>>(slice<netip.Addr>([x])), lib.At<netip.Addr, lib.KeyedΔshapeDyn<netip.Addr>>(slice<netip.Addr>([x]), x), lib.Strings<ж<bytes.Buffer>, lib.fmtꓸStringerΔshapeDyn<ж<bytes.Buffer>>>(bytes.NewBufferString("buf")));
    var f = lib.Join<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>;
    Funcꓸꓸꓸ<ж<pt>, slice<@string>> g = lib.Strings<ж<pt>, lib.fmtꓸStringerΔshapeDyn<ж<pt>>>;
    fmt.Println(f([3]), g(a, b), len(lib.Strings<own, lib.fmtꓸStringerΔshapeDyn<own>>()), lib.Join<ж<pt>, lib.fmtꓸStringerΔshapeDyn<ж<pt>>>(default) == ""u8);
}

} // end main_package
