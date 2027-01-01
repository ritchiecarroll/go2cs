namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using testing = testing_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct quad /*[4]nint*/;

internal static any sink;

internal static bool costs(Action a, Action b) {
    return testing.AllocsPerRun(100, a) == testing.AllocsPerRun(100, b);
}

internal static partial void row(@string name, any v, reflect.Type want) { GoFrame ᒐ = default; try {
    defer([GoFunc("row.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "PANIC");
        }
    }, ref ᒐ);
    var t = reflect.TypeOf(v);
    fmt.Println(name, t.String(), AreEqual(t, want));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void line(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("line.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "PANIC");
        }
    }, ref ᒐ);
    fmt.Println(name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    var sa = reflect.TypeOf(GoReflect.WithElemDims(new array<byte>[]{}.slice(), 2));
    var psa = reflect.PointerTo(sa);
    var a2 = reflect.TypeOf(new byte[]{}.array(2));

    fmt.Println("-- controls");
    row("1 [][2]byte{{1,2}}", GoReflect.WithElemDims(new array<byte>[]{array<byte>([1, 2])}.slice(), 2), sa);
    row("1b [][2]byte{}", GoReflect.WithElemDims(new array<byte>[]{}.slice(), 2), sa);
    row("2 [2]byte", new byte[]{}.array(2), a2);
    row("3 new([2]byte)", Ꮡ(new array<byte>(2)), reflect.PointerTo(a2));
    row("4 new([]byte)", @new<slice<byte>>(), reflect.TypeOf(@new<slice<byte>>()));
    fmt.Println("11", sa.Elem(), sa.Elem().Len(), psa.Elem().Elem().Len());

    fmt.Println("-- a pointer to a slice of arrays");
    row("5 new([][2]byte)", @newOfDims<slice<array<byte>>>(2L), psa);
    row("6 &[][2]byte{{1,2}}", Ꮡ(GoReflect.WithElemDims(new array<byte>[]{array<byte>([1, 2])}.slice(), 2)).OrTypedNil(2L), psa);
    ref var s6 = ref heap<slice<array<byte>>>(GoReflect.WithElemDims(new array<byte>[]{array<byte>([1, 2])}.slice(), 2), out var Ꮡs6);
    row("6b &s, s live", Ꮡs6.OrTypedNil(2L), psa);
    row("10 new([]([2]byte))", @newOfDims<slice<array<byte>>>(2L), psa);
    ж<slice<array<byte>>> pn = ж<slice<array<byte>>>.NilBoxOfDims(2L);
    row("12 var pn *[][2]byte", pn.OrTypedNil(2L), psa);
    row("13 (*[][2]byte)(nil)", ж<slice<array<byte>>>.NilBoxOfDims(2L), psa);

    fmt.Println("-- reflect.New");
    var v7 = reflect.New(sa).Interface();
    row("7 reflect.New(sa).Interface()", v7, psa);
    var p8 = v7._<ж<slice<array<byte>>>>(2);
    row("8 asserted and re-boxed", p8.OrTypedNil(2L), psa);
    var v9 = reflect.New(sa);
    v9.Elem().Set(reflect.MakeSlice(sa, 0, 0));
    row("9a reflect.New, Set(MakeSlice), asserted, re-boxed", v9.Interface()._<ж<slice<array<byte>>>>(2).OrTypedNil(2L), psa);
    var mk = reflect.TypeOf(GoReflect.WithMapKeyDims(new map<array<int32>, bool>{}, 2));
    var mkʗ1 = mk;
    line("7m reflect.New(map[[2]int32]bool) key len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => reflect.TypeOf(reflect.New(mkʗ1).Interface()).Elem().Key().Len());

    fmt.Println("-- a nil slice or map into an interface");
    row("1c [][2]byte(nil)", (slice<array<byte>>(default)).OrTypedNil(2L), sa);
    slice<array<byte>> sn = default;
    row("1d var sn [][2]byte", sn.OrTypedNil(2L), sa);
    var snʗ1 = sn;
    line("14 %T", [GoFunc("main.func2")] () => fmt.Sprintf("%T %T"u8, snʗ1.OrTypedNil(2L), @newOfDims<slice<array<byte>>>(2L)));
    any x = sn.OrTypedNil(2L);
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<slice<array<byte>>>(out var _, 2): {
        fmt.Println("15 type switch [][2]byte");
        break;
    }
    default: {
        fmt.Println("15 type switch default");
        break;
    }}

    var xʗ1 = x;
    line("15b assert back, len and nil", [GoFunc("main.func3")] () => {
        var s = xʗ1._<slice<array<byte>>>(2);
        return fmt.Sprint(len(s), " ", s == nil);
    });
    map<array<quad>, nint> mn = default;
    row("b3 var mn map[[2]quad]int", mn.OrTypedNilKeyDims([2L, 4L]), reflect.TypeOf(GoReflect.WithMapKeyDims(new map<array<quad>, nint>{}, 2, 4)));
    var mnʗ1 = mn;
    line("b4 nil map key len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => reflect.TypeOf(mnʗ1.OrTypedNilKeyDims([2L, 4L])).Key().Len());
    map<array<byte>, @string> mb = default;
    row("b7 var mb map[[3]byte]string", mb.OrTypedNilKeyDims([3L]), reflect.TypeOf(GoReflect.WithMapKeyDims(new map<array<byte>, @string>{}, 3)));
    slice<ж<array<nint>>> sp = default;
    row("c4 var sp []*[4]int", sp.OrTypedNil(4L), reflect.TypeOf(GoReflect.WithElemDims(slice<ж<array<nint>>>([Ꮡ(new array<nint>(4))]), 4)));

    fmt.Println("-- a live slice or map into an interface costs the conversion alone");
    var lk = GoReflect.WithMapKeyDims(new map<array<byte>, nint>{[array<byte>([1, 2])] = 3}, 2);
    var ls = new map<@string, nint>{["a"] = 3};
    var lkʗ1 = lk;

    var lsʗ1 = ls;
    fmt.Println("e1 live map, key lengths", costs([GoFunc("main.func5")] () => {
        sink = lkʗ1.OrTypedNilKeyDims([2L]);
    }, [GoFunc("main.func6")] () => {
        sink = lsʗ1;
    }));
    var lv = GoReflect.WithMapElemDims(new map<@string, array<array<nint>>>{["a"] = new array<nint>[]{}.array(2, () => new(3))}, 2, 3);
    var lvʗ1 = lv;

    var lsʗ2 = ls;
    fmt.Println("e2 live map, two value lengths", costs([GoFunc("main.func7")] () => {
        sink = lvʗ1.OrTypedNil(2L, 3L);
    }, [GoFunc("main.func8")] () => {
        sink = lsʗ2;
    }));
    var s3 = GoReflect.WithElemDims(new slice<array<array<array<byte>>>>(1, () => new(2, () => new(3, () => new(4)))), 2, 3, 4);
    var s0 = new slice<nint>(1);
    var s3ʗ1 = s3;

    var s0ʗ1 = s0;
    fmt.Println("e3 live slice, three element lengths", costs([GoFunc("main.func9")] () => {
        sink = s3ʗ1.OrTypedNil(2L, 3L, 4L);
    }, [GoFunc("main.func10")] () => {
        sink = s0ʗ1;
    }));
    var s1 = GoReflect.WithElemDims(new slice<array<byte>>(1, () => new(2)), 2);
    var s1ʗ1 = s1;

    var s0ʗ2 = s0;
    fmt.Println("e4 live slice, one element length", costs([GoFunc("main.func11")] () => {
        sink = s1ʗ1.OrTypedNil(2L);
    }, [GoFunc("main.func12")] () => {
        sink = s0ʗ2;
    }));
    var p3 = Ꮡ(new array<array<array<byte>>>(2, () => new(3, () => new(4))));
    var pk = Ꮡ(GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new map<array<byte>, array<nint>>{}, 3), 2));
    var pi = @new<nint>();
    var p3ʗ1 = p3;

    var piʗ1 = pi;
    fmt.Println("e5 live pointer, three lengths", costs([GoFunc("main.func13")] () => {
        sink = p3ʗ1.OrTypedNil(2L, 3L, 4L);
    }, [GoFunc("main.func14")] () => {
        sink = piʗ1.OrTypedNil();
    }));
    var pkʗ1 = pk;

    var piʗ2 = pi;
    fmt.Println("e6 live pointer, a key and a length", costs([GoFunc("main.func15")] () => {
        sink = pkʗ1.OrTypedNilKeyDims([2L], 3L);
    }, [GoFunc("main.func16")] () => {
        sink = piʗ2.OrTypedNil();
    }));

    fmt.Println("-- a nil slice or map into an interface costs what a nil with one length does");
    slice<array<byte>> n1 = default;
    slice<array<array<array<byte>>>> n3 = default;
    var n3ʗ1 = n3;

    var n1ʗ1 = n1;
    fmt.Println("e7 nil slice, three element lengths", costs([GoFunc("main.func17")] () => {
        sink = n3ʗ1.OrTypedNil(2L, 3L, 4L);
    }, [GoFunc("main.func18")] () => {
        sink = n1ʗ1.OrTypedNil(2L);
    }));
    map<@string, array<nint>> nm1 = default;
    map<@string, array<array<nint>>> nm2 = default;
    var nm2ʗ1 = nm2;

    var nm1ʗ1 = nm1;
    fmt.Println("e8 nil map, two value lengths", costs([GoFunc("main.func19")] () => {
        sink = nm2ʗ1.OrTypedNil(2L, 3L);
    }, [GoFunc("main.func20")] () => {
        sink = nm1ʗ1.OrTypedNil(2L);
    }));
    map<array<byte>, nint> nk = default;
    var nkʗ1 = nk;

    var nm1ʗ2 = nm1;
    fmt.Println("e9 nil map, key lengths", costs([GoFunc("main.func21")] () => {
        sink = nkʗ1.OrTypedNilKeyDims([2L]);
    }, [GoFunc("main.func22")] () => {
        sink = nm1ʗ2.OrTypedNil(2L);
    }));
}

} // end main_package
