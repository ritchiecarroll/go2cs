namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct num {
    internal int64 a;
    internal nint n;
}
partial struct str {
    internal @string a;
    internal nint n;
}
partial struct wide {
    internal key k;
    internal int32 n;
}
partial struct kk /*[2]key*/;
partial struct kks {
    internal kk k;
}
partial struct head {
    internal array<byte> magic = new(4);
    internal uint32 size;
    internal array<uint16> tail = new(2);
}
partial struct emb {
    /*embed*/ internal head head;
    internal slice<nint> s;
}
partial struct outer {
    internal more @in;
    internal map<@string, nint> m;
}

internal static readonly ж<more> Ꮡglob = new StaticBox<more>(new more(array<int64>([1, 2]), 3));
internal static ref more glob => ref ((StaticBox<more>)Ꮡglob).ValueSlot;
internal static readonly ж<slice<outer>> Ꮡglobs = new StaticBox<slice<outer>>([new(@in: new more(n: 1)), new(@in: new more(n: 2))]);
internal static ref slice<outer> globs => ref ((StaticBox<slice<outer>>)Ꮡglobs).ValueSlot;

internal static ж<more> first(ж<int64> p) { return p.Reinterpret<int64, more>(); }
internal static ж<T> @as<T, E>(ж<E> p) { return p.Reinterpret<E, T>(); }

