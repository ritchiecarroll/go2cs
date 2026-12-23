namespace go;

using errors = errors_package;
using flag = flag_package;
using fmt = fmt_package;
using lib = global::go.go.xpkgvar_package;
using global::go.go;
using xpkgvar = global::go.go.xpkgvar_package;

partial class main_package {

internal static partial void main() {
    var p = lib.ᏑN;
    p.Value = 5;
    var evalᴛ1 = lib.ReadN();
    fmt.Println("&lib.N write:", lib.N, evalᴛ1);

    fmt.Println("&lib.N identity:", lib.ᏑN == lib.ᏑN, p == lib.ᏑN);

    ref var y = ref heap<nint>(9, out var Ꮡy);
    p = Ꮡy;
    p.Value = 10;
    fmt.Println("re-point:", lib.N, y);

    var f = lib.ᏑV.Inc;
    f();
    f();
    fmt.Println("method value:", lib.V.Value());

    lib.V.Inc();
    fmt.Println("direct call:", lib.V.Value());

    var fs = flag.NewFlagSet("guard", flag.ContinueOnError);
    fs.BoolVar(lib.ᏑFlag, "x", false, "");
    fs.Parse(["-x"]);
    fmt.Println("flag.BoolVar:", lib.Flag);

    var q = lib.ᏑS.ᏑN;
    q.Value = 3;
    var evalᴛ2 = lib.ReadS();
    fmt.Println("field pointer:", lib.S.N, evalᴛ2);

    lib.ᏑS.ᏑWG.Add(1);
    lib.ᏑS.ᏑWG.Done();
    lib.ᏑS.ᏑWG.Wait();
    fmt.Println("field-path pointer calls: ok");

    var e = lib.ᏑArr.at<nint>(1);
    e.Value = 7;
    fmt.Println("element pointer:", lib.Arr[1], lib.Arr);

    var t = lib.ᏑTable;
    t.ValueSlot = append(t.ValueSlot, (nint)4);
    fmt.Println("lazy slice:", len(lib.Table), lib.Table);

    var restore = swap(Ꮡ(static () => ref lib.ErrMissing, "go/xpkgvar.ErrMissing"), errors.New("replaced"));
    var evalᴛ3 = lib.Lookup();
    fmt.Println("&interface write:", lib.ErrMissing, evalᴛ3);
    restore();
    var evalᴛ4 = lib.Lookup();
    fmt.Println("restored:", lib.ErrMissing, evalᴛ4);

    var was = lib.Shared;
    var restore2 = swap(Ꮡ(static () => ref lib.Shared, "go/xpkgvar.Shared"), Ꮡ(new lib.Counter()));
    lib.Shared.Inc();
    lib.Shared.Inc();
    fmt.Println("&pointer write:", lib.Count(), lib.Shared == was);
    restore2();
    fmt.Println("restored:", lib.Count(), lib.Shared == was);

    var u = Ꮡ(static () => ref lib.Unset, "go/xpkgvar.Unset");
    fmt.Println("nil pointer variable:", u.ValueSlot == nil, lib.Unset == nil);
    u.ValueSlot = was;
    (u.ValueSlot).Inc();
    fmt.Println("set:", lib.Count(), lib.Unset == lib.Shared);

    fmt.Println("identity:", Ꮡ(static () => ref lib.ErrMissing, "go/xpkgvar.ErrMissing") == errAddress(), Ꮡ(static () => ref lib.Shared, "go/xpkgvar.Shared") == sharedAddress(), Ꮡ(static () => ref lib.Shared, "go/xpkgvar.Shared") == Ꮡ(static () => ref lib.Unset, "go/xpkgvar.Unset"));

    var seen = new map<ж<ж<lib.Counter>>, @string>{[Ꮡ(static () => ref lib.Shared, "go/xpkgvar.Shared")] = "shared", [Ꮡ(static () => ref lib.Unset, "go/xpkgvar.Unset")] = "unset"};
    fmt.Println("as map keys:", len(seen), seen[sharedAddress()], seen[u]);
}

internal static Action swap<T>(ж<T> Ꮡp, T value) {
    ref var p = ref Ꮡp.DerefOrNull();

    var old = p.ΔCopy();
    p = value.ΔCopy();

    var oldʗ1 = old;
    return [GoFunc("swap[...].func1")] () => {
        Ꮡp.ValueSlot = oldʗ1.ΔCopy();
    };
}

} // end main_package
