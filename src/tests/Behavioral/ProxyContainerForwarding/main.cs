namespace go;

using fmt = fmt_package;
using iter = iter_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial interface Tree<N> {
    slice<N> Children();
    @string Label();
}

partial struct Leaf {
    internal @string name;
    internal slice<Leaf> kids;
}

public static slice<Leaf> Children(this Leaf l) { return l.kids; }

public static @string Label(this Leaf l) { return l.name; }

public static partial nint Count<N>(N n)
    where N : Tree<N>
{
    nint total = 1;

    foreach (var (_, kid) in range(n.Children())) {
        total += Count(kid);
    }

    return total;
}

public static partial slice<@string> Labels<N>(N n)
    where N : Tree<N>
{
    n = n.ΔCopy();

    var @out = slice<@string>([n.Label()]);

    foreach (var (_, kid) in range(n.Children())) {
        @out = appendꓸꓸꓸ(@out, Labels(kid));
    }

    return @out;
}

public static partial void Rename<N>(N n, Func<N, N> rename)
    where N : Tree<N>
{
    var kids = n.Children();

    foreach (var i in range(len(kids))) {
        assign(ref kids[i], rename(kids[i]));
    }
}

partial interface Stepper<N> {
    Func<N> Next();
    [return: GoSigDims("func()([3])")] array<N> Triple();
    iter.Seq<N> Path();
    @string Label();
}

partial struct Node {
    internal @string name;
    internal ж<Node> next;
}

public static Func<ж<Node>> Next(this ж<Node> Ꮡn) {
    ref var n = ref Ꮡn.DerefOrNull();

    if (n.next == nil) {
        return default;
    }

    return [GoFunc("(*Node).Next.func1")] () => Ꮡn.Value.next;
}

public static /*[3]*/ array<ж<Node>> Triple(this ж<Node> Ꮡn) { return array<ж<Node>>([Ꮡn, Ꮡn, Ꮡn]); }

public static iter.Seq<ж<Node>> Path(this ж<Node> Ꮡn) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*Node).Path.func1")] (Func<ж<Node>, bool> yield) => {
        for (var p = Ꮡn; p != nil; p = p.next) {
            if (!yield(p)) {
                return;
            }
        }
    };
}

public static @string Label(this ref Node n) { return n.name; }

public static partial slice<@string> Walk<N>(N n)
    where N : Stepper<N>
{
    n = n.ΔCopy();

    slice<@string> @out = default;

    for (;;) {
        var triple = n.Triple();
        @out = append(@out, n.Label() + "/"u8 + triple[2].Label());

        var next = n.Next();

        if (next == nil) {
            break;
        }

        n = next();
    }

    return @out;
}

public static partial slice<@string> Names<N>(N n)
    where N : Stepper<N>
{
    ref var @out = ref heap<slice<@string>>(out var Ꮡout);

    // for p := range n.Path()
    var seqᴛ1 = n.Path();
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("Names[...]-range1")] (N p) => {
        rangeᴛ1.Enter();
        var evalᴛ1 = p.Label();
        Ꮡout.ValueSlot = append(Ꮡout.ValueSlot, evalᴛ1);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();

    return @out;
}

internal static void main() {
    var root = new Leaf(name: "root", kids: [new(name: "a"), new(name: "b", kids: [new(name: "c")])]);

    fmt.Println(Count(root));
    fmt.Println(Labels(root));

    Rename(root, [GoFunc("main.func1")] Leaf (Leaf l) => {
        l.name += "!"u8;
        return l;
    });

    fmt.Println(Labels(root));

    var c = Ꮡ(new Node(name: "c"));
    var b = Ꮡ(new Node(name: "b", next: c));
    var a = Ꮡ(new Node(name: "a", next: b));

    fmt.Println(Walk<NodeжStepper>(a));
    fmt.Println(Names<NodeжStepper>(b));
}

} // end main_package