internal static void through() {
    @try("value", [GoFunc("through.func1")] () => {
        var t = Ꮡ(new more(array<int64>([1, 2]), 3));
        var v = (t.at(more.Ꮡa, 0).Reinterpret<int64, more>()).GoValue().ΔClone();
        v.a[0] = 9;
        fmt.Println("value", v, (t).GoValue());
        var p = t.at(more.Ꮡa, 0);
        (p.Reinterpret<int64, more>()).Value.AssignFrom(new more(array<int64>([5, 6]), 7));
        var evalᴛ1 = first(t.at(more.Ꮡa, 0));
        var evalᴛ2 = evalᴛ1 == t;
        var evalᴛ3 = @as<more, int64>(t.at(more.Ꮡa, 0));
        fmt.Println((t).GoValue().ΔClone(), p.Value, evalᴛ2, evalᴛ3 == t);
        t.Value.AssignFrom(new more(array<int64>([7, 8]), 9));
        fmt.Println(p.Value, (p.Reinterpret<int64, more>()).n);
        foreach (var i in range(len(t.a))) {
            var q = t.at(more.Ꮡa, i);
            if (i == 0) {
                fmt.Println((q.Reinterpret<int64, more>()).n, q.Value);
            }
        }
    });
    @try("array of it", [GoFunc("through.func2")] () => {
        var t = Ꮡ(new more(array<int64>([1, 2]), 3));
        var (p, q) = (array<int64>.AliasPointer(t.at(more.Ꮡa, 0), 2), array<int64>.AliasPointer(t.at(more.Ꮡa, 0), 1));
        (p.Value[1], q.Value[0]) = (20, 10);
        fmt.Println("array of it", p == t.Ꮡa, t.a, /* len(q) */ (nint)1);
        fmt.Println(p.Reinterpret<array<int64>, more>() == t, (p.Reinterpret<array<int64>, more>()).n, q.Reinterpret<array<int64>, more>() == t, (q.at<int64>(0).Reinterpret<int64, more>()).n);
        var r = @unsafe.ArrayPointer<int64>.Of(t.Ꮡa, 1);
        fmt.Println(r.Reinterpret<array<int64>, more>() == t, (r.Reinterpret<array<int64>, more>()).n);
        var k = Ꮡ(new wide(new key(new byte[]{1, 2}.array(4)), 5));
        var d = @unsafe.Pointer.To<key>(@unsafe.Pointer.FromPinnedBox(k.of(wide.Ꮡk).at<byte>(0)));
        d.Value[3] = 4;
        fmt.Println(d == k.Ꮡk, k.k, d.Reinterpret<key, wide>() == k, (k.of(wide.Ꮡk).at<byte>(0).Reinterpret<byte, wide>()).n);
        var m = Ꮡ(new kks());
        fmt.Println(m.of(kks.Ꮡk).at<key>(0).at<byte>(0).Reinterpret<byte, kks>() == m, m.of(kks.Ꮡk).at<key>(0).Reinterpret<key, kks>() == m, @unsafe.Pointer.To<kk>(@unsafe.Pointer.FromPinnedBox(m.of(kks.Ꮡk).at<key>(0))) == m.Ꮡk);
    });
    @try("views", [GoFunc("through.func3")] () => {
        var t = Ꮡ(new more(array<int64>([1, 2]), 3));
        var b = @unsafe.Pointer.ToArray<byte>(@unsafe.Pointer.FromPinnedBox(t.at(more.Ꮡa, 0)), 16);
        fmt.Println("views", b.ElementRef(8), b.Reinterpret<array<byte>, more>() == t, b.at<byte>(0).Reinterpret<byte, more>() == t, (b.at<byte>(0).Reinterpret<byte, more>()).n);
        var w = t.at(more.Ꮡa, 0).Reinterpret<int64, uint32>();
        fmt.Println(w.Value, w.Reinterpret<uint32, more>() == t, (w.Reinterpret<uint32, more>()).n);
        fmt.Println((@unsafe.Pointer.To<more>(ptr(@unsafe.Pointer.FromPinnedBox(t.at(more.Ꮡa, 0))))).n, @unsafe.Pointer.To<more>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(t.at(more.Ꮡa, 0)), 0)) == t);
    });
    @try("places", [GoFunc("through.func4")] () => {
        fmt.Println("places", Ꮡglob.at(more.Ꮡa, 0).Reinterpret<int64, more>() == Ꮡglob, Ꮡ(globs, 1).Ꮡin.at(more.Ꮡa, 0).Reinterpret<int64, outer>() == Ꮡ(globs, 1));
        (Ꮡ(globs, 1).Ꮡin.at(more.Ꮡa, 0).Reinterpret<int64, outer>()).m = new map<@string, nint>{["a"] = 1};
        (Ꮡ(globs, 1).Ꮡin.at(more.Ꮡa, 0).Reinterpret<int64, more>()).n = 5;
        fmt.Println(globs[1]);
        var e = Ꮡ(new emb());
        (e.at(emb.Ꮡmagic, 0).Reinterpret<byte, emb>()).s = [1];
        (e.at(emb.Ꮡmagic, 0).Reinterpret<byte, head>()).size = 4;
        fmt.Println((e).GoValue(), e.at(emb.Ꮡmagic, 0).Reinterpret<byte, head>() == e.Ꮡhead);
        ref var loc = ref heap(new outer(), out var Ꮡloc);
        var p = Ꮡloc.Ꮡin.at(more.Ꮡa, 0);
        p.Value = 3;
        (p.Reinterpret<int64, outer>()).@in.n = 4;
        fmt.Println(loc);
        ref var m = ref heap<array<array<byte>>>(new array<byte>[]{}.array(2, () => new(4)), out var Ꮡm);
        var n = Ꮡm.at<array<byte>>(1).at<byte>(0).Reinterpret<byte, only>();
        n.of(only.Ꮡa).ElementRef(0) = 6;
        fmt.Println(m, n == Ꮡm.at<array<byte>>(1).Reinterpret<array<byte>, only>());
    });
    @try("number", [GoFunc("through.func5")] () => {
        var t = Ꮡ(new more(array<int64>([1, 2]), 3));
        fmt.Println("number", (@unsafe.Pointer.To<more>((@unsafe.Pointer)(uintptr)t.at(more.Ꮡa, 0))).n, @unsafe.Pointer.To<more>((@unsafe.Pointer)(uintptr)t.Ꮡa) == t);
        var n = reflect.NewAt(reflect.TypeOf(new more()), @unsafe.Pointer.FromPinnedBox(t.at(more.Ꮡa, 0))).Interface()._<ж<more>>();
        var f = reflect.ValueOf(t.OrTypedNil()).Elem().Field(0);
        var evalᴛ4 = n == t;
        var evalᴛ5 = f.Index(0);
        var evalᴛ6 = evalᴛ5.Addr();
        var evalᴛ7 = evalᴛ6.UnsafePointer();
        var evalᴛ8 = @unsafe.Pointer.To<more>(evalᴛ7) == t;
        var evalᴛ9 = f.Addr();
        var evalᴛ10 = evalᴛ9.UnsafePointer();
        fmt.Println(evalᴛ4, n.n, evalᴛ8, (@unsafe.Pointer.To<more>(evalᴛ10)).n);
        fmt.Println(@unsafe.Pointer.To<more>(reflect.ValueOf(t.Ꮡa).UnsafePointer()) == t, (@unsafe.Pointer.To<more>(reflect.ValueOf(t.at(more.Ꮡa, 0)).UnsafePointer())).n);
        var (u, v) = (Ꮡ(new num(1, 2)), Ꮡ(new str("1", 2)));
        fmt.Println(@unsafe.Pointer.To<num>(reflect.ValueOf(u.Ꮡa).UnsafePointer()) == u, @unsafe.Pointer.To<str>(reflect.ValueOf(v.Ꮡa).UnsafePointer()) == v);
        fmt.Println((@unsafe.Pointer.To<str>((@unsafe.Pointer)(uintptr)v.Ꮡa)).n);
    });
    @try("equal", [GoFunc("through.func6")] () => {
        var k = Ꮡ(new wide(new key(new byte[]{1, 2}.array(4)), 5));
        var (p, q) = (k.of(wide.Ꮡk).at<byte>(0), k.of(wide.Ꮡk).at<byte>(0));
        var s = k.Ꮡk.inItsPlace().Value[..];
        any i = p.OrTypedNil();
        fmt.Println("equal", p == q, p == Ꮡ(s, 0), @unsafe.Pointer.FromPinnedBox(p) == @unsafe.Pointer.FromPinnedBox(k), new map<ж<byte>, nint>{[p] = 1}[q], new map<ж<byte>, nint>{[Ꮡ(s, 0)] = 1}[q], AreEqual(i, ((any)q.OrTypedNil())));
        k.k.Assign(new key(new byte[]{7}.array(4)));
        p.Value++;
        fmt.Println(p.Value, q.Value, s[0], k.k);
    });
    @try("bytes", [GoFunc("through.func7")] () => {
        var buf = slice<byte>([(byte)'M', (byte)'A', (byte)'G', (byte)'I', 1, 0, 0, 0, 2, 0, 3, 0, 9, 9]);
        var h = Ꮡ(buf, 0).Reinterpret<byte, head>();
        fmt.Println("bytes", (@string)(h.of(head.Ꮡmagic).slice()), h.size, h.of(head.Ꮡtail).ElementRef(1));
        (h.size, h.of(head.Ꮡmagic).ElementRef(1)) = (7, (byte)'x');
        var g = Ꮡ(buf, 2).Reinterpret<byte, head>();
        g.of(head.Ꮡtail).ElementRef(1) = 0x0506;
        fmt.Println(buf, g.of(head.Ꮡmagic).ElementRef(1), g.size);
        ref var arr = ref heap(new array<byte>(12), out var Ꮡarr);
        var (a, b) = (Ꮡarr.at<byte>(0).Reinterpret<byte, head>(), Ꮡarr.Reinterpret<array<byte>, head>());
        a.size = 5;
        b.size++;
        b.of(head.Ꮡtail).ElementRef(0) = 3;
        fmt.Println(arr, a == b);
    });
}

} // end main_package
