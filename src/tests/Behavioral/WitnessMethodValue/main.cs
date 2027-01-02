global using boxes = go.main_package.keep<go.ж<go.main_package.box>, go.main_package.boxжslotΔshape>;

namespace go;

using fmt = fmt_package;
using strings = strings_package;
using flow = WitnessMethodValue.flow_package;
using System.Runtime.CompilerServices;
using WitnessMethodValue;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct highest {
    internal nint bottom;
}

internal static nint Ident(this highest h) { return h.bottom; }
internal static bool ΔEquals(this highest h, nint a, nint b) { return max(a, h.bottom) == max(b, h.bottom); }
internal static nint Merge(this highest h, nint a, nint b) { return max(a, b, h.bottom); }

partial struct row {
    internal @string name;
    internal array<nint> cells = new(2);
}

internal static @string Name(this row r) {
    r = r.ΔClone();

    return fmt.Sprint(r.name, r.cells);
}

internal static (@string, nint) Log(this row r, @string sep, params ꓸꓸꓸnint partsʗp) {
    var parts = partsʗp.sslice();
    r = r.ΔClone();

    var @out = slice<@string>([r.name]);
    foreach (var (_, part) in range(parts)) {
        @out = append(@out, fmt.Sprint(part + r.cells[0]));
    }
    return (strings.Join(@out, sep), len(parts));
}

partial struct box {
    internal @string label;
}

internal static @string Name(this ref box b) { return "box "u8 + b.label; }
internal static (@string, nint) Log(this ref box b, @string sep, params ꓸꓸꓸnint partsʗp) {
    var parts = partsʗp.slice();

    var evalᴛ1 = fmt.Sprint(parts);
    return (b.label + sep + evalᴛ1, len(parts));
}

partial interface slot {
    @string Name();
    (@string, nint) Log(@string sep, params ꓸꓸꓸnint partsʗp);
}

partial struct keep<T, TΔslot>
    where TΔslot : struct, slotΔshape<T>
{
    internal T slot;
    internal slice<T> all;
    internal nint read;
}

internal static T next<T, TΔslot>(this ref keep<T, TΔslot> k)
    where TΔslot : struct, slotΔshape<T>
{
    k.read++;
    return k.all[k.read % len(k.all)].ΔCopy();
}

internal static partial @string twice(Func<@string> f) { return f() + "|"u8 + f(); }

internal delegate @string namer();

