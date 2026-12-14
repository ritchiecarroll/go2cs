namespace go;

using context = context_package;
using fmt = fmt_package;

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

    var (i, found) = t.items.find(v, t.less);

    if (found) {
        return false;
    }

    t.items = append(t.items, v.ΔCopy());
    copy(t.items.slice(i + 1), t.items.slice(i));
    t.items[i] = v.ΔCopy();

    return true;
}

internal static void ascend<T>(this ref tree<T> t, ItemIteratorG<T> iter) {
    foreach (var (_, v) in range<T>(t.items)) {
        if (!iter(v)) {
            return;
        }
    }
}

partial struct ItemIterator /*ItemIteratorG<nint>*/;

internal static void ascendInts(ж<tree<nint>> Ꮡt, ItemIterator iter) {
    ref var t = ref Ꮡt.DerefOrNull();

    t.ascend(iter is {} fnᴛ1 ? new ItemIteratorG<nint>(fnᴛ1) : null);
}

public delegate nint Doubler(nint _);

partial struct Twice /*Doubler*/;

partial struct Visit<T> /*ItemIteratorG<T>*/;

partial struct Stop /*global::go.context_package.CancelFunc*/;

internal static void main() {
    var t = Ꮡ(new tree<nint>(less: [GoFunc("main.func1")] (nint a, nint b) => a < b));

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

    Visit<@string> w = [GoFunc("main.func4")] (@string s) => len(s) > 2;
    fmt.Println("visit:", w("go"), (w is {} fnᴛ2 ? new ItemIteratorG<@string>(fnᴛ2) : null)("gopher"));

    var (ctx, cancel) = context.WithCancel(context.Background());
    var stop = cancel is {} fnᴛ3 ? new Stop(fnᴛ3) : null;
    stop();
    fmt.Println("stopped:", ctx.Err());
}

} // end main_package
