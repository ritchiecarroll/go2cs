namespace go;

using fmt = fmt_package;
using time = time_package;

partial class main_package {

partial struct Node {
    public nint Kind;
    public nint Val;
    public slice<ж<Node>> Kids;
}

public static bool ForEachChild(this ref Node n, Func<ж<Node>, bool> f) {
    foreach (var (_, k) in range(n.Kids)) {
        if (f(k)) {
            return true;
        }
    }
    return false;
}

partial struct walker {
    internal nint count;
    internal nint sum;
}

internal static bool visit(this ж<walker> Ꮡw, ж<Node> Ꮡn) {
    ref var w = ref Ꮡw.DerefOrNull();
    ref var n = ref Ꮡn.DerefOrNull();

    w.count++;
    w.sum += (n.Val ^ n.Kind);
    return n.ForEachChild(Ꮡw.visit);
}

internal static ж<Node> build(nint depth, nint seed) {
    var n = Ꮡ(new Node(Kind: seed % 13, Val: seed % 101));
    if (depth > 0) {
        for (nint i = 0; i < 3; i++) {
            var evalᴛ1 = build(depth - 1, seed * 3 + i + 1);
            n.Kids = append(n.Kids, evalᴛ1);
        }
    }
    return n;
}

internal static nint run(nint rounds) {
    var root = build(8, 1);
    nint total = 0;
    for (nint rᴛ1 = 0; rᴛ1 < rounds; rᴛ1++) {
        var r = rᴛ1;
        var w = Ꮡ(new walker());
        w.visit(root);
        total += w.count + w.sum;

        nint depthSum = 0;
        ref var visit = ref heap<Func<ж<Node>, bool>>(out var Ꮡvisit);
        visit = [GoFunc("run.func1")] (ж<Node> n) => {
            depthSum += n.Kind + (r & 1);
            return n.ForEachChild(Ꮡvisit.ValueSlot);
        };
        visit(root);
        total ^= (nint)(depthSum);
    }
    return total;
}

internal static void main() {
    var start = time.Now().UnixNano();

    nint total = run(1200);

    var elapsed = time.Now().UnixNano() - start;
    fmt.Println("checksum:", total);
    fmt.Println("elapsed_ns:", elapsed);
}

} // end main_package