internal static partial void values<T, TΔslot>(this ж<keep<T, TΔslot>> Ꮡk, T other)
    where TΔslot : struct, slotΔshape<T> { GoFrame ᒐ = default; try
{
    other = other.ΔCopy();
    ref var k = ref Ꮡk.DerefOrNull();

    var recvʗ1 = k.slot.ΔReceiver();
    var f = [GoWrapper("(*keep[...]).values.func1")] () => TΔslot.Name(recvʗ1);
    var otherʗ1 = other.ΔReceiver();
    var g = [GoWrapper("(*keep[...]).values.func2")] () => TΔslot.Name(otherʗ1);

    var otherʗ2 = other.ΔReceiver();
    Funcꓸꓸꓸ<@string, nint, (@string, nint)> h = [GoWrapper("(*keep[...]).values.func3")] (@string p1, params ꓸꓸꓸnint p2) => TΔslot.Log(otherʗ2, p1, p2);
    ref var kᴛ1 = ref k.slot;
    (var kᴛ2, other) = (other, k.slot.ΔCopy());
    assign(ref kᴛ1, kᴛ2);
    fmt.Println(f(), g(), TΔslot.Name(k.slot), TΔslot.Name(other));
    var (ᴛ1, ᴛ2) = h("-", 1, 2);
    fmt.Println(ᴛ1, ᴛ2);
    var recvʗ2 = k.slot.ΔReceiver();
    h = [GoWrapper("(*keep[...]).values.func4")] (@string p1, params ꓸꓸꓸnint p2) => TΔslot.Log(recvʗ2, p1, p2);
    var (ᴛ3, ᴛ4) = h("+");
    fmt.Println(ᴛ3, ᴛ4);

    var recvʗ3 = k.next().ΔReceiver();
    fmt.Println(twice([GoWrapper("(*keep[...]).values.func5")] () => TΔslot.Name(recvʗ3)), k.read);
    var recvʗ4 = k.next().ΔReceiver();
    var once = [GoWrapper("(*keep[...]).values.func6")] () => TΔslot.Name(recvʗ4);
    fmt.Println(once(), once(), k.read);

    var otherʗ3 = other.ΔReceiver();
    var named = new namer([GoWrapper("(*keep[...]).values.func7")] () => TΔslot.Name(otherʗ3));
    fmt.Println(named());

    var otherʗ4 = other.ΔReceiver();
    any boxed = [GoWrapper("(*keep[...]).values.func8")] () => TΔslot.Name(otherʗ4);
    fmt.Println(boxed._ᶠ<Func<@string>>()());

    var recvʗ5 = k.slot.ΔReceiver();
    var recvʗ6 = k.all[0].ΔReceiver();
    var otherʗ5 = other.ΔReceiver();
    var list = new Func<@string>[]{[GoWrapper("(*keep[...]).values.func9")] () => TΔslot.Name(recvʗ5), [GoWrapper("(*keep[...]).values.func10")] () => TΔslot.Name(recvʗ6), [GoWrapper("(*keep[...]).values.func11")] () => TΔslot.Name(otherʗ5)}.slice();
    assign(ref k.all[0], other);
    foreach (var (_, name) in range(list)) {
        fmt.Print(name(), " ");
    }
    fmt.Println();

    if (len(k.all) > 1 && (k.all[1].ΔReceiver() is var recvʗ7 && twice([GoWrapper("(*keep[...]).values.func12")] () => TΔslot.Name(recvʗ7)) != ""u8)) {
        fmt.Println("operand", TΔslot.Name(k.all[1]));
    }

    [GoFunc("(*keep[...]).values.func13")] Func<@string> nested(T t) {
        t = t.ΔCopy();
        var tʗ1 = t.ΔReceiver();
        var late = [GoWrapper("(*keep[...]).values.func13.1")] () => TΔslot.Name(tʗ1);
        t = Ꮡk.Value.all[1].ΔCopy();
        var lateʗ1 = late;
        return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*keep[...]).values.func13.2")] () => lateʗ1() + "/"u8 + TΔslot.Name(t);
    }
    fmt.Println(nested(other)());

    var otherʗ6 = other.ΔReceiver();
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*keep[...]).values.func14")] (Func<@string> name) => {
        fmt.Println("deferred", name());
    }, [GoWrapper("(*keep[...]).values.func15")] () => TΔslot.Name(otherʗ6), ref ᒐ);
    var recvʗ8 = k.slot.ΔReceiver();
    defer(ᴛ1 => fmt.Println("argument", ᴛ1), twice([GoWrapper("(*keep[...]).values.func16")] () => TΔslot.Name(recvʗ8)), ref ᒐ);
    other = k.all[1].ΔCopy();

    var expr = ((Func<T, @string>)([GoWrapper("(*keep[...]).values.T.Name")] (p0) => TΔslot.Name(p0)));
    fmt.Println("expression", expr(other));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static @string noted(@string s) {
    fmt.Print("[", s, "]");
    return s;
}

internal static @string pair(@string s, Func<@string> f) { return s + "|"u8 + twice(f); }

