namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using testing = testing_package;
using @unsafe = unsafe_package;

partial class main_package {

internal static bool sinkBool;
internal static @string sinkStr;

internal static void equalityArm() {
    ref var a = ref heap<nint>(out var Ꮡa);
    a = 1;
    ref var b = ref heap<nint>(out var Ꮡb);
    b = 1;
    var (p, q, r) = (new PT(Ꮡa), new PT(Ꮡa), new PT(Ꮡb));
    var m = new map<PT, @string>{[p] = "a"};
    m[r] = "b";
    PT none = default;
    var mʗ1 = m;
    var noneʗ1 = none;
    var pʗ1 = p;
    var qʗ1 = q;
    var rʗ1 = r;
    arm("equality", [GoFunc("equalityArm.func1")] () => fmt.Sprint(pʗ1 == qʗ1, pʗ1 == rʗ1, mʗ1[qʗ1], mʗ1[rʗ1], len(mʗ1), mʗ1[noneʗ1] == ""));
    var mʗ2 = m;
    var pʗ2 = p;
    var qʗ2 = q;
    arm("equality allocs", [GoFunc("equalityArm.func2")] () => {
        var mʗ3 = mʗ2;
        var pʗ3 = pʗ2;
        var qʗ3 = qʗ2;
        return fmt.Sprint(testing.AllocsPerRun(100, [GoFunc("equalityArm.func2.1")] () => {
            sinkBool = pʗ3 == qʗ3;
            sinkStr = mʗ3[qʗ3];
        }));
    });
}

internal static void assertArm() {
    ref var x = ref heap<nint>(6, out var Ꮡx);
    ref var i = ref heap<any>(out var Ꮡi);

    i = new PT(Ꮡx);
    arm("assert", [GoFunc("assertArm.func1")] () => {
        var (q, ok) = Ꮡi.ValueSlot._<PT>(ᐧ);
        var (_, isPtr) = Ꮡi.ValueSlot._<ж<nint>>(ᐧ);
        @string kind = "other";
        switch (Ꮡi.ValueSlot.type()) {
        case ж<nint>: {
            kind = "*int";
            break;
        }
        case PT: {
            kind = "PT";
            break;
        }}

        return fmt.Sprint(q.Value, ok, isPtr, kind);
    });
    arm("header", [GoFunc("assertArm.func2")] () => {
        var words = @unsafe.Pointer.To<array<@unsafe.Pointer>>(@unsafe.Pointer.FromPinnedBox(Ꮡi));
        return fmt.Sprint(words.Value[1] == @unsafe.Pointer.FromPinnedBox(Ꮡx));
    });
}

internal static void reflectArm() {
    ref var x = ref heap<nint>(out var Ꮡx);
    x = 3;
    ref var y = ref heap<nint>(out var Ꮡy);
    y = 11;
    var p = new PT(Ꮡx);
    ref var v = ref heap<reflect.Value>(reflect.ValueOf(p), out var Ꮡv);
    var t = v.Type();
    var tʗ1 = t;
    var vʗ1 = v;
    arm("reflect value", [GoFunc("reflectArm.func1")] () => {
        var evalᴛ1 = tʗ1.Kind();
        var evalᴛ2 = tʗ1.Elem();
        var evalᴛ3 = evalᴛ2.Kind();
        var evalᴛ4 = vʗ1.Pointer();
        var evalᴛ5 = evalᴛ4 == (uintptr)Ꮡx;
        var evalᴛ6 = vʗ1.Elem();
        var evalᴛ7 = evalᴛ6.Int();
        var evalᴛ8 = vʗ1.IsNil();
        return fmt.Sprint(tʗ1, evalᴛ1, evalᴛ3, evalᴛ5, evalᴛ7, evalᴛ8);
    });
    var tʗ2 = t;
    arm("reflect methods", [GoFunc("reflectArm.func2")] () => {
        var (_, found) = tʗ2.MethodByName("DerefOrNull");
        return fmt.Sprint(tʗ2.NumMethod(), reflect.PointerTo(tʗ2).NumMethod(), found);
    });
    arm("reflect set", [GoFunc("reflectArm.func3")] () => {
        ref var hold = ref heap<PT>(out var Ꮡhold);
        reflect.ValueOf(Ꮡhold).Elem().Set(reflect.ValueOf(new PT(Ꮡy)));
        return fmt.Sprint(Ꮡhold.ValueSlot.Value);
    });
    var tʗ3 = t;
    var vʗ2 = v;
    arm("reflect New", [GoFunc("reflectArm.func4")] () => {
        var n = reflect.New(tʗ3);
        n.Elem().Set(vʗ2);
        var evalᴛ9 = n.Elem();
        var evalᴛ10 = evalᴛ9.Interface();
        var evalᴛ11 = evalᴛ10._<PT>();
        var evalᴛ12 = reflect.Zero(tʗ3);
        var evalᴛ13 = evalᴛ12.IsNil();
        return fmt.Sprint(evalᴛ11.Value, evalᴛ13);
    });
    var tʗ4 = t;
    var vʗ3 = v;
    arm("reflect ArrayOf", [GoFunc("reflectArm.func5")] () => {
        var a = reflect.New(reflect.ArrayOf(2, tʗ4)).Elem();
        a.Index(1).Set(vʗ3);
        var evalᴛ14 = a.Type();
        var evalᴛ15 = a.Index(1);
        var evalᴛ16 = evalᴛ15.Interface();
        var evalᴛ17 = evalᴛ16._<PT>();
        var evalᴛ18 = a.Index(0);
        var evalᴛ19 = evalᴛ18.IsNil();
        return fmt.Sprint(evalᴛ14, evalᴛ17.Value, evalᴛ19);
    });
    var tʗ5 = t;
    var vʗ4 = v;
    arm("reflect SliceOf", [GoFunc("reflectArm.func6")] () => {
        var s = reflect.MakeSlice(reflect.SliceOf(tʗ5), 2, 2);
        s.Index(0).Set(vʗ4);
        var evalᴛ20 = s.Type();
        var evalᴛ21 = s.Index(0);
        var evalᴛ22 = evalᴛ21.Interface();
        var evalᴛ23 = evalᴛ22._<PT>();
        var evalᴛ24 = s.Index(1);
        var evalᴛ25 = evalᴛ24.IsNil();
        return fmt.Sprint(evalᴛ20, evalᴛ23.Value, evalᴛ25);
    });
    var tʗ6 = t;
    var vʗ5 = v;
    arm("reflect MapOf", [GoFunc("reflectArm.func7")] () => {
        var evalᴛ26 = reflect.TypeOf((nint)0);
        var m = reflect.MakeMap(reflect.MapOf(tʗ6, evalᴛ26));
        var evalᴛ27 = reflect.ValueOf((nint)5);
        m.SetMapIndex(vʗ5, evalᴛ27);
        return fmt.Sprint(m.Type(), m.Len(), m.MapIndex(reflect.ValueOf(new PT(Ꮡx))).Int());
    });
    var tʗ7 = t;
    var vʗ6 = v;
    arm("reflect ChanOf", [GoFunc("reflectArm.func8")] () => {
        var c = reflect.MakeChan(reflect.ChanOf(reflect.BothDir, tʗ7), 1);
        c.Send(vʗ6);
        var (got, ok) = c.Recv();
        return fmt.Sprint(c.Type(), got.Interface()._<PT>().Value, ok);
    });
    var tʗ8 = t;
    var vʗ7 = v;
    arm("reflect StructOf", [GoFunc("reflectArm.func9")] () => {
        var s = reflect.New(reflect.StructOf([new(Name: "P", Type: tʗ8)])).Elem();
        s.Field(0).Set(vʗ7);
        return fmt.Sprint(s.Type(), s.Field(0).Interface()._<PT>().Value);
    });
}

partial struct holder2 {
    internal holder h;
}

internal static void holderArm() {
    ref var n = ref heap<nint>(out var Ꮡn);
    n = 7;
    ref var m = ref heap<nint>(out var Ꮡm);
    m = 8;
    arm("holder read", [GoFunc("holderArm.func1")] () => {
        ref var h = ref heap<holder>(new holder(Ꮡn), out var Ꮡh);
        var q = Ꮡh.Reinterpret<holder, ж<nint>>();
        return fmt.Sprint((q.ValueSlot).Value);
    });
    arm("holder write", [GoFunc("holderArm.func2")] () => {
        ref var h = ref heap<holder>(new holder(Ꮡn), out var Ꮡh);
        var q = Ꮡh.Reinterpret<holder, ж<nint>>();
        global::go.golib.HeaderStore.StoreSlot(q, Ꮡm);
        return fmt.Sprint(h.p.Value);
    });
    arm("nested holder", [GoFunc("holderArm.func3")] () => {
        ref var hh = ref heap<holder2>(new holder2(new holder(Ꮡn)), out var Ꮡhh);
        var q = Ꮡhh.Reinterpret<holder2, ж<nint>>();
        nint r = (q.ValueSlot).Value;
        global::go.golib.HeaderStore.StoreSlot(q, Ꮡm);
        return fmt.Sprint(r, hh.h.p.Value);
    });
    arm("word view", [GoFunc("holderArm.func4")] () => {
        ref var pt = ref heap<PT>(new PT(Ꮡn), out var Ꮡpt);
        var w = Ꮡpt.Reinterpret<PT, uintptr>();
        var q = w.Reinterpret<uintptr, ж<nint>>();
        nint r = (q.ValueSlot).Value;
        global::go.golib.HeaderStore.StoreSlot(q, Ꮡm);
        return fmt.Sprint(r, pt.Value);
    });
    arm("word view *int", [GoFunc("holderArm.func5")] () => {
        ref var ip = ref heap<ж<nint>>(Ꮡn, out var Ꮡip);
        var w = Ꮡip.Reinterpret<ж<nint>, uintptr>();
        var q = w.Reinterpret<uintptr, ж<nint>>();
        nint r = (q.ValueSlot).Value;
        global::go.golib.HeaderStore.StoreSlot(q, Ꮡm);
        return fmt.Sprint(r, ip.Value);
    });
    arm("word view holder", [GoFunc("holderArm.func6")] () => {
        ref var h = ref heap<holder>(new holder(Ꮡn), out var Ꮡh);
        var w = Ꮡh.Reinterpret<holder, uintptr>();
        var q = w.Reinterpret<uintptr, ж<nint>>();
        nint r = (q.ValueSlot).Value;
        global::go.golib.HeaderStore.StoreSlot(q, Ꮡm);
        return fmt.Sprint(r, h.p.Value);
    });
    arm("reflect NewAt", [GoFunc("holderArm.func7")] () => {
        ref var pt = ref heap<PT>(new PT(Ꮡn), out var Ꮡpt);
        var v = reflect.NewAt(reflect.TypeOf((ж<nint>)nil), @unsafe.Pointer.FromBox(Ꮡpt));
        var r = v.Elem().Elem().Int();
        v.Elem().Set(reflect.ValueOf(Ꮡm));
        return fmt.Sprint(r, pt.Value);
    });
    arm("reflect NewAt holder", [GoFunc("holderArm.func8")] () => {
        ref var h = ref heap<holder>(new holder(Ꮡn), out var Ꮡh);
        var v = reflect.NewAt(reflect.TypeOf((ж<nint>)nil), @unsafe.Pointer.FromPinnedBox(Ꮡh));
        var r = v.Elem().Elem().Int();
        v.Elem().Set(reflect.ValueOf(Ꮡm));
        return fmt.Sprint(r, h.p.Value);
    });
}

partial struct withPT {
    internal PT a;
    internal nint b;
}

partial struct withIP {
    internal ж<nint> a;
    internal nint b;
}

partial struct pairInts {
    internal nint a, b;
}

partial struct holdsInt {
    internal ж<nint> p;
    internal nint k;
}

internal static @string /*out*/ honestB(Func<nint> read) { @string @out = default; GoFrame ᒐ = default; try {
    defer([GoFunc("honestB.func1")] () => {
        var r = recover(); if (r != nil) {
            @out = "ok";
        }
    }, ref ᒐ);
    nint b = read(); if (b != 5) {
        @out = fmt.Sprint("b read as ", b); goto ᒐdone;
    }
    @out = "ok";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return @out; }

internal static void layoutArm() {
    ref var n = ref heap<nint>(7, out var Ꮡn);
    arm("struct view var", [GoFunc("layoutArm.func1")] () => {
        ref var w = ref heap<withPT>(new withPT(new PT(Ꮡn), 5), out var Ꮡw);
        return honestB([GoFunc("layoutArm.func1.1")] () => (Ꮡw.Reinterpret<withPT, withIP>()).b);
    });
    arm("struct view elem", [GoFunc("layoutArm.func2")] () => {
        var s = slice<withPT>([new(new PT(Ꮡn), 5)]);
        var sʗ1 = s;
        return honestB([GoFunc("layoutArm.func2.1")] () => (Ꮡ(sʗ1, 0).Reinterpret<withPT, withIP>()).b);
    });
    arm("struct view back", [GoFunc("layoutArm.func3")] () => {
        ref var w = ref heap<withIP>(new withIP(Ꮡn, 5), out var Ꮡw);
        return honestB([GoFunc("layoutArm.func3.1")] () => (Ꮡw.Reinterpret<withIP, withPT>()).b);
    });
    arm("struct view scalar", [GoFunc("layoutArm.func4")] () => {
        ref var w = ref heap<withPT>(new withPT(new PT(Ꮡn), 5), out var Ꮡw);
        var v = Ꮡw.Reinterpret<withPT, withIP>();
        nint r = v.b;
        v.b = 6;
        var p = v.Ꮡb;
        return fmt.Sprint(r, " ", w.b, " ", p.Value);
    });
    arm("struct view inline", [GoFunc("layoutArm.func5")] () => {
        ref var w = ref heap<withPT>(new withPT(new PT(Ꮡn), 5), out var Ꮡw);
        nint r = (Ꮡw.Reinterpret<withPT, withIP>()).b;
        (Ꮡw.Reinterpret<withPT, withIP>()).b = 6;
        var p = Ꮡw.Reinterpret<withPT, withIP>().Ꮡb;
        return fmt.Sprint(r, " ", w.b, " ", p.Value);
    });
    arm("slice of a variable", [GoFunc("layoutArm.func6")] () => {
        ref var k = ref heap<nint>(7, out var Ꮡk);
        var s = @unsafe.Slice(Ꮡk, 1);
        s[0] = 9;
        nint r = k;
        k = 11;
        return fmt.Sprint(len(s), r, s[0]);
    });
    arm("slice of a pointer, n 0", [GoFunc("layoutArm.func7")] () => {
        ref var x = ref heap<ж<nint>>(Ꮡn, out var Ꮡx);
        var s = @unsafe.Slice(Ꮡx, 0);
        return fmt.Sprint(len(s), cap(s), s == nil);
    });
    arm("slice of a field", [GoFunc("layoutArm.func8")] () => {
        ref var st = ref heap<pairInts>(new pairInts(1, 2), out var Ꮡst);
        var s = @unsafe.Slice(Ꮡst.Ꮡb, 1);
        s[0] = 9;
        nint r = st.b;
        st.b = 4;
        var evalᴛ1 = Ꮡ(s, 0) == Ꮡst.Ꮡb;
        var evalᴛ2 = @unsafe.SliceData(s);
        return fmt.Sprint(r, " ", s[0], " ", st.a, " ", evalᴛ1, " ", evalᴛ2 == Ꮡst.Ꮡb);
    });
    arm("slice of a variable, its pointer", [GoFunc("layoutArm.func9")] () => {
        ref var k = ref heap<nint>(7, out var Ꮡk);
        var s = @unsafe.Slice(Ꮡk, 1);
        return fmt.Sprint(Ꮡ(s, 0) == Ꮡk, " ", @unsafe.SliceData(s) == Ꮡk);
    });
    arm("slice of a field beside a pointer", [GoFunc("layoutArm.func10")] () => honestB([GoFunc("layoutArm.func10.1")] () => {
            ref var h = ref heap<holdsInt>(new holdsInt(Ꮡn, 1), out var Ꮡh);
            var s = @unsafe.Slice(Ꮡh.Ꮡk, 1);
            s[0] = 5;
            return h.k;
        }));
    arm("slice of an array variable", [GoFunc("layoutArm.func11")] () => honestB([GoFunc("layoutArm.func11.1")] () => {
            ref var a = ref heap(new array<nint>(2), out var Ꮡa);
            var s = @unsafe.Slice(Ꮡa, 1);
            s[0][1] = 5;
            return a[1];
        }));
}

} // end main_package
