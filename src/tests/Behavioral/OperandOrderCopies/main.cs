namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct pt {
    internal nint a, b;
}
partial struct one {
    internal int64 a;
}
partial struct big {
    internal array<nint> v = new(40);
}
partial struct ptr {
    internal nint n;
}
partial struct strs {
    internal @string s;
}

internal static nint g;
internal static @string s;
internal static bool b;
internal static byte by;
internal static float64 f;
internal static complex128 c;
internal static readonly ж<array<nint>> Ꮡarr = new StaticBox<array<nint>>(new array<nint>(3));
internal static ref array<nint> arr => ref ((StaticBox<array<nint>>)Ꮡarr).ValueSlot;
internal static readonly ж<slice<nint>> Ꮡsl = new StaticBox<slice<nint>>(default(slice<nint>));
internal static ref slice<nint> sl => ref ((StaticBox<slice<nint>>)Ꮡsl).ValueSlot;
internal static slice<byte> bs;
internal static pt st;
internal static one o1;
internal static any i;
internal static any ip;
internal static error e;
internal static ж<ptr> p;
internal static map<@string, nint> mi;
internal static map<@string, bool> mb;
internal static map<@string, pt> ms;
internal static map<pt, nint> mk;
internal static map<one, nint> mo;
internal static map<any, nint> ma;
internal static map<float64, nint> mf;
internal static map<nint, big> mbig;
internal static map<strs, nint> mss;
internal static map<array<byte>, nint> marr;
internal static channel<nint> ch;
internal static Func<nint> fn;
internal static array<byte> arr2 = new(2);
internal static ж<nint> px;
internal static readonly ж<nint> Ꮡx0 = new StaticBox<nint>(100);
internal static ref nint x0 => ref ((StaticBox<nint>)Ꮡx0).ValueSlot;
internal static readonly ж<nint> Ꮡx1 = new StaticBox<nint>(200);
internal static ref nint x1 => ref ((StaticBox<nint>)Ꮡx1).ValueSlot;
internal static readonly ж<slice<nint>> Ꮡxs = new StaticBox<slice<nint>>([1, 2, 3]);
internal static ref slice<nint> xs => ref ((StaticBox<slice<nint>>)Ꮡxs).ValueSlot;

internal static void reset() {
    (g, s, b, by, f, c) = (1, "one", true, 1, 1D, complex(1D, 1D));
    (var arrᴛ1, sl, bs) = (array<nint>([1, 1, 1]), slice<nint>([1, 1, 1]), slice<byte>("one"u8));
    arr.Assign(arrᴛ1);
    (st, o1, i, ip, e, p) = (new pt(1, 1), new one(1), (nint)1, Ꮡ(new ptr(1)), fmt.Errorf("one"u8), Ꮡ(new ptr(1)));
    (mi, mb, ms) = (new map<@string, nint>{["one"] = 1, ["two"] = 12}, new map<@string, bool>{["k"] = true}, new map<@string, pt>{["k"] = new(1, 1)});
    mk = new map<pt, nint>{[new(1, 1)] = 1, [new(2, 2)] = 2, [new(1, 2)] = 12, [new(2, 1)] = 21};
    mo = new map<one, nint>{[new(1)] = 1, [new(2)] = 2};
    ma = new map<any, nint>{[(nint)1] = 1, [(nint)2] = 2, [true] = 3, [false] = 4};
    mf = new map<float64, nint>{[1D] = 1, [2D] = 2, [3D] = 3};
    mbig = new map<nint, big>{[1] = new(array<nint>(40, [1])), [2] = new(array<nint>(40, [2])), [3] = new(array<nint>(40, [3]))};
    mss = new map<strs, nint>{[new("one")] = 1, [new("two")] = 2};
    marr = GoReflect.WithMapKeyDims(new map<array<byte>, nint>{[array<byte>([1, 1])] = 1, [array<byte>([2, 2])] = 2}, 2);
    arr2.Assign(array<byte>([1, 1]));
    fn = [GoFunc("reset.func1")] nint () => 1;
    px = Ꮡx0;
}