internal static partial void order<T, TΔslot>(this ref keep<T, TΔslot> k)
    where TΔslot : struct, slotΔshape<T>
{
    var evalᴛ1 = noted(TΔslot.Name(k.next()));
    var recvʗ1 = k.next().ΔReceiver();
    fmt.Println(pair(evalᴛ1, [GoWrapper("(*keep[...]).order.func1")] () => TΔslot.Name(recvʗ1)), k.read);
    var evalᴛ2 = noted(TΔslot.Name(k.next()));
    var recvʗ2 = k.next().ΔReceiver();
    @string s = evalᴛ2;
    var f = [GoWrapper("(*keep[...]).order.func2")] () => TΔslot.Name(recvʗ2);
    fmt.Println(s, twice(f), k.read);

    var recvʗ3 = k.next().ΔReceiver();
    var exprᴛ1 = twice([GoWrapper("(*keep[...]).order.func3")] () => TΔslot.Name(recvʗ3));
    switch (ᐧ) {
    case {} when exprᴛ1 == ""u8: {
        fmt.Println("empty");
        break;
    }
    default: {
        fmt.Println("tag", k.read);
        break;
    }}

    var recvʗ4 = k.next().ΔReceiver();
    switch (((any)([GoWrapper("(*keep[...]).order.func4")] () => TΔslot.Name(recvʗ4))).type()) {
    case {} ᴛ0 when ᴛ0._ᶠ<Func<@string>>(out var _): {
        fmt.Println("type tag", k.read);
        break;
    }}

    var recvʗ5 = k.slot.ΔReceiver();
    var evalᴛ3 = ((any)([GoWrapper("(*keep[...]).order.func5")] () => TΔslot.Name(recvʗ5)))._ᶠ<Func<@string>>()();
    var recvʗ6 = k.slot.ΔReceiver();
    var evalᴛ4 = ((any)new namer([GoWrapper("(*keep[...]).order.func6")] () => TΔslot.Name(recvʗ6)))._ᶠ<namer>()();
    var recvʗ7 = k.slot.ΔReceiver();
    fmt.Println(evalᴛ3, evalᴛ4, ((Func<@string>)([GoWrapper("(*keep[...]).order.func7")] () => TΔslot.Name(recvʗ7)))());
    var recvʗ8 = k.slot.ΔReceiver();

    var (ᴛ5, ᴛ6) = ((any)((Funcꓸꓸꓸ<@string, nint, (@string, nint)>)([GoWrapper("(*keep[...]).order.func8")] (@string p1, params ꓸꓸꓸnint p2) => TΔslot.Log(recvʗ8, p1, p2))))._ᶠ<Funcꓸꓸꓸ<@string, nint, (@string, nint)>>()("-", 1, 2);
    fmt.Println(ᴛ5, ᴛ6);
    var recvʗ9 = k.slot.ΔReceiver();
    var evalᴛ5 = logged([GoWrapper("(*keep[...]).order.func9")] (@string p1, params ꓸꓸꓸnint p2) => TΔslot.Log(recvʗ9, p1, p2));
    var recvʗ10 = k.next().ΔReceiver();
    fmt.Println(evalᴛ5, logged([GoWrapper("(*keep[...]).order.func10")] (@string p1, params ꓸꓸꓸnint p2) => TΔslot.Log(recvʗ10, p1, p2)), k.read);
    var recvʗ11 = k.slot.ΔReceiver();
    var evalᴛ6 = ((Func<@string>)([GoWrapper("(*keep[...]).order.func11")] () => TΔslot.Name(recvʗ11))) != nil;
    var recvʗ12 = k.next().ΔReceiver();
    var evalᴛ7 = nil == ((Func<@string>)([GoWrapper("(*keep[...]).order.func12")] () => TΔslot.Name(recvʗ12)));
    var recvʗ13 = k.slot.ΔReceiver();
    var evalᴛ8 = ((Func<@string>)(([GoWrapper("(*keep[...]).order.func13")] () => TΔslot.Name(recvʗ13)))) != nil;
    var recvʗ14 = k.slot.ΔReceiver();
    fmt.Println(evalᴛ6, evalᴛ7, evalᴛ8, ((any)([GoWrapper("(*keep[...]).order.func14")] () => TΔslot.Name(recvʗ14))) != nil, k.read);
}

internal static partial @string logged(Funcꓸꓸꓸ<@string, nint, (@string, nint)> log) {
    var (text, count) = log("+", 5, 6);
    return fmt.Sprint(text, count);
}

internal static partial void plain(row r, ж<box> b, slot s) {
    r = r.ΔClone();

    var rʗ1 = r.ΔClone();
    fmt.Println(((any)([GoWrapper("row.Name-fm")] () => rʗ1.Name()))._ᶠ<Func<@string>>()(), ((any)b.Name)._ᶠ<Func<@string>>()(), ((any)s.Name)._ᶠ<Func<@string>>()());
    var rʗ2 = r.ΔClone();

    var (ᴛ7, ᴛ8) = ((any)((Funcꓸꓸꓸ<@string, nint, (@string, nint)>)([GoWrapper("row.Log-fm")] (@string p1, params ꓸꓸꓸnint p2) => rʗ2.Log(p1, p2))))._ᶠ<Funcꓸꓸꓸ<@string, nint, (@string, nint)>>()("-", 1, 2);
    fmt.Println(ᴛ7, ᴛ8);
    var rʗ3 = r.ΔClone();
    fmt.Println(logged([GoWrapper("row.Log-fm")] (@string p1, params ꓸꓸꓸnint p2) => rʗ3.Log(p1, p2)), logged(b.Log), logged(s.Log));
    var rʗ4 = r.ΔClone();
    fmt.Println(((Func<@string>)([GoWrapper("row.Name-fm")] () => rʗ4.Name()))(), ((Func<@string>)(b.Name))(), ((Func<@string>)(s.Name))());
    var rʗ5 = r.ΔClone();
    var evalᴛ1 = ((Func<@string>)([GoWrapper("row.Name-fm")] () => rʗ5.Name())) != nil;
    var evalᴛ2 = ((Func<@string>)(b.Name)) == nil;
    var evalᴛ3 = nil != ((Func<@string>)(s.Name));
    var rʗ6 = r.ΔClone();
    fmt.Println(evalᴛ1, evalᴛ2, evalᴛ3, ((Func<@string>)(([GoWrapper("row.Name-fm")] () => rʗ6.Name()))) != nil, ((any)b.Name) != nil);
}

