namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct bytesHeader {
    public ж<byte> Data;
    public nint Len;
    public nint Cap;
}

partial struct textHeader {
    public ж<byte> Data;
    public nint Len;
}

partial struct sliceOf<T> {
    public ж<T> Data;
    public nint Len;
    public nint Cap;
}

partial struct point {
    public nint X, Y;
}

partial struct node {
    internal @string name;
    internal ж<node> next;
}

partial struct span {
    internal ж<byte> first;
    internal nint from;
    internal nint to;
}

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(name, "panic:", e);
        }
    }, ref ᒐ);

    fmt.Print(name, ": ");
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static ж<sliceOf<T>> header<T>(ж<slice<T>> s) {
    return s.Reinterpret<slice<T>, sliceOf<T>>();
}

internal static (T first, nint n, nint c) readOf<T>(slice<T> sʗp) {
    T first = builtin.GoZero<T>();
    ref var s = ref heap(sʗp, out var Ꮡs);

    var h = header(Ꮡs);

    if (h.Data != nil) {
        first = h.Data.ValueSlot.ΔCopy();
    }

    return (first, h.Len, h.Cap);
}

internal static @string text(slice<byte> bʗp) {
    ref var b = ref heap(bʗp, out var Ꮡb);

    var h = Ꮡb.Reinterpret<slice<byte>, bytesHeader>();
    ref var t = ref heap<textHeader>(new textHeader(h.Data, h.Len), out var Ꮡt);
    return ~Ꮡt.Reinterpret<textHeader, @string>();
}

internal static slice<byte> bytesOf(@string sʗp) {
    ref var s = ref heap(sʗp, out var Ꮡs);

    var h = Ꮡs.Reinterpret<@string, textHeader>();
    ref var b = ref heap<bytesHeader>(new bytesHeader(h.Data, h.Len, h.Len), out var Ꮡb);
    return ~Ꮡb.Reinterpret<bytesHeader, slice<byte>>();
}

partial struct holder {
    internal nint id;
    internal slice<byte> data;
    internal @string name;
}

