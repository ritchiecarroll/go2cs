namespace go;

using fmt = fmt_package;
using lib = SelfConstraintCrossPackage.lib_package;
using SelfConstraintCrossPackage;
using System.Runtime.CompilerServices;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial struct item {
    internal nint n;
}

internal static bool Less(this ref item a, ж<item> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    return a.n < b.n;
}

partial struct dir {
    internal nint size;
    internal slice<ж<dir>> sub;
}

internal static slice<ж<dir>> Children(this ref dir d) { return d.sub; }
internal static nint Weight(this ref dir d) { return d.size; }

partial interface queue_T<T> /*dyn*/ {
    bool Less(T _);
}

partial struct queue<T, TΔqueue_T, TΔlibꓸLesser>
    where TΔqueue_T : struct, queue_TΔshape<T, T>
    where TΔlibꓸLesser : struct, lib.LesserΔshape<T, T>
{
    /*embed*/ public SelfConstraintCrossPackage.lib_package.Heap<T, TΔlibꓸLesser> Heap;
    internal map<@string, T> last;
}

internal static partial T /*m*/ biggest<T, TΔqueue_T>(slice<T> s)
    where TΔqueue_T : struct, queue_TΔshape<T, T>
{
    T m = builtin.GoZero<T>();

    m = s[0].ΔCopy();
    foreach (var (_, vᴛ1) in range(s)) {
        var v = vᴛ1.ΔCopy();

        if (TΔqueue_T.Less(m, v)) {
            m = v;
        }
    }
    return m;
}

public partial struct tallied {
    /*embed*/ public ж<SelfConstraintCrossPackage.lib_package.Counted<ж<tallied>>> Counted;
    internal @string name;
}

partial interface runner<T> :
    lib.Report
{
    bool Run(@string _Δp0, Action<T> _Δp1);
}

internal static partial nint /*ran*/ each<T, TΔrunner>(T t, Action<T, nint> f, params ꓸꓸꓸstring namesʗp)
    where TΔrunner : struct, runnerΔshape<T, T>
{
    nint ran = default;
    var names = namesʗp.sslice();
    t = t.ΔCopy();

    TΔrunner.Say(t, "start");
    foreach (var (i, name) in range(names)) {
        if (TΔrunner.Run(t, name, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("each[...].func1")] (T tΔ1) => {
            f(tΔ1, i);
        })) {
            ran++;
        }
    }
    return ran;
}

internal static void report(ж<lib.Node> Ꮡn, nint i) {
    ref var n = ref Ꮡn.DerefOrNull();

    n.Say(fmt.Sprint(i));
}

partial struct num /*num:nint*/;

internal static bool Less(this num a, num b) { return a < b; }

