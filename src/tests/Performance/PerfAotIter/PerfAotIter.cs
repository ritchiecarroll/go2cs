namespace go;

using fmt = fmt_package;
using iter = iter_package;
using time = time_package;

partial class main_package {

partial struct Node {
    public nint Val;
    public slice<ж<Node>> Kids;
}

internal static bool walk(this ж<Node> Ꮡn, Func<ж<Node>, bool> yield) {
    ref var n = ref Ꮡn.DerefOrNull();

    if (!yield(Ꮡn)) {
        return false;
    }
    foreach (var (_, k) in range(n.Kids)) {
        if (!k.walk(yield)) {
            return false;
        }
    }
    return true;
}

public static iter.Seq<ж<Node>> All(this ж<Node> Ꮡn) {
    return [GoFunc("(*Node).All.func1")] (Func<ж<Node>, bool> yield) => {
        Ꮡn.walk(yield);
    };
}

public static iter.Seq2<nint, nint> Indexed(slice<nint> s) {
    var sʗ1 = s;
    return [GoFunc("Indexed.func1")] (Func<nint, nint, bool> yield) => {
        foreach (var (i, v) in range(sʗ1)) {
            if (!yield(i, v)) {
                return;
            }
        }
    };
}

internal static ж<Node> build(nint depth, nint seed) {
    var n = Ꮡ(new Node(Val: seed % 89));
    if (depth > 0) {
        for (nint i = 0; i < 3; i++) {
            var evalᴛ1 = build(depth - 1, seed * 3 + i + 1);
            n.Kids = append(n.Kids, evalᴛ1);
        }
    }
    return n;
}

internal static nint run(nint rounds) {
    var root = build(7, 1);
    var xs = new slice<nint>(1024);
    foreach (var i in range(len(xs))) {
        xs[i] = i * 17 + 3;
    }

    nint total = 0;
    for (nint r = 0; r < rounds; r++) {
        foreach (var n in range<ж<Node>>(root.All().Invoke)) {
            total += n.Val;
            if (n.Val == 88 && r % 2 == 1) {
                break;
            }
        }
        foreach (var (i, v) in range<nint, nint>(Indexed(xs).Invoke)) {
            total ^= (nint)(i + v);
        }
    }
    return total;
}

internal static void main() {
    var start = time.Now().UnixNano();

    nint total = run(10000);

    var elapsed = time.Now().UnixNano() - start;
    fmt.Println("checksum:", total);
    fmt.Println("elapsed_ns:", elapsed);
}

} // end main_package
