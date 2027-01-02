namespace go;

using fmt = fmt_package;
using iter = iter_package;
using maps = maps_package;
using reflect = reflect_package;
using runtime = runtime_package;
using slices = slices_package;
using strings = strings_package;
using System.Collections.Generic;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct Stack {
    internal slice<nint> items;
    internal @string name;
}

public static iter.Seq<nint> All(this ж<Stack> Ꮡs) {
    return iter.Iterator(All_func1);
    [GoFunc("(*Stack).All.func1")] IEnumerable<nint> All_func1() {
        for (nint i = len(Ꮡs.Value.items) - 1; i >= 0; i--) {
            yield return Ꮡs.Value.items[i];
        }
    }
}

public static iter.Seq2<nint, @string> Each(this Stack s) {
    var sʗ1 = s;
    return iter.Iterator2(Each_func1);
    [GoFunc("Stack.Each.func1")] IEnumerable<(nint, @string)> Each_func1() {
        foreach (var (i, v) in range(sʗ1.items)) {
            yield return (i, sʗ1.name + fmt.Sprint(v));
        }
        yield return (-1, "end");
    }
}

partial struct Grid {
    internal array<nint> cells = new(4);
}

internal static iter.Seq<nint> Cells⁔(/*this*/ ж<Grid> Ꮡg) {
    return iter.Iterator(Cells_func1);
    [GoFunc("(*Grid).Cells.func1")] IEnumerable<nint> Cells_func1() {
        foreach (var (_, c) in range(Ꮡg.Value.cells.ΔRangeSnapshot())) {
            yield return c;
        }
    }
}

public static iter.Seq<@string> Words(@string text) {
    return iter.Iterator(Words_func1);
    [GoFunc("Words.func1")] IEnumerable<@string> Words_func1() {
        for (;;) {
            nint i = strings.IndexByte(text, (byte)' ');
            if (i < 0) {
                break;
            }
            yield return text.slice(0, i);
            text = text.slice(i + 1);
        }
        yield return text;
    }
}

public static iter.Seq<nint> Fib() {
    return iter.Iterator(Fib_func1);
    [GoFunc("Fib.func1")] IEnumerable<nint> Fib_func1() {
        nint a = 1;
        nint b = 1;
        for (;;) {
            yield return a;
            (a, b) = (b, a + b);
        }
    }
}

public static iter.Seq<nint> Count(nint n) {
    return iter.Iterator(Count_func1);
    [GoFunc("Count.func1")] IEnumerable<nint> Count_func1() {
        foreach (var i in range(n)) {
            yield return i;
        }
    }
}

public static iter.Seq2<@string, nint> Keyed(map<@string, nint> m) {
    var mʗ1 = m;
    return iter.Iterator2(Keyed_func1);
    [GoFunc("Keyed.func1")] IEnumerable<(@string, nint)> Keyed_func1() {
        foreach (var (_, k) in range(slices.Sorted(maps.Keys<map<@string, nint>, @string, nint>(mʗ1)))) {
            yield return (k, mʗ1[k]);
        }
    }
}

public static iter.Seq<any> Boxed() {
    return iter.Iterator(Boxed_func1);
    [GoFunc("Boxed.func1")] IEnumerable<any> Boxed_func1() {
        yield return (@string)"s";
        yield return (nint)1;
        yield return default;
    }
}

public static iter.Seq<U> Numbers<T, U>(slice<T> values, Func<T, U> f) {
    var valuesʗ1 = values;
    return iter.Iterator(Numbers_func1);
    [GoFunc("Numbers[...].func1")] IEnumerable<U> Numbers_func1() {
        foreach (var (_, v) in range(valuesʗ1)) {
            yield return f(v);
        }
    }
}

public static iter.Seq<nint> Wrap(bool ok) {
    if (!ok) {
        return default;
    }
    return Fib();
}

