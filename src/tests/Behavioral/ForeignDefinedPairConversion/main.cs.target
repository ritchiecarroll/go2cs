global using R = go.ForeignDefinedPairConversion.lib_package.Release;

namespace go;

using fmt = fmt_package;
using lib = ForeignDefinedPairConversion.lib_package;
using other = ForeignDefinedPairConversion.other_package;
using third = ForeignDefinedPairConversion.third_package;
using ForeignDefinedPairConversion;

partial class main_package {

partial struct Mine /*global::go.ForeignDefinedPairConversion.lib_package.Press*/;

partial struct Deep /*Mine*/;

partial struct Yours /*global::go.ForeignDefinedPairConversion.lib_package.Release*/;

partial struct box {
    internal lib.Release r;
}

internal static lib.Release global = ((lib.Release)(lib.Key)new lib.Press(new lib.Key(Code: 1, Text: "global")));

internal static @string take(lib.Release r) { return r.String(); }

internal static lib.Release give(lib.Press p) { return (lib.Release)(lib.Key)p; }

internal static void main() {
    var p = new lib.Press(new lib.Key(Code: 2, Text: "p"));
    var r = (lib.Release)(lib.Key)p;
    r.Code = 9;
    fmt.Println("copy:", r, r.Code, p.Code);
    fmt.Println("places:", take((lib.Release)(lib.Key)p), give(p), global, new box(r: ((lib.Release)(lib.Key)p)).r, (lib.Release)(lib.Key)p);
    fmt.Println("selected:", ((lib.Release)(lib.Key)p).String(), ((lib.Release)(lib.Key)p).Text, ((lib.Release)(lib.Key)p) == ((lib.Release)(lib.Key)p));
    fmt.Println("longer:", (lib.Long)(lib.Release)(lib.Key)p, (lib.Press)(lib.Key)(lib.Release)((lib.Long)(lib.Release)(lib.Key)p), (lib.Long)(lib.Release)new lib.Key(Text: "k"), (lib.Key)(lib.Release)((lib.Long)(lib.Release)(lib.Key)p));
    fmt.Println("different structs:", (other.Event)otherꓸKey((lib.Key)p), (lib.Long)(lib.Release)libꓸKey((other.Key)new other.Event(new other.Key(Text: "e"))), (lib.Release)libꓸKey(new other.Key(Text: "o")), otherꓸKey((lib.Key)(lib.Release)((lib.Long)(lib.Release)(lib.Key)p)).Text);
    fmt.Println("once:", (lib.Release)(lib.Key)lib.Next(), lib.Next().Code);

    ref var a = ref heap<lib.A>((lib.A)third.New(3), out var Ꮡa);
    var pa = Ꮡa;
    var b = ((lib.B)(third.Base)a).ΔClone();
    var bs = slice<lib.B>([((lib.B)(third.Base)(pa.Value)).ΔClone(), ((lib.B)(third.Base)a).ΔClone()]);
    b.Cells[0] = 100;
    bs[0].Cells[1] = 7;
    var evalᴛ1 = b.First();
    var evalᴛ2 = ((lib.B)(third.Base)a).First();
    var evalᴛ3 = ((lib.B)(third.Base)a).Note();
    fmt.Println("array:", evalᴛ1, bs[0].Cells.Clone(), bs[1].Cells.Clone(), a.Cells.Clone(), evalᴛ2, evalᴛ3);

    var m = new map<lib.Release, nint>{[((lib.Release)(lib.Key)p)] = 1};
    m[((lib.Release)(lib.Key)p)]++;
    any i = ((lib.Release)(lib.Key)p);
    var (_, isPress) = i._<lib.Press>(ᐧ);
    fmt.Printf("map and interface: %d %d %T %v\n"u8, len(m), m[r] + m[((lib.Release)(lib.Key)p)], i, isPress);

    var x = new Mine(new lib.Key(Code: 1, Text: "x"));
    var d = (Deep)x;
    d.Text = "d";
    fmt.Println("own over lib's:", (lib.Release)(lib.Key)(lib.Press)x, (lib.Press)x, (lib.Key)(lib.Press)x, (lib.Release)(lib.Key)(lib.Press)(Mine)d, (lib.Long)(lib.Release)(lib.Key)(lib.Press)(Mine)d, (other.Event)otherꓸKey((lib.Key)(lib.Press)(Mine)d));
    fmt.Println("and back:", ((Mine)(lib.Press)(lib.Key)((lib.Release)(lib.Key)p)).Text, ((Deep)(Mine)(lib.Press)(lib.Key)(lib.Release)((lib.Long)(lib.Release)(lib.Key)p)).Text, ((Mine)(lib.Press)new lib.Key(Code: 4)).Code, ((Yours)(lib.Release)(lib.Key)(lib.Press)x).Text, ((Mine)(lib.Press)(lib.Key)(lib.Release)((Yours)(lib.Release)(lib.Key)(lib.Press)(Mine)d)).Text, x.Text);
}

} // end main_package
