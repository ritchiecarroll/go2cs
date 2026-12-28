namespace go;

using fmt = fmt_package;

partial class main_package {

    partial struct Δtype<K, V> /*dyn*/ {
        public K Key;
        public V Val;
    }

partial struct entry<K, V> /*ж<Δtype<K, V>>*/;

    partial struct Δtypeᴛ1<T> /*dyn*/ {
        public T Val;
    }

partial struct cell<T> /*ж<Δtypeᴛ1<T>>*/;
partial struct other<U> /*ж<Δtypeᴛ1<U>>*/;

    partial struct Δtypeᴛ2<T> /*dyn*/ {
        public T ΔV;
    }

partial struct plain<T> /*ж<Δtypeᴛ2<T>>*/;
partial struct sameName<V> /*ж<Δtypeᴛ2<V>>*/;

    partial struct Δtypeᴛ3<T> /*dyn*/ {
        public T A;
        public slice<T> B;
    }

partial struct cells<T> /*ж<slice<Δtypeᴛ3<T>>>*/;
    partial struct Δtypeᴛ4<K> /*dyn*/ {
        public K Name;
    }

partial struct byName<K> /*ж<map<K, Δtypeᴛ4<K>>>*/;

    partial struct typeᴛ5_Inner<V> /*dyn*/ {
        public V A, B;
    }


    partial struct Δtypeᴛ5<K, V> /*dyn*/ {
        public K Key;
        public typeᴛ5_Inner<V> Inner;
        public ж<Δtypeᴛ1<V>> Left;
    }

partial struct branch<K, V> /*ж<Δtypeᴛ5<K, V>>*/;

    partial struct Δtypeᴛ6<T> /*dyn*/ {
        public ж<chained<T>> Next;
        public T V;
    }

public partial struct chained<T> /*ж<Δtypeᴛ6<T>>*/;

partial struct @base<T> {
    public T B;
}

internal static T get⁔<T>(/*this*/ ref @base<T> b) { return b.B.ΔCopy(); }

    partial struct Δtypeᴛ7<T> /*dyn*/ {
        /*embed*/ internal @base<T> @base;
        internal nint n;
    }

partial struct embeds<T> /*ж<Δtypeᴛ7<T>>*/;

