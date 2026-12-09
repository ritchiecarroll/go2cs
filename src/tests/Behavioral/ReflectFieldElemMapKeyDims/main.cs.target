namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct PF {
    public map</*[3]*/ array<nint>, bool> M;
    public slice<map</*[2]*/ array<nint>, bool>> F;
    public array<map</*[4]*/ array<nint>, bool>> A = new(2);
    public slice<slice<map</*[5]*/ array<nint>, bool>>> N;
    public ж<slice<map</*[6]*/ array<nint>, bool>>> P;
    public channel<map</*[7]*/ array<nint>, bool>> C;
    public /*[2][3]*/ slice<array<array<map</*[2][5]*/ array<array<nint>>, @string>>>> Q;
    public map<@string, slice<map<array<nint>, bool>>> V;
    public slice<map<pair, bool>> K;
}

public partial struct pair /*[9]nint*/;

internal static @string /*s*/ l(reflect.Type t) { @string s = default; GoFrame ᒐ = default; try {
    defer([GoFunc("l.func1")] () => {
        if (recover() != nil) {
            s = "PANIC";
        }
    }, ref ᒐ);
    s = fmt.Sprint(t.Len());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal static reflect.Type key(reflect.Type t) {
    while (t.Kind() != reflect.Map) {
        t = t.Elem();
    }
    return t.Key();
}

internal static void main() {
    var byType = reflect.TypeFor<PF>();
    var byValue = reflect.ValueOf(new PF(F: [GoReflect.WithMapKeyDims(new map<array<nint>, bool>{[array<nint>([1, 2])] = true}, 2)]));
    for (nint i = 0; i < byType.NumField(); i++) {
        var f = byType.Field(i);
        if (f.Name == "V"u8) {
            continue;
        }
        var k = key(f.Type);
        var vk = key(byValue.Field(i).Type());
        fmt.Println(f.Name, f.Type, "key", l(k), l(vk), k.String(), AreEqual(f.Type, byValue.Field(i).Type()));
    }
    var v = byType.Field(7).Type;
    fmt.Println("V key", v.Key());
    fmt.Println("Q key dims", l(key(byType.Field(6).Type)), l(key(byType.Field(6).Type).Elem()));
}

} // end main_package
