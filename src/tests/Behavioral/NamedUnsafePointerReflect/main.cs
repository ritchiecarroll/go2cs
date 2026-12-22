namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct UP /*global::go.unsafe_package.Pointer*/;
partial struct UQ /*global::go.unsafe_package.Pointer*/;

partial struct holder {
    public nint N;
    public UP P;
    public @unsafe.Pointer Up;
}

internal static void @try(@string name, Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "PANIC", r);
        }
    }, ref ᒐ);
    var evalᴛ1 = f();
    fmt.Println(name, evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial struct main_one /*dyn*/ {
    public @unsafe.Pointer U;
}

internal static void main() {
    ref var n = ref heap<nint>(7, out var Ꮡn);
    @unsafe.Pointer u = @unsafe.Pointer.FromPinnedBox(Ꮡn);
    var upT = reflect.TypeOf((UP)default);
    var upTʗ1 = upT;
    @try("typeof kind", [GoFunc("main.func1")] () => {
        var evalᴛ1 = upTʗ1.Kind();
        var evalᴛ2 = upTʗ1.Name();
        var evalᴛ3 = upTʗ1.Size();
        return fmt.Sprint(evalᴛ1, " ", upTʗ1, " ", evalᴛ2, " ", evalᴛ3);
    });
    var upTʗ2 = upT;
    @try("comparable", [GoFunc("main.func2")] () => fmt.Sprint(upTʗ2.Comparable(), upTʗ2.Align(), upTʗ2.PkgPath()));
    @try("valueof kind", [GoFunc("main.func3")] () => fmt.Sprint(reflect.ValueOf((UP)u).Kind()));
    var upTʗ3 = upT;
    @try("convertible", [GoFunc("main.func4")] () => {
        var evalᴛ4 = reflect.TypeOf(@unsafe.Pointer.OrTypedNil(u));
        var evalᴛ5 = evalᴛ4.ConvertibleTo(upTʗ3);
        var evalᴛ6 = reflect.TypeOf(@unsafe.Pointer.OrTypedNil(u));
        var evalᴛ7 = upTʗ3.ConvertibleTo(evalᴛ6);
        var evalᴛ8 = ((UQ)default);
        var evalᴛ9 = reflect.TypeOf(evalᴛ8);
        var evalᴛ10 = upTʗ3.ConvertibleTo(evalᴛ9);
        var evalᴛ11 = reflect.TypeOf(@unsafe.Pointer.OrTypedNil(u));
        var evalᴛ12 = evalᴛ11.AssignableTo(upTʗ3);
        var evalᴛ13 = ((UQ)default);
        var evalᴛ14 = reflect.TypeOf(evalᴛ13);
        return fmt.Sprint(evalᴛ5, evalᴛ7, evalᴛ10, evalᴛ12, upTʗ3.AssignableTo(evalᴛ14));
    });
    var upTʗ4 = upT;
    @try("convert kind", [GoFunc("main.func5")] () => fmt.Sprint(reflect.ValueOf(@unsafe.Pointer.OrTypedNil(u)).Convert(upTʗ4).Kind()));
    var upTʗ5 = upT;
    @try("convert value", [GoFunc("main.func6")] () => fmt.Sprint(reflect.ValueOf(@unsafe.Pointer.OrTypedNil(u)).Convert(upTʗ5).Interface()._<UP>() == ((UP)u)));
    @try("convert back", [GoFunc("main.func7")] () => fmt.Sprint(reflect.ValueOf((UP)u).Convert(reflect.TypeOf(@unsafe.Pointer.OrTypedNil(u))).Interface()._<@unsafe.Pointer>() == u));
    @try("convert sibling", [GoFunc("main.func8")] () => fmt.Sprint(reflect.ValueOf((UP)u).Convert(reflect.TypeOf((UQ)default)).Interface()._<UQ>() == ((UQ)u)));
    var upTʗ6 = upT;
    @try("convert nil", [GoFunc("main.func9")] () => {
        var v = reflect.ValueOf(@unsafe.Pointer.OrTypedNil((@unsafe.Pointer)default)).Convert(upTʗ6);
        return fmt.Sprint(v.Kind(), v.IsNil(), v.IsZero(), v.Type());
    });
    @try("unsafepointer", [GoFunc("main.func10")] () => fmt.Sprint(reflect.ValueOf((UP)u).UnsafePointer() == u));
    @try("pointer", [GoFunc("main.func11")] () => fmt.Sprint(reflect.ValueOf((UP)u).Pointer() == (uintptr)u));
    @try("isnil", [GoFunc("main.func12")] () => fmt.Sprint(reflect.ValueOf((UP)u).IsNil(), reflect.ValueOf((UP)default).IsNil(), reflect.ValueOf((UP)u).IsZero(), reflect.ValueOf((UP)default).IsZero()));
    var upTʗ7 = upT;
    @try("zero", [GoFunc("main.func13")] () => {
        var z = reflect.Zero(upTʗ7);
        return fmt.Sprint(z.Kind(), z.IsNil(), z.Interface()._<UP>() == default);
    });
    var upTʗ8 = upT;
    @try("new", [GoFunc("main.func14")] () => {
        var p = reflect.New(upTʗ8);
        p.Elem().Set(reflect.ValueOf((UP)u));
        return fmt.Sprint(p.Elem().Kind(), p.Interface()._<ж<UP>>().Value == ((UP)u));
    });
    var upTʗ9 = upT;
    @try("new set raw", [GoFunc("main.func15")] () => {
        var p = reflect.New(upTʗ9);
        p.Elem().Set(reflect.ValueOf(@unsafe.Pointer.OrTypedNil(u)));
        return fmt.Sprint(p.Interface()._<ж<UP>>().Value == ((UP)u));
    });
    var upTʗ10 = upT;
    @try("new setpointer", [GoFunc("main.func16")] () => {
        var p = reflect.New(upTʗ10);
        p.Elem().SetPointer(u);
        return fmt.Sprint(p.Interface()._<ж<UP>>().Value == ((UP)u));
    });
    @try("new raw setpointer", [GoFunc("main.func17")] () => {
        var p = reflect.New(reflect.TypeOf(@unsafe.Pointer.OrTypedNil(u))).Elem();
        p.SetPointer(u);
        return fmt.Sprint(p.UnsafePointer() == u);
    });
    @try("new raw set", [GoFunc("main.func18")] () => {
        var p = reflect.New(reflect.TypeOf(@unsafe.Pointer.OrTypedNil(u))).Elem();
        p.Set(reflect.ValueOf(@unsafe.Pointer.OrTypedNil(u)));
        return fmt.Sprint(p.UnsafePointer() == u, p.Interface()._<@unsafe.Pointer>() == u);
    });
    @try("field", [GoFunc("main.func19")] () => {
        ref var h = ref heap<holder>(new holder(1, (UP)u, u), out var Ꮡh);
        var v = reflect.ValueOf(Ꮡh).Elem();
        @string s = fmt.Sprint(v.Field(1).Kind(), v.Field(1).UnsafePointer() == u, v.Field(2).UnsafePointer() == u, v.Field(1).IsNil());
        v.Field(1).SetZero();
        return s + fmt.Sprint(Ꮡh.Value.P == default, v.Field(1).IsNil());
    });
    @try("field setpointer", [GoFunc("main.func20")] () => {
        ref var h = ref heap<holder>(new holder(), out var Ꮡh);
        var v = reflect.ValueOf(Ꮡh).Elem();
        v.Field(2).SetPointer(u);
        return fmt.Sprint(Ꮡh.Value.Up == u);
    });
    @try("field named setpointer", [GoFunc("main.func21")] () => {
        ref var h = ref heap<holder>(new holder(), out var Ꮡh);
        var v = reflect.ValueOf(Ꮡh).Elem();
        v.Field(1).SetPointer(u);
        return fmt.Sprint(Ꮡh.Value.P == ((UP)u));
    });
    @try("deepequal", [GoFunc("main.func22")] () => {
        ref var m = ref heap<nint>(7, out var Ꮡm);
        return fmt.Sprint(reflect.DeepEqual((UP)u, (UP)u), reflect.DeepEqual((UP)u, new UP(@unsafe.Pointer.FromPinnedBox(Ꮡm))), reflect.DeepEqual(new holder(1, (UP)u, u), new holder(1, (UP)u, u)), reflect.DeepEqual(new holder(1, (UP)u, u), new holder(1, new UP(@unsafe.Pointer.FromPinnedBox(Ꮡm)), u)));
    });
    @try("value equal", [GoFunc("main.func23")] () => {
        ref var m = ref heap<nint>(7, out var Ꮡm);
        return fmt.Sprint(reflect.ValueOf((UP)u).Equal(reflect.ValueOf((UP)u)), reflect.ValueOf((UP)u).Equal(reflect.ValueOf(new UP(@unsafe.Pointer.FromPinnedBox(Ꮡm)))));
    });
    @try("printf v", [GoFunc("main.func24")] () => fmt.Sprint(fmt.Sprintf("%v"u8, (UP)u) == fmt.Sprintf("%v"u8, @unsafe.Pointer.OrTypedNil(u)), fmt.Sprintf("%p"u8, (UP)u) == fmt.Sprintf("%p"u8, @unsafe.Pointer.OrTypedNil(u)), fmt.Sprintf("%x"u8, (UP)u) == fmt.Sprintf("%x"u8, (uintptr)u)));
    @try("printf nil", [GoFunc("main.func25")] () => fmt.Sprintf("%v %p %+v"u8, (UP)default, (UP)default, new holder()));
    @try("printf plus sharp", [GoFunc("main.func26")] () => fmt.Sprint(fmt.Sprintf("%#v"u8, (UP)u) == fmt.Sprintf("(main.UP)(%#x)"u8, (uintptr)u)));
    @try("map key", [GoFunc("main.func27")] () => {
        var m = new map<UP, nint>{[((UP)u)] = 5};
        var evalᴛ15 = reflect.ValueOf(m);
        var evalᴛ16 = ((UP)u);
        var evalᴛ17 = reflect.ValueOf(evalᴛ16);
        var evalᴛ18 = evalᴛ15.MapIndex(evalᴛ17);
        var evalᴛ19 = reflect.ValueOf(m);
        var evalᴛ20 = evalᴛ19.MapKeys();
        var evalᴛ21 = evalᴛ20[0].Kind();
        return fmt.Sprint(m[((UP)u)], evalᴛ18, evalᴛ21);
    });
    var upTʗ11 = upT;
    @try("slice of", [GoFunc("main.func28")] () => {
        var s = reflect.MakeSlice(reflect.SliceOf(upTʗ11), 2, 2);
        return fmt.Sprint(s.Index(0).Kind(), s.Index(0).IsNil(), s.Type());
    });
    @try("make func", [GoFunc("main.func29")] () => {
        var f = [GoFunc("main.func29.1")] (UP p) => p;
        var r = reflect.ValueOf((f).OrTypedNilFunc()).Call(slice<reflect.Value>([reflect.ValueOf((UP)u)]));
        return fmt.Sprint(r[0].Kind(), r[0].Interface()._<UP>() == ((UP)u));
    });
    @try("set through fields", [GoFunc("main.func30")] () => {
        ref var h = ref heap<holder>(new holder(), out var Ꮡh);
        var v = reflect.ValueOf(Ꮡh).Elem();
        v.Field(1).Set(reflect.ValueOf((UP)u));
        v.Field(2).Set(reflect.ValueOf(@unsafe.Pointer.OrTypedNil(u)));
        return fmt.Sprint(Ꮡh.Value.P == ((UP)u), Ꮡh.Value.Up == u);
    });
    @try("set nil", [GoFunc("main.func31")] () => {
        ref var h = ref heap<holder>(new holder(P: ((UP)u), Up: u), out var Ꮡh);
        var v = reflect.ValueOf(Ꮡh).Elem();
        v.Field(1).SetPointer(nil);
        v.Field(2).SetPointer(nil);
        return fmt.Sprint(Ꮡh.Value.P == default, Ꮡh.Value.Up == nil);
    });
    @try("setpointer on an int", [GoFunc("main.func32")] () => {
        ref var x = ref heap<nint>(1, out var Ꮡx);
        reflect.ValueOf(Ꮡx).Elem().SetPointer(u);
        return "set";
    });
    @try("setpointer unaddressable", [GoFunc("main.func33")] () => {
        reflect.ValueOf((UP)u).SetPointer(u);
        return "set";
    });
    @try("type switch", [GoFunc("main.func34")] () => {
        any a = ((UP)u);
        switch (a.type()) {
        case @unsafe.Pointer v: {
            return "unsafe.Pointer";
        }
        case UP v: {
            return fmt.Sprint("UP ", ~@unsafe.Pointer.To<nint>(v));
        }}
        return "neither";
    });
    @try("a struct of one unsafe.Pointer stays a struct", [GoFunc("main.func35")] () => {
        return fmt.Sprint(reflect.TypeOf(new main_one()).Kind(), reflect.TypeOf(new main_one()).NumField());
    });
    var upTʗ12 = upT;
    @try("array and map of", [GoFunc("main.func36")] () => {
        var t = reflect.ArrayOf(2, upTʗ12);
        var evalᴛ22 = reflect.TypeOf((nint)0);
        var m = reflect.MakeMap(reflect.MapOf(upTʗ12, evalᴛ22));
        m.SetMapIndex(reflect.ValueOf((UP)u), reflect.ValueOf((nint)9));
        return fmt.Sprint(t, t.Size(), " ", m.Type(), m.Interface()._<map<UP, nint>>()[((UP)u)]);
    });
    @try("a pointer variable's address, read back", [GoFunc("main.func37")] () => {
        ref var pk = ref heap<ж<nint>>(Ꮡn, out var Ꮡpk);
        @unsafe.Pointer g = reflect.ValueOf(@unsafe.Pointer.FromBox(Ꮡpk)).UnsafePointer();
        @unsafe.Pointer h = reflect.ValueOf(new UP(@unsafe.Pointer.FromPinnedBox(Ꮡpk))).UnsafePointer();
        return fmt.Sprint((~@unsafe.Pointer.To<ж<nint>>(g)).Value, (~@unsafe.Pointer.To<ж<nint>>(h)).Value, g == h);
    });
    @try("the pointer inside, by address", [GoFunc("main.func38")] () => {
        ref var m = ref heap<nint>(11, out var Ꮡm);
        ref var p = ref heap<UP>((UP)u, out var Ꮡp);
        var @in = Ꮡp.Reinterpret<UP, @unsafe.Pointer>();
        nint before = ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(@in));
        @unsafe.Pointer.StoreWord(@in, @unsafe.Pointer.FromPinnedBox(Ꮡm));
        ref var h = ref heap<holder>(new holder(N: 1, P: ((UP)u)), out var Ꮡh);
        var at = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡh), /* unsafe.Offsetof(h.P) */ (uintptr)8));
        nint held = ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(at));
        @unsafe.Pointer.StoreWord(at, @unsafe.Pointer.FromPinnedBox(Ꮡm));
        ref var q = ref heap<@unsafe.Pointer>(u, out var Ꮡq);
        var @out = Ꮡq.Reinterpret<@unsafe.Pointer, UP>();
        @out.Value = new UP(@unsafe.Pointer.FromPinnedBox(Ꮡm));
        return fmt.Sprint(before, ~@unsafe.Pointer.To<nint>(p), held, ~@unsafe.Pointer.To<nint>(h.P), ~@unsafe.Pointer.To<nint>(q));
    });
    @try("a cleanup whose argument holds the pointer", [GoFunc("main.func39")] () => {
        var big = Ꮡ(new array<nint>(64));
        runtime.AddCleanup(big, [GoFunc("main.func39.1")] (UP _) => {
        }, new UP(@unsafe.Pointer.FromPinnedBox(big)));
        return "added";
    });
    @try("a cleanup whose struct argument holds the pointer", [GoFunc("main.func40")] () => {
        var big = Ꮡ(new array<nint>(64));
        runtime.AddCleanup(big, [GoFunc("main.func40.1")] (holder _) => {
        }, new holder(P: new UP(@unsafe.Pointer.FromPinnedBox(big))));
        return "added";
    });

    runTimePairs();
}

} // end main_package
