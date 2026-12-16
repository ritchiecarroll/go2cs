namespace go;

using fmt = fmt_package;
using lib = ExportedFieldTypeArgUnexported.lib_package;
using ExportedFieldTypeArgUnexported;

partial class main_package {

public partial struct pod {
    internal @string name;
}

public partial struct kind /*num:nint*/;

public partial struct item {
    internal @string name;
}

public partial struct pair<K, V> {
    public K Key;
    public V Val;
}

partial struct Outer {
    /*embed*/ public ExportedFieldTypeArgUnexported.lib_package.Box<ж<pod>> Box;
}

partial struct Fields {
    public lib.Box<ж<pod>> Pods;
    public slice<lib.Box<kind>> Kinds;
    public map<@string, pair<kind, ж<pod>>> ByKey;
    public pair<pod, kind> Local;
}

public static readonly ж<lib.Box<kind>> ᏑDefault = new StaticBox<lib.Box<kind>>(default(lib.Box<kind>));
public static ref lib.Box<kind> Default => ref ((StaticBox<lib.Box<kind>>)ᏑDefault).ValueSlot;

public static lib.Box<item> Make() { return new lib.Box<item>(Tag: "made"); }

internal static void main() {
    Outer o = new(nil);
    o.Box.Put(Ꮡ(new pod("a")));
    o.Box.Put(Ꮡ(new pod("b")));
    fmt.Println(o.Box.Len(), o.Box.At(1).name, o.Box.Tag == ""u8);

    var f = new Fields(ByKey: new map<@string, pair<kind, ж<pod>>>{});
    f.Pods.Put(Ꮡ(new pod("c")));
    f.Kinds = append(f.Kinds, new lib.Box<kind>(Tag: "k"));
    f.Kinds[0].Put((kind)7);
    f.ByKey["x"] = new pair<kind, ж<pod>>(Key: 3, Val: Ꮡ(new pod("d")));
    f.Local = new pair<pod, kind>(Key: new pod("e"), Val: 9);
    var evalᴛ1 = f.Pods.At(0);
    var evalᴛ2 = f.Kinds[0].At(0);
    fmt.Println(evalᴛ1.name, evalᴛ2, f.ByKey["x"].Val.name, f.Local.Key.name, f.Local.Val);

    Default.Put((kind)4);
    var m = Make();
    m.Put(new item("f"));
    var evalᴛ3 = Default.Len();
    var evalᴛ4 = m.At(0);
    fmt.Println(evalᴛ3, m.Tag, evalᴛ4.name);
}

} // end main_package
