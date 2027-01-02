namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using sync;

partial class main_package {

partial struct @in {
    internal uint16 x;
    internal uint32 y;
}

partial struct T {
    internal int32 a;
    internal int64 b;
    internal ж<nint> p;
    /*embed*/ internal @in @in;
    internal @string s;
    internal uint32 c;
    internal array<int16> arr = new(4);
    internal Action f;
}

internal static uintptr num<E>(ж<E> p) { return (uintptr)p; }

internal static void check(@string title, ж<T> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    var @base = (uintptr)Ꮡt;
    fmt.Println(title, "distance", (uintptr)Ꮡt.Ꮡa - @base, (uintptr)Ꮡt.Ꮡb - @base, (uintptr)@unsafe.Pointer.FromBox(Ꮡt.Ꮡp) - @base,
        (uintptr)Ꮡt.Ꮡin - @base, (uintptr)Ꮡt.Ꮡin.Ꮡy - @base, (uintptr)Ꮡt.Ꮡs - @base, (uintptr)Ꮡt.Ꮡc - @base, (uintptr)Ꮡt.Ꮡf - @base);
    fmt.Println(title, "generic", num(Ꮡt.Ꮡa) - num(Ꮡt), num(Ꮡt.Ꮡb) - num(Ꮡt.Ꮡa), num(Ꮡt.Ꮡc) - num(Ꮡt.of(T.Ꮡy)));
    fmt.Println(title, "first", (uintptr)Ꮡt.Ꮡa == @base, num(Ꮡt.of(T.Ꮡx)) == num(Ꮡt.Ꮡin));
    var m = new map<uintptr, @string>{
        [(uintptr)@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡt), /* unsafe.Offsetof(t.b) */ (uintptr)8)] = "b",
        [@base + /* unsafe.Offsetof(t.c) */ (uintptr)48] = "c",
        [(uintptr)Ꮡt.of(T.Ꮡy)] = "y"
    };
    fmt.Println(title, "map", m[(uintptr)Ꮡt.Ꮡb], m[(uintptr)Ꮡt.Ꮡc], m[@base + /* unsafe.Offsetof(t.in) */ (uintptr)24 + /* unsafe.Offsetof(t.in.y) */ (uintptr)4]);
    runtime.GC();
    fmt.Println(title, "after GC", m[(uintptr)Ꮡt.Ꮡb], m[(uintptr)Ꮡt.Ꮡc], (uintptr)Ꮡt.Ꮡb - (uintptr)Ꮡt);

    (@unsafe.Pointer.To<int64>((@unsafe.Pointer)(uintptr)Ꮡt.Ꮡb)).Value = 11;
    (@unsafe.Pointer.To<uint32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡt.Ꮡb), /* unsafe.Offsetof(t.c) */ (uintptr)48 - /* unsafe.Offsetof(t.b) */ (uintptr)8))).Value = 12;
    (@unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡt.Ꮡb), -8))).Value = 13;
    atomic.AddUint32(Ꮡt.of(T.Ꮡy), 14);
    fmt.Println(title, "stores", t.a, t.b, t.y, t.c);

    var bytes = @unsafe.Slice(Ꮡt.Ꮡb.Reinterpret<int64, byte>(), 8);
    bytes[1] = 1;
    @unsafe.ArrayPointer<byte>.Of(Ꮡt.Ꮡb, 8).ElementRef(2) = 1;
    (@unsafe.Pointer.To<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡt.Ꮡb), 3))).Value = 1;
    (@unsafe.Pointer.To<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡt.Ꮡb), 4))).Value = 1;
    @unsafe.ArrayPointer<uint16>.Store(@unsafe.ArrayPointer<uint16>.Of(Ꮡt.Ꮡc, 2), array<uint16>([1, 2]));
    fmt.Println(title, "bytes", t.b, t.c, bytes);

    var v = reflect.ValueOf(Ꮡt.OrTypedNil()).Elem();
    fmt.Println(title, "reflect", v.Field(1).UnsafeAddr() - v.UnsafeAddr(), v.Field(1).Addr().Pointer() == (uintptr)Ꮡt.Ꮡb, v.Field(1).UnsafeAddr() == (uintptr)Ꮡt.Ꮡb,
        fmt.Sprintf("%p"u8, Ꮡt.Ꮡb) == fmt.Sprintf("0x%x"u8, (uintptr)Ꮡt.Ꮡb));
    @unsafe.Pointer q = @unsafe.Pointer.FromPinnedBox(Ꮡt.Ꮡc);
    fmt.Println(title, "pointers", @unsafe.Add(q, -(nint)/* unsafe.Offsetof(t.c) */ (uintptr)48) == @unsafe.Pointer.FromPinnedBox(Ꮡt), @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡt.Ꮡa), 8) == @unsafe.Pointer.FromPinnedBox(Ꮡt.Ꮡb), (@unsafe.Pointer)(uintptr)q == q, @unsafe.Pointer.To<uint32>((@unsafe.Pointer)(uintptr)q) == Ꮡt.Ꮡc);
}

