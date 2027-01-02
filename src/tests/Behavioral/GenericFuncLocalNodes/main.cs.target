namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial interface Num<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

internal partial struct tree_leaf<K, V> /*dyn*/ {
    internal V v;
}

internal partial struct tree_node<K, V> /*dyn*/ {
    internal K k;
    internal ж<tree_leaf<K, V>> val;
    internal ж<tree_node<K, V>> left, right;
}

internal static partial slice<V> /*out*/ tree<K, V>(slice<K> ks, slice<V> vs)
    where K : /* Num */ IAdditionOperators<K, K, K>, ISubtractionOperators<K, K, K>, IMultiplyOperators<K, K, K>, IDivisionOperators<K, K, K>, IIncrementOperators<K>, IDecrementOperators<K>, IUnaryNegationOperators<K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
{
    slice<V> @out = default;

    ref var root = ref heap<ж<tree_node<K, V>>>(out var Ꮡroot);
    foreach (var (i, k) in range(ks)) {
        var at = Ꮡroot;
        while (at.ValueSlot != nil) {
            if (k < (at.ValueSlot).k) {
                at = (at.ValueSlot).Ꮡleft;
            } else {
                at = (at.ValueSlot).Ꮡright;
            }
        }
        at.ValueSlot = Ꮡ(new tree_node<K, V>(k: k, val: Ꮡ(new tree_leaf<K, V>(vs[i].ΔCopy()))));
    }
    ref var walk = ref heap<Action<ж<tree_node<K, V>>>>(out var Ꮡwalk);
    walk = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("tree[...].func1")] (ж<tree_node<K, V>> n) => {
        if (n == nil) {
            return;
        }
        Ꮡwalk.ValueSlot(n.left);
        @out = append(@out, n.val.v.ΔCopy());
        Ꮡwalk.ValueSlot(n.right);
    };
    walk(root);
    var p = root.Ꮡk;
    p.ValueSlot += builtin.ConvertToType<K>(1);
    fmt.Println(root.k, ks[0]);
    return @out;
}

internal partial struct rev_cell<T> /*dyn*/ {
    internal T v;
    internal nint n;
    internal ж<rev_cell<T>> prev;
}

internal static slice<T> rev<T>(this stack<T> s) {
    ж<rev_cell<T>> top = default;
    foreach (var (iᴛ1, x) in range<T>(s)) {
        ref var i = ref heap(new nint(), out var Ꮡi);
        i = iᴛ1;

        top = Ꮡ(new rev_cell<T>(x.ΔCopy(), i, top));
        top.n++;
    }
    slice<T> r = default;
    for (var c = top; c != nil; c = c.prev) {
        r = append(r, c.v.ΔCopy());
    }
    return r;
}

partial struct stack<T> /*[]T*/;

internal partial struct count_node<T> /*dyn*/ {
    internal T v;
    internal ж<count_node<T>> next;
}

internal static nint count<T>(slice<T> xs) {
    ж<count_node<T>> head = default;
    foreach (var (_, x) in range(xs)) {
        head = Ꮡ(new count_node<T>(x.ΔCopy(), head));
    }
    nint n = 0;
    for (; head != nil; head = head.next) {
        n++;
    }
    return n;
}

internal partial struct last_tail<K, V> /*dyn*/ {
    internal slice<V> vs;
    internal ж<V> end;
}

internal static V /*v*/ last<K, V>(map<K, slice<V>> m, K k) {
    V v = builtin.GoZero<V>();

    var t = Ꮡ(new last_tail<K, V>(vs: m[k]));
    foreach (var i in range(len(t.vs))) {
        t.end = Ꮡ(t.vs, i);
    }
    if (t.end != nil) {
        v = t.end.ValueSlot.ΔCopy();
    }
    return v;
}

internal static void main() {
    fmt.Println(count(slice<@string>(["a", "b"])), count(slice<nint>(default)));
    fmt.Println(tree(slice<nint>([3, 1, 2]), slice<@string>(["c", "a", "b"])), new stack<@string>(new @string[]{"x", "y"}.slice()).rev());
    fmt.Println((any)(tree(slice<float64>([3D, 1D, 2D]), slice<any>([(@string)"c", (nint)1, default]))));
    fmt.Println(last(new map<@string, slice<nint>>{["a"] = [1, 2]}, (@string)"a"), last(new map<nint, slice<@string>>{}, 1));
}

} // end main_package
