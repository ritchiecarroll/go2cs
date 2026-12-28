namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct pt_in /*dyn*/ {
    internal uint16 a, b;
}

partial struct pt {
    internal int32 x, y;
    internal pt_in @in;
    internal array<int32> z = new(3);
}

partial struct nums {
    internal int32 a;
    internal int64 b;
    internal array<uint16> c = new(2);
    internal float32 d;
}

partial struct rec {
    internal int32 n;
    internal @string s;
    internal int64 m;
}

internal static uintptr num<T>(ж<T> p) { return (uintptr)p; }

internal static ж<T> at<T>(uintptr n) { return @unsafe.Pointer.To<T>((@unsafe.Pointer)n); }

internal static void churn() {
    slice<slice<byte>> keep = default;
    for (nint i = 0; i < 300; i++) {
        keep = append(keep, new slice<byte>(4096));
    }
    runtime.GC();
    runtime.KeepAlive(keep);
}

internal static readonly ж<array<uint8>> Ꮡtable = new StaticBox<array<uint8>>(array<uint8>(64, [1, 2, 3]));
internal static ref array<uint8> table => ref ((StaticBox<array<uint8>>)Ꮡtable).ValueSlot;
internal static readonly ж<array<array<int32>>> Ꮡtables = new StaticBox<array<array<int32>>>(new array<array<int32>>(4, () => new(8)));
internal static ref array<array<int32>> tables => ref ((StaticBox<array<array<int32>>>)Ꮡtables).ValueSlot;
internal static readonly ж<int64> Ꮡone = new StaticBox<int64>(5);
internal static ref int64 one => ref ((StaticBox<int64>)Ꮡone).ValueSlot;
internal static readonly ж<nums> Ꮡwhole = new StaticBox<nums>(new nums());
internal static ref nums whole => ref ((StaticBox<nums>)Ꮡwhole).ValueSlot;
internal static readonly ж<array<nums>> Ꮡmany = new StaticBox<array<nums>>(new array<nums>(3, () => new()));
internal static ref array<nums> many => ref ((StaticBox<array<nums>>)Ꮡmany).ValueSlot;

internal static partial /*[7]*/ array<uintptr> pkgNumbers() {
    var pt = Ꮡtable;
    return array<uintptr>([num(Ꮡtable.at<uint8>(0)), num(Ꮡtables.at<array<int32>>(2).at<int32>(0)), num(Ꮡone), num(Ꮡwhole), num(Ꮡwhole.Ꮡd), num(Ꮡmany.at<nums>(1).Ꮡb), num(pt.at<uint8>(5))]);
}

internal static void pkg() {
    var n = pkgNumbers();
    for (nint i = 0; i < 400; i++) {
        var b = new slice<int64>(4 + i % 7);
        at<int64>(num(Ꮡ(b, 0)) + 8).Value = (int64)i;
        runtime.KeepAlive(b);
    }
    churn();
    churn();
    fmt.Println("package", n == pkgNumbers());
    at<uint8>(n[0] + 3).Value = 4;
    at<uint8>(n[6]).Value = 6;
    at<int32>(n[1] + 8).Value = 9;
    at<int64>(n[2]).Value++;
    at<int32>(n[3]).Value = 1;
    at<float32>(n[4]).Value = 2.5F;
    at<int64>(n[5]).Value = 7;
    fmt.Println(table[..8], tables[2], one, whole, many);
    fmt.Println(at<uint8>(n[0] + 3) == Ꮡtable.at<uint8>(3), at<int32>(n[1] + 8) == Ꮡtables.at<array<int32>>(2).at<int32>(2), at<int64>(n[2]) == Ꮡone, at<float32>(n[4]) == Ꮡwhole.Ꮡd, at<int64>(n[5]) == Ꮡmany.at<nums>(1).Ꮡb);
    fmt.Println("end", at<uint8>(n[0] + 64) == Ꮡtable.at<uint8>(63), at<uint8>(n[0] + 63) == Ꮡtable.at<uint8>(63), @unsafe.Slice(at<uint8>(n[0]), 8));
}

partial struct entry {
    internal uintptr name;
    internal uint32 size;
    internal uintptr next;
}

internal static slice<byte> shared;

internal static void written() {
    shared = new slice<byte>(512);
    var buf = shared;
    var size = /* unsafe.Sizeof(entry{}) */ (uintptr)24;
    var @base = num(Ꮡ(buf, 0));
    for (var i = (uintptr)0; i < 3; i++) {
        var e = Ꮡ(buf, i * size).Reinterpret<byte, entry>();
        e.name = @base + 256 + i * 8;
        e.size = (uint32)copy(buf.slice((nint)(256 + i * 8)), slice<@string>(["one", "two", "three"])[i]);
        if (i < 2) {
            e.next = @base + (i + 1) * size;
        }
    }
    for (var e = at<entry>(@base); e != nil; e = at<entry>(e.next)) {
        churn();
        var evalᴛ1 = at<byte>(e.name);
        var evalᴛ2 = at<byte>(e.name);
        fmt.Print((@string)@unsafe.Slice(evalᴛ1, e.size), " ", evalᴛ2 == Ꮡ(buf, e.name - @base), " ");
    }
    fmt.Println("written");
    runtime.KeepAlive(buf);
}

internal partial struct main_st /*dyn*/ {
    internal uintptr p;
    internal nint k;
}

