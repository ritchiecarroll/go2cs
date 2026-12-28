namespace go;

using fmt = fmt_package;
using other = ForeignTwinNameConversion.other_package;
using uv = ForeignTwinNameConversion.uv_package;
using ForeignTwinNameConversion;

partial class main_package {

partial struct Key {
    public @string Text;
    public rune Code;
}

public static @string String(this Key k) { return "own "u8 + k.Text; }
public static @string Keystroke(this Key k) { return ((uv.Key)k).Keystroke(); }

public partial struct at {
    public nint X, Y;
}
partial struct Mouse /*at*/;
partial struct Wheel /*Mouse*/;

partial struct Mod /*num:uintptr*/;
partial struct Size /*num:float64*/;
partial struct Count /*num:int64*/;

partial struct Pair<T> {
    public T A, B;
}

internal static @string take(uv.Key k) { return k.Keystroke(); }

internal partial struct main_anon /*dyn*/ {
    public @string Text;
    public rune Code;
}

internal static void main() {
    ref var k = ref heap<Key>(new Key("a", 'x'), out var Ꮡk);
    var evalᴛ1 = k.Keystroke();
    var evalᴛ2 = take((uv.Key)k);
    fmt.Println(k, evalᴛ1, evalᴛ2);
    fmt.Println(((uv.Mouse)new Mouse(new at(1, 2))).Where(), ((uv.Wheel)new Mouse(new at(3, 4))).Where(), ((uv.Mouse)new Wheel(new at(5, 6))).Where(), ((uv.Wheel)new at(7, 8)).Where());
    fmt.Println((Mouse)new uv.Mouse(X: 1, Y: 2), (Wheel)new uv.Mouse(X: 3, Y: 4), (Mouse)new uv.Wheel(new uv.Mouse(X: 5, Y: 6)), (at)new uv.Wheel(new uv.Mouse(X: 7, Y: 8)));
    var u = new uv.Key(Text: "u", Code: 'z');
    var o = otherꓸKey(u);
    fmt.Println(o.Name(), uvꓸKey(o).Keystroke(), (Key)o, ((other.Key)k).Name());
    var (m, big) = ((uv.Mod)(-2.5D), (uv.Mod)10D);
    fmt.Println((Size)(float64)m, (Count)trunc<int64>(m), (uv.Mod)(float64)((Size)1.5D), (uv.Mod)(float64)((Mod)7), (Mod)trunc<uintptr>(big), (float64)m);
    var anon = new main_anon("n", 'w');
    fmt.Println(take(anon), (Key)anon, take((uv.Key)anon));
    var p = Ꮡk.Reinterpret<Key, uv.Key>();
    p.Text = "through";
    var evalᴛ3 = p.Keystroke();
    fmt.Println(k, evalᴛ3, p.Reinterpret<uv.Key, Key>().OrTypedNil());
    fmt.Println(builtin.structcast<Pair<nint>, uv.Pair<nint>>(new Pair<nint>(1, 2)).Sum(), builtin.structcast<uv.Pair<@string>, Pair<@string>>(new uv.Pair<@string>(A: "s", B: "t")));
    any a = ((uv.Key)k);
    var (_, own) = a._<Key>(ᐧ);
    var (_, their) = a._<uv.Key>(ᐧ);
    fmt.Println(own, their);
}

} // end main_package
