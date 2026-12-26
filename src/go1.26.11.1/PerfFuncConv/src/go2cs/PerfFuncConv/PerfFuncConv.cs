namespace go;

using fmt = fmt_package;
using time = time_package;
using static main_package;

partial class main_package {

partial struct Node {
    internal nint value;
    internal slice<ж<Node>> children;
}

// type Visitor is a methodless func type — rendered inline as its base delegate

} partial class mainᴛNode {

internal static bool forEachChild(this ref Node n, Func<ж<Node>, bool> v) {
    foreach (var (_, c) in range(n.children)) {
        if (v(c)) {
            return true;
        }
    }
    return false;
}

} partial class main_package {

partial struct binder {
    internal nint sum;
    internal Func<ж<Node>, bool> bindFunc;
}

} partial class mainᴛbinder {

internal static bool bind(this ref binder b, ж<Node> Ꮡn) {
    ref var n = ref Ꮡn.DerefOrNull();

    b.sum += n.value;
    n.forEachChild(NilSafeDelegateConversion<Func<ж<Node>, bool>, Func<ж<Node>, bool>>(b.bindFunc));
    return false;
}

} partial class main_package {

internal static ж<Node> build(nint depth, nint fanout, ref uint32 seed) {
    var x = seed;
    x ^= (uint32)((x << 13));
    x ^= (uint32)((x >> 17));
    x ^= (uint32)((x << 5));
    seed = x;
    var n = Ꮡ(new Node(value: (nint)(x % 1000)));
    if (depth > 0) {
        n.children = new slice<ж<Node>>(fanout);
        foreach (var i in range(len(n.children))) {
            n.children[i] = build(depth - 1, fanout, ref seed);
        }
    }
    return n;
}

internal static void main() {
    var seed = (uint32)2463534242U;
    var root = build(8, 4, ref seed);

    var b = Ꮡ(new binder());
    var bʗ1 = b;
        b.bindFunc = (ж<Node> p1) => bʗ1.bind(p1);

    var start = time.Now().UnixNano();

    for (nint i = 0; i < 400; i++) {
        b.bind(root);
    }

    var elapsed = time.Now().UnixNano() - start;
    fmt.Println("checksum:", b.sum);
    fmt.Println("elapsed_ns:", elapsed);
}

} // end main_package