internal static void reads() {
    ref var src = ref heap<slice<byte>>(slice<byte>("hello world"u8), out var Ꮡsrc);

    @try("bytes", [GoFunc("reads.func1")] () => {
        var (ᴛ1, ᴛ2, ᴛ3) = readOf(Ꮡsrc.ValueSlot);
        fmt.Println(ᴛ1, ᴛ2, ᴛ3);
    });
    @try("tail", [GoFunc("reads.func2")] () => {
        var (ᴛ4, ᴛ5, ᴛ6) = readOf(Ꮡsrc.ValueSlot[6..9]);
        fmt.Println(ᴛ4, ᴛ5, ᴛ6);
    });
    @try("ints", [GoFunc("reads.func3")] () => {
        var (ᴛ7, ᴛ8, ᴛ9) = readOf(slice<nint>([7, 8, 9])[1..]);
        fmt.Println(ᴛ7, ᴛ8, ᴛ9);
    });
    @try("floats", [GoFunc("reads.func4")] () => {
        var (ᴛ10, ᴛ11, ᴛ12) = readOf(slice<float64>([1.5D, 2.5D]));
        fmt.Println(ᴛ10, ᴛ11, ᴛ12);
    });
    @try("strings", [GoFunc("reads.func5")] () => {
        var (ᴛ13, ᴛ14, ᴛ15) = readOf(slice<@string>(["a", "b"]));
        fmt.Println(ᴛ13, ᴛ14, ᴛ15);
    });
    @try("structs", [GoFunc("reads.func6")] () => {
        var (ᴛ16, ᴛ17, ᴛ18) = readOf(slice<point>([new(1, 2), new(3, 4)])[1..]);
        fmt.Println(ᴛ16, ᴛ17, ᴛ18);
    });
    @try("pointers", [GoFunc("reads.func7")] () => {
        var (p, n, c) = readOf(slice<ж<node>>([Ꮡ(new node(name: "n"))]));
        fmt.Println(p.name, n, c);
    });
    @try("slices", [GoFunc("reads.func8")] () => {
        var (ᴛ19, ᴛ20, ᴛ21) = readOf(slice<slice<nint>>([[1], [2, 3]])[1..]);
        fmt.Println(ᴛ19, ᴛ20, ᴛ21);
    });
    @try("nil", [GoFunc("reads.func9")] () => {
        var (ᴛ22, ᴛ23, ᴛ24) = readOf<nint>(default);
        fmt.Println(ᴛ22, ᴛ23, ᴛ24);
    });
    @try("empty", [GoFunc("reads.func10")] () => {
        ref var s = ref heap<slice<byte>>(new slice<byte>(0, 4), out var Ꮡs);
        var h = Ꮡs.Reinterpret<slice<byte>, bytesHeader>();
        fmt.Println(h.Data != nil, h.Len, h.Cap);
    });
    @try("copied header", [GoFunc("reads.func11")] () => {
        var h = ~Ꮡsrc.Reinterpret<slice<byte>, bytesHeader>();
        h.Data.Value = (byte)'J';
        fmt.Println((@string)Ꮡsrc.ValueSlot, h.Len, h.Cap);
        h.Data.Value = (byte)'h';
    });
    @try("the same element", [GoFunc("reads.func12")] () => {
        var h = Ꮡsrc.Reinterpret<slice<byte>, bytesHeader>();
        fmt.Println(h.Data == Ꮡ(Ꮡsrc.ValueSlot, 0), h.Data == @unsafe.SliceData(Ꮡsrc.ValueSlot), h.Data == Ꮡ(Ꮡsrc.ValueSlot, 1));
    });
    @try("written through Data", [GoFunc("reads.func13")] () => {
        ref var b = ref heap<slice<nint>>(slice<nint>([1, 2, 3]), out var Ꮡb);
        var h = header(Ꮡb);
        h.Data.Value = 40;
        h.Data.Value += 2;
        fmt.Println(b);
    });
    @try("the next element", [GoFunc("reads.func14")] () => {
        var h = Ꮡsrc.Reinterpret<slice<byte>, bytesHeader>();
        fmt.Println(~@unsafe.Pointer.To<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(h.Data), 4)), (@string)@unsafe.Slice(h.Data, 5));
    });
    @try("string", [GoFunc("reads.func15")] () => {
        ref var s = ref heap<@string>("header"u8[1..], out var Ꮡs);
        var h = Ꮡs.Reinterpret<@string, textHeader>();
        fmt.Println(h.Data.Value, h.Len);
    });
    @try("empty string", [GoFunc("reads.func16")] () => {
        ref var s = ref heap<@string>("", out var Ꮡs);
        var h = Ꮡs.Reinterpret<@string, textHeader>();
        fmt.Println(h.Len);
    });
    @try("field", [GoFunc("reads.func17")] () => {
        ref var x = ref heap<holder>(new holder(id: 1, data: Ꮡsrc.ValueSlot[..5], name: "field"), out var Ꮡx);
        var (d, n) = (Ꮡx.Ꮡdata.Reinterpret<slice<byte>, bytesHeader>(), Ꮡx.Ꮡname.Reinterpret<@string, textHeader>());
        fmt.Println(d.Data.Value, d.Len, d.Cap, n.Data.Value, n.Len);
        x.data = Ꮡsrc.ValueSlot[6..];
        fmt.Println(d.Data.Value, d.Len, d.Cap);
    });
    @try("element", [GoFunc("reads.func18")] () => {
        var all = slice<slice<byte>>([Ꮡsrc.ValueSlot[..1], Ꮡsrc.ValueSlot[4..7]]);
        var h = Ꮡ(all, 1).Reinterpret<slice<byte>, bytesHeader>();
        fmt.Println(h.Data.Value, h.Len, h.Cap);
    });
    @try("there and back", [GoFunc("reads.func19")] () => {
        @string s = text(Ꮡsrc.ValueSlot);
        var b = bytesOf(s);
        fmt.Println(s, len(b), cap(b), Ꮡelem(b, 0) == Ꮡelem(Ꮡsrc.ValueSlot, 0));
    });
}

