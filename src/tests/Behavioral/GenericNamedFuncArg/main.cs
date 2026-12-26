namespace go;

using context = context_package;
using fmt = fmt_package;
using iterlib = GenericNamedFuncArg.iterlib_package;
using GenericNamedFuncArg;

partial class main_package {

public delegate bool LessFunc<T>(T a, T b);

public delegate bool ItemIteratorG<T>(T item);

partial struct items<T> /*[]T*/;

internal static (nint, bool) find<T>(this items<T> s, T item, Func<T, T, bool> less) {
    item = item.ΔCopy();

    foreach (var (i, vᴛ1) in range<T>(s)) {
        var x = vᴛ1.ΔCopy();

        if (!less(x, item)) {
            return (i, !less(item, x));
        }
    }

    return (len(s), false);
}

partial struct tree<T> {
    internal LessFunc<T> less;
    internal items<T> items;
}

internal static bool insert<T>(this ref tree<T> t, T v) {
    v = v.ΔCopy();

    var (i, found) = t.items.find(v, (t.less is {} fnᴛ1 ? new Func<T, T, bool>(fnᴛ1) : null));

    if (found) {
        return false;
    }

    t.items = append(t.items, v.ΔCopy());
    copy(t.items.slice(i + 1), t.items.slice(i));
    global::go.golib.GoValueAssign.CopyInto(ref t.items[i], v);

    return true;
}

internal static nint count<T>(this ж<tree<T>> Ꮡt, slice<T> vs) {
    nint n = 0;

    forEach(vs, [GoFunc("(*tree[...]).count.func1")] (T v) => {
        var (_, found) = Ꮡt.Value.items.find(v, (Ꮡt.Value.less is {} fnᴛ1 ? new Func<T, T, bool>(fnᴛ1) : null)); if (found) {
            n++;
        }
    });

    return n;
}

internal static bool has<U>(this ref tree<U> t, U v) {
    var (_, found) = t.items.find(v, (t.less is {} fnᴛ1 ? new Func<U, U, bool>(fnᴛ1) : null));
    return found;
}

internal static void forEach<T>(slice<T> vs, Action<T> f) {
    foreach (var (_, v) in range(vs)) {
        f(v);
    }
}

internal static void ascend<T>(this ref tree<T> t, ItemIteratorG<T> iter) {
    foreach (var (_, v) in range<T>(t.items)) {
        if (!iter(v)) {
            return;
        }
    }
}

public delegate bool ItemIterator(nint item);

internal static void ascendInts(ж<tree<nint>> Ꮡt, ItemIterator iter) {
    ref var t = ref Ꮡt.DerefOrNull();

    t.ascend(iter is {} fnᴛ1 ? new ItemIteratorG<nint>(fnᴛ1) : null);
}

public delegate nint Doubler(nint _);

public delegate nint Twice(nint _);

public static partial nint Apply(this Twice t, nint x) { return t(x) + 1; }

partial interface applier {
    nint Apply(nint _);
}

public delegate bool Visit<T>(T item);

public delegate void Stop();

internal static void main() {
    var t = Ꮡ(new tree<nint>(less: [GoFunc("main.func1")] (nint aΔ1, nint b) => aΔ1 < b));

    foreach (var (_, v) in range(slice<nint>([5, 1, 4, 1, 3]))) {
        fmt.Println("insert", v, t.insert(v));
    }

    ref var got = ref heap<slice<nint>>(out var Ꮡgot);
    ascendInts(t, [GoFunc("main.func2")] (nint v) => {
        Ꮡgot.ValueSlot = append(Ꮡgot.ValueSlot, v);
        return v < 4;
    });
    fmt.Println("ascend:", got);

    ItemIterator nilIter = default;
    fmt.Println("nil iterator:", nilIter == nil);

    Twice d = [GoFunc("main.func3")] (nint x) => 2 * x;
    fmt.Println("twice:", d(21), (d is {} fnᴛ1 ? new Doubler(fnᴛ1) : null)(5));

    applier a = new Twiceᴠapplier(d);
    fmt.Println("apply:", d.Apply(4), a.Apply(5));

    Visit<@string> w = [GoFunc("main.func4")] (@string s) => len(s) > 2;
    fmt.Println("visit:", w("go"), (w is {} fnᴛ2 ? new ItemIteratorG<@string>(fnᴛ2) : null)("gopher"));

    var (ctx, cancel) = context.WithCancel(context.Background());
    var stop = cancel is {} fnᴛ3 ? new Stop(fnᴛ3) : null;
    stop();
    fmt.Println("stopped:", ctx.Err());

    fmt.Println("count:", t.count(slice<nint>([1, 2, 3, 4, 5])), "has:", t.has(4), t.has(2));

    var g = new iterlib.ItemIteratorG<nint>([GoFunc("main.func5")] (nint v) => v < 3);
    fmt.Println("each:", iterlib.Each([1, 2, 3, 4], [GoFunc("main.func6")] (nint v) => v != 2),
        iterlib.Each([1, 2, 3, 4], g is {} fnᴛ4 ? new iterlib.ItemIterator(fnᴛ4) : null));

    fmt.Printf("types: %T %T %T %T\n"u8, (d).OrTypedNilFunc(), (w).OrTypedNilFunc(), (nilIter).OrTypedNilFunc(), (stop).OrTypedNilFunc());
}

} // end main_package
