namespace go;

using bytes = bytes_package;
using gob = encoding.gob_package;
using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using encoding;
using Δio = io_package;

partial class main_package {

/*[2]*/ partial struct grid /*[]array<nint>*/;

partial struct rec {
    public /*[2]*/ slice<array<nint>> F;
    public /*[2]*/ slice<slice<array<float64>>> N;
    public /*[3]*/ map<@string, slice<array<nint>>> M;
}

internal static slice<byte> doc = slice<byte>(@"[[1,2],[3,4]]"u8);
internal static slice<byte> nested = slice<byte>(@"[[[1,2]],[[3,4],[5,6]]]"u8);
internal static readonly ж<slice<array<nint>>> Ꮡglobal = new StaticBox<slice<array<nint>>>(slice<array<nint>>(default));
internal static ref slice<array<nint>> global => ref ((StaticBox<slice<array<nint>>>)Ꮡglobal).ValueSlot;

internal static slice<array<nint>> none() { return default; }
internal static (slice<array<nint>>, error) pair() { return (default, default); }

internal static (slice<array<nint>> r, error err) named() { heap<slice<array<nint>>>(out var Ꮡr); error err = default; GoFrame ᒐ = default; try {
    ref var r = ref Ꮡr.ValueSlot;

    defer([GoFunc("named.func1")] () => {
        fmt.Println("deferred", Ꮡr.ValueSlot.OrTypedNil(2L), err);
    }, ref ᒐ);
    err = json.Unmarshal(doc, Ꮡr.OrTypedNil(2L));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (Ꮡr.ValueSlot, err); }

internal static void param(slice<array<nint>> xʗp) {
    ref var x = ref heap(xʗp, out var Ꮡx);

    var err = json.Unmarshal(doc, Ꮡx.OrTypedNil(2L));
    fmt.Println("parameter", x.OrTypedNil(2L), err);
}

internal static void variadic(params variadic<array<nint>> xsʗp) {
    ref var xs = ref heap(xsʗp.slice(), out var Ꮡxs);

    var err = json.Unmarshal(doc, Ꮡxs.OrTypedNil(2L));
    fmt.Println("variadic", xs.OrTypedNil(2L), err);
}

internal static error through(ж<slice<array<nint>>> p) { return json.Unmarshal(doc, p.OrTypedNil(2L)); }

internal static error load(this ж<rec> Ꮡr) { return json.Unmarshal(doc, Ꮡr.ᏑF.OrTypedNil(2L)); }

internal static void sites() {
    ref var conv = ref heap<slice<array<nint>>>(slice<array<nint>>(default), out var Ꮡconv);
    var err = json.Unmarshal(doc, Ꮡconv.OrTypedNil(2L));
    fmt.Println("conversion", conv.OrTypedNil(2L), err);

    param(default);
    variadic();
    var (ᴛ2, ᴛ3) = named();
    fmt.Println(ᴛ2.OrTypedNil(2L), ᴛ3);

    ref var result = ref heap<slice<array<nint>>>(none(), out var Ꮡresult);
    err = json.Unmarshal(doc, Ꮡresult.OrTypedNil(2L));
    fmt.Println("result", result.OrTypedNil(2L), err);

    ref var first = ref heap<slice<array<nint>>>(out var Ꮡfirst);
    (first, _) = pair();
    err = json.Unmarshal(doc, Ꮡfirst.OrTypedNil(2L));
    fmt.Println("result of two", first.OrTypedNil(2L), err);

    ref var assigned = ref heap<slice<array<nint>>>(out var Ꮡassigned, 2L);
    assigned = none();
    err = json.Unmarshal(doc, Ꮡassigned.OrTypedNil(2L));
    fmt.Println("assignment", assigned.OrTypedNil(2L), err);

    ref var cleared = ref heap<slice<array<nint>>>(GoReflect.WithElemDims(new array<nint>[]{array<nint>([9, 9])}.slice(), 2), out var Ꮡcleared);
    any held = Ꮡcleared.OrTypedNil(2L);
    cleared = default;
    err = json.Unmarshal(doc, held);
    fmt.Println("cleared", cleared.OrTypedNil(2L), err);

    ref var r = ref heap<rec>(new rec(F: none()), out var Ꮡr);
    err = json.Unmarshal(doc, Ꮡr.ᏑF.OrTypedNil(2L));
    fmt.Println("field", r.F.OrTypedNil(2L), err);

    var pr = Ꮡ(new rec(F: none()));
    err = pr.load();
    fmt.Println("field through a pointer", pr.F.OrTypedNil(2L), err);

    var elems = GoReflect.WithElemDims(new slice<slice<array<nint>>>(1), 2);
    err = json.Unmarshal(doc, Ꮡ(elems, 0).OrTypedNil(2L));
    fmt.Println("element", elems.OrTypedNil(2L), err);

    ref var Δarray = ref heap(new array<slice<array<nint>>>(2), out var Ꮡarray);
    err = json.Unmarshal(doc, Ꮡarray.at<slice<array<nint>>>(1).OrTypedNil(2L));
    fmt.Println("array element", Δarray.Clone(), err);

    var entries = GoReflect.WithMapElemDims(new map<nint, slice<array<nint>>>{[1] = default}, 2);
    ref var entry = ref heap<slice<array<nint>>>(entries[1], out var Ꮡentry);
    err = json.Unmarshal(doc, Ꮡentry.OrTypedNil(2L));
    fmt.Println("map element", entry.OrTypedNil(2L), err);

    foreach (var (k, vᴛ1) in entries) {
        ref var v = ref heap<slice<array<nint>>>(out var Ꮡv, 2L);
        v = vᴛ1;

        err = json.Unmarshal(doc, Ꮡv.OrTypedNil(2L));
        fmt.Println("range", k, v.OrTypedNil(2L), err);
    }

    ref var captured = ref heap<slice<array<nint>>>(none(), out var Ꮡcaptured);
    func([GoFunc("sites.func1")] () => {
        var errΔ1 = json.Unmarshal(doc, Ꮡcaptured.OrTypedNil(2L));
        fmt.Println("closure variable", Ꮡcaptured.ValueSlot.OrTypedNil(2L), errΔ1);
    })();

    func([GoFunc("sites.func2")] (slice<array<nint>> xʗp) => {
        ref var x = ref heap(xʗp, out var Ꮡx);
        var errΔ2 = json.Unmarshal(doc, Ꮡx.OrTypedNil(2L));
        fmt.Println("closure parameter", x.OrTypedNil(2L), errΔ2);
    })(default);

    var ch = new channel<slice<array<nint>>>(1, ChanCargo.Of(null, new nint[] { 2 }));
    ch.ᐸꟷ(default);
    ref var received = ref heap<slice<array<nint>>>(ᐸꟷ(ch), out var Ꮡreceived);
    err = json.Unmarshal(doc, Ꮡreceived.OrTypedNil(2L));
    fmt.Println("received", received.OrTypedNil(2L), err);

    any boxed = (none()).OrTypedNil(2L);
    ref var asserted = ref heap<slice<array<nint>>>(boxed._<slice<array<nint>>>(2), out var Ꮡasserted);
    err = json.Unmarshal(doc, Ꮡasserted.OrTypedNil(2L));
    fmt.Println("asserted", asserted.OrTypedNil(2L), err);

    switch (boxed.type()) {
    case {} Δxᴛ1 when Δxᴛ1._<slice<array<nint>>>(out var xᴛ1, 2): {
        ref var x = ref heap(xᴛ1, out var Ꮡx);
        err = json.Unmarshal(doc, Ꮡx.OrTypedNil(2L));
        fmt.Println("type switch", x.OrTypedNil(2L), err);
        break;
    }}

    err = json.Unmarshal(doc, Ꮡglobal.OrTypedNil(2L));
    fmt.Println("package variable", global.OrTypedNil(2L), err);

    ref var defined = ref heap<grid>((grid)default, out var Ꮡdefined);
    err = json.Unmarshal(doc, Ꮡdefined);
    fmt.Println("defined type", defined, err);

    ref var converted = ref heap<slice<array<nint>>>(none(), out var Ꮡconverted);
    err = json.Unmarshal(doc, Ꮡconverted.Reinterpret<slice<array<nint>>, grid>());
    fmt.Println("defined pointer", converted.OrTypedNil(2L), err);

    ref var target = ref heap<slice<array<nint>>>(none(), out var Ꮡtarget);
    err = through(Ꮡtarget);
    fmt.Println("pointer parameter", target.OrTypedNil(2L), err);

    ref var inner = ref heap<slice<array<nint>>>(none(), out var Ꮡinner);
    ref var p = ref heap<ж<slice<array<nint>>>>(Ꮡinner, out var Ꮡp);
    err = json.Unmarshal(doc, Ꮡp.OrTypedNil(2L));
    fmt.Println("pointer to pointer", inner.OrTypedNil(2L), err);
}

internal static void kinds() {
    ref var m = ref heap<map<nint, slice<array<nint>>>>((map<nint, slice<array<nint>>>)default, out var Ꮡm);
    var err = json.Unmarshal(slice<byte>(@"{""1"":[[1,2]]}"u8), Ꮡm.OrTypedNil(2L));
    var evalᴛ1 = reflect.DeepEqual(m.OrTypedNil(2L), GoReflect.WithMapElemDims(new map<nint, slice<array<nint>>>{[1] = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2)}, 2));
    fmt.Println("map of slices", m.OrTypedNil(2L), err, evalᴛ1);

    ref var arrays = ref heap<map<@string, array<nint>>>((map<@string, array<nint>>)default, out var Ꮡarrays);
    err = json.Unmarshal(slice<byte>(@"{""a"":[1,2]}"u8), Ꮡarrays.OrTypedNil(2L));
    fmt.Println("map of arrays", arrays.OrTypedNil(2L), err);

    ref var pointers = ref heap<slice<ж<array<nint>>>>(slice<ж<array<nint>>>(default), out var Ꮡpointers);
    err = json.Unmarshal(doc, Ꮡpointers.OrTypedNil(2L));
    fmt.Println("slice of pointers", pointers[0].Value.Clone(), pointers[1].Value.Clone(), err);

    ref var deep = ref heap<slice<slice<array<nint>>>>(slice<slice<array<nint>>>(default), out var Ꮡdeep);
    err = json.Unmarshal(nested, Ꮡdeep.OrTypedNil(2L));
    fmt.Println("nested nil", deep.OrTypedNil(2L), err);

    ref var live = ref heap<slice<slice<array<nint>>>>(GoReflect.WithElemDims(slice<slice<array<nint>>>([GoReflect.WithElemDims(new array<nint>[]{array<nint>([7, 7])}.slice(), 2)]), 2), out var Ꮡlive);
    err = json.Unmarshal(nested, Ꮡlive.OrTypedNil(2L));
    fmt.Println("nested live", live.OrTypedNil(2L), err);

    ref var r = ref heap(new rec(), out var Ꮡr);
    err = json.Unmarshal(slice<byte>(@"{""F"":[[1,2]],""N"":[[[1.5,2]]],""M"":{""k"":[[1,2,3]]}}"u8), Ꮡr);
    fmt.Println("struct", r, err);

    ref var wire = ref heap(new bytes.Buffer(), out var Ꮡwire);
    var want = GoReflect.WithMapElemDims(new map<nint, slice<array<nint>>>{[1] = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2)}, 2);
    fmt.Println(gob.NewEncoder(new bytes_BufferжWriter(Ꮡwire)).Encode(want.OrTypedNil(2L)));
    ref var got = ref heap<map<nint, slice<array<nint>>>>((map<nint, slice<array<nint>>>)default, out var Ꮡgot);
    err = gob.NewDecoder(new bytes_BufferжReader(Ꮡwire)).Decode(Ꮡgot.OrTypedNil(2L));
    var evalᴛ2 = reflect.DeepEqual(got.OrTypedNil(2L), want.OrTypedNil(2L));
    fmt.Println("gob", got.OrTypedNil(2L), err, evalᴛ2);
}