internal static void main() {
    var s = new slice<int64>(5);
    var n = num(Ꮡ(s, 0)) + 16;
    var y = at<int64>(n);
    fmt.Println("slice", y == Ꮡ(s, 2), num(y) == num(Ꮡ(s, 2)), @unsafe.Pointer.FromPinnedBox(y) == @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 2)));
    var m = new map<ж<int64>, @string>{[Ꮡ(s, 2)] = "two", [Ꮡ(s, 4)] = "four"};
    var evalᴛ1 = at<int64>(n + 16);
    fmt.Println("map", m[y], m[evalᴛ1]);
    var um = new map<@unsafe.Pointer, @string>{[@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 2))] = "two"};
    fmt.Println("umap", um[(@unsafe.Pointer)n]);
    nint steps = 0;
    for (var p = num(Ꮡ(s, 0)); steps < 10 && at<int64>(p) != Ꮡ(s, 3); p += 8) {
        steps++;
    }
    fmt.Println("walk", steps);
    y.Value = 7;
    churn();
    y.Value += 1;
    fmt.Println("held", s, y.Value, y == Ꮡ(s, 2));

    ref var arr = ref heap(new array<pt>(4, () => new()), out var Ꮡarr);
    var pa = Ꮡarr;
    var b = num(pa);
    var sz = /* unsafe.Sizeof(arr[0]) */ (uintptr)24;
    fmt.Println("array", at<pt>(b + 2 * sz) == pa.at<pt>(2), at<int32>(b + 2 * sz + 4) == pa.at<pt>(2).Ꮡy, at<uint16>(b + sz + 10) == pa.at<pt>(1).Ꮡin.of(pt_in.Ꮡb), at<int32>(b + 3 * sz) == pa.at<pt>(3).Ꮡx);
    fmt.Println("inner", at<int32>(b + sz + 16) == pa.at<pt>(1).at(pt.Ꮡz, 1), at<array<int32>>(b + sz + 12) == pa.at<pt>(1).Ꮡz);
    at<int32>(b + 2 * sz + 4).Value = 5;
    at<uint16>(b + sz + 10).Value = 6;
    at<pt>(b + 3 * sz).Value.AssignFrom(new pt(x: 1, y: 2));
    fmt.Println(arr);

    var v = Ꮡ(new nums(1, 2, array<uint16>([3, 4]), 5F));
    var k = num(v);
    fmt.Println("struct", at<int64>(k + 8) == v.Ꮡb, at<float32>(k + 20) == v.Ꮡd, at<int32>(k) == v.Ꮡa, at<nums>(k) == v);
    k = num(v.Ꮡd) - 12;
    fmt.Println("back", at<int64>(k) == v.Ꮡb, at<int64>(k).Value);
    ref var x = ref heap(new array<float64>(2), out var Ꮡx);
    x[1] = 2.5D;
    var bits = at<uint64>(num(Ꮡx.at<float64>(0)) + 8);
    fmt.Printf("bits %x\n"u8, bits.Value);
    bits.Value = 0x4010000000000000UL;
    fmt.Println(x);

    var by = new slice<byte>(16);
    var w = at<uint32>(num(Ꮡ(by, 0)) + 4);
    w.Value = 0x01020304;
    churn();
    w.Value++;
    fmt.Println("bytes", by, w == Ꮡ(by, 4).Reinterpret<byte, uint32>());

    var rs = new slice<rec>(3);
    var r = num(Ꮡ(rs, 0));
    fmt.Println("refs", at<rec>(r + /* unsafe.Sizeof(rs[0]) */ (uintptr)32) == Ꮡ(rs, 1), at<int64>(r + 2 * /* unsafe.Sizeof(rs[0]) */ (uintptr)32 + /* unsafe.Offsetof(rs[0].m) */ (uintptr)24) == Ꮡ(rs, 2).Ꮡm, at<@string>(r + 8) == Ꮡ(rs, 0).Ꮡs);

    var q = reflect.NewAt(reflect.TypeOf((uint64)0), (@unsafe.Pointer)(num(Ꮡ(s, 0)) + 8));
    q.Elem().SetUint(99);
    var evalᴛ2 = reflect.TypeOf((int64)0);
    var evalᴛ3 = num(Ꮡ(s, 0));
    var evalᴛ4 = reflect.NewAt(evalᴛ2, (@unsafe.Pointer)(evalᴛ3 + 8));
    var evalᴛ5 = evalᴛ4.Interface();
    fmt.Println("newat", s[1], evalᴛ5._<ж<int64>>() == Ꮡ(s, 1));

    var end = num(Ꮡ(s, 4)) + 8;
    fmt.Println("end", end - num(Ꮡ(s, 0)), at<int64>(end) == Ꮡ(s, 4), at<int64>(end - 8) == Ꮡ(s, 4));
    ref var alone = ref heap(new int64(), out var Ꮡalone);
    var po = Ꮡalone;
    fmt.Println("one", at<int64>(num(po) + 8 - 8) == po, at<int32>(num(po) + 4) != nil);
    var st = new main_st(num(Ꮡ(s, 0)), 3);
    fmt.Println("kept", at<int64>(st.p + (uintptr)st.k * 8) == Ꮡ(s, 3));
    runtime.KeepAlive(s);
    runtime.KeepAlive(v.OrTypedNil());
    pkg();
    written();
}

} // end main_package