internal static partial void main() {
    var h = Ꮡ(new lib.Heap<ж<item>, lib.LesserΔshapeDyn<ж<item>, ж<item>>>());
    foreach (var (_, vᴛ1) in range(slice<nint>([5, 3, 4]))) {
        ref var n = ref heap(new nint(), out var Ꮡn);
        n = vᴛ1;

        h.Push(Ꮡ(new item(n)));
    }
    fmt.Println(h.Top().n, h.Items[1].n, len(h.Items));
    var evalᴛ1 = lib.MinOf<ж<item>, lib.LesserΔshapeDyn<ж<item>, ж<item>>>(h.Items.ꓸꓸꓸ);
    var evalᴛ2 = lib.MinOf<ж<item>, lib.LesserΔshapeDyn<ж<item>, ж<item>>>(Ꮡ(new item(9)), Ꮡ(new item(8)));
    var evalᴛ3 = lib.Min<ж<item>, lib.LesserΔshapeDyn<ж<item>, ж<item>>>(h.Items[1], h.Items[2]);
    fmt.Println(evalᴛ1.n, evalᴛ2.n, evalᴛ3.n);
    var d = Ꮡ(new dir(1, [Ꮡ(new dir(2, default)), Ꮡ(new dir(3, slice<ж<dir>>([Ꮡ(new dir(4, default))])))]));
    fmt.Println(lib.Sum<ж<dir>, lib.TreeΔshapeDyn<ж<dir>, ж<dir>>>(d));
    var q = Ꮡ(new queue<ж<item>, itemжqueue_TΔshape, lib.LesserΔshapeDyn<ж<item>, ж<item>>>(last: new map<@string, ж<item>>{}));
    q.of(queue<ж<item>, itemжqueue_TΔshape, lib.LesserΔshapeDyn<ж<item>, ж<item>>>.ᏑHeap).Push(Ꮡ(new item(2)));
    var evalᴛ4 = q.of(queue<ж<item>, itemжqueue_TΔshape, lib.LesserΔshapeDyn<ж<item>, ж<item>>>.ᏑHeap).Top();
    q.last["a"] = evalᴛ4;
    q.last["a"].n++;
    fmt.Println(q.of(queue<ж<item>, itemжqueue_TΔshape, lib.LesserΔshapeDyn<ж<item>, ж<item>>>.ᏑHeap).Top().n, q.Items[0] == q.last["a"]);
    var evalᴛ5 = biggest<ж<item>, itemжqueue_TΔshape>(h.Items);
    var evalᴛ6 = biggest<num, queue_TΔshapeOf<num, num>>(slice<num>([1, 4, 2]));
    fmt.Println(evalᴛ5.n, evalᴛ6);
    lib.Heap<num, lib.LesserΔshapeDyn<num, num>> hn = default;
    hn.Push((num)2);
    hn.Push((num)1);
    var evalᴛ7 = lib.MinOf<num, lib.LesserΔshapeDyn<num, num>>(3, 2);
    fmt.Println(hn.Items, evalᴛ7);

    var (a, b) = (Ꮡ(new tallied(Ꮡ(new lib.Counted<ж<tallied>>()), "a")), Ꮡ(new tallied(Ꮡ(new lib.Counted<ж<tallied>>()), "b")));
    var evalᴛ8 = lib.Min<ж<tallied>, lib.LesserΔshapeDyn<ж<tallied>, ж<tallied>>>(a, b);
    var evalᴛ9 = lib.Min<ж<tallied>, lib.LesserΔshapeDyn<ж<tallied>, ж<tallied>>>(a, b);
    var evalᴛ10 = lib.MinOf<ж<tallied>, lib.LesserΔshapeDyn<ж<tallied>, ж<tallied>>>(b, a);
    fmt.Println(evalᴛ8.name, evalᴛ9.name, b.Calls, evalᴛ10.name);

    ref var left = ref heap<nint>(out var Ꮡleft);
    left = 4;
    nint seen = 0;
    var next = [GoFunc("main.func1")] () => {
        Ꮡleft.Value--;
        return Ꮡ(new item(Ꮡleft.Value));
    };
    fmt.Println(lib.Lowest<ж<item>, lib.LesserΔshapeDyn<ж<item>, ж<item>>>(next, [GoFunc("main.func2")] (ж<item> i) => {
        seen += i.n;
    }, 3).n, seen);
    var lowest = lib.Lowest<ж<item>, lib.LesserΔshapeDyn<ж<item>, ж<item>>>;
    fmt.Println(lowest(next, [GoFunc("main.func3")] (ж<item> i) => {
        seen = i.n;
    }, 1).n, seen);

    var root = lib.NewNode("root");
    fmt.Println(each<ж<lib.Node>, libꓸNodeжrunnerΔshape>(root, report, "a", "b"), root.Said);
    fmt.Println(each<ж<lib.Node>, libꓸNodeжrunnerΔshape>(root, [GoFunc("main.func4")] (ж<lib.Node> n, nint i) => {
        if (i > 0) {
            n.Say("lit");
        }
    }, "c", "d"), root.Said);
}

} // end main_package
