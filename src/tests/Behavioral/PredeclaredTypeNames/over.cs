namespace go;

using fmt = fmt_package;
using over = PredeclaredTypeNames.over_package;
using PredeclaredTypeNames;

partial class main_package {

internal static void overInterfaces() {
    over.Show();
    var ints = over.Ints();
    var h = new over.Holder(E: (nint)1, I: ints[..2], R: default);
    var evalᴛ1 = ints[2] == nil;
    var evalᴛ2 = len(h.I);
    var evalᴛ3 = h.R == nil;
    var evalᴛ4 = over.Record();
    var evalᴛ5 = over.Errors();
    var evalᴛ6 = len(evalᴛ5);
    var evalᴛ7 = over.Records();
    fmt.Println(ints[1], evalᴛ1, h.E, evalᴛ2, evalᴛ3, evalᴛ4, evalᴛ6, len(evalᴛ7));
    fmt.Printf("%T %T %T\n"u8, global::go.golib.DeclaredType.Of(slice<any>([(nint)1]), typeof(slice<go.PredeclaredTypeNames.over_package.ΔSystemᴅ>)), global::go.golib.DeclaredType.Of(new overꓸToken[]{}.array(2), typeof(array<go.PredeclaredTypeNames.over_package.Tokenᴅ>)), global::go.golib.DeclaredType.Of(new map<any, ж<overꓸToken>>{}, typeof(map<go.PredeclaredTypeNames.over_package.ΔSystemᴅ, ж<go.PredeclaredTypeNames.over_package.Tokenᴅ>>)));
    var (_, system) = ((any)global::go.golib.DeclaredType.Of(slice<any>([]), typeof(slice<go.PredeclaredTypeNames.over_package.ΔSystemᴅ>))).AsGoType(typeof(slice<go.PredeclaredTypeNames.over_package.ΔSystemᴅ>))._<slice<any>>(ᐧ);
    var (_, token) = ((any)global::go.golib.DeclaredType.Of(slice<any>([]), typeof(slice<go.PredeclaredTypeNames.over_package.ΔSystemᴅ>))).AsGoType(typeof(slice<go.PredeclaredTypeNames.over_package.Tokenᴅ>))._<slice<overꓸToken>>(ᐧ);
    fmt.Println(system, token, over.Sum(over.Image(3)));
}

} // end main_package