internal static @unsafe.Pointer hide(@unsafe.Pointer p) { return p; }

internal static Func<@unsafe.Pointer, @unsafe.Pointer> through = hide;

internal static partial void hidden() {
    ref var v = ref heap<nint>(out var Ꮡv);
    v = 7;
    ref var w = ref heap<nint>(out var Ꮡw);
    w = 8;
    ref var x = ref heap<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡv), out var Ꮡx);
    fmt.Print("hidden ", ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(through(@unsafe.Pointer.FromBox(Ꮡx))))));
    @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(through(@unsafe.Pointer.FromBox(Ꮡx))), @unsafe.Pointer.FromPinnedBox(Ꮡw));
    ref var y = ref heap<ж<nint>>(Ꮡv, out var Ꮡy);
    @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(through(@unsafe.Pointer.FromBox(Ꮡy))), x);
    fmt.Println("", ~@unsafe.Pointer.To<nint>(x), y.Value);

    var t = Ꮡ(new T(b: -1, p: Ꮡv, s: "beside"));
    var at = (uintptr)t.Ꮡb;
    fmt.Print("beside ", ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>((@unsafe.Pointer)(at + /* unsafe.Offsetof(t.p) */ (uintptr)16 - /* unsafe.Offsetof(t.b) */ (uintptr)8)))));
    @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>((@unsafe.Pointer)(at + /* unsafe.Offsetof(t.p) */ (uintptr)16 - /* unsafe.Offsetof(t.b) */ (uintptr)8)), @unsafe.Pointer.FromPinnedBox(Ꮡw));
    fmt.Println("", t.p.Value, ~@unsafe.Pointer.To<@string>((@unsafe.Pointer)(at - /* unsafe.Offsetof(t.b) */ (uintptr)8 + /* unsafe.Offsetof(t.s) */ (uintptr)32)));

    var u = reflect.NewAt(reflect.TypeOf((uint64)0), through(@unsafe.Pointer.FromPinnedBox(t.Ꮡb))).Elem();
    fmt.Print("NewAt ", u.Uint());
    u.SetUint(5);
    var evalᴛ1 = new T();
    var evalᴛ2 = reflect.TypeOf(evalᴛ1);
    var evalᴛ3 = through(@unsafe.Pointer.FromPinnedBox(t.Ꮡa));
    var evalᴛ4 = reflect.NewAt(evalᴛ2, evalᴛ3);
    var evalᴛ5 = evalᴛ4.Elem();
    var evalᴛ6 = evalᴛ5.Field(1);
    var evalᴛ7 = evalᴛ6.Int();
    fmt.Println("", t.b, evalᴛ7);
}

internal static void main() {
    check("new", Ꮡ(new T(s: "s")));
    ref var t = ref heap(new T(), out var Ꮡt);
    check("var", Ꮡt);
    var ts = new slice<T>(3, () => new(nil));
    check("element", Ꮡ(ts, 1));
    fmt.Println(ts[0].b, ts[2].b, (uintptr)Ꮡ(ts, 2).Ꮡb - (uintptr)Ꮡ(ts, 1).Ꮡb, (uintptr)Ꮡ(ts, 2).Ꮡc - (uintptr)Ꮡ(ts, 0));
    ref var a = ref heap(new array<ж<nint>>(3), out var Ꮡa);
    fmt.Println("pointers", (uintptr)@unsafe.Pointer.FromBox(Ꮡa.at<ж<nint>>(2)) - (uintptr)Ꮡa, (uintptr)@unsafe.Pointer.FromBox(Ꮡa.at<ж<nint>>(0)) == (uintptr)Ꮡa, (uintptr)@unsafe.Pointer.FromBox(Ꮡa.at<ж<nint>>(2)) - (uintptr)@unsafe.Pointer.FromBox(Ꮡa.at<ж<nint>>(1)));
    hidden();
    rowTables();
    nestedTables();
    definedArrays();
    flatWalks();
}

} // end main_package
