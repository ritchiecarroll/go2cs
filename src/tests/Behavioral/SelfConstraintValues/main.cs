namespace go;

using fmt = fmt_package;
using time = time_package;
using elem = SelfConstraintValues.elem_package;
using lib = SelfConstraintValues.lib_package;
using SelfConstraintValues;

partial class main_package {

internal static time.Time start = time.Unix(100, 0).UTC();

internal static void trees() {
    lib.Tree<lib.Cents, lib.ComparerΔshapeOf<lib.Cents, lib.Cents>> cents = default;
    cents.Insert((lib.Cents)3);
    cents.Insert((lib.Cents)1);
    lib.Tree<lib.Money, lib.ComparerΔshapeOf<lib.Money, lib.Money>> money = default;
    money.Insert(new lib.Money(C: 2));
    money.Insert(new lib.Money(C: 1));
    lib.Own.Insert(new lib.Money(C: 9));
    fmt.Println(cents.Items, money.Items, lib.Own.Items);

    lib.Tree<elem.Val, lib.ComparerΔshapeDyn<elem.Val, elem.Val>> vals = default;
    vals.Insert(new elem.Val(N: 5));
    vals.Insert(new elem.Val(N: 4));
    lib.Tree<time.Time, lib.ComparerΔshapeDyn<time.Time, time.Time>> times = default;
    times.Insert(start.Add(time.Second));
    times.Insert(start);
    var evalᴛ1 = times.Items[0].Unix();
    var evalᴛ2 = times.Items[1].Unix();
    fmt.Println(vals.Items, evalᴛ1, evalᴛ2);
    fmt.Printf("%T %T\n"u8, cents, vals);
}

internal static void functions() {
    fmt.Println(lib.MaxOf<lib.Cents, lib.ComparerΔshapeOf<lib.Cents, lib.Cents>>(slice<lib.Cents>([1, 3, 2])), lib.MaxOf<elem.Num, lib.ComparerΔshapeDyn<elem.Num, elem.Num>>(slice<elem.Num>([1, 3])));
    var evalᴛ1 = lib.Max<lib.Cents, lib.ComparerΔshapeOf<lib.Cents, lib.Cents>>((lib.Cents)1, (lib.Cents)2);
    var evalᴛ2 = lib.Max<elem.Num, lib.ComparerΔshapeDyn<elem.Num, elem.Num>>((elem.Num)3, (elem.Num)2);
    var evalᴛ3 = start.Add(1);
    fmt.Println(evalᴛ1, evalᴛ2, lib.Max<time.Time, lib.ComparerΔshapeDyn<time.Time, time.Time>>(start, evalᴛ3).Nanosecond());
    var (a, b) = (Ꮡ(new lib.Ref(C: 4)), Ꮡ(new lib.Ref(C: 3)));
    fmt.Println(lib.Max<ж<lib.Ref>, lib.ComparerΔshapeDyn<ж<lib.Ref>, ж<lib.Ref>>>(a, b) == a, lib.Max<ж<lib.Ref>, lib.ComparerΔshapeDyn<ж<lib.Ref>, ж<lib.Ref>>>(b, a) == a);
}

internal static void otherConstraint() {
    var money = new lib.Low<lib.Money, lib.meetꓸMeeterΔshapeOf<lib.Money, lib.Money>>(V: new lib.Money(C: 5));
    money.Meet(new lib.Money(C: 3));
    var val = new lib.Low<elem.Val, lib.meetꓸMeeterΔshapeDyn<elem.Val, elem.Val>>(V: new elem.Val(N: 5));
    val.Meet(new elem.Val(N: 4));
    fmt.Println(money.V, val.V);
}

partial interface Ordered<T> {
    nint Compare(T _);
}

partial struct set<E, EΔOrdered>
    where EΔOrdered : struct, OrderedΔshape<E, E>
{
    internal slice<E> items;
}

internal static bool add<E, EΔOrdered>(this ref set<E, EΔOrdered> s, E v)
    where EΔOrdered : struct, OrderedΔshape<E, E>
{
    v = v.ΔCopy();

    foreach (var (_, x) in range(s.items)) {
        if (EΔOrdered.Compare(x, v) == 0) {
            return false;
        }
    }
    s.items = append(s.items, v.ΔCopy());
    return true;
}

internal static E newest<E, EΔOrdered>(slice<E> s)
    where EΔOrdered : struct, OrderedΔshape<E, E>
{
    var m = s[0].ΔCopy();
    foreach (var (_, vᴛ1) in range(s)) {
        var v = vᴛ1.ΔCopy();

        if (EΔOrdered.Compare(v, m) > 0) {
            m = v;
        }
    }
    return m;
}

internal static partial E later<E, EΔOrdered>(E a, E b)
    where EΔOrdered : struct, OrderedΔshape<E, E>
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    if (EΔOrdered.Compare(a, b) < 0) {
        return b;
    }
    return a;
}