    partial struct Δtypeᴛ8 /*dyn*/ {
        public nint N;
    }

partial struct tagOnly<T> /*ж<Δtypeᴛ8>*/;

partial struct flag /*ж<Δtypeᴛ1<bool>>*/;
partial struct twice<T> /*ж<ж<Δtypeᴛ1<T>>>*/;

internal static entry<A, B> makeEntry<A, B>(A a, B b) {
    return Ꮡ(new Δtype<A, B>(a.ΔCopy(), b.ΔCopy()));
}

internal static void swapEntry<K>(entry<K, K> e) { swap(ref e.Value.Key, ref e.Value.Val); }

internal static other<T> recast<T>(cell<T> c) { return new other<T>((ж<Δtypeᴛ1<T>>)c); }

internal static @string takeCell(cell<@string> c) { return c.Value.Val; }

internal partial struct inFunction_type<T> /*dyn*/ {
    internal T v;
}

internal partial struct inFunction_local<T> /*ж<inFunction_type<T>>*/;

internal static T inFunction<T>(T v) {
    var l = new inFunction_local<T>(Ꮡ(new inFunction_type<T>(v.ΔCopy())));
    var w = l.Value;
    return w.v.ΔCopy();
}

internal static void unnamed() {
    var e = makeEntry<@string, nint>((@string)"a", 1);
    e.Value.Val++;
    fmt.Println(e.Value.Key, e.Value.Val, e.Value);
    fmt.Printf("%T\n"u8, e);
    var q = new entry<nint, nint>(Ꮡ(new Δtype<nint, nint>(3, 4)));
    swapEntry(q);
    fmt.Println(q.Value.Key, q.Value.Val, q == nil);
    entry<@string, bool> none = default;
    fmt.Println(none == nil);
    var n = new entry<@string, bool>(@new<Δtype<@string, bool>>());
    n.Value.Val = true;
    var c = n.Value;
    c.Key = "c";
    fmt.Println(n.Value.Key == ""u8, n.Value.Val, c);
    any a = e;
    var (_, ok) = a._<entry<@string, nint>>(ᐧ);
    var (_, no) = a._<entry<@string, @string>>(ᐧ);
    fmt.Println(ok, no);

    fmt.Println(takeCell(Ꮡ(new Δtypeᴛ1<@string>("x"))));
    var o = recast<nint>(new cell<nint>(Ꮡ(new Δtypeᴛ1<nint>(40))));
    o.Value.Val++;
    ж<Δtypeᴛ1<nint>> raw = o;
    raw.Value.Val++;
    fmt.Println(o.Value.Val, ((other<nint>)(raw)) == o, raw.Value == new Δtypeᴛ1<nint>(42), new cell<nint>(raw) == new cell<nint>((ж<Δtypeᴛ1<nint>>)o));
    a = raw.OrTypedNil();
    var (_, isRaw) = a._<ж<Δtypeᴛ1<nint>>>(ᐧ);
    var (_, isCell) = a._<cell<nint>>(ᐧ);
    fmt.Println(isRaw, isCell);

    var pl = new plain<@string>(Ꮡ(new Δtypeᴛ2<@string>("v")));
    var nm = new sameName<@string>((ж<Δtypeᴛ2<@string>>)pl);
    nm.Value.ΔV += "w"u8;
    var evalᴛ1 = inFunction(pl.Value);
    fmt.Println(pl.Value.ΔV, nm.Value, evalᴛ1.ΔV);

    var l = new cells<nint>(Ꮡ(slice<Δtypeᴛ3<nint>>([new(1, [2]), new(A: 3)])));
    l.ValueSlot = append(l.ValueSlot, new Δtypeᴛ3<nint>(5, default));
    fmt.Println(len(l.ValueSlot), (l.ValueSlot)[0].B, (l.ValueSlot)[2].A);

    var m = new byName<@string>(Ꮡ(new map<@string, Δtypeᴛ4<@string>>{["k"] = new("v")}));
    (m.ValueSlot)["z"] = new Δtypeᴛ4<@string>("y");
    fmt.Println(len(m.ValueSlot), (m.ValueSlot)["k"].Name, (m.ValueSlot)["z"]);

    var t = new branch<nint, @string>(Ꮡ(new Δtypeᴛ5<nint, @string>(Key: 1)));
    t.Value.Inner.A = "a";
    t.Value.Left = Ꮡ(new Δtypeᴛ1<@string>("left"));
    fmt.Println(t.Value.Key, t.Value.Inner, (~t.Value.Left).Val);

    ref var r = ref heap<chained<nint>>(new chained<nint>(@new<Δtypeᴛ6<nint>>()), out var Ꮡr);
    r.Value.Next = Ꮡr;
    r.Value.V = 6;
    fmt.Println((r.Value.Next.ValueSlot).Value.V);

    var b = new embeds<nint>(@new<Δtypeᴛ7<nint>>());
    (b.Value.B, b.Value.n) = (9, 3);
    fmt.Println(b.of(main_package.Δtypeᴛ7<nint>.Ꮡbase).get(), b.Value);

    var g = new tagOnly<@string>(Ꮡ(new Δtypeᴛ8(7)));
    g.Value.N++;
    fmt.Println(g.Value.N);

    flag f = Ꮡ(new Δtypeᴛ1<bool>(true));
    ref var inner = ref heap<ж<Δtypeᴛ1<nint>>>((ж<Δtypeᴛ1<nint>>)(o), out var Ꮡinner);
    twice<nint> tw = Ꮡinner;
    fmt.Println(f.Value.Val, (~(tw.ValueSlot)).Val);

    var arr = new cell<array<nint>>(Ꮡ(new Δtypeᴛ1<array<nint>>(array<nint>([1, 2]))));
    arr.Value.Val[1]++;
    var held = arr.Value.ΔClone();
    held.Val[0] = 9;
    fmt.Println(arr.Value.Val, held.Val);
    fmt.Println(inFunction<nint>(3), inFunction((@string)"s"));
}

} // end main_package
