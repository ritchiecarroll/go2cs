namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using head = ZeroSizeEmbedOfOtherPackage.head_package;
using System.Runtime.InteropServices;
using ZeroSizeEmbedOfOtherPackage;
using encoding;

partial class main_package {

public partial struct none {
}

public static @string Show(this none _) { return "none"; }
public static @string Set(this ref none _) { return "set"; }

[StructLayout(LayoutKind.Explicit, Size = 8)] public partial struct pair {
    [FieldOffset(0)] public int32 N;
    [FieldOffset(4)] public readonly none Z;
    [FieldOffset(4)] public int32 M;
}
[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct last {
    [FieldOffset(0)] public int32 N;
    [FieldOffset(4)] internal readonly EmptyStruct @lock;
}
[StructLayout(LayoutKind.Explicit, Size = 16)] partial struct first {
    [FieldOffset(0)] /*embed*/ internal readonly none none;
    [FieldOffset(0)] /*embed*/ internal last last;
    [FieldOffset(8)] public nint K;
}
partial struct tail {
    public nint N;
    internal array<Action> z = new(0);
}
public partial struct overPair /*pair*/;
partial struct twice /*overPair*/;
partial struct overLast /*last*/;
partial struct overFirst /*first*/;

// Go method set entry for 'overFirst.Set()', which first promotes from an embedded field; overFirst is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Set(this ref overFirst recvᴛ) => first.Ꮡnone(ref global::System.Runtime.CompilerServices.Unsafe.As<overFirst, first>(ref recvᴛ)).Set();

// Go method set entry for 'overFirst.Show()', which first promotes from an embedded field; overFirst is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Show(this overFirst recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<overFirst, first>(ref recvᴛ).none.Show();
partial struct overTail /*tail*/;
partial struct overHead /*global::go.ZeroSizeEmbedOfOtherPackage.head_package.Head*/;

// Go method set entry for 'overHead.Lock()', which Head promotes from an embedded field; overHead is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Lock(this ref overHead recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<overHead, head.Head>(ref recvᴛ).Lock();

// Go method set entry for 'overHead.Unlock()', which Head promotes from an embedded field; overHead is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Unlock(this ref overHead recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<overHead, head.Head>(ref recvᴛ).Unlock();
partial struct overNamed /*global::go.ZeroSizeEmbedOfOtherPackage.head_package.Named*/;
partial struct overMarked /*global::go.ZeroSizeEmbedOfOtherPackage.head_package.Marked*/;

// Go method set entry for 'overMarked.Set()', which Marked promotes from an embedded field; overMarked is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Set(this ref overMarked recvᴛ) => head.Marked.ᏑMark(ref global::System.Runtime.CompilerServices.Unsafe.As<overMarked, head.Marked>(ref recvᴛ)).Set();
partial struct overOver /*global::go.ZeroSizeEmbedOfOtherPackage.head_package.OverMarked*/;

// Go method set entry for 'overOver.Set()', which OverMarked promotes from an embedded field; overOver is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Set(this ref overOver recvᴛ) => head.OverMarked.ᏑMark(ref global::System.Runtime.CompilerServices.Unsafe.As<overOver, head.OverMarked>(ref recvᴛ)).Set();
partial struct holds {
    /*embed*/ internal overMarked overMarked;
    public overPair P;
}
partial struct overHolds /*holds*/;

// Go method set entry for 'overHolds.Inc()', which holds promotes from an embedded field; overHolds is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Inc(this ref overHolds recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<overHolds, holds>(ref recvᴛ).overMarked.Inc();

// Go method set entry for 'overHolds.Set()', which holds promotes from an embedded field; overHolds is defined over it.
[global::go.GoPromoted(Depth = 2)] internal static @string Set(this ref overHolds recvᴛ) => overMarked.ᏑMark(ref global::System.Runtime.CompilerServices.Unsafe.As<overHolds, holds>(ref recvᴛ).overMarked).Set();

internal static void Inc(this ref overMarked o) { o.N++; }

partial interface setter {
    @string Set();
}

internal static partial void view(any v) {
    var t = reflect.TypeOf(v);
    var p = reflect.New(t).Elem();
    p.Set(reflect.ValueOf(v));
    foreach (var i in range(t.NumField())) {
        var f = t.Field(i);
        fmt.Print(f.Name, " ", f.Type, " ", f.Offset, "; ");
        if (f.Type.Size() == 0 && f.IsExported()) {
            p.Field(i).Set(reflect.Zero(f.Type));
        }
    }
    var (j, err) = json.Marshal(v);
    fmt.Printf("%+v %#v %d %d %v %s %v\n"u8, v, v, t.Size(), reflect.PointerTo(t).NumMethod(), AreEqual(p.Interface(), v), j, err);
}

internal static partial void defined() {
    foreach (var (_, v) in range(slice<any>([new overPair(new pair(N: 1, M: 2)), new twice(new pair(N: 3, M: 4)), new overLast(new last(N: 5)), new overFirst(new first(last: new last(N: 6), K: 7)), new overHead(new head.Head(N: 8)), new overNamed(new head.Named(N: 9, M: 10)), new overMarked(new head.Marked(N: 11)),
        new holds(new overMarked(new head.Marked(N: 13)), new overPair(new pair(N: 14))), new overHolds(new holds(new overMarked(new head.Marked(N: 15)), new overPair(new pair(M: 16))))]))) {
        view(v);
    }

    ref var x = ref heap<overPair>(new overPair(new pair(1, new none(), 2)), out var Ꮡx);
    overPair.ᏑZ(ref x) = new none();
    var z = Ꮡx.of(overPair.ᏑZ);
    z.Value = new none();
    var y = x;
    (overPair.ᏑZ(ref y), overPair.ᏑZ(ref x)) = (x.Z, y.Z);
    var evalᴛ1 = x == y;
    var evalᴛ2 = x.Z.Show();
    var evalᴛ3 = overPair.ᏑZ(ref x).Set();
    var evalᴛ4 = z.Set();
    fmt.Println(x, y, evalᴛ1, evalᴛ2, evalᴛ3, evalᴛ4, (pair)x, (twice)x, /* unsafe.Offsetof(x.M) */ (uintptr)4);

    ref var m = ref heap<overMarked>(new overMarked(new head.Marked(N: 20)), out var Ꮡm);
    overMarked.ᏑMark(ref m) = new head.Mark();
    var p = Ꮡm;
    overMarked.ᏑMark(ref p.Value) = new head.Mark();
    var r = p.of(overMarked.ᏑMark);
    r.Value = new head.Mark();
    setter s = new overMarkedжsetter(p);
    
    var pʗ1 = p;
    var set = [GoWrapper("(*Mark).Set-fm", "ZeroSizeEmbedOfOtherPackage/head")] () => pʗ1.Set();
    p.Inc();
    var evalᴛ5 = Ꮡm.of(overMarked.ᏑMark).Set();
    var evalᴛ6 = p.of(overMarked.ᏑMark).Set();
    var evalᴛ7 = overMarked.ᏑMark(ref m).Set();
    var evalᴛ8 = r.Set();
    var evalᴛ9 = s.Set();
    var evalᴛ10 = set();
    var evalᴛ11 = ((Func<ж<overMarked>, @string>)(main_package.Set))(p);
    fmt.Println(m, evalᴛ5, evalᴛ6, evalᴛ7, evalᴛ8, evalᴛ9, evalᴛ10, evalᴛ11, (head.Marked)m, r == Ꮡm.of(overMarked.ᏑMark));

    var o = new overOver(new head.Marked(N: 30));
    var h = new overHolds(new holds());
    h.N = 31;
    overPair.ᏑZ(ref h.P) = new none();
    h.overMarked.Inc();
    h.Mark = new head.Mark();
    var f = new overFirst(new first(K: 32));
    overFirst.Ꮡnone(ref f) = new none();
    f.N = 33;
    f.@lock = new EmptyStruct();
    var t = new overTail(new tail(N: 34));
    var evalᴛ12 = overOver.ᏑMark(ref o).Set();
    var evalᴛ13 = overMarked.ᏑMark(ref h.overMarked).Set();
    var evalᴛ14 = overFirst.Ꮡnone(ref f).Set();
    var evalᴛ15 = f.Show();
    fmt.Println(o, evalᴛ12, h, evalᴛ13, f, evalᴛ14, evalᴛ15, t.N, len(t.z));

    var xs = slice<overPair>([new(new pair(N: 1, M: 2)), new(new pair(N: 3, M: 4))]);
    foreach (var i in range(len(xs))) {
        var e = Ꮡ(xs, i);
        overPair.ᏑZ(ref e.Value) = new none();
        e.Value.N++;
    }
    fmt.Println(xs, new map<overPair, overLast>{[xs[0]] = new(new last(N: 50))});
}

} // end main_package