internal static nint mut() {
    (g, s, b, by, f, c) = (2, "two", false, 2, 2D, complex(2D, 2D));
    ref var slᴛ1 = ref sl[0];
    ref var slᴛ3 = ref sl[1];
    (var arrᴛ1, nint slᴛ2, nint slᴛ4) = (array<nint>([2, 2, 2]), 2, 2);
    arr.Assign(arrᴛ1);
    slᴛ1 = slᴛ2;
    slᴛ3 = slᴛ4;
    bs[0] = (byte)'t';
    (st, o1, i, ip, e) = (new pt(2, 2), new one(2), (nint)2, Ꮡ(new ptr(2)), fmt.Errorf("two"u8));
    p.n = 2;
    p = Ꮡ(new ptr(3));
    (mi["one"], mb["k"], ms["k"]) = (5, false, new pt(2, 2));
    arr2.Assign(array<byte>([2, 2]));
    fn = [GoFunc("mut.func1")] nint () => 2;
    px = Ꮡx1;
    return 0;
}

internal static T two<T>(T v, nint _) {
    v = v.ΔCopy();

    return v;
}

internal static void show(@string name, params ꓸꓸꓸany vʗp) {
    var v = vʗp.sslice();

    fmt.Println(appendꓸꓸꓸ(slice<any>([name]), v).ꓸꓸꓸ);
}

internal static void boxed(@string name, any v, nint _) { fmt.Println(name, "boxed", v); }

internal static (any, nint) results() { return (g > 1, mut()); }
internal static (any, nint) resultsC() { return (c + (complex128)1D, mut()); }

internal static (pt, nint) resultsS() {
    var evalᴛ1 = mut();
    return (new pt(g, g), evalᴛ1);
}

internal static (any, nint) resultsA() { return ((any)(g > 1), mut()); }
internal static any first(any v, nint _) { return v; }
internal static nint at(ref ptr q, nint _) { return q.n; }
internal static nint ifn(nint n, nint _) { return n; }
internal static @string strn(@string n, nint _) { return n; }
internal static bool ib(bool n, nint _) { return n; }
internal static pt ipt(pt n, nint _) { return n; }

internal partial struct main_v /*dyn*/ {
    internal nint a, b;
}

