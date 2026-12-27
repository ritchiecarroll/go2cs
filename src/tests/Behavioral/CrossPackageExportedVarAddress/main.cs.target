namespace go;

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

    references();
}

} // end main_package