public static iter.Seq<nint> Checked(slice<nint> values) {
    var valuesʗ1 = values;
    return iter.Iterator(Checked_func1);
    [GoFunc("Checked.func1")] IEnumerable<nint> Checked_func1() {
        foreach (var i in range(len(valuesʗ1) + 1)) {
            yield return valuesʗ1[i];
        }
    }
}

public static iter.Seq<nint> Deferred() {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Deferred.func1")] (Func<nint, bool> yield) => { GoFrame ᒐ = default; try {
        defer(() => fmt.Println("Deferred: done"), ref ᒐ);
        foreach (var i in range(10)) {
            if (!yield(i)) {
                return;
            }
        }
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
}

public static iter.Seq<nint> Ignores() {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Ignores.func1")] (Func<nint, bool> yield) => {
        yield(1);
        yield(2);
    };
}

internal static partial @string caller() {
    var (pc, _, _, _) = runtime.Caller(1);
    return runtime.FuncForPC(pc).Name();
}

public static partial iter.Seq<@string> Named() {
    return iter.Iterator(Named_func1);
    [GoFunc("Named.func1")] IEnumerable<@string> Named_func1() {
        yield return caller();
    }
}

partial struct Cell {
    internal nint n;
    internal array<nint> a = new(2);
}

internal static Cell cell = new();

public static iter.Seq2<Cell, array<nint>> Cells() {
    return iter.Iterator2(Cells_func1);
    [GoFunc("Cells.func1")] IEnumerable<(Cell, array<nint>)> Cells_func1() {
        var arr = array<nint>([1, 2]);
        foreach (var _ᴛ1 in range(2)) {
            cell.n++;
            yield return (cell, arr);
            cell.a[0] += 100;
            arr[0] += 100;
        }
    }
}

public static iter.Seq<array<nint>> Arrays() {
    return iter.Iterator(Arrays_func1);
    [GoFunc("Arrays.func1")] IEnumerable<array<nint>> Arrays_func1() {
        var arr = array<nint>([3, 4]);
        foreach (var _ᴛ1 in range(2)) {
            yield return arr;
            arr[0] += 100;
        }
    }
}

internal static partial void copies() {
    slice<Cell> kept = default;
    foreach (var (iᴛ1, vᴛ1) in Cells()) {
        var g = iᴛ1.ΔClone();
        var aΔ1 = vᴛ1.Clone();
        g.a[1] = 10;
        aΔ1[1] = 20;
        kept = append(kept, g.ΔClone());
        fmt.Println(g, aΔ1);
    }
    fmt.Println(cell, kept);
    slice<array<nint>> arrays = default;
    foreach (var iᴛ2 in Arrays()) {
        var aΔ2 = iᴛ2.Clone();
        arrays = append(arrays, aΔ2.Clone());
        aΔ2[1] = 30;
        fmt.Println(aΔ2);
    }
    fmt.Println(arrays.OrTypedNil(2L));
    array<nint> last = new(2);
    foreach (var iᴛ3 in Arrays()) {
        last.Assign(iᴛ3);
        last[1] = 40;
        fmt.Println(last);
    }
    fmt.Println(last);
    slice<Func<array<nint>>> funcs = default;
    foreach (var iᴛ4 in Arrays()) {
        ref var a = ref heap(new array<nint>(2), out var Ꮡa);
        a = iᴛ4.Clone();

        funcs = append(funcs, [GoFunc("copies.func1")] [return: GoSigDims("func()([2])")] () => Ꮡa.Value.Clone());
        a[1] = 50;
    }
    fmt.Println(funcs[0](), funcs[1]());
}

internal static (nint, bool) find(nint want) {
    foreach (var i in Count(10)) {
        foreach (var j in Count(10)) {
            if (i * 10 + j == want) {
                return (i + j, true);
            }
        }
    }
    return (0, false);
}

