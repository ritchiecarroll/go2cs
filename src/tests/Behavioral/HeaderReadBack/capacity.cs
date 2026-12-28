namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct numberHeader {
    internal uintptr data;
    internal nint len;
    internal nint cap;
}

partial struct int32Pair {
    internal int32 a, b;
}

internal static void capacities() {
    var b = slice<byte>("hello"u8);
    b = b.slice(0, 5, 5);
    var bʗ1 = b;
    show("capacity, value", [GoFunc("capacities.func1")] () => {
        ref var h = ref heap<sliceHeader>(new sliceHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(bʗ1, 0)), 5, 8), out var Ꮡh);
        return (@string)(~Ꮡh.Reinterpret<sliceHeader, slice<byte>>());
    });
    var bʗ2 = b;
    show("capacity, middle", [GoFunc("capacities.func2")] () => {
        ref var h = ref heap<sliceHeader>(new sliceHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(bʗ2, 2)), 3, 5), out var Ꮡh);
        return (@string)(~Ꮡh.Reinterpret<sliceHeader, slice<byte>>());
    });
    var bʗ3 = b;
    show("capacity, shared", [GoFunc("capacities.func3")] () => {
        ref var h = ref heap<sliceHeader>(new sliceHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(bʗ3, 1)), 2, 50), out var Ꮡh);
        var s = ~Ꮡh.Reinterpret<sliceHeader, slice<byte>>();
        s[0] = (byte)'E';
        return (@string)bʗ3;
    });
    var bʗ4 = b;
    show("capacity, number", [GoFunc("capacities.func4")] () => {
        ref var h = ref heap<numberHeader>(new numberHeader((uintptr)Ꮡ(bʗ4, 0), 5, 9), out var Ꮡh);
        return (@string)(~Ꮡh.Reinterpret<numberHeader, slice<byte>>());
    });
    var bʗ5 = b;
    show("capacity, reflect", [GoFunc("capacities.func5")] () => {
        ref var h = ref heap<reflect.SliceHeader>(new reflect.SliceHeader(Data: (uintptr)Ꮡ(bʗ5, 0), Len: 4, Cap: 9), out var Ꮡh);
        return (@string)(~Ꮡh.Reinterpret<reflect.SliceHeader, slice<byte>>());
    });
    var bʗ6 = b;
    show("capacity, string", [GoFunc("capacities.func6")] () => {
        @string s = fmt.Sprint("world", len(bʗ6));
        ref var h = ref heap<sliceHeader>(new sliceHeader(@unsafe.Pointer.FromPinnedBox(@unsafe.StringData(s)), len(s), 40), out var Ꮡh);
        return (@string)(~Ꮡh.Reinterpret<sliceHeader, slice<byte>>());
    });
    show("capacity, words", [GoFunc("capacities.func7")] () => {
        var n = slice<int32>([1, 2, 3]);
        ref var h = ref heap<sliceHeader>(new sliceHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(n, 0)), 12, 64), out var Ꮡh);
        return ~Ꮡh.Reinterpret<sliceHeader, slice<byte>>();
    });
    show("capacity, structs", [GoFunc("capacities.func8")] () => {
        var n = slice<int32Pair>([new(1, 2), new(3, 4)]);
        ref var h = ref heap<sliceHeader>(new sliceHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(n, 1)), 1, 4), out var Ꮡh);
        return ~Ꮡh.Reinterpret<sliceHeader, slice<int32Pair>>();
    });
    show("capacity, nil", [GoFunc("capacities.func9")] () => {
        ref var h = ref heap<sliceHeader>(new sliceHeader(default, 0, 4), out var Ꮡh);
        var s = ~Ꮡh.Reinterpret<sliceHeader, slice<byte>>();
        return fmt.Sprint(s == nil, len(s));
    });
    var bʗ7 = b;
    show("capacity, over", [GoFunc("capacities.func10")] () => {
        ref var s = ref heap<slice<byte>>(out var Ꮡs);
        var h = Ꮡs.Reinterpret<slice<byte>, reflect.SliceHeader>();
        h.Data = (uintptr)Ꮡ(bʗ7, 0);
        h.Len = 5;
        h.Cap = 7;
        return fmt.Sprint((@string)s, len(s), h.Len, h.Cap);
    });
    show("capacity, cap first", [GoFunc("capacities.func11")] () => {
        ref var s = ref heap<slice<byte>>(slice<byte>("abc"u8), out var Ꮡs);
        var @long = new slice<byte>(100);
        copy(@long, "0123456789"u8);
        var h = Ꮡs.Reinterpret<slice<byte>, reflect.SliceHeader>();
        h.Cap = 100;
        h.Data = (uintptr)Ꮡ(@long, 0);
        h.Len = 10;
        return fmt.Sprint((@string)s, len(s), cap(s));
    });
    var bʗ8 = b;
    show("capacity, pointer over", [GoFunc("capacities.func12")] () => {
        ref var s = ref heap<slice<byte>>(out var Ꮡs);
        var h = Ꮡs.Reinterpret<slice<byte>, sliceHeader>();
        h.data = @unsafe.Pointer.FromPinnedBox(Ꮡ(bʗ8, 1));
        h.len = 3;
        h.cap = 30;
        return fmt.Sprint((@string)s, len(s), h.cap);
    });
    var bʗ9 = b;
    show("capacity, whole", [GoFunc("capacities.func13")] () => {
        ref var s = ref heap<slice<byte>>(out var Ꮡs);
        global::go.golib.HeaderStore.Store(Ꮡs.Reinterpret<slice<byte>, sliceHeader>(), new sliceHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(bʗ9, 0)), 2, 11));
        return (@string)s;
    });
}

} // end main_package
