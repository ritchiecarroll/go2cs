namespace go;

using fmt = fmt_package;
using time = time_package;

partial class main_package {

partial struct Node {
    public nint Kind;
    public nint Pos;
    public nint Flags;
}

public static slice<U> Map<T, U>(slice<T> s, Func<T, U> f) {
    var r = new slice<U>(0, len(s));
    foreach (var (_, v) in range(s)) {
        r = append(r, f(v));
    }
    return r;
}

public static slice<T> Filter<T>(slice<T> s, Func<T, bool> keep) {
    slice<T> r = default;
    foreach (var (_, v) in range(s)) {
        if (keep(v)) {
            r = append(r, v);
        }
    }
    return r;
}

public static A Reduce<T, A>(slice<T> s, A acc, Func<A, T, A> f) {
    foreach (var (_, v) in range(s)) {
        acc = f(acc, v);
    }
    return acc;
}

partial struct Stack<T> {
    internal slice<T> items;
}

public static void Push<T>(this ref Stack<T> s, T v) { s.items = append(s.items, v); }

public static (T, bool) Pop<T>(this ref Stack<T> s) {
    T zero = builtin.GoZero<T>();
    if (len(s.items) == 0) {
        return (zero, false);
    }
    var v = s.items[len(s.items) - 1];
    s.items = s.items.slice(0, len(s.items) - 1);
    return (v, true);
}

public static nint Len<T>(this ref Stack<T> s) { return len(s.items); }

partial struct OrderedMap<K, V> {
    internal slice<K> keys;
    internal map<K, V> m;
}

public static ж<OrderedMap<K, V>> NewOrderedMap<K, V>() {
    return Ꮡ(new OrderedMap<K, V>(m: new map<K, V>()));
}

public static void Set<K, V>(this ref OrderedMap<K, V> o, K k, V v) {
    var (_, ok) = o.m[k, ꟷ]; if (!ok) {
        o.keys = append(o.keys, k);
    }
    o.m[k] = v;
}

public static void Each<K, V>(this ref OrderedMap<K, V> o, Action<K, V> f) {
    foreach (var (_, k) in range(o.keys)) {
        f(k, o.m[k]);
    }
}

internal static nint run(nint rounds) {
    var nodes = new slice<ж<Node>>(256);
    foreach (var i in range(len(nodes))) {
        nodes[i] = Ꮡ(new Node(Kind: i % 17, Pos: i * 3, Flags: i % 5));
    }
    var ints = new slice<nint>(256);
    foreach (var i in range(len(ints))) {
        ints[i] = i * 7 % 101;
    }

    nint total = 0;
    for (nint rᴛ1 = 0; rᴛ1 < rounds; rᴛ1++) {
        var r = rᴛ1;
        var kinds = Map(nodes, [GoFunc("run.func1")] nint (ж<Node> n) => n.Kind + (r & 3));
        var kept = Filter(nodes, [GoFunc("run.func2")] (ж<Node> n) => n.Flags != r % 5);
        var evalᴛ1 = Reduce(kept, 0, [GoFunc("run.func3")] nint (nint a, ж<Node> n) => a + n.Pos);
        total += evalᴛ1;
        var evalᴛ2 = Reduce(kinds, 0, [GoFunc("run.func4")] nint (nint a, nint k) => a ^ k);
        total += evalᴛ2;

        Stack<ж<Node>> sn = default;
        foreach (var (_, n) in range(kept[..32])) {
            sn.Push(n);
        }
        while (sn.Len() > 0) {
            var (n, _) = sn.Pop();
            total += n.Kind;
        }

        Stack<nint> si = default;
        foreach (var (_, v) in range(ints[..32])) {
            si.Push(v);
        }
        while (si.Len() > 0) {
            var (v, _) = si.Pop();
            total += v;
        }

        if (r % 64 == 0) {
            var om = NewOrderedMap<ж<Node>, nint>();
            foreach (var (_, n) in range(nodes[..64])) {
                om.Set(n, n.Pos);
            }
            om.Each([GoFunc("run.func5")] (ж<Node> n, nint v) => {
                total += v - n.Kind;
            });
        }
    }
    return total;
}

internal static void main() {
    var start = time.Now().UnixNano();

    nint total = run(20000);

    var elapsed = time.Now().UnixNano() - start;
    fmt.Println("checksum:", total);
    fmt.Println("elapsed_ns:", elapsed);
}

} // end main_package
