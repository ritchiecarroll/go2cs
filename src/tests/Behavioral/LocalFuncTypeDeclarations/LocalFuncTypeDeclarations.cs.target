global using Alias_Mk = System.Func<go.main_package.Alias_item>;

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸOut = variadic<main_package.unexported_Out>;

partial class main_package {

partial struct hidden {
    internal nint n;
}

partial struct Shown {
    public nint N;
}

internal partial struct Run_item /*dyn*/ {
    internal nint v;
}

internal partial struct Run_items /*[]Run_item*/;

[GoLocalName("next")] internal delegate Run_item Run_next();

[GoLocalName("visit")] internal delegate bool Run_visit(Run_item _Δp0, hidden _Δp1);

[GoLocalName("chain")] internal delegate Run_visit Run_chain(Run_next _Δp0);

internal partial struct Run_holder /*dyn*/ {
    public Run_next Next;
    public Run_visit Visit;
}

internal partial interface Run_source /*dyn*/ {
    Run_next Make();
}

internal partial struct Run_table /*map[@string, Run_visit]*/;

[GoLocalName("loop")] internal delegate Run_loop Run_loop(nint _Δp0);

public static partial @string Run() {
    nint calls = 0;
    var n = new Run_next([GoFunc("Run.func1")] () => {
        calls++;
        return new Run_item(calls);
    });
    Run_chain c = [GoFunc("Run.func2")] (Run_next nΔ1) => (Run_visit)([MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func2.1")] (Run_item i, hidden hΔ1) => nΔ1().v > i.v + hΔ1.n);
    var h = new Run_holder(Next: n, Visit: c(n));
    var t = new Run_table(new map<@string, Run_visit>{["a"] = h.Visit});
    ref var l = ref heap<Run_loop>(out var Ꮡl);
    nint total = 0;
    l = [GoFunc("Run.func3")] (nint k) => {
        total += k;
        return Ꮡl.ValueSlot;
    };
    l(1)(2)(3);
    var (_, isSource) = ((any)h)._<Run_source>(ᐧ);
    @string @out = fmt.Sprintf("%T %T %T %T %T %v"u8, (n).OrTypedNilFunc(), (c).OrTypedNilFunc(), h, t, (l).OrTypedNilFunc(), isSource);
    return fmt.Sprint(@out, " ", h.Visit(new Run_item(0), new hidden(1)), t["a"](new Run_item(5), new hidden(0)), len(new Run_items(new Run_item[]{n(), n()}.slice())), total);
}

partial struct Exported {
}

internal partial struct Each_Pair /*dyn*/ {
    public nint A, B;
}

[GoLocalName("Walk")] internal delegate (hidden, ж<Each_Pair>) Each_Walk(Each_Pair _);

public static any Each(this Exported _) {
    return new Each_Walk([GoFunc("Exported.Each.func1")] (Each_Pair pʗp) => {
        ref var p = ref heap(pʗp, out var Ꮡp);
        return (new hidden(p.A + p.B), Ꮡp);
    });
}

internal partial struct unexported_Out /*dyn*/ {
    public nint N;
}

[GoLocalName("fn")] internal delegate slice<unexported_Out> unexported_fn(params ꓸꓸꓸOut _ʗp);

internal static any unexported() {
    return (unexported_fn)(new unexported_fn([GoFunc("unexported.func1")] (params ꓸꓸꓸOut oʗp) => {
        var o = oʗp.slice();
        return o;
    }));
}

internal partial struct Generic_box<T> /*dyn*/ {
    internal T v;
}

[GoLocalName("get")] internal delegate Generic_box<T> Generic_get<T>();

public static partial @string Generic<T>(T v) {
    v = v.ΔCopy();

    var g = new Generic_get<T>([GoFunc("Generic[...].func1")] () => new Generic_box<T>(v.ΔCopy()));
    return fmt.Sprintf("%v"u8, (g().v.ΔCopy()).OrTypedNilOf());
}

internal static void surveyed() {
    fmt.Println(Run());
    fmt.Println(reflect.TypeOf(new Exported().Each()), reflect.TypeOf(unexported()));
    fmt.Println(Generic<nint>(4), Generic(new Shown(5)));
}


internal partial struct Table_key /*dyn*/ {
    internal nint k;
}

[GoLocalName("Fn")] internal delegate Table_key Table_Fn(Table_key _);
[GoLazy] partial class lazyᴛTable { public static map<@string, Func<any>> Table = new map<@string, Func<any>>{
    ["a"] = [GoFunc("init.func1")] () => {
        return new Table_Fn([GoFunc("init.func1.1")] (Table_key k) => new Table_key(k.k + 1));
    }
}; }


[GoLocalName("rec")] internal delegate Direct_rec Direct_rec(nint _);
public static any Direct = func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func2")] any () => {
    ref var r = ref heap<Direct_rec>(out var Ꮡr);
    nint n = 0;
    Ꮡr.ValueSlot = [GoFunc("init.func2.1")] (nint k) => {
        n += k;
        return Ꮡr.ValueSlot;
    };
    Ꮡr.ValueSlot(1)(2);
    return fmt.Sprintf("%T %d"u8, (Ꮡr.ValueSlot).OrTypedNilFunc(), n);
})();

internal partial struct Alias_item /*dyn*/ {
    internal nint v;
}

[GoLocalName("Over")] internal delegate Alias_item Alias_Over();

[GoLocalName("Again")] internal delegate Alias_item Alias_Again();

[GoLocalName("pair")] internal delegate (Alias_Mk, error) Alias_pair(Alias_Over a, ж<Alias_Again> b);

public static partial any Alias() {
    Alias_Mk m = [GoFunc("Alias.func1")] () => new Alias_item(3);
    return fmt.Sprintf("%T %T %T %v"u8, ((m is {} fnᴛ1 ? new Alias_Over(fnᴛ1) : null)).OrTypedNilFunc(), ((m is {} fnᴛ2 ? new Alias_Again(fnᴛ2) : null)).OrTypedNilFunc(), (default(Alias_pair)!).OrTypedNilFunc(), (m is {} fnᴛ3 ? new Alias_Over(fnᴛ3) : null)().v);
}

internal partial struct Tree_func_R0 /*dyn*/ {
    public hidden Y;
}

internal partial struct Tree_func_P0 /*dyn*/ {
    public nint X;
}

[GoLocalName("anon")] internal delegate Tree_func_R0 Tree_anon(Tree_func_P0 _);

[GoLocalName("walk")] internal delegate Tree_walk Tree_walk(nint _Δp0, Tree_walk _Δp1);

[GoLocalName("both")] internal delegate map<@string, Tree_both> Tree_both(Func<Tree_both, Tree_both> _);

public static partial any Tree() {
    var f = new Tree_anon([GoFunc("Tree.func1")] (Tree_func_P0 s) => new Tree_func_R0(new hidden(s.X)));
    Tree_walk w = default;
    w = [GoFunc("Tree.func2")] (nint n, Tree_walk next) => {
        if (n == 0) {
            return default;
        }
        return next;
    };
    return fmt.Sprintf("%T %T %T %v %v"u8, (f).OrTypedNilFunc(), (w).OrTypedNilFunc(), (default(Tree_both)!).OrTypedNilFunc(), f(new Tree_func_P0(4)), w(1, w)(0, w) == nil);
}

[GoLocalName("step")] internal delegate List_step<T> List_step<T>(nint _Δp0);

[GoLocalName("node")] internal delegate (T, List_node<T>) List_node<T>();

public static partial nint List<T>(params variadic<T> vsʗp) {
    var vs = vsʗp.slice();

    ref var build = ref heap<Func<nint, List_node<T>>>(out var Ꮡbuild);
    var vsʗ1 = vs;
    build = [GoFunc("List[...].func1")] (nint i) => {
        if (i == len(vsʗ1)) {
            return default;
        }
        var vsʗ2 = vsʗ1;
        return (List_node<T>)([MethodImpl(MethodImplOptions.NoInlining), GoFunc("List[...].func1.1")] () => {
            var evalᴛ1 = Ꮡbuild.ValueSlot(i + 1);
            return (vsʗ2[i].ΔCopy(), evalᴛ1);
        });
    };
    nint n = 0;
    for (var at = build(0); at != nil; n++) {
        (_, at) = at();
    }
    ref var s = ref heap<List_step<T>>(out var Ꮡs);
    s = [GoFunc("List[...].func2")] (nint k) => {
        n += k;
        return Ꮡs.ValueSlot;
    };
    s(10)(20);
    return n;
}

partial struct Runner {
}

[GoLocalName("cb")] internal delegate Do_cb Do_cb(Runner _);

public static partial @string Do(this Runner _) {
    ref var c = ref heap<Do_cb>(out var Ꮡc);
    c = [GoFunc("Runner.Do.func1")] (Runner _) => Ꮡc.ValueSlot;
    return fmt.Sprintf("%T"u8, (c(new Runner())(new Runner())).OrTypedNilFunc());
}

