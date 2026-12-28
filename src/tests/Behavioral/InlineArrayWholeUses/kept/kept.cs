namespace go.InlineArrayWholeUses;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class kept_package {

[global::go.golib.GoInlineLayout(Size = 20, Align = 4), StructLayout(LayoutKind.Explicit, Size = 20)] partial struct rec {
    [FieldOffset(0)] public uint32 Id;
    [FieldOffset(4)] public array4<uint32> A;
}

internal static ж<rec> at(slice<byte> b) { return Ꮡ(b, 0).Reinterpret<byte, rec>(); }

internal static /*[4]*/ ж<array<uint32>> ofSlice(slice<uint32> s) { return Ꮡ(array<uint32>.Alias(s, 4)); }
internal static /*[4]*/ ж<array<uint32>> ofPointer(@unsafe.Pointer p) { return @unsafe.Pointer.ToArray<uint32>(p, 4); }
internal static /*[4]*/ ж<array<uint32>> ofElement(ж<uint32> p) { return array<uint32>.AliasPointer(p, 4); }

internal static void use(@string name, /*[4]*/ ж<array<uint32>> Ꮡp, ж<rec> Ꮡr) {
    ref var p = ref Ꮡp.DerefOrNull();
    ref var r = ref Ꮡr.DerefOrNull();

    p[2] = 5;
    fmt.Println(name, p[2], r.A[2], /* len(p) */ (nint)4, p, Ꮡp.OrTypedNil(4L));
    p.Assign(array<uint32>([1, 2, 3, 4]));
    var total = (uint32)0;

    foreach (var (_, v) in range(p)) {
        total += v;
    }

    var s = p[1..];
    s[0] = 9;
    fmt.Println(name, total, s, r.A.ΔCopy(), ((any)Ꮡp.OrTypedNil(4L))._<ж<array<uint32>>>(4).Value, @unsafe.Pointer.FromPinnedBox(Ꮡp) == @unsafe.Pointer.FromPinnedBox(Ꮡr.ᏑA.ΔInlineArray<uint32>()));
}

public static void Run() {
    _ = (Func<slice<byte>, ж<rec>>)(at);
    var rs = new slice<rec>(4, () => new());
    use("slice", ofSlice(Ꮡ(rs, 1).ᏑA.ΔInlineSlice<uint32>()[..]), Ꮡ(rs, 1));
    use("pointer", ofPointer(@unsafe.Pointer.FromPinnedBox(Ꮡ(rs, 2).ᏑA.ΔInlineArray<uint32>())), Ꮡ(rs, 2));
    use("element", ofElement(Ꮡ(rs, 3).ᏑA.ΔInlineArray<uint32>().at<uint32>(0)), Ꮡ(rs, 3));

    var r = @new<rec>();
    use("new", ofPointer(@unsafe.Pointer.FromPinnedBox(r.ᏑA.ΔInlineArray<uint32>())), r);
    fmt.Println(rs);
}

} // end kept_package
