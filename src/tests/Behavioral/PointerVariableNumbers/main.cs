namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using sync;

partial class main_package {

internal static @unsafe.Pointer noescape(@unsafe.Pointer p) {
    var x = (uintptr)p;
    return (@unsafe.Pointer)((uintptr)(x ^ 0));
}

partial struct node {
    internal nint n;
    internal ж<node> next;
    internal uintptr w;
    internal any any;
    internal @unsafe.Pointer p;
    internal @string name;
}

partial struct three {
    internal uintptr a, b, c;
}

internal static readonly ж<array<uintptr>> Ꮡglobal = new StaticBox<array<uintptr>>(new array<uintptr>(4));
internal static ref array<uintptr> global => ref ((StaticBox<array<uintptr>>)Ꮡglobal).ValueSlot;
internal static readonly ж<@unsafe.Pointer> ᏑglobalPtr = new StaticBox<@unsafe.Pointer>(default(@unsafe.Pointer));
internal static ref @unsafe.Pointer globalPtr => ref ((StaticBox<@unsafe.Pointer>)ᏑglobalPtr).ValueSlot;
internal static readonly ж<node> ᏑglobalNode = new StaticBox<node>(default(node));
internal static ref node globalNode => ref ((StaticBox<node>)ᏑglobalNode).ValueSlot;

internal static void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            @string s = fmt.Sprint(e);
            if (len(s) > 200) {
                s = s[..200];
            }
            fmt.Println(name, "PANIC", s);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void gc() {
    foreach (var _ᴛ1 in range(3)) {
        runtime.GC();
    }
}

internal static uintptr num(@unsafe.Pointer p) { return (uintptr)p; }

internal static void main() {
    var f = noescape;
    ref var n = ref heap<nint>(7, out var Ꮡn);
    ref var pp = ref heap<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡn), out var Ꮡpp);
    var fʗ1 = f;
    @try("var load", [GoFunc("main.func1")] () => {
        fmt.Println("var load", ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(fʗ1(@unsafe.Pointer.FromBox(Ꮡpp))))));
    });
    var fʗ2 = f;
    @try("var load gc", [GoFunc("main.func2")] () => {
        @unsafe.Pointer q = fʗ2(@unsafe.Pointer.FromBox(Ꮡpp));
        gc();
        fmt.Println("var load gc", ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(q))));
    });
    @try("var number gc", [GoFunc("main.func3")] () => {
        var x = num(@unsafe.Pointer.FromBox(Ꮡpp));
        gc();
        fmt.Println("var number gc", x == num(@unsafe.Pointer.FromBox(Ꮡpp)), ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>((@unsafe.Pointer)x))));
    });
    var fʗ3 = f;
    @try("var store", [GoFunc("main.func4")] () => {
        ref var m = ref heap<nint>(8, out var Ꮡm);
        ref var q = ref heap<@unsafe.Pointer>(out var Ꮡq);
        @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(fʗ3(@unsafe.Pointer.FromBox(Ꮡq))), @unsafe.Pointer.FromPinnedBox(Ꮡm));
        gc();
        fmt.Println("var store", ~@unsafe.Pointer.To<nint>(q));
    });
    var fʗ4 = f;
    @try("typed", [GoFunc("main.func5")] () => {
        ref var q = ref heap<ж<nint>>(Ꮡn, out var Ꮡq);
        fmt.Println("typed", (~@unsafe.Pointer.To<ж<nint>>(fʗ4(@unsafe.Pointer.FromBox(Ꮡq)))).Value);
    });
    @try("typed number", [GoFunc("main.func6")] () => {
        ref var q = ref heap<ж<nint>>(Ꮡn, out var Ꮡq);
        var x = (uintptr)@unsafe.Pointer.FromBox(Ꮡq);
        gc();
        (~@unsafe.Pointer.To<ж<nint>>((@unsafe.Pointer)x)).Value = 7;
        fmt.Println("typed number", (~@unsafe.Pointer.To<ж<nint>>((@unsafe.Pointer)x)).Value, ~@unsafe.Pointer.To<ж<nint>>((@unsafe.Pointer)x) == q);
    });
    var fʗ5 = f;
    @try("typed store", [GoFunc("main.func7")] () => {
        ref var m = ref heap<nint>(9, out var Ꮡm);
        ref var q = ref heap<ж<nint>>(Ꮡn, out var Ꮡq);
        global::go.golib.HeaderStore.StoreSlot(@unsafe.Pointer.To<ж<nint>>(fʗ5(@unsafe.Pointer.FromBox(Ꮡq))), Ꮡm);
        gc();
        fmt.Println("typed store", q.Value);
    });
    var fʗ6 = f;
    @try("typed as word", [GoFunc("main.func8")] () => {
        ref var q = ref heap<ж<nint>>(Ꮡn, out var Ꮡq);
        fmt.Println("typed as word", ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(fʗ6(@unsafe.Pointer.FromBox(Ꮡq))))));
    });
    var fʗ7 = f;
    @try("map", [GoFunc("main.func9")] () => {
        ref var m = ref heap<map<@string, nint>>(new map<@string, nint>{["a"] = 3}, out var Ꮡm);
        fmt.Println("map", (@unsafe.Pointer.To<map<@string, nint>>(fʗ7(@unsafe.Pointer.FromPinnedBox(Ꮡm)))).Value["a"]);
    });
    var fʗ8 = f;
    @try("chan", [GoFunc("main.func10")] () => {
        ref var c = ref heap<channel<nint>>(new channel<nint>(1), out var Ꮡc);
        c.ᐸꟷ(4);
        fmt.Println("chan", ᐸꟷ(~@unsafe.Pointer.To<channel<nint>>(fʗ8(@unsafe.Pointer.FromPinnedBox(Ꮡc)))));
    });
    var fʗ9 = f;
    @try("any", [GoFunc("main.func11")] () => {
        ref var v = ref heap<any>(out var Ꮡv);
        v = (nint)5;
        fmt.Println("any", ~@unsafe.Pointer.To<any>(fʗ9(@unsafe.Pointer.FromPinnedBox(Ꮡv))));
    });
    var fʗ10 = f;
    @try("string", [GoFunc("main.func12")] () => {
        ref var s = ref heap<@string>("str", out var Ꮡs);
        fmt.Println("string", ~@unsafe.Pointer.To<@string>(fʗ10(@unsafe.Pointer.FromPinnedBox(Ꮡs))));
    });
    var fʗ11 = f;
    @try("slice", [GoFunc("main.func13")] () => {
        ref var s = ref heap<slice<nint>>(slice<nint>([1, 2]), out var Ꮡs);
        (@unsafe.Pointer.To<slice<nint>>(fʗ11(@unsafe.Pointer.FromPinnedBox(Ꮡs)))).ValueSlot = [3];
        gc();
        fmt.Println("slice", s);
    });
    var fʗ12 = f;
    @try("func", [GoFunc("main.func14")] () => {
        ref var g = ref heap<Func<nint>>([GoFunc("main.func14.1")] nint () => 6, out var Ꮡg);
        fmt.Println("func", (@unsafe.Pointer.To<Func<nint>>(fʗ12(@unsafe.Pointer.FromPinnedBox(Ꮡg)))).ValueSlot());
    });
    var nd = Ꮡ(new node(n: 1, w: 2, any: (nint)3, p: pp, name: "nd"));
    nd.next = nd;
    var fʗ13 = f;
    var ndʗ1 = nd;
    @try("struct", [GoFunc("main.func15")] () => {
        var evalᴛ1 = fʗ13(@unsafe.Pointer.FromPinnedBox(ndʗ1));
        var evalᴛ2 = fʗ13(@unsafe.Pointer.FromPinnedBox(ndʗ1));
        fmt.Println("struct", (@unsafe.Pointer.To<node>(evalᴛ1)).name, @unsafe.Pointer.To<node>(evalᴛ2) == ndʗ1);
    });
    var fʗ14 = f;
    var ndʗ2 = nd;
    @try("struct first", [GoFunc("main.func16")] () => {
        fmt.Println("struct first", ~@unsafe.Pointer.To<nint>(fʗ14(@unsafe.Pointer.FromPinnedBox(ndʗ2))));
    });
    var fʗ15 = f;
    var ndʗ3 = nd;
    @try("struct value", [GoFunc("main.func17")] () => {
        ref var v = ref heap<node>(ndʗ3.Value, out var Ꮡv);
        fmt.Println("struct value", (@unsafe.Pointer.To<node>(fʗ15(@unsafe.Pointer.FromPinnedBox(Ꮡv)))).n);
    });
    var fʗ16 = f;
    var ndʗ4 = nd;
    @try("field int", [GoFunc("main.func18")] () => {
        fmt.Println("field int", ~@unsafe.Pointer.To<nint>(fʗ16(@unsafe.Pointer.FromPinnedBox(ndʗ4.Ꮡn))));
    });
    var fʗ17 = f;
    var ndʗ5 = nd;
    @try("field uintptr", [GoFunc("main.func19")] () => {
        (@unsafe.Pointer.To<uintptr>(fʗ17(@unsafe.Pointer.FromBox(ndʗ5.Ꮡw)))).Value = 20;
        var evalᴛ3 = fʗ17(@unsafe.Pointer.FromBox(ndʗ5.Ꮡw));
        fmt.Println("field uintptr", ndʗ5.w, ~@unsafe.Pointer.To<uintptr>(evalᴛ3));
    });
    var fʗ18 = f;
    var ndʗ6 = nd;
    @try("field uintptr word", [GoFunc("main.func20")] () => {
        fmt.Println("field uintptr word", (uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(fʗ18(@unsafe.Pointer.FromBox(ndʗ6.Ꮡw))))));
    });
    var fʗ19 = f;
    var ndʗ7 = nd;
    @try("field ptr", [GoFunc("main.func21")] () => {
        fmt.Println("field ptr", ~@unsafe.Pointer.To<ж<node>>(fʗ19(@unsafe.Pointer.FromBox(ndʗ7.Ꮡnext))) == ndʗ7);
    });
    var fʗ20 = f;
    var ndʗ8 = nd;
    @try("field unsafe", [GoFunc("main.func22")] () => {
        fmt.Println("field unsafe", ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(fʗ20(@unsafe.Pointer.FromBox(ndʗ8.Ꮡp))))));
    });
    var fʗ21 = f;
    var ndʗ9 = nd;
    @try("field unsafe store", [GoFunc("main.func23")] () => {
        ref var m = ref heap<nint>(11, out var Ꮡm);
        @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(fʗ21(@unsafe.Pointer.FromBox(ndʗ9.Ꮡp))), @unsafe.Pointer.FromPinnedBox(Ꮡm));
        gc();
        fmt.Println("field unsafe store", ~@unsafe.Pointer.To<nint>(ndʗ9.p));
    });
    var fʗ22 = f;
    var ndʗ10 = nd;
    @try("field any", [GoFunc("main.func24")] () => {
        fmt.Println("field any", ~@unsafe.Pointer.To<any>(fʗ22(@unsafe.Pointer.FromPinnedBox(ndʗ10.Ꮡany))));
    });
    var fʗ23 = f;
    var ndʗ11 = nd;
    @try("field string", [GoFunc("main.func25")] () => {
        (@unsafe.Pointer.To<@string>(fʗ23(@unsafe.Pointer.FromPinnedBox(ndʗ11.Ꮡname)))).Value = "new";
        fmt.Println("field string", ndʗ11.name);
    });
    var ndʗ12 = nd;
    @try("field offset", [GoFunc("main.func26")] () => {
        fmt.Println("field offset", ~@unsafe.Pointer.To<uintptr>((@unsafe.Pointer)(num(@unsafe.Pointer.FromPinnedBox(ndʗ12)) + /* unsafe.Offsetof(nd.w) */ (uintptr)16)));
    });
    var ndʗ13 = nd;
    @try("field offset ptr", [GoFunc("main.func27")] () => {
        fmt.Println("field offset ptr", (~@unsafe.Pointer.To<ж<node>>((@unsafe.Pointer)(num(@unsafe.Pointer.FromPinnedBox(ndʗ13)) + /* unsafe.Offsetof(nd.next) */ (uintptr)8))) == ndʗ13);
    });
    ref var es = ref heap<slice<ж<node>>>(slice<ж<node>>([nd, Ꮡ(new node(n: 2, name: "two")), Ꮡ(new node(n: 3))]), out var Ꮡes);
    var fʗ24 = f;
    @try("elem", [GoFunc("main.func28")] () => {
        fmt.Println("elem", (~@unsafe.Pointer.To<ж<node>>(fʗ24(@unsafe.Pointer.FromBox(Ꮡ(Ꮡes.ValueSlot, 1))))).name);
    });
    @try("elem gc", [GoFunc("main.func29")] () => {
        var x = num(@unsafe.Pointer.FromBox(Ꮡ(Ꮡes.ValueSlot, 1)));
        gc();
        fmt.Println("elem gc", x == num(@unsafe.Pointer.FromBox(Ꮡ(Ꮡes.ValueSlot, 1))), (~@unsafe.Pointer.To<ж<node>>((@unsafe.Pointer)x)).name);
    });
    var fʗ25 = f;
    @try("elem store", [GoFunc("main.func30")] () => {
        (@unsafe.Pointer.To<ж<node>>(fʗ25(@unsafe.Pointer.FromBox(Ꮡ(Ꮡes.ValueSlot, 2))))).ValueSlot = Ꮡes.ValueSlot[1];
        gc();
        fmt.Println("elem store", Ꮡes.ValueSlot[2].name);
    });
    @try("elem step", [GoFunc("main.func31")] () => {
        var evalᴛ4 = num(@unsafe.Pointer.FromBox(Ꮡ(Ꮡes.ValueSlot, 0)));
        var evalᴛ5 = num(@unsafe.Pointer.FromBox(Ꮡ(Ꮡes.ValueSlot, 2)));
        var evalᴛ6 = num(@unsafe.Pointer.FromBox(Ꮡ(Ꮡes.ValueSlot, 0)));
        fmt.Println("elem step", (~@unsafe.Pointer.To<ж<node>>((@unsafe.Pointer)(evalᴛ4 + 8))).name, evalᴛ5 - evalᴛ6);
    });
    var us = slice<@unsafe.Pointer>([pp, @unsafe.Pointer.FromPinnedBox(nd)]);
    var fʗ26 = f;
    var usʗ1 = us;
    @try("elem unsafe", [GoFunc("main.func32")] () => {
        fmt.Println("elem unsafe", ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(fʗ26(@unsafe.Pointer.FromBox(Ꮡ(usʗ1, 0)))))));
    });
    var ss = slice<@string>(["x", "y"]);
    var fʗ27 = f;
    var ssʗ1 = ss;
    @try("elem string", [GoFunc("main.func33")] () => {
        fmt.Println("elem string", ~@unsafe.Pointer.To<@string>(fʗ27(@unsafe.Pointer.FromPinnedBox(Ꮡ(ssʗ1, 1)))));
    });
    var ns = slice<node>([new(n: 1), new(n: 2, name: "b")]);
    var fʗ28 = f;
    var nsʗ1 = ns;
    @try("elem struct", [GoFunc("main.func34")] () => {
        fmt.Println("elem struct", (@unsafe.Pointer.To<node>(fʗ28(@unsafe.Pointer.FromPinnedBox(Ꮡ(nsʗ1, 1))))).name);
    });
    var fʗ29 = f;
    var nsʗ2 = ns;
    @try("elem struct field", [GoFunc("main.func35")] () => {
        fmt.Println("elem struct field", ~@unsafe.Pointer.To<@string>(fʗ29(@unsafe.Pointer.FromPinnedBox(Ꮡ(nsʗ2, 1).Ꮡname))));
    });

    var w = slice<uintptr>([1, 2, 3]);
    var fʗ30 = f;
    var wʗ1 = w;
    @try("word elem", [GoFunc("main.func36")] () => {
        @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(fʗ30(@unsafe.Pointer.FromBox(Ꮡ(wʗ1, 1)))), default);
        fmt.Println("word elem", wʗ1, (uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(fʗ30(@unsafe.Pointer.FromBox(Ꮡ(wʗ1, 2)))))));
    });
    @try("word interior", [GoFunc("main.func37")] () => {
        ref var t = ref heap<three>(new three(1, 2, 3), out var Ꮡt);
        fmt.Println("word interior", (uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>((@unsafe.Pointer)(num(@unsafe.Pointer.FromPinnedBox(Ꮡt)) + 8)))));
    });
    @try("word bytes", [GoFunc("main.func38")] () => {
        ref var b = ref heap(new array<byte>(32), out var Ꮡb);
        b[8] = 5;
        fmt.Println("word bytes", (uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>((@unsafe.Pointer)(num(@unsafe.Pointer.FromPinnedBox(Ꮡb)) + 8)))));
    });
    var fʗ31 = f;
    @try("word global", [GoFunc("main.func39")] () => {
        global[2] = 6;
        fmt.Println("word global", (uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(fʗ31(@unsafe.Pointer.FromBox(Ꮡglobal.at<uintptr>(2)))))));
    });
    var fʗ32 = f;
    @try("word var", [GoFunc("main.func40")] () => {
        ref var v = ref heap<uintptr>((uintptr)12, out var Ꮡv);
        fmt.Println("word var", (uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(fʗ32(@unsafe.Pointer.FromBox(Ꮡv))))));
    });
    var fʗ33 = f;
    var wʗ2 = w;
    @try("word pinned", [GoFunc("main.func41")] () => { GoFrame ᒐ = default; try {
        ref var pin = ref heap(new runtime.Pinner(), out var Ꮡpin);
        Ꮡpin.Value.Pin(Ꮡ(wʗ2, 0));
        defer(Ꮡpin.Unpin, ref ᒐ);
        fmt.Println("word pinned", (uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(fʗ33(@unsafe.Pointer.FromBox(Ꮡ(wʗ2, 2)))))));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    var fʗ34 = f;
    @try("atomic var", [GoFunc("main.func42")] () => {
        fmt.Println("atomic var", ~@unsafe.Pointer.To<nint>(atomic.LoadPointer(@unsafe.Pointer.To<@unsafe.Pointer>(fʗ34(@unsafe.Pointer.FromBox(Ꮡpp))))));
    });
    var fʗ35 = f;
    @try("atomic store", [GoFunc("main.func43")] () => {
        ref var m = ref heap<nint>(13, out var Ꮡm);
        atomic.StorePointer(@unsafe.Pointer.To<@unsafe.Pointer>(fʗ35(@unsafe.Pointer.FromBox(Ꮡpp))), @unsafe.Pointer.FromPinnedBox(Ꮡm));
        gc();
        fmt.Println("atomic store", ~@unsafe.Pointer.To<nint>(Ꮡpp.Value));
    });
    var fʗ36 = f;
    @try("atomic word", [GoFunc("main.func44")] () => {
        ref var v = ref heap<uintptr>((uintptr)3, out var Ꮡv);
        atomic.StorePointer(@unsafe.Pointer.To<@unsafe.Pointer>(fʗ36(@unsafe.Pointer.FromBox(Ꮡv))), nil);
        var evalᴛ7 = fʗ36(@unsafe.Pointer.FromBox(Ꮡv));
        var evalᴛ8 = atomic.LoadPointer(@unsafe.Pointer.To<@unsafe.Pointer>(evalᴛ7));
        fmt.Println("atomic word", v, evalᴛ8 == nil);
    });
    var fʗ37 = f;
    var ndʗ14 = nd;
    @try("global ptr", [GoFunc("main.func45")] () => {
        globalPtr = @unsafe.Pointer.FromPinnedBox(ndʗ14);
        fmt.Println("global ptr", @unsafe.Pointer.To<node>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(fʗ37(@unsafe.Pointer.FromBox(ᏑglobalPtr))))) == ndʗ14);
    });
    var fʗ38 = f;
    var ndʗ15 = nd;
    @try("global field", [GoFunc("main.func46")] () => {
        globalNode.next = ndʗ15;
        fmt.Println("global field", ~@unsafe.Pointer.To<ж<node>>(fʗ38(@unsafe.Pointer.FromBox(ᏑglobalNode.Ꮡnext))) == ndʗ15);
    });
    var ndʗ16 = nd;
    @try("equal", [GoFunc("main.func47")] () => {
        @unsafe.Pointer a = @unsafe.Pointer.FromPinnedBox(ndʗ16);
        @unsafe.Pointer b = @unsafe.Pointer.FromPinnedBox(ndʗ16.nilcheck());
        var evalᴛ9 = num(a);
        var evalᴛ10 = num(b);
        var evalᴛ11 = evalᴛ9 == evalᴛ10;
        var evalᴛ12 = num(a);
        var evalᴛ13 = (uintptr)ndʗ16 == evalᴛ12;
        var evalᴛ14 = num(@unsafe.Pointer.FromBox(Ꮡpp));
        var evalᴛ15 = (uintptr)@unsafe.Pointer.FromBox(Ꮡpp) == evalᴛ14;
        var evalᴛ16 = num(@unsafe.Pointer.FromBox(Ꮡ(Ꮡes.ValueSlot, 1)));
        fmt.Println("equal", evalᴛ11, evalᴛ13, evalᴛ15, (uintptr)@unsafe.Pointer.FromBox(Ꮡ(Ꮡes.ValueSlot, 1)) == evalᴛ16);
    });
    var ndʗ17 = nd;
    @try("printed", [GoFunc("main.func48")] () => {
        fmt.Println("printed", fmt.Sprintf("%p"u8, ndʗ17.OrTypedNil()) == fmt.Sprintf("%#x"u8, num(@unsafe.Pointer.FromPinnedBox(ndʗ17))), fmt.Sprintf("%p"u8, Ꮡ(Ꮡes.ValueSlot, 1)) == fmt.Sprintf("%#x"u8, num(@unsafe.Pointer.FromBox(Ꮡ(Ꮡes.ValueSlot, 1)))));
    });
    var ndʗ18 = nd;
    @try("field gc", [GoFunc("main.func49")] () => {
        var (y, z) = (num(@unsafe.Pointer.FromBox(ndʗ18.Ꮡnext)), num(@unsafe.Pointer.FromPinnedBox(ndʗ18)));
        gc();
        churn();
        gc();
        fmt.Println("field gc", ~@unsafe.Pointer.To<ж<node>>((@unsafe.Pointer)y) == ndʗ18, @unsafe.Pointer.To<node>((@unsafe.Pointer)z) == ndʗ18);
        fmt.Println("field gc again", y == num(@unsafe.Pointer.FromBox(ndʗ18.Ꮡnext)));
    });
    var nsʗ3 = ns;
    @try("elem all gc", [GoFunc("main.func50")] () => {
        slice<uintptr> xs = default;
        foreach (var i in range(len(nsʗ3))) {
            xs = append(xs, num(@unsafe.Pointer.FromPinnedBox(Ꮡ(nsʗ3, i))), num(@unsafe.Pointer.FromPinnedBox(Ꮡ(nsʗ3, i).Ꮡname)));
        }
        gc();
        churn();
        gc();
        fmt.Println("elem all gc", (@unsafe.Pointer.To<node>((@unsafe.Pointer)xs[0])).n, (@unsafe.Pointer.To<node>((@unsafe.Pointer)xs[2])).n, ~@unsafe.Pointer.To<@string>((@unsafe.Pointer)xs[3]));
    });
    @try("local number", [GoFunc("main.func51")] () => {
        var x = num(@unsafe.Pointer.FromPinnedBox(Ꮡes));
        gc();
        fmt.Println("local number", len(~@unsafe.Pointer.To<slice<ж<node>>>((@unsafe.Pointer)x)));
    });
    var fʗ39 = f;
    var ndʗ19 = nd;
    @try("slot swap", [GoFunc("main.func52")] () => {
        ref var a = ref heap<@unsafe.Pointer>(out var Ꮡa);
        a = @unsafe.Pointer.FromPinnedBox(Ꮡn);
        @unsafe.Pointer b = @unsafe.Pointer.FromPinnedBox(ndʗ19);
        var x = @unsafe.Pointer.To<@unsafe.Pointer>(fʗ39(@unsafe.Pointer.FromBox(Ꮡa)));
        @unsafe.Pointer old = atomic.SwapPointer(x, b);
        fmt.Println("slot swap", old == @unsafe.Pointer.FromPinnedBox(Ꮡn), a == b, atomic.CompareAndSwapPointer(x, b, old), ~@unsafe.Pointer.To<nint>(a));
    });
    var fʗ40 = f;
    @try("pointer to pointer", [GoFunc("main.func53")] () => {
        ref var q = ref heap<ж<nint>>(Ꮡn, out var Ꮡq);
        ref var qq = ref heap<ж<ж<nint>>>(Ꮡq, out var Ꮡqq);
        fmt.Println("pointer to pointer", ((~@unsafe.Pointer.To<ж<ж<nint>>>(fʗ40(@unsafe.Pointer.FromBox(Ꮡqq)))).ValueSlot).Value);
    });
    runtime.KeepAlive(nd.OrTypedNil());
    runtime.KeepAlive(ns);
    runtime.KeepAlive(es);
}

internal static slice<slice<ж<node>>> sink;

internal static void churn() {
    foreach (var i in range(2000)) {
        sink = append(sink, new slice<ж<node>>(1 + i % 50));
    }
    sink = default;
}

} // end main_package