    public partial struct func_P0 /*dyn*/ {
        public nint X;
    }

    public partial interface func_P1 /*dyn*/ {
        nint Len();
    }

public delegate nint Measure(func_P0 _Δp0, func_P1 _Δp1);

    public partial struct func_P0ᴛ1 /*dyn*/ {
        public float64 G;
    }

public delegate float64 Weigh(func_P0ᴛ1 _);

partial struct size /*num:nint*/;

internal static nint Len(this size s) { return (nint)s; }

internal partial struct apply_f /*dyn*/ {
    public nint X, Y;
}

internal static partial nint apply(Func<apply_f, @string, nint> f) { return f(new apply_f(5, 6), ""); }

internal static partial void main() {
    surveyed();
    fmt.Println(new Measure([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] (func_P0 s, func_P1 l) => s.X * l.Len())(new func_P0(4), (size)3));
    fmt.Println(new Weigh([GoFunc("main.func2")] (func_P0ᴛ1 s) => s.G / 2D)(new func_P0ᴛ1(5D)));
    fmt.Println(apply([GoFunc("main.func3")] (apply_f s, @string _) => s.X * s.Y));
    fmt.Printf("%T\n"u8, Table["a"]());
    fmt.Println(Direct);
    fmt.Println(Alias());
    fmt.Println(Tree());
    fmt.Println(List((@string)"a", (@string)"b", (@string)"c"), List<nint>());
    fmt.Println(new Runner().Do());
}

} // end main_package