internal static void recovered(slice<nint> values) { GoFrame ᒐ = default; try {
    defer([GoFunc("recovered.func1")] () => {
        fmt.Println("recovered:", recover());
    }, ref ᒐ);
    foreach (var v in Checked(values)) {
        fmt.Println(v);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void inBody() { GoFrame ᒐ = default; try {
    defer([GoFunc("inBody.func1")] () => {
        fmt.Println("recovered:", recover());
    }, ref ᒐ);
    foreach (var v in Count(3)) {
        defer(ᴛ1 => fmt.Println("deferred", ᴛ1), v, ref ᒐ);
        if (v == 1) {
            throw panic("in the body");
        }
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void inRange(iter.Seq<nint> seq) { GoFrame ᒐ = default; try {
    defer([GoFunc("inRange.func1")] () => {
        fmt.Println("recovered:", recover());
    }, ref ᒐ);
    // for v := range seq
    var rangeᴛ1 = new golib.RangeFuncState();
    seq([GoFunc("inRange-range1")] (nint v) => {
        rangeᴛ1.Enter();
        fmt.Println(v);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static partial iter.Seq<nint> Values(slice<nint> values) {
    var valuesʗ1 = values;
    return iter.Iterator(Values_func1);
    [GoFunc("Values.func1")] IEnumerable<nint> Values_func1() {
        for (nint i = 0; ; i++) {
            yield return valuesʗ1[i];
        }
    }
}

internal static nint /*sum*/ take(slice<nint> values, nint n) {
    nint sum = default;

    foreach (var v in Values(values)) {
        sum += v;
        n--; if (n == 0) {
            break;
        }
    }
    return sum;
}

internal static void pastEnd() { GoFrame ᒐ = default; try {
    var values = slice<nint>([1, 2, 3]);
    fmt.Println(take(values, 2));
    defer([GoFunc("pastEnd.func1")] () => {
        fmt.Println("recovered:", recover());
    }, ref ᒐ);
    take(values, 5);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static iter.Seq2<nint, @string> Pairs(bool ok) {
    if (!ok) {
        return default;
    }
    return new Stack(items: [1], name: "p").Each();
}

internal static void rangeNil(bool pairs) { GoFrame ᒐ = default; try {
    defer([GoFunc("rangeNil.func1")] () => {
        fmt.Println("recovered:", recover());
    }, ref ᒐ);
    if (!pairs) {
        foreach (var v in Wrap(false)) {
            fmt.Println(v);
        }
    }
    foreach (var (k, v) in Pairs(false)) {
        fmt.Println(k, v);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    var s = Ꮡ(new Stack(items: [1, 2, 3], name: "n"));
    var all = s.All();
    s.items = append(s.items, (nint)4);
    // for v := range all
    var rangeᴛ1 = new golib.RangeFuncState();
    all([GoFunc("main-range1")] (nint v) => {
        rangeᴛ1.Enter();
        fmt.Println(v);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    foreach (var (i, v) in s.Each()) {
        if (i == 2) {
            continue;
        }
        fmt.Println(i, v);
    }
    var g = Ꮡ(new Grid(cells: array<nint>([1, 2, 3, 4])));
    foreach (var c in g.Cells()) {
        g.cells[3] = 9;
        fmt.Println(c);
    }

    var words = Words("a bb ccc");
    // for w := range words
    var rangeᴛ2 = new golib.RangeFuncState();
    words([GoFunc("main-range4")] (@string w) => {
        rangeᴛ2.Enter();
        w += "!"u8;
        fmt.Println(w);
        return rangeᴛ2.Break();
    });
    rangeᴛ2.Exit();
    // for w := range words
    var rangeᴛ3 = new golib.RangeFuncState();
    words([GoFunc("main-range5")] (@string w) => {
        rangeᴛ3.Enter();
        fmt.Println(w);
        return rangeᴛ3.Continue();
    });
    rangeᴛ3.Exit();

    slice<Action> funcs = default;
    slice<ж<nint>> pointers = default;
    foreach (var iᴛ1 in Fib()) {
        ref var n = ref heap(new nint(), out var Ꮡn);
        n = iᴛ1;

        if (n > 20) {
            break;
        }
        funcs = append(funcs, [GoFunc("main.func1")] () => {
            fmt.Print(Ꮡn.Value, " ");
        });
        pointers = append(pointers, Ꮡn);
    }
    foreach (var (i, f) in range(funcs)) {
        f();
        fmt.Print(pointers[i].Value, " ");
    }
    fmt.Println();

    var (ᴛ1, ᴛ2) = find(23);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = find(200);
    fmt.Println(ᴛ3, ᴛ4);

outer:
    foreach (var i in Count(3)) {
        foreach (var j in Count(3)) {
            if (j == 2) {
                goto continue_outer;
            }
            if (i == 2) {
                goto break_outer;
            }
            fmt.Println(i, j);
        }
continue_outer:;
    }
break_outer:;

    @string key = default;
    nint total = default;
    foreach (var (iᴛ2, vᴛ1) in Keyed(new map<@string, nint>{["b"] = 2, ["a"] = 1})) {
        key = iᴛ2;
        total = vᴛ1;
        fmt.Println(key, total);
    }
    fmt.Println(key, total);
    foreach (var (keyΔ1, _) in Keyed(new map<@string, nint>{["c"] = 3})) {
        fmt.Println(keyΔ1);
    }
    foreach (var _ᴛ1 in Count(2)) {
        fmt.Println("again");
    }
    foreach (var v in Boxed()) {
        fmt.Printf("%T %v\n"u8, v, v);
    }
    foreach (var v in Numbers<nint, @string>(slice<nint>([1, 2]), [GoFunc("main.func2")] @string (nint vΔ1) => strings.Repeat("x", vΔ1))) {
        fmt.Println(v);
    }

    Count(5)([GoFunc("main.func3")] (nint v) => {
        fmt.Println("yielded", v);
        return v < 2;
    });
    var (next, stop) = iter.Pull(Count(3));
    for (;;) {
        var (v, ok) = next();
        if (!ok) {
            break;
        }
        fmt.Println("pulled", v);
    }
    stop();
    fmt.Println(slices.Collect(Count(4)));

    recovered([7, 8]);
    inBody();
    inRange(default);
    inRange(Wrap(false));
    foreach (var v in Wrap(true)) {
        if (v > 3) {
            break;
        }
        fmt.Println(v);
    }

    // for v := range Deferred()
    var seqᴛ1 = Deferred();
    var rangeᴛ4 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("main-range15")] (nint v) => {
        rangeᴛ4.Enter();
        if (v == 2) {
            return rangeᴛ4.Break();
        }
        fmt.Println(v);
        return rangeᴛ4.Continue();
    });
    rangeᴛ4.Exit();
    inRange(Ignores());
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func4.1")] () => {
            fmt.Println("recovered:", recover());
        }, ref ᒐ);
        // for v := range Ignores()
        var seqᴛ2 = Ignores();
        var rangeᴛ5 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("main.func4-range1")] (nint v) => {
            rangeᴛ5.Enter();
            fmt.Println(v);
            return rangeᴛ5.Break();
        });
        rangeᴛ5.Exit();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    foreach (var name in Named()) {
        fmt.Println(name);
        fmt.Println(caller());
    }
    var (first, second) = (Named(), Fib());
    fmt.Println(runtime.FuncForPC(reflect.ValueOf((first).OrTypedNilFunc()).Pointer()).Name());
    fmt.Println(reflect.ValueOf((first).OrTypedNilFunc()).Pointer() == reflect.ValueOf((Named()).OrTypedNilFunc()).Pointer(),
        reflect.ValueOf((first).OrTypedNilFunc()).Pointer() == reflect.ValueOf((second).OrTypedNilFunc()).Pointer());

    any seq = (Fib()).OrTypedNilFunc();
    fmt.Printf("%T\n"u8, seq);
    copies();
    pastEnd();
    rangeNil(false);
    rangeNil(true);
}

} // end main_package