partial interface setter<T> {
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string _);
    @string Name();
}

internal static void Set(this ref box b, @string label) { b.label = label; }

internal static partial slice<T> fill<T, PTΔsetter>(slice<@string> labels)
    /* where PT : setter[T] (erased: PT renders as ж<T>) */
    where PTΔsetter : struct, setterΔshape<ж<T>, T>
{
    var @out = new slice<T>(len(labels));
    foreach (var (i, label) in range(labels)) {
        var recvʗ1 = Ꮡ(@out, i);
        var set = [GoWrapper("fill[...].func1")] (@string p1) => PTΔsetter.Set(recvʗ1, p1);
        set(label);
        var p = Ꮡ(@out, i);
        var pʗ1 = p;
        var name = [GoWrapper("fill[...].func2")] () => PTΔsetter.Name(pʗ1);
        p = default;
        fmt.Println(name(), p == nil);
    }
    return @out;
}

internal static partial void main() {
    var ints = flow.Over<@string, nint, highest, flow.SemilatticeΔshapeDyn<highest, nint>>(new highest(3));
    fmt.Println(ints.ΔEquals(new map<@string, nint>{["a"] = 1}, new map<@string, nint>{["a"] = 2}), ints.ΔEquals(new map<@string, nint>{["a"] = 1}, new map<@string, nint>{["a"] = 4}));
    var merge = ints.Merge();
    ints.Replace(new highest(9));
    fmt.Println(merge(1, 2), ints.Merge()(1, 2));

    fmt.Println(flow.SameScores(new map<@string, nint>{["a"] = -1}, new map<@string, nint>{["a"] = 0}), flow.SameScores(default, new map<@string, nint>{["a"] = 0}));

    var rows = slice<row>([new("a", array<nint>([1, 2])), new("b", array<nint>([3, 4]))]);
    var (names, logs) = flow.Names<row, flow.SlotΔshapeDyn<row>>(rows);
    rows[0].cells[0] = 100;
    rows[1].name = "changed";
    rows[1].cells[0] = 200;
    fmt.Println(names[0](), names[1]());
    var (ᴛ9, ᴛ10) = logs[1](", ", 5, 6);
    fmt.Println(ᴛ9, ᴛ10);

    var kr = Ꮡ(new keep<row, slotΔshapeOf<row>>(slot: new row("slot", array<nint>([7, 8])), all: rows));
    kr.values(new row("other", array<nint>([9, 10])));

    var list = slice<ж<box>>([Ꮡ(new box("one")), Ꮡ(new box("two"))]);
    var (bnames, _) = flow.Names<ж<box>, flow.SlotΔshapeDyn<ж<box>>>(list);
    list[0].label = "renamed";
    fmt.Println(bnames[0](), bnames[1]());
    var kb = Ꮡ(new keep<ж<box>, boxжslotΔshape>(slot: Ꮡ(new box("slot")), all: list));
    kb.values(Ꮡ(new box("other")));

    var ks = Ꮡ(new keep<slot, slotΔshapeOf<slot>>(slot: rows[0].ΔClone(), all: [new boxжslot(list[0]), rows[1].ΔClone()]));
    ks.values(new boxжslot(list[1]));

    kr.order();
    kb.order();
    ks.order();
    plain(rows[0], list[0], new boxжslot(list[1]));

    fmt.Println(len(fill<box, boxжsetterΔshape>(slice<@string>(["p", "q"]))));

    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func1.1")] () => {
            fmt.Println("recovered", recover() != nil);
        }, ref ᒐ);
        flow.Slot none = default;
        (_, _) = flow.Names<flow.Slot, flow.SlotΔshapeOf<flow.Slot>>(slice<flow.Slot>([none]));
        fmt.Println("not reached");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    func([GoFunc("main.func2")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func2.1")] () => {
            fmt.Println("recovered", recover());
        }, ref ᒐ);
        var empty = Ꮡ(new keep<slot, slotΔshapeOf<slot>>());
        empty.values((slot)(default));
        fmt.Println("not reached");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end main_package