internal static partial void main() { GoFrame ᒐ = default; try {
    defer(later, ref ᒐ);
    reset();
    show("and", ib(g == 1 && b, mut()));
    reset();
    show("or", ib(g == 2 || !b, mut()));
    reset();
    boxed("and", g == 1 && b, mut());
    reset();
    show("and in arith", ib((g == 1 && b) == true, mut()));
    reset();
    show("not and", ib(!(g == 1 && b), mut()));
    reset();
    var evalᴛ1 = mut();
    show("compare", ib(g == 1, evalᴛ1));
    reset();
    boxed("compare", g == 1, mut());
    reset();
    var evalᴛ2 = mut();
    show("assert pointer", at(ref (ip._<ж<ptr>>()).DerefOrNull(), evalᴛ2));
    reset();
    show("assert int", ifn(i._<nint>(), mut()));
    reset();
    boxed("assert int", i._<nint>(), mut());
    reset();
    var evalᴛ3 = mut();
    boxed("assert pointer", ip._<ж<ptr>>().n, evalᴛ3);
    reset();
    show("assert iface", first(e._<error>().Error(), mut()));
    reset();
    var evalᴛ4 = mut();
    show("add", ifn(g + 1, evalᴛ4));
    reset();
    var evalᴛ5 = mut();
    show("concat", strn(s + "x"u8, evalᴛ5));
    reset();
    var evalᴛ6 = mut();
    show("concat6", strn(s + "a"u8 + s + "b"u8 + s + "c"u8 + s, evalᴛ6));
    reset();
    var evalᴛ7 = mut();
    show("index map", ifn(mi[s], evalᴛ7));
    reset();
    var evalᴛ8 = mut();
    show("index map elem", ifn(mi["one"], evalᴛ8));
    reset();
    var evalᴛ9 = new pt(g, g);
    var evalᴛ10 = mut();
    show("index struct key literal", ifn(mk[evalᴛ9], evalᴛ10));
    reset();
    var evalᴛ11 = mut();
    show("index struct key var", ifn(mk[st], evalᴛ11));
    reset();
    var evalᴛ12 = new pt(g, 1);
    var evalᴛ13 = mut();
    show("index struct key half", ifn(mk[evalᴛ12], evalᴛ13));
    reset();
    var evalᴛ14 = o1;
    var evalᴛ15 = mut();
    show("index one-word struct var", ifn(mo[evalᴛ14], evalᴛ15));
    reset();
    var evalᴛ16 = new one((int64)g);
    var evalᴛ17 = mut();
    show("index one-word struct literal", ifn(mo[evalᴛ16], evalᴛ17));
    reset();
    var evalᴛ18 = g;
    var evalᴛ19 = mut();
    show("index any key", ifn(ma[evalᴛ18], evalᴛ19));
    reset();
    var evalᴛ20 = mut();
    show("index any key iface", ifn(ma[i], evalᴛ20));
    reset();
    var evalᴛ21 = g == 1;
    var evalᴛ22 = mut();
    show("index any key bool", ifn(ma[evalᴛ21], evalᴛ22));
    reset();
    var evalᴛ23 = f + 1D;
    var evalᴛ24 = mut();
    show("index float key", ifn(mf[evalᴛ23], evalᴛ24));
    reset();
    var evalᴛ25 = mut();
    show("index float key var", ifn(mf[f], evalᴛ25));
    reset();
    var evalᴛ26 = g + 1;
    var evalᴛ27 = mut();
    show("index big elem", ifn(mbig[evalᴛ26].v[0], evalᴛ27));
    reset();
    var evalᴛ28 = mut();
    show("index big elem var", ifn(mbig[g].v[0], evalᴛ28));
    reset();
    var evalᴛ29 = new strs(s);
    var evalᴛ30 = mut();
    show("index string struct key", ifn(mss[evalᴛ29], evalᴛ30));
    reset();
    show("index bytes struct key", ifn(mss[new strs((@string)bs)], mut()));
    reset();
    show("index bytes key", ifn(mi[builtin.tmpstring(bs)], mut()));
    reset();
    var evalᴛ31 = array<byte>([by, by]);
    var evalᴛ32 = mut();
    show("index array key literal", ifn(marr[evalᴛ31], evalᴛ32));
    reset();
    var evalᴛ33 = mut();
    show("index array key var", ifn(marr[arr2], evalᴛ33));
    reset();
    var evalᴛ34 = mut();
    show("index slice", ifn(sl[g - 1], evalᴛ34));
    reset();
    var evalᴛ35 = mut();
    show("index array", ifn(arr[g], evalᴛ35));
    reset();
    var evalᴛ36 = mut();
    show("index string", (nint)two(s[g - 1], evalᴛ36));
    reset();
    var evalᴛ37 = mut();
    show("bytes to string", strn((@string)bs, evalᴛ37));
    reset();
    show("string to bytes", (@string)two(slice<byte>(s), mut()));
    reset();
    var evalᴛ38 = mut();
    show("slice to array", two(new array<nint>(sl, 3), evalᴛ38));
    reset();
    var evalᴛ39 = mut();
    show("slice to array ptr", two(Ꮡ(array<nint>.Alias(sl, 3)), evalᴛ39).Value[0]);
    reset();
    var evalᴛ40 = mut();
    show("convert", (nint)two((int64)g, evalᴛ40));
    reset();
    var evalᴛ41 = mut();
    show("struct literal", ipt(new pt(g, g), evalᴛ41));
    reset();
    var evalᴛ42 = mut();
    show("array literal", two(array<nint>([g, g]), evalᴛ42));
    reset();
    var evalᴛ43 = mut();
    show("slice literal", two(slice<nint>([g, g]), evalᴛ43));
    reset();
    var evalᴛ44 = mut();
    show("pointer literal", two(Ꮡ(new pt(g, g)), evalᴛ44).a);
    reset();
    show("map literal", two(new map<@string, nint>{["k"] = g}, mut()));
    reset();
    show("map literal const key", two(new map<nint, @string>{[g] = "k"}, mut()));
    reset();
    show("struct compare literal", ib(new pt(g, g) == new pt(1, 1), mut()));
    reset();
    var evalᴛ45 = mut();
    show("struct compare var", ib(st == new pt(1, 1), evalᴛ45));
    reset();
    show("struct compare map elem", ib(ms["k"] == new pt(1, 1), mut()));
    reset();
    show("array compare literal", ib(array<nint>([g, g]) == array<nint>([1, 1]), mut()));
    reset();
    var evalᴛ46 = mut();
    show("array compare var", ib(arr == array<nint>([1, 1, 1]), evalᴛ46));
    reset();
    var evalᴛ47 = mut();
    show("iface compare", ib(AreEqual(i, ((any)(nint)1)), evalᴛ47));
    reset();
    var evalᴛ48 = mut();
    show("iface compare concrete", ib(AreEqual(i, (nint)1), evalᴛ48));
    reset();
    show("iface compare bool", ib(AreEqual(((any)true), (g == 1)), mut()));
    reset();
    show("iface compare struct literal", ib(AreEqual(((any)new pt(1, 1)), new pt(g, g)), mut()));
    reset();
    var evalᴛ49 = mut();
    show("string compare", ib(s == "one"u8, evalᴛ49));
    reset();
    var evalᴛ50 = mut();
    show("string compare bytes", ib(((sstring)bs) == "one"u8, evalᴛ50));
    reset();
    var evalᴛ51 = len(s);
    var evalᴛ52 = mut();
    show("len", ifn(evalᴛ51 + g, evalᴛ52));
    reset();
    show("min", ifn(min(g, 5), mut()));
    reset();
    show("max typed", ifn(max(g, 0), mut()));
    reset();
    show("real", trunc<nint>(two(real(c), mut())));
    reset();
    show("complex", two(complex(f, f), mut()));
    reset();
    show("append", two(append(slice<nint>(default), g), mut()));
    reset();
    show("new", two(@new<nint>(), mut()).Value);
    reset();
    var evalᴛ53 = mut();
    show("deref", ifn(px.Value, evalᴛ53));
    reset();
    var evalᴛ54 = mut();
    show("field through pointer", ifn(p.n, evalᴛ54));
    reset();
    var evalᴛ55 = mut();
    show("address of element", two(Ꮡ(sl, g - 1), evalᴛ55).Value);
    reset();
    var evalᴛ56 = mut();
    show("address of array element", two(Ꮡarr.at<nint>(g), evalᴛ56).Value);
    reset();
    var evalᴛ57 = mut();
    show("func value", two(fn, evalᴛ57)());
    reset();
    show("closure", two([GoFunc("main.func1")] nint () => g, mut())());
    reset();
    var evalᴛ58 = mut();
    show("unsafe slice", len(two(@unsafe.Slice(Ꮡ(xs, 0), g), evalᴛ58)));
    reset();
    var evalᴛ59 = slice<byte>("ab"u8);
    var evalᴛ60 = mut();
    show("unsafe string", len(two(@unsafe.String(Ꮡ(evalᴛ59, 0), g), evalᴛ60)));
    reset();
    var evalᴛ61 = mut();
    show("unsafe add", two((uintptr)g, evalᴛ61));
    reset();
    var evalᴛ62 = mut();
    show("shift", ifn(g.Lsh((int64)(g)), evalᴛ62));
    reset();
    var evalᴛ63 = mut();
    show("division", ifn(10 / g, evalᴛ63));
    reset();
    var evalᴛ64 = mut();
    show("negate", ifn(-g, evalᴛ64));
    reset();
    var evalᴛ65 = mut();
    show("not", ib(!b, evalᴛ65));
    reset();
    var evalᴛ66 = mut();
    show("any conversion int", first((any)g, evalᴛ66));
    reset();
    show("any conversion bool", first((any)(g == 1), mut()));
    reset();
    show("any conversion struct", first((any)new pt(g, g), mut()));
    reset();
    var evalᴛ67 = mut();
    show("rune string", strn((@string)(rune)(64 + g), evalᴛ67));
    reset();
    var evalᴛ68 = slice<rune>(s);
    var evalᴛ69 = len(evalᴛ68);
    var evalᴛ70 = mut();
    show("runes len", ifn(evalᴛ69 + g, evalᴛ70));
    reset();
    boxed("map elem bool", mb["k"], mut());
    reset();
    boxed("map elem struct", ms["k"], mut());
    reset();
    var evalᴛ71 = mut();
    boxed("map elem struct field", ms["k"].a, evalᴛ71);
    reset();
    var evalᴛ72 = mut();
    boxed("map elem int", mi["one"], evalᴛ72);
    reset();
    var evalᴛ73 = mut();
    boxed("complex var", c, evalᴛ73);
    reset();
    boxed("complex expr", c + (complex128)1D, mut());
    reset();
    boxed("complex64 expr", (complex64)c, mut());
    reset();
    var evalᴛ74 = mut();
    boxed("float expr", f + 1D, evalᴛ74);
    reset();
    var evalᴛ75 = mut();
    boxed("int expr", g + 1, evalᴛ75);
    reset();
    boxed("byte expr", (byte)(by + 1), mut());
    reset();
    var evalᴛ76 = mut();
    boxed("byte var", by, evalᴛ76);
    reset();
    boxed("int8 conv", (int8)g, mut());
    reset();
    var evalᴛ77 = mut();
    boxed("int16 conv", (int16)g, evalᴛ77);
    reset();
    var evalᴛ78 = mut();
    boxed("string expr", s + "x", evalᴛ78);
    reset();
    var evalᴛ79 = mut();
    boxed("bool var", b, evalᴛ79);
    reset();
    boxed("not", !b, mut());
    reset();
    var evalᴛ80 = mut();
    boxed("struct var", st, evalᴛ80);
    reset();
    boxed("struct literal", new pt(g, g), mut());
    reset();
    var evalᴛ81 = mut();
    boxed("one struct literal", new one((int64)g), evalᴛ81);
    reset();
    boxed("struct conv", (main_v)st, mut());
    reset();
    var evalᴛ82 = mut();
    boxed("array var", arr.Clone(), evalᴛ82);
    reset();
    boxed("array literal", array<nint>([g, g]), mut());
    reset();
    var evalᴛ83 = mut();
    boxed("array elem", arr[g], evalᴛ83);
    reset();
    boxed("slice var", sl[..1], mut());
    reset();
    var evalᴛ84 = mut();
    boxed("slice literal", slice<nint>([g, g]), evalᴛ84);
    reset();
    boxed("map literal", new map<@string, nint>{["k"] = g}, mut());
    reset();
    var evalᴛ85 = mut();
    boxed("pointer literal", (Ꮡ(new pt(g, g))).Value, evalᴛ85);
    reset();
    var evalᴛ86 = mut();
    boxed("error", e, evalᴛ86);
    reset();
    var evalᴛ87 = mut();
    boxed("error conv", (any)e, evalᴛ87);
    reset();
    var evalᴛ88 = mut();
    boxed("deref", px.Value, evalᴛ88);
    reset();
    var evalᴛ89 = mut();
    boxed("deref struct", (p.Value).n, evalᴛ89);
    reset();
    boxed("string index", s[0], mut());
    reset();
    boxed("slice to array", new array<nint>(sl, 3), mut());
    reset();
    var evalᴛ90 = mut();
    boxed("func call elem", sl[0], evalᴛ90);
    reset();
    var evalᴛ91 = mut();
    boxed("named string conv", (name)s, evalᴛ91);
    reset();
    var evalᴛ92 = mut();
    boxed("uintptr conv", (uintptr)g, evalᴛ92);
    reset();
    var evalᴛ93 = mut();
    boxed("rune conv", (rune)g, evalᴛ93);
    reset();
    var evalᴛ94 = mut();
    boxed("field", st.a, evalᴛ94);
    reset();
    boxed("pointer elem", first(Ꮡ(sl, g - 1), mut())._<ж<nint>>().Value, 0);
    reset();
    var evalᴛ95 = mut();
    boxed("pointer conv", (p.Reinterpret<ptr, ptr2>()).Value.n, evalᴛ95);
    reset();
    boxed("pointer conv whole", (~first(p.Reinterpret<ptr, ptr2>().OrTypedNil(), mut())._<ж<ptr2>>()).n, 0);
    reset();
    var evalᴛ96 = mut();
    boxed("pointer whole", first(p.OrTypedNil(), evalᴛ96)._<ж<ptr>>().n, 0);
    reset();
    var (r, _) = results();
    show("return bool as any", r);
    reset();
    (r, _) = resultsC();
    show("return complex as any", r);
    reset();
    (r, _) = resultsA();
    show("return any(bool)", r);
    reset();
    var (q, _) = resultsS();
    show("return struct", q);
    any z = default;
    nint n = default;
    reset();
    (z, n) = (g == 1, mut());
    show("assign bool to any", z);
    _ = n;
    reset();
    (z, n) = (new pt(g, g), mut());
    show("assign struct to any", z);
    reset();
    var evalᴛ97 = mut();
    (z, n) = (g, evalᴛ97);
    show("assign int to any", z);
    reset();
    var list = slice<any>([g == 1, mut(), g]);
    show("list", (any)(list));
    reset();
    var kv = new map<any, nint>{[g == 1] = mut()};
    show("map key", kv);
    reset();
    kv[g == 1] = mut();
    show("store key", len(kv));
    reset();
    var chz = new channel<pair>(1);
    chz.ᐸꟷ(new pair(g == 1, mut()));
    show("send", (ᐸꟷ(chz)).v);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct ptr2 /*ptr*/;
partial struct name /*@string*/;
partial struct pair {
    internal any v;
    internal nint n;
}

partial struct flags {
    internal bool on;
    internal ж<flags> next;
}

internal static partial void later() {
    reset();
    ref var fl = ref heap<ж<flags>>(Ꮡ(new flags(on: true, next: Ꮡ(new flags()))), out var Ꮡfl);
    [GoFunc("later.func1")] nint off() {
        Ꮡfl.ValueSlot.on = false;
        Ꮡfl.ValueSlot = Ꮡfl.ValueSlot.next;
        return 0;
    }
    show("and field", ib(fl.on && g == 1, off()));
    fl = Ꮡ(new flags(on: true, next: Ꮡ(new flags())));
    show("nested and", ib((fl.on && g == 1) || (b && fl.on), off()));
    fl = Ꮡ(new flags(on: true, next: Ꮡ(new flags())));
    if ((fl.on && g == 1) == (off() == 0)) {
        show("if and", (nint)1);
    }
    fl = Ꮡ(new flags(on: true, next: Ꮡ(new flags())));
    show("short circuit", ib(fl.next.next != nil && fl.next.next.on, off()));
    reset();
    show("divide in compare", func([GoFunc("later.func2")] any () => { any r = default; GoFrame ᒐ = default; try {
        defer([GoFunc("later.func2.1")] () => {
            r = fmt.Sprint(recover(), g);
        }, ref ᒐ);
        g = 0;
        r = ib(new pt(10 / g, 1) == st, mut()); goto ᒐdone;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return r; })());
    reset();
    boxed("elem of map elem", GoReflect.WithMapElemDims(new map<@string, array<bool>>{["a"] = array<bool>([b, b])}, 2)["a", () => new array<bool>(2)][0], mut());
    reset();
    var evalᴛ1 = mut();
    boxed("two conv", (ptr2)(p.Value), evalᴛ1);
    reset();
    nint x = i._<nint>();
    nint y = mut();
    show("int assert pair", x + y);
    reset();
    var evalᴛ2 = mut();
    var q = ip._<ж<ptr>>();
    _ = evalᴛ2;
    show("pointer assert pair", q.n);
    reset();
    any w = b && g == 1, k = mut();
    show("var spec", w, k);
    reset();
    var evalᴛ3 = new pt(g, g);
    var evalᴛ4 = mut();
    mk[evalᴛ3] += evalᴛ4;
    show("op store", len(mk));
    reset();
    var evalᴛ5 = new pt(g, 7);
    var evalᴛ6 = mut();
    mk[evalᴛ5] = evalᴛ6;
    show("struct key store", mk[new pt(1, 7)] == 0 && len(mk) == 5);
    reset();
    var evalᴛ7 = mut();
    (mi[s], g) = (evalᴛ7, g + 1);
    show("string key store", len(mi), g);
    var c = new channel<any>(1);
    reset();
    var evalᴛ8 = mut();
    c.ᐸꟷ(new pt(g, evalᴛ8));
    show("send struct", ᐸꟷ(c));
    reset();
    var cʗ1 = c;
    goǃ([GoFunc("later.func3")] (any v, nint _Δp1) => {
        cʗ1.ᐸꟷ(v);
    }, g == 1, mut());
    show("go", ᐸꟷ(c));
    reset();
    func([GoFunc("later.func4")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("later.func4.1")] (any v, nint _Δp1) => {
            show("defer", v);
        }, g == 1, mut(), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    reset();
    var evalᴛ9 = Ꮡ(g);
    var evalᴛ10 = mut();
    var evalᴛ11 = two(evalᴛ9, evalᴛ10);
    var evalᴛ12 = Ꮡ(g + 1);
    var evalᴛ13 = mut();
    var evalᴛ14 = two(evalᴛ12, evalᴛ13);
    show("new of a value", evalᴛ11.Value, evalᴛ14.Value);
    reset();
    show("generic", key<pt>(mk, st, mut), eq<pt>(st, mut));
    reset();
    var evalᴛ15 = g == 1;
    var evalᴛ16 = Ꮡ(new pt(g, 1));
    var evalᴛ17 = len(c);
    var evalᴛ18 = mut();
    fmt.Println(evalᴛ15, evalᴛ16, evalᴛ17, i, ip._<ж<ptr>>().n, evalᴛ18, g == 1);
}

internal static partial nint key<K>(map<K, nint> m, K k, Func<nint> f) {
    k = k.ΔCopy();

    var evalᴛ1 = f();
    return m[k] + evalᴛ1;
}

internal static partial bool eq<K>(K k, Func<nint> f) {
    k = k.ΔCopy();

    return ib(AreEqual(k, k), f());
}

} // end main_package
