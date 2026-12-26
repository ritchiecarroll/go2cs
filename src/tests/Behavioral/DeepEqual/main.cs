namespace go;

using fmt = fmt_package;
using Δmath = math_package;
using reflect = reflect_package;
using Δsync = sync_package;

partial class main_package {

partial struct point {
    internal nint x, y;
    internal slice<@string> tags;
}

partial struct node {
    internal nint val;
    internal ж<node> next;
}

partial struct named /*map[@string, nint]*/;

partial struct namedAny /*map[any, nint]*/;

partial struct namedSlices /*map[@string, slice<nint>]*/;

partial struct charData /*[]byte*/;

partial struct myByte /*num:byte*/;

partial struct myBytes /*[]myByte*/;

partial struct names /*[]@string*/;

partial struct recur /*[]any*/;

partial struct wrap {
    internal named m;
}

partial struct hooks {
    internal @string name;
    internal Func<nint, nint> fill;
    internal Action step;
}

partial struct info {
    internal nint n;
    internal Action step;
}

partial struct message {
    internal ж<info> mi;
}

internal static readonly ж<slice<info>> Ꮡinfos = new StaticBox<slice<info>>(new info[]{new(0, [GoFunc("init.func1")] () => {
}), new(1, [GoFunc("init.func2")] () => {
})}.slice());
internal static ref slice<info> infos => ref ((StaticBox<slice<info>>)Ꮡinfos).ValueSlot;

internal static ж<info> infoAt(nint i) { return Ꮡ(infos, i); }

partial struct infoPtr /*ж<info>*/;

partial struct guarded {
    internal Δsync.Mutex mu;
    internal Δsync.RWMutex rw;
    internal Δsync.Once once;
    internal nint n;
    internal @string name;
}

internal partial struct main_hold /*dyn*/ {
    internal info @in;
}

internal static void main() {
    fmt.Println(reflect.DeepEqual(slice<@string>(["a", "bc"]), slice<@string>(["a", "bc"])));
    fmt.Println(reflect.DeepEqual(slice<@string>(["a"]), slice<@string>(["b"])));
    fmt.Println(reflect.DeepEqual(slice<nint>([1, 2, 3]), slice<nint>([1, 2, 3])));
    fmt.Println(reflect.DeepEqual(slice<nint>([1, 2, 3]), slice<nint>([1, 2, 4])));
    fmt.Println(reflect.DeepEqual(slice<slice<byte>>([slice<byte>("ab"u8), default]), slice<slice<byte>>([slice<byte>("ab"u8), default])));
    fmt.Println(reflect.DeepEqual(slice<slice<byte>>([slice<byte>("ab"u8)]), slice<slice<byte>>([slice<byte>("ac"u8)])));

    fmt.Println(reflect.DeepEqual(slice<byte>(default), slice<byte>([])));
    fmt.Println(reflect.DeepEqual(slice<byte>([]), slice<byte>([])));
    slice<nint> nilInts = default;
    fmt.Println(reflect.DeepEqual(nilInts, nilInts));
    fmt.Println(reflect.DeepEqual(nilInts, slice<nint>([])));

    var zero = 0.0D;
    var nan = slice<float64>([zero / zero]);
    fmt.Println(reflect.DeepEqual(nan, nan));
    fmt.Println(reflect.DeepEqual(nan, slice<float64>([nan[0]])));

    var p1 = new point(1, 2, ["n"]);
    var p2 = new point(1, 2, ["n"]);
    var p3 = new point(1, 3, ["n"]);
    fmt.Println(reflect.DeepEqual(p1, p2));
    fmt.Println(reflect.DeepEqual(p1, p3));

    var m1 = new map<@string, nint>{["a"] = 1, ["b"] = 2};
    var m2 = new map<@string, nint>{["b"] = 2, ["a"] = 1};
    fmt.Println(reflect.DeepEqual(m1, m2));
    fmt.Println(reflect.DeepEqual(m1, new map<@string, nint>{["a"] = 1}));
    fmt.Println(reflect.DeepEqual(m1, new map<@string, nint>{["a"] = 1, ["c"] = 2}));
    fmt.Println(reflect.DeepEqual(m1, new map<@string, nint>{["a"] = 1, ["b"] = 3}));
    map<@string, nint> nilMap = default;
    fmt.Println(reflect.DeepEqual(nilMap, nilMap));
    fmt.Println(reflect.DeepEqual(nilMap, new map<@string, nint>{}));
    fmt.Println(reflect.DeepEqual(m1, m1));

    var q1 = Ꮡ(new point(1, 2, default));
    var q2 = Ꮡ(new point(1, 2, default));
    var q3 = q1;
    fmt.Println(reflect.DeepEqual(q1.OrTypedNil(), q2.OrTypedNil()));
    fmt.Println(reflect.DeepEqual(q1.OrTypedNil(), q3.OrTypedNil()));
    q2.y = 9;
    fmt.Println(reflect.DeepEqual(q1.OrTypedNil(), q2.OrTypedNil()));
    ж<point> np1 = default, np2 = default;
    fmt.Println(reflect.DeepEqual(np1.OrTypedNil(), np2.OrTypedNil()));
    fmt.Println(reflect.DeepEqual(np1.OrTypedNil(), q1.OrTypedNil()));

    var a = Ꮡ(new node(val: 1));
    a.next = a;
    var b = Ꮡ(new node(val: 1));
    b.next = b;
    fmt.Println(reflect.DeepEqual(a.OrTypedNil(), b.OrTypedNil()));
    var c = Ꮡ(new node(val: 2));
    c.next = c;
    fmt.Println(reflect.DeepEqual(a.OrTypedNil(), c.OrTypedNil()));

    fmt.Println(reflect.DeepEqual(slice<nint>([1]), slice<@string>(["1"])));
    fmt.Println(reflect.DeepEqual(default, default));

    var n1 = new named(new map<@string, nint>{["a"] = 1, ["b"] = 2});
    var n2 = new named(new map<@string, nint>{["b"] = 2, ["a"] = 1});
    var n3 = new named(new map<@string, nint>{["a"] = 1, ["b"] = 3});
    var n4 = new named(new map<@string, nint>{["a"] = 1, ["c"] = 2});
    fmt.Println(reflect.DeepEqual(n1, n2));
    fmt.Println(reflect.DeepEqual(n1, n3));
    fmt.Println(reflect.DeepEqual(n1, n4));
    fmt.Println(reflect.DeepEqual(n1, new named(new map<@string, nint>{["a"] = 1})));
    fmt.Println(reflect.DeepEqual(n1, n1));
    named nilNamed = default;
    fmt.Println(reflect.DeepEqual(nilNamed, nilNamed));
    fmt.Println(reflect.DeepEqual(nilNamed, new named(new map<@string, nint>{})));

    fmt.Println(reflect.DeepEqual(new wrap(n1), new wrap(n2)));
    fmt.Println(reflect.DeepEqual(new wrap(n1), new wrap(n3)));
    var s1 = new namedSlices(new map<@string, slice<nint>>{["k"] = [1, 2]});
    var s2 = new namedSlices(new map<@string, slice<nint>>{["k"] = [1, 2]});
    var s3 = new namedSlices(new map<@string, slice<nint>>{["k"] = [1, 3]});
    fmt.Println(reflect.DeepEqual(s1, s2));
    fmt.Println(reflect.DeepEqual(s1, s3));

    var k1 = new map<any, nint>{[default] = 1, [(@string)"b"] = 2};
    var k2 = new map<any, nint>{[(@string)"b"] = 2, [default] = 1};
    var k3 = new map<any, nint>{[default] = 9, [(@string)"b"] = 2};
    var k4 = new map<any, nint>{[(@string)"b"] = 2, [(@string)"c"] = 1};
    fmt.Println(reflect.DeepEqual(k1, k2));
    fmt.Println(reflect.DeepEqual(k1, k3));
    fmt.Println(reflect.DeepEqual(k1, k4));
    var j1 = new namedAny(new map<any, nint>{[default] = 1, [(@string)"b"] = 2});
    var j2 = new namedAny(new map<any, nint>{[(@string)"b"] = 2, [default] = 1});
    var j3 = new namedAny(new map<any, nint>{[default] = 9, [(@string)"b"] = 2});
    var j4 = new namedAny(new map<any, nint>{[(@string)"b"] = 2, [(@string)"c"] = 1});
    fmt.Println(reflect.DeepEqual(j1, j2));
    fmt.Println(reflect.DeepEqual(j1, j3));
    fmt.Println(reflect.DeepEqual(j1, j4));

    var h1 = new hooks(name: "a");
    var h2 = new hooks(name: "a");
    var h3 = new hooks(name: "a", step: [GoFunc("main.func1")] () => {
    });
    fmt.Println(reflect.DeepEqual(h1, h2));
    fmt.Println(reflect.DeepEqual(h1, h3));
    fmt.Println(reflect.DeepEqual(h3, h3));
    fmt.Println(reflect.DeepEqual(new hooks(name: "a"), new hooks(name: "b")));
    fmt.Println(reflect.DeepEqual(slice<Action>([default, default]), slice<Action>([default, default])));
    fmt.Println(reflect.DeepEqual(slice<Action>([default]), new Action[]{[GoFunc("main.func2")] () => {
    }}.slice()));
    fmt.Println(reflect.DeepEqual(new map<@string, Action>{["k"] = default}, new map<@string, Action>{["k"] = default}));
    Action nilFn = default;
    fmt.Println(reflect.DeepEqual((nilFn).OrTypedNilFunc(), (nilFn).OrTypedNilFunc()));
    fmt.Println(reflect.DeepEqual((nilFn).OrTypedNilFunc(), [GoFunc("main.func3")] () => {
    }));

    var g1 = Ꮡ(new guarded(n: 1, name: "a"));
    var g2 = Ꮡ(new guarded(n: 1, name: "a"));
    g1.Ꮡmu.Lock();
    g1.Ꮡmu.Unlock();
    g1.Ꮡrw.RLock();
    g1.Ꮡrw.RUnlock();
    fmt.Println(reflect.DeepEqual(g1.OrTypedNil(), g2.OrTypedNil()));
    fmt.Println(reflect.DeepEqual(g1.OrTypedNil(), g1.OrTypedNil()));
    fmt.Println(reflect.DeepEqual(g1.OrTypedNil(), Ꮡ(new guarded(n: 2, name: "a"))));
    fmt.Println(reflect.DeepEqual(g1.OrTypedNil(), Ꮡ(new guarded(n: 1, name: "b"))));
    fmt.Println(reflect.DeepEqual(slice<ж<guarded>>([g1]), slice<ж<guarded>>([g2])));
    fmt.Println(reflect.DeepEqual(new map<@string, ж<guarded>>{["k"] = g1}, new map<@string, ж<guarded>>{["k"] = g2}));
    var g3 = Ꮡ(new guarded(n: 1, name: "a"));
    g3.Ꮡonce.Do([GoFunc("main.func4")] () => {
    });
    fmt.Println(reflect.DeepEqual(g3.OrTypedNil(), g2.OrTypedNil()));

    var data = slice<byte>("same data"u8);
    var c1 = (charData)data;
    var c2 = (charData)appendꓸꓸꓸ(slice<byte>(default), data);
    fmt.Println(reflect.DeepEqual(c1, c2));
    data[1] = (byte)'o';
    fmt.Println(reflect.DeepEqual(c1, c2));
    fmt.Println(reflect.DeepEqual(c1, c1));
    fmt.Println(reflect.DeepEqual((charData)slice<byte>((@string)"ab"u8), (charData)slice<byte>((@string)"ab"u8)));
    fmt.Println(reflect.DeepEqual((charData)slice<byte>((@string)"ab"u8), (charData)slice<byte>((@string)"ac"u8)));
    fmt.Println(reflect.DeepEqual((charData)slice<byte>((@string)"ab"u8), (charData)slice<byte>((@string)"abc"u8)));

    any tok1 = ((charData)data);
    any tok2 = ((charData)appendꓸꓸꓸ(slice<byte>(default), data));
    fmt.Println(reflect.DeepEqual(tok1, tok2));
    tok2 = (any)((charData)data);
    fmt.Println(reflect.DeepEqual(tok1, tok2));
    fmt.Println(reflect.DeepEqual(slice<charData>([(charData)slice<byte>((@string)"ab"u8)]), slice<charData>([(charData)slice<byte>((@string)"ac"u8)])));
    fmt.Println(reflect.DeepEqual(new map<@string, charData>{["k"] = ((charData)slice<byte>((@string)"ab"u8))}, new map<@string, charData>{["k"] = ((charData)slice<byte>((@string)"ac"u8))}));

    charData nilCD = default;
    fmt.Println(reflect.DeepEqual(nilCD, nilCD));
    fmt.Println(reflect.DeepEqual(nilCD, new charData(new byte[]{}.slice())));
    fmt.Println(reflect.DeepEqual(new charData(new byte[]{}.slice()), new charData(new byte[]{}.slice())));

    fmt.Println(reflect.DeepEqual(new myBytes(new myByte[]{1, 2}.slice()), new myBytes(new myByte[]{1, 2}.slice())));
    fmt.Println(reflect.DeepEqual(new myBytes(new myByte[]{1, 2}.slice()), new myBytes(new myByte[]{1, 3}.slice())));
    fmt.Println(reflect.DeepEqual(new names(new @string[]{"a", "b"}.slice()), new names(new @string[]{"a", "b"}.slice())));
    fmt.Println(reflect.DeepEqual(new names(new @string[]{"a", "b"}.slice()), new names(new @string[]{"a", "c"}.slice())));

    var nanCD = new names(new @string[]{"a"}.slice());
    fmt.Println(reflect.DeepEqual(nanCD, nanCD));

    var r1 = new recur(1);
    r1[0] = r1;
    var r2 = new recur(1);
    r2[0] = r2;
    fmt.Println(reflect.DeepEqual(r1, r2));
    var r3 = new recur(1);
    r3[0] = (@string)"x";
    fmt.Println(reflect.DeepEqual(r1, r3));

    fmt.Println(infoAt(0) == infoAt(0), reflect.DeepEqual(infoAt(0).OrTypedNil(), infoAt(0).OrTypedNil()));
    fmt.Println(reflect.DeepEqual(infoAt(0).OrTypedNil(), infoAt(1).OrTypedNil()));
    fmt.Println(reflect.DeepEqual(new message(infoAt(1)), new message(infoAt(1))));
    fmt.Println(reflect.DeepEqual(Ꮡ(new message(infoAt(1))), Ꮡ(new message(infoAt(0)))));
    fmt.Println(reflect.DeepEqual(slice<ж<info>>([infoAt(0)]), slice<ж<info>>([infoAt(0)])));
    fmt.Println(reflect.DeepEqual(new map<nint, ж<info>>{[1] = infoAt(0)}, new map<nint, ж<info>>{[1] = infoAt(0)}));
    fmt.Println(reflect.DeepEqual(new infoPtr(infoAt(1)), new infoPtr(infoAt(1))));
    var nans = Ꮡ(array<float64>([Δmath.NaN(), Δmath.NaN()]));
    fmt.Println(reflect.DeepEqual(nans.at<float64>(1), nans.at<float64>(1)));
    fmt.Println(reflect.DeepEqual(nans.at<float64>(0), nans.at<float64>(1)));
    var hold = Ꮡ(new main_hold(new info(2, [GoFunc("main.func5")] () => {
    })));
    fmt.Println(reflect.DeepEqual(hold.of(main_hold.Ꮡin), hold.of(main_hold.Ꮡin)), reflect.DeepEqual(hold.of(main_hold.Ꮡin).Ꮡstep, hold.of(main_hold.Ꮡin).Ꮡstep));

    unknownLengths();
    hiddenState();
}

} // end main_package