internal static void types() { GoFrame ᒐ = default; try {
    ref var x = ref heap<slice<array<nint>>>(out var Ꮡx);
    x = none();
    ref var y = ref heap<slice<array<nint>>>(out var Ꮡy);
    y = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    fmt.Println(AreEqual(reflect.TypeOf(Ꮡx.OrTypedNil(2L)).Elem(), reflect.TypeOf(x.OrTypedNil(2L))), AreEqual(reflect.TypeOf(Ꮡx.OrTypedNil(2L)), reflect.TypeOf(Ꮡy.OrTypedNil(2L))), reflect.TypeOf(Ꮡx.OrTypedNil(2L)));
    fmt.Println(reflect.TypeOf(Ꮡx.OrTypedNil(2L)).Elem().Elem().Len(), reflect.MakeSlice(reflect.TypeOf(x.OrTypedNil(2L)), 2, 2));

    ref var n = ref heap<slice<slice<array<float64>>>>(GoReflect.WithElemDims(slice<slice<array<float64>>>([GoReflect.WithElemDims(new array<float64>[]{array<float64>([1D, 2D])}.slice(), 2)]), 2), out var Ꮡn);
    var (field, _) = reflect.TypeOf(new rec()).FieldByName("N");
    fmt.Println(AreEqual(reflect.TypeOf(Ꮡn.OrTypedNil(2L)).Elem(), reflect.TypeOf(n.OrTypedNil(2L))), AreEqual(field.Type, reflect.TypeOf(n.OrTypedNil(2L))), AreEqual(field.Type, reflect.TypeOf(ж<slice<slice<array<float64>>>>.NilBoxOfDims(2L)).Elem()));
    fmt.Println(reflect.TypeOf(GoReflect.WithElemDims(slice<slice<array<float64>>>([]), 2)).AssignableTo(field.Type), reflect.TypeOf(n.OrTypedNil(2L)).AssignableTo(reflect.TypeOf(Ꮡn.OrTypedNil(2L)).Elem()), field.Type);

    var m = GoReflect.WithMapElemDims(new map<@string, slice<array<nint>>>{}, 3);
    var (entry, _) = reflect.TypeOf(new rec()).FieldByName("M");
    var made = reflect.MakeMap(reflect.TypeOf(m.OrTypedNil(3L)));
    fmt.Println(AreEqual(entry.Type, reflect.TypeOf(m.OrTypedNil(3L))), AreEqual(made.Type(), entry.Type), reflect.DeepEqual(made.Interface(), m.OrTypedNil(3L)), entry.Type.Elem().Elem().Len());

    ref var keys = ref heap<map<array<nint>, bool>>((map<array<nint>, bool>)default, out var Ꮡkeys);
    fmt.Println(reflect.TypeOf(Ꮡkeys.OrTypedNilKeyDims([2L])).Elem().Key().Len(), AreEqual(reflect.TypeOf(Ꮡkeys.OrTypedNilKeyDims([2L])).Elem(), reflect.TypeOf(keys.OrTypedNilKeyDims([2L]))));

    defer([GoFunc("types.func1")] () => {
        fmt.Println(recover());
    }, ref ᒐ);
    reflect.ValueOf(y.OrTypedNil(2L)).Index(3);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    sites();
    kinds();
    types();
}

} // end main_package