internal static void stores() {
    ref var src = ref heap<slice<byte>>(slice<byte>("hello world"u8), out var Ꮡsrc);
    var data = (Ꮡsrc.Reinterpret<slice<byte>, bytesHeader>()).Data;

    var dataʗ1 = data;
    @try("length first", [GoFunc("stores.func1")] () => {
        ref var ret = ref heap<slice<byte>>(slice<byte>([]), out var Ꮡret);
        var h = Ꮡret.Reinterpret<slice<byte>, bytesHeader>();
        h.Len = 3;
        global::go.golib.HeaderStore.Commit(h);
        h.Cap = 8;
        global::go.golib.HeaderStore.Commit(h);
        h.Data = dataʗ1;
        global::go.golib.HeaderStore.Commit(h);
        fmt.Println((@string)ret, len(ret), cap(ret));
    });
    var dataʗ2 = data;
    @try("data first", [GoFunc("stores.func2")] () => {
        ref var ret = ref heap<slice<byte>>(out var Ꮡret);
        var h = Ꮡret.Reinterpret<slice<byte>, bytesHeader>();
        h.Data = dataʗ2;
        global::go.golib.HeaderStore.Commit(h);
        h.Len = 3;
        global::go.golib.HeaderStore.Commit(h);
        h.Cap = 8;
        global::go.golib.HeaderStore.Commit(h);
        fmt.Println((@string)ret, len(ret), cap(ret));
    });
    var dataʗ3 = data;
    @try("together", [GoFunc("stores.func3")] () => {
        ref var ret = ref heap<slice<byte>>(out var Ꮡret);
        var h = Ꮡret.Reinterpret<slice<byte>, bytesHeader>();
        (h.Data, h.Len, h.Cap) = (dataʗ3, 4, 4);
        global::go.golib.HeaderStore.Commit(h);
        fmt.Println((@string)ret, len(ret), cap(ret));
    });
    var dataʗ4 = data;
    @try("whole", [GoFunc("stores.func4")] () => {
        ref var ret = ref heap<slice<byte>>(out var Ꮡret);
        var h = Ꮡret.Reinterpret<slice<byte>, bytesHeader>();
        global::go.golib.HeaderStore.Store(h, new bytesHeader(dataʗ4, 5, 11));
        fmt.Println((@string)ret, len(ret), cap(ret));
    });
    @try("counted", [GoFunc("stores.func5")] () => {
        ref var ret = ref heap<slice<byte>>(Ꮡsrc.ValueSlot[..2], out var Ꮡret);
        var h = Ꮡret.Reinterpret<slice<byte>, bytesHeader>();
        h.Len++;
        global::go.golib.HeaderStore.Commit(h);
        fmt.Println((@string)ret);
        h.Len += 2;
        global::go.golib.HeaderStore.Commit(h);
        fmt.Println((@string)ret);
        h.Len--;
        global::go.golib.HeaderStore.Commit(h);
        fmt.Println((@string)ret);

        while (h.Len > 1) {
            h.Len--;
            global::go.golib.HeaderStore.Commit(h);
        }

        fmt.Println((@string)ret);
    });
    var dataʗ5 = data;
    @try("in one expression", [GoFunc("stores.func6")] () => {
        ref var ret = ref heap<slice<byte>>(out var Ꮡret);
        var headerᴛ1 = Ꮡret.Reinterpret<slice<byte>, bytesHeader>();
        headerᴛ1.Data = dataʗ5;
        global::go.golib.HeaderStore.Commit(headerᴛ1);
        var headerᴛ2 = Ꮡret.Reinterpret<slice<byte>, bytesHeader>();
        headerᴛ2.Cap = 11;
        global::go.golib.HeaderStore.Commit(headerᴛ2);
        var headerᴛ3 = Ꮡret.Reinterpret<slice<byte>, bytesHeader>();
        headerᴛ3.Len = 6;
        global::go.golib.HeaderStore.Commit(headerᴛ3);
        var headerᴛ4 = Ꮡret.Reinterpret<slice<byte>, bytesHeader>();
        headerᴛ4.Len++;
        global::go.golib.HeaderStore.Commit(headerᴛ4);
        fmt.Println((@string)ret, len(ret), cap(ret));
    });
    @try("structs", [GoFunc("stores.func7")] () => {
        var all = slice<point>([new(1, 2), new(3, 4), new(5, 6)]);
        ref var ret = ref heap<slice<point>>(out var Ꮡret);
        var h = header(Ꮡret);
        h.Data = Ꮡ(all, 1);
        global::go.golib.HeaderStore.Commit(h);
        h.Len = 2;
        global::go.golib.HeaderStore.Commit(h);
        h.Cap = 2;
        global::go.golib.HeaderStore.Commit(h);
        ret[0].X = 30;
        fmt.Println(ret, all);
    });
    @try("nodes", [GoFunc("stores.func8")] () => {
        var all = slice<ж<node>>([Ꮡ(new node(name: "a")), Ꮡ(new node(name: "b"))]);
        ref var ret = ref heap<slice<ж<node>>>(out var Ꮡret);
        var h = header(Ꮡret);
        (h.Data, h.Len, h.Cap) = (Ꮡ(all, 0), 2, 2);
        global::go.golib.HeaderStore.Commit(h);
        ret[1] = Ꮡ(new node(name: "c", next: ret[0]));
        fmt.Println(all[1].name, all[1].next.name);
    });
    var dataʗ6 = data;
    @try("string", [GoFunc("stores.func9")] () => {
        ref var s = ref heap(new @string(), out var Ꮡs);
        var h = Ꮡs.Reinterpret<@string, textHeader>();
        h.Data = dataʗ6;
        global::go.golib.HeaderStore.Commit(h);
        h.Len = 5;
        global::go.golib.HeaderStore.Commit(h);
        fmt.Println(s, len(s));
        h.Len = 2;
        global::go.golib.HeaderStore.Commit(h);
        fmt.Println(s, len(s));
    });
    var dataʗ7 = data;
    @try("field", [GoFunc("stores.func10")] () => {
        var x = Ꮡ(new holder());
        var h = x.Ꮡdata.Reinterpret<slice<byte>, bytesHeader>();
        (h.Data, h.Len, h.Cap) = (dataʗ7, 3, 3);
        global::go.golib.HeaderStore.Commit(h);
        var n = x.Ꮡname.Reinterpret<@string, textHeader>();
        (n.Data, n.Len) = (dataʗ7, 4);
        global::go.golib.HeaderStore.Commit(n);
        fmt.Println((@string)x.data, x.name);
    });
    var dataʗ8 = data;
    @try("returned", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("stores.func11")] () => {
        var dataʗ9 = dataʗ8;
        [GoFunc("stores.func11.1")] slice<byte> f() {
            ref var ret = ref heap<slice<byte>>(slice<byte>([]), out var Ꮡret);
            var h = Ꮡret.Reinterpret<slice<byte>, bytesHeader>();
            h.Len = 5;
            global::go.golib.HeaderStore.Commit(h);
            h.Cap = 8;
            global::go.golib.HeaderStore.Commit(h);
            h.Data = dataʗ9;
            global::go.golib.HeaderStore.Commit(h);
            return ret;
        }

        var b = f();
        b[0] = (byte)'H';
        fmt.Println((@string)b, (@string)Ꮡsrc.ValueSlot);
        b = append(b, ((@string)"!!").ꓸꓸꓸ);
        fmt.Println(len(b), (@string)Ꮡsrc.ValueSlot);
    });
    var dataʗ10 = data;
    @try("a plain struct", [GoFunc("stores.func12")] () => {
        ref var s = ref heap<span>(new span(dataʗ10, 1, 2), out var Ꮡs);
        var p = Ꮡs;
        p.from++;
        p.to = 9;
        fmt.Println(p.first.Value, s.from, s.to);
    });
}

internal static partial void shared() {
    ref var src = ref heap<slice<byte>>(slice<byte>("shared by all"u8), out var Ꮡsrc);
    ref var name = ref heap<@string>("a name", out var Ꮡname);
    var one = Ꮡsrc.Reinterpret<slice<byte>, bytesHeader>();
    var sums = new slice<nint>(8);

    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);

    foreach (var g in range(len(sums))) {
        Ꮡwg.Add(1);

        var oneʗ1 = one;
        var sumsʗ1 = sums;
        goǃ([GoFunc("shared.func1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);

            foreach (var _ᴛ1 in range(2000)) {
                var own = Ꮡsrc.Reinterpret<slice<byte>, bytesHeader>();
                var t = Ꮡname.Reinterpret<@string, textHeader>();
                sumsʗ1[g] += (nint)(own.Data.Value) + own.Len + own.Cap + (nint)(oneʗ1.Data.Value) + oneʗ1.Len + (nint)(t.Data.Value) + t.Len;
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }

    Ꮡwg.Wait();
    fmt.Println(sums);
}

internal static void main() {
    reads();
    stores();
    shared();
}

} // end main_package
