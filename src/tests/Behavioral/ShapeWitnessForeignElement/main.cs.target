namespace go;

using fmt = fmt_package;
using elem = ShapeWitnessForeignElement.elem_package;
using inst1 = ShapeWitnessForeignElement.inst1_package;
using inst2 = ShapeWitnessForeignElement.inst2_package;
using shape = ShapeWitnessForeignElement.shape_package;
using ShapeWitnessForeignElement;

partial class main_package {

internal static void main() {
    var p = Ꮡ(new elem.Item(N: "a"));
    var (a, b) = (inst1.Box(p), inst2.Box(p));
    fmt.Println(AreEqual(a, b));
    var (ᴛ1, ᴛ2) = inst2.Is(a);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = inst1.Is(b);
    fmt.Println(ᴛ3, ᴛ4);
    var (_, ok) = a._<shape.Box<ж<elem.Item>, shape.NamedΔshapeDyn<ж<elem.Item>>>>(ᐧ);
    fmt.Println(ok);

    var (t1, t2) = (inst1.TagBox((@string)"x"), inst2.TagBox((@string)"x"));
    fmt.Println(AreEqual(t1, t2));
    var (ᴛ5, ᴛ6) = inst2.Is(t1);
    fmt.Println(ᴛ5, ᴛ6);

    var o = Ꮡ(new shape.Own(N: "o"));
    fmt.Println(AreEqual(inst1.OwnBox(o), inst2.OwnBox(o)));
    var (ᴛ7, ᴛ8) = inst1.Is(inst2.OwnBox(o));
    fmt.Println(ᴛ7, ᴛ8);

    shape.OwnVal v = (shape.OwnVal)(@string)"v";
    fmt.Println(AreEqual(inst1.OwnValBox(v), shape.OwnValBox(v)));
    var (ᴛ9, ᴛ10) = inst1.Is(shape.OwnValBox(v));
    fmt.Println(ᴛ9, ᴛ10);
    fmt.Println(inst1.NumGot((elem.Num)21));
    var (ᴛ11, ᴛ12) = inst1.SlotName(new elem.Item(N: "s"));
    fmt.Println(ᴛ11, ᴛ12);
    var (ᴛ13, ᴛ14, ᴛ15, ᴛ16) = inst1.SlotsName([new(N: "a"), new(N: "b")]);
    fmt.Println(ᴛ13, ᴛ14, ᴛ15, ᴛ16);

    fmt.Println(inst1.Describe(p), p.N);
    fmt.Println(inst2.IdentInline(new elem.Item(N: "b")));
    fmt.Println(inst1.Ident(new elem.Item(N: "g")));
    fmt.Println(shape.Wrap<ж<elem.Item>, shape.NamedΔshapeDyn<ж<elem.Item>>>(p).Label(), shape.Wrap<elem.Tag, shape.NamedΔshapeDyn<elem.Tag>>((elem.Tag)(@string)"y").Label());
}

} // end main_package