partial struct stamp {
    internal nint n;
}

internal static nint Compare(this ref stamp a, ж<stamp> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    return a.n - b.n;
}

internal static void local() {
    set<elem.Val, OrderedΔshapeDyn<elem.Val, elem.Val>> vals = default;
    fmt.Println(vals.add(new elem.Val(N: 1)), vals.add(new elem.Val(N: 1)));
    set<time.Time, OrderedΔshapeDyn<time.Time, time.Time>> times = default;
    var evalᴛ1 = times.add(start);
    var evalᴛ2 = times.add(start);
    var evalᴛ3 = start.Add(1);
    fmt.Println(evalᴛ1, evalᴛ2, newest<time.Time, OrderedΔshapeDyn<time.Time, time.Time>>(slice<time.Time>([start, evalᴛ3])).Nanosecond());
    set<lib.Cents, OrderedΔshapeDyn<lib.Cents, lib.Cents>> cents = default;
    fmt.Println(cents.add((lib.Cents)1), cents.add((lib.Cents)2), len(cents.items), newest<elem.Num, OrderedΔshapeDyn<elem.Num, elem.Num>>(slice<elem.Num>([2, 1])));
    var evalᴛ4 = start.Add(2);
    fmt.Println(later<time.Time, OrderedΔshapeDyn<time.Time, time.Time>>(start, evalᴛ4).Nanosecond(), later<ж<stamp>, stampжOrderedΔshape>(Ꮡ(new stamp(1)), Ꮡ(new stamp(2))).n);
}

internal static void behindFunc() {
    ref var n = ref heap<nint>(0, out var Ꮡn);
    var stamps = new lib.Source<ж<stamp>, lib.ComparerΔshapeDyn<ж<stamp>, ж<stamp>>>(Next: [GoFunc("behindFunc.func1")] () => {
        Ꮡn.Value++;
        return Ꮡ(new stamp(Ꮡn.Value));
    });
    fmt.Println(stamps.Bigger().n);
    var times = new lib.Source<time.Time, lib.ComparerΔshapeDyn<time.Time, time.Time>>(Next: [GoFunc("behindFunc.func2")] () => {
        Ꮡn.Value++;
        return start.Add((time.Duration)(int64)Ꮡn.Value);
    });
    fmt.Println(times.Bigger().Nanosecond());
    fmt.Println(new source<time.Time, OrderedΔshapeDyn<time.Time, time.Time>>(next: [GoFunc("behindFunc.func3")] () => start).agrees(start), new source<lib.Cents, OrderedΔshapeDyn<lib.Cents, lib.Cents>>(next: [GoFunc("behindFunc.func4")] () => 2).agrees((lib.Cents)1));
}

partial struct source<E, EΔOrdered>
    where EΔOrdered : struct, OrderedΔshape<E, E>
{
    internal Func<E> next;
}

internal static partial bool agrees<E, EΔOrdered>(this source<E, EΔOrdered> s, E v)
    where EΔOrdered : struct, OrderedΔshape<E, E>
{
    v = v.ΔCopy();

    return EΔOrdered.Compare(s.next(), v) == 0;
}

internal static void main() {
    trees();
    functions();
    otherConstraint();
    local();
    behindFunc();
}

} // end main_package
