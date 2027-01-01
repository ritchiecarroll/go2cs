namespace go;

using errors = errors_package;
using fmt = fmt_package;
using reflect = reflect_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸfmtꓸStringer = variadic<fmt_package.Stringer>;

partial class main_package {

public partial interface holder_E /*dyn*/ {
    @string Error();
}

partial struct holder {
    public zeroer Z;
    public any A;
    public zeroer N;
    public holder_E E;
}

partial struct failure {
    internal @string text;
}

internal static @string Error(this ref failure f) { return f.text; }

internal static bool IsZero(this ж<failure> Ꮡf) { return Ꮡf == nil; }

internal static @string String(this ref failure f) { return "failure"; }

internal static partial void declared() {
    ref var h = ref heap<holder>(new holder(Z: new number(5), A: (nint)6, E: errorᴠholder_E.ᐧFrom(errors.New("held"))), out var Ꮡh);
    var fields = reflect.ValueOf(Ꮡh).Elem();
    ref var z = ref heap<reflect.Value>(out var Ꮡz);
    z = fields.Field(0);
    ref var a = ref heap<reflect.Value>(out var Ꮡa);
    a = fields.Field(1);
    ref var @null = ref heap<reflect.Value>(out var Ꮡnull);
    @null = fields.Field(2);
    ref var e = ref heap<reflect.Value>(out var Ꮡe);
    e = fields.Field(3);
    [GoFunc("declared.func1")] reflect.Value slot(any pΔ1) => reflect.ValueOf(pΔ1).Elem();

    ref var s = ref heap<fmt.Stringer>(out var Ꮡs);
    ref var wide = ref heap<zeroStringer>(out var Ꮡwide);
    ref var also = ref heap<alsoZeroer>(out var Ꮡalso);
    ref var n = ref heap(new number(), out var Ꮡn);
    ref var i = ref heap(new nint(), out var Ꮡi);
    ref var p = ref heap<ж<failure>>(out var Ꮡp);
    ref var err = ref heap<error>(out var Ꮡerr);
    ref var empty = ref heap<any>(out var Ꮡempty);

    var slotʗ1 = slot;
    var zʗ1 = z;
    attempt("Set a wider interface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func2")] () => {
        slotʗ1(Ꮡs).Set(zʗ1);
        return Ꮡs.ValueSlot;
    });
    var slotʗ2 = slot;
    var zʗ2 = z;
    attempt("Set the wider one of both", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func3")] () => {
        slotʗ2(Ꮡwide).Set(zʗ2);
        return Ꮡwide.ValueSlot;
    });
    var aʗ1 = a;
    var slotʗ3 = slot;
    attempt("Set from any", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func4")] () => {
        slotʗ3(Ꮡs).Set(aʗ1);
        return Ꮡs.ValueSlot;
    });
    var slotʗ4 = slot;
    var zʗ3 = z;
    attempt("Set the type held", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func5")] () => {
        slotʗ4(Ꮡn).Set(zʗ3);
        return Ꮡn.Value;
    });
    var aʗ2 = a;
    var slotʗ5 = slot;
    attempt("Set an int from any", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func6")] () => {
        slotʗ5(Ꮡi).Set(aʗ2);
        return Ꮡi.Value;
    });
    var nullʗ1 = @null;
    var slotʗ6 = slot;
    attempt("Set from a nil interface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func7")] () => {
        slotʗ6(Ꮡs).Set(nullʗ1);
        return Ꮡs.ValueSlot;
    });
    var nullʗ2 = @null;
    var slotʗ7 = slot;
    attempt("Set a pointer from a nil interface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func8")] () => {
        slotʗ7(Ꮡp).Set(nullʗ2);
        return Ꮡp.ValueSlot == nil;
    });
    h.N = new failureжzeroer(((ж<failure>)nil));
    var nullʗ3 = @null;
    var slotʗ8 = slot;
    attempt("Set from a typed nil", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func9")] () => {
        slotʗ8(Ꮡerr).Set(nullʗ3);
        return Ꮡerr.ValueSlot;
    });
    var nullʗ4 = @null;
    var slotʗ9 = slot;
    attempt("Set a pointer from a typed nil", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func10")] () => {
        slotʗ9(Ꮡp).Set(nullʗ4);
        return Ꮡp.ValueSlot == nil;
    });
    h.N = default;

    var slotʗ10 = slot;
    var zʗ4 = z;
    attempt("Set the same methods", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func11")] () => {
        slotʗ10(Ꮡalso).Set(zʗ4);
        return Ꮡalso.ValueSlot;
    });
    var eʗ1 = e;
    var slotʗ11 = slot;
    attempt("Set an error", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func12")] () => {
        slotʗ11(Ꮡerr).Set(eʗ1);
        return Ꮡerr.ValueSlot;
    });
    var slotʗ12 = slot;
    var zʗ5 = z;
    attempt("Set any", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func13")] () => {
        slotʗ12(Ꮡempty).Set(zʗ5);
        return Ꮡempty.ValueSlot;
    });
    var nullʗ5 = @null;
    var slotʗ13 = slot;
    attempt("Set any from nil", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func14")] () => {
        slotʗ13(Ꮡempty).Set(nullʗ5);
        return Ꮡempty.ValueSlot;
    });
    var slotʗ14 = slot;
    var zʗ6 = z;
    attempt("Set Elem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func15")] () => {
        slotʗ14(Ꮡs).Set(zʗ6.Elem());
        return Ꮡs.ValueSlot;
    });
    var slotʗ15 = slot;
    var zʗ7 = z;
    attempt("Set Elem of the type held", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func16")] () => {
        slotʗ15(Ꮡn).Set(zʗ7.Elem());
        return Ꮡn.Value;
    });
    var aʗ3 = a;
    var slotʗ16 = slot;
    attempt("Set an int from Elem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func17")] () => {
        slotʗ16(Ꮡi).Set(aʗ3.Elem());
        return Ꮡi.Value;
    });
    var slotʗ17 = slot;
    var zʗ8 = z;
    attempt("Set ValueOf Interface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func18")] () => {
        slotʗ17(Ꮡwide).Set(reflect.ValueOf(zʗ8.Interface()));
        return Ꮡwide.ValueSlot;
    });

    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func19")] void convert(@string name, reflect.Value v, reflect.Type t) {
        var vʗ1 = v;
        attempt(name, [GoFunc("declared.func19.1")] () => {
            var can = vʗ1.CanConvert(t);
            fmt.Print(can, " ");
            var r = vʗ1.Convert(t);
            return fmt.Sprint(r.Type(), " ", r.Kind(), " ", r);
        });
    }
    convert("Convert to a wider interface", z, reflect.TypeFor<fmt.Stringer>());
    convert("Convert any to an interface", a, reflect.TypeFor<fmt.Stringer>());
    convert("Convert to the type held", z, reflect.TypeFor<number>());
    convert("Convert any to int", a, reflect.TypeFor<nint>());
    convert("Convert any to int64", a, reflect.TypeFor<int64>());
    convert("Convert any to string", a, reflect.TypeFor<@string>());
    convert("Convert a nil interface", @null, reflect.TypeFor<fmt.Stringer>());
    convert("Convert a nil interface to a pointer", @null, reflect.TypeFor<ж<failure>>());
    convert("Convert to the same methods", z, reflect.TypeFor<alsoZeroer>());
    convert("Convert to any", z, reflect.TypeFor<any>());
    convert("Convert to itself", z, reflect.TypeFor<zeroer>());
    convert("Convert Elem", a.Elem(), reflect.TypeFor<int64>());

    var zʗ9 = z;
    attempt("Append", [GoFunc("declared.func20")] () => reflect.Append(reflect.ValueOf(slice<fmt.Stringer>([])), zʗ9).Len());
    var zʗ10 = z;
    attempt("Append Elem", [GoFunc("declared.func21")] () => reflect.Append(reflect.ValueOf(slice<fmt.Stringer>([])), zʗ10.Elem()).Len());

    var (byName, byKey, unmade) = (new map<@string, fmt.Stringer>{}, new map<fmt.Stringer, nint>{[new number(5)] = 50}, (map<fmt.Stringer, nint>)default);
    ref var key = ref heap<reflect.Value>(out var Ꮡkey);
    key = reflect.ValueOf("k");
    ref var one = ref heap<reflect.Value>(out var Ꮡone);
    one = reflect.ValueOf((nint)1);
    var byNameʗ1 = byName;
    var keyʗ1 = key;
    var zʗ11 = z;
    attempt("SetMapIndex an element", [GoFunc("declared.func22")] () => {
        reflect.ValueOf(byNameʗ1).SetMapIndex(keyʗ1, zʗ11);
        return len(byNameʗ1);
    });
    var byKeyʗ1 = byKey;
    var oneʗ1 = one;
    var zʗ12 = z;
    attempt("SetMapIndex a key", [GoFunc("declared.func23")] () => {
        reflect.ValueOf(byKeyʗ1).SetMapIndex(zʗ12, oneʗ1);
        return len(byKeyʗ1);
    });
    var oneʗ2 = one;
    var unmadeʗ1 = unmade;
    var zʗ13 = z;
    attempt("SetMapIndex a key of a nil map", [GoFunc("declared.func24")] () => {
        reflect.ValueOf(unmadeʗ1).SetMapIndex(zʗ13, oneʗ2);
        return (nint)0;
    });
    var byKeyʗ2 = byKey;
    var zʗ14 = z;
    attempt("SetMapIndex deletes", [GoFunc("declared.func25")] () => {
        reflect.ValueOf(byKeyʗ2).SetMapIndex(zʗ14, new reflect.Value());
        return len(byKeyʗ2);
    });
    var byKeyʗ3 = byKey;
    var zʗ15 = z;
    attempt("MapIndex", [GoFunc("declared.func26")] () => reflect.ValueOf(byKeyʗ3).MapIndex(zʗ15));
    var byKeyʗ4 = byKey;
    var zʗ16 = z;
    attempt("MapIndex Elem", [GoFunc("declared.func27")] () => reflect.ValueOf(byKeyʗ4).MapIndex(zʗ16.Elem()));
    var aʗ4 = a;
    attempt("MapIndex an int from any", [GoFunc("declared.func28")] () => reflect.ValueOf(new map<nint, @string>{[6] = "six"}).MapIndex(aʗ4));
    var aʗ5 = a;
    attempt("MapIndex an int from Elem", [GoFunc("declared.func29")] () => reflect.ValueOf(new map<nint, @string>{[6] = "six"}).MapIndex(aʗ5.Elem()));

    ref var show = ref heap<reflect.Value>(reflect.ValueOf([MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func30")] @string (fmt.Stringer sΔ1) => sΔ1.String()), out var Ꮡshow);
    ref var shows = ref heap<reflect.Value>(reflect.ValueOf(((Funcꓸꓸꓸ<fmt.Stringer, nint>)([GoFunc("declared.func31")] nint (params ꓸꓸꓸfmtꓸStringer allʗp) => {
        var all = allʗp.sslice();
        return len(all);
    }))), out var Ꮡshows);
    var showʗ1 = show;
    var zʗ17 = z;
    attempt("Call", [GoFunc("declared.func32")] () => showʗ1.Call([zʗ17])[0]);
    var showʗ2 = show;
    var zʗ18 = z;
    attempt("Call Elem", [GoFunc("declared.func33")] () => showʗ2.Call(slice<reflect.Value>([zʗ18.Elem()]))[0]);
    var aʗ6 = a;
    attempt("Call with an int from any", [GoFunc("declared.func34")] () => reflect.ValueOf([GoFunc("declared.func34.1")] nint (nint iΔ1) => iΔ1).Call([aʗ6])[0]);
    var showsʗ1 = shows;
    var zʗ19 = z;
    attempt("Call variadic", [GoFunc("declared.func35")] () => showsʗ1.Call(slice<reflect.Value>([zʗ19.Elem(), zʗ19.Elem()]))[0]);

    var pipe = new channel<fmt.Stringer>(3);
    var pipeʗ1 = pipe;
    var zʗ20 = z;
    attempt("Send", [GoFunc("declared.func36")] () => {
        reflect.ValueOf(pipeʗ1).Send(zʗ20);
        return len(pipeʗ1);
    });
    var pipeʗ2 = pipe;
    var zʗ21 = z;
    attempt("TrySend", [GoFunc("declared.func37")] () => reflect.ValueOf(pipeʗ2).TrySend(zʗ21));
    var pipeʗ3 = pipe;
    var zʗ22 = z;
    attempt("Send Elem", [GoFunc("declared.func38")] () => {
        reflect.ValueOf(pipeʗ3).Send(zʗ22.Elem());
        return len(pipeʗ3);
    });
    var pipeʗ4 = pipe;
    var zʗ23 = z;
    attempt("Select", [GoFunc("declared.func39")] () => {
        var (chosen, _, _) = reflect.Select(slice<reflect.SelectCase>([new(Dir: reflect.SelectSend, Chan: reflect.ValueOf(pipeʗ4), Send: zʗ23)]));
        return chosen;
    });
    var zʗ24 = z;
    attempt("MakeFunc", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declared.func40")] () => {
        var zʗ25 = zʗ24;
        var f = reflect.MakeFunc(reflect.TypeFor<Func<fmt.Stringer>>(), [GoFunc("declared.func40.1")] (slice<reflect.Value> _Δp0) => slice<reflect.Value>([zʗ25]));
        return f.Interface()._ᶠ<Func<fmt.Stringer>>()();
    });
}

} // end main_package
