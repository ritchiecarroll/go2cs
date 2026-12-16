namespace go.ShapeWitnessForeignElement;

using elem = go.ShapeWitnessForeignElement.elem_package;
using shape = go.ShapeWitnessForeignElement.shape_package;
using go.ShapeWitnessForeignElement;

partial class inst1_package {

public static any Box(ж<elem.Item> p) { return shape.Wrap<ж<elem.Item>, shape.NamedΔshapeDyn<ж<elem.Item>>>(p); }

public static any TagBox(elem.Tag t) { return shape.Wrap<elem.Tag, shape.NamedΔshapeDyn<elem.Tag>>(t); }

public static any OwnBox(ж<shape.Own> o) { return shape.Wrap<ж<shape.Own>, shape.NamedΔshapeDyn<ж<shape.Own>>>(o); }

public static any OwnValBox(shape.OwnVal v) { return shape.Wrap<shape.OwnVal, shape.NamedΔshapeOf<shape.OwnVal>>(v); }

public static nint NumGot(elem.Num n) { return new shape.Holder<elem.Num, nint, shape.GetterΔshapeDyn<elem.Num, nint>>(V: n).Got(); }

public static (@string, bool) Is(any x) {
    switch (x.type()) {
    case shape.Box<ж<elem.Item>, shape.NamedΔshapeDyn<ж<elem.Item>>> b: {
        return (b.Label(), true);
    }
    case shape.Box<elem.Tag, shape.NamedΔshapeDyn<elem.Tag>> b: {
        return (b.Label(), true);
    }
    case shape.Box<ж<shape.Own>, shape.NamedΔshapeDyn<ж<shape.Own>>> b: {
        return (b.Label(), true);
    }
    case shape.Box<shape.OwnVal, shape.NamedΔshapeOf<shape.OwnVal>> b: {
        return (b.Label(), true);
    }}
    return ("", false);
}

public static @string Describe(ж<elem.Item> p) { return shape.Describe<ItemжNamedᴾ>(p); }

public static @string IdentInline(elem.Item i) { return shape.IdentInline<elem.Item, shape.IdentInline_PΔshapeDyn<ж<elem.Item>, elem.Item>>(i); }

public static @string Ident(elem.Item i) { return shape.Ident<elem.Item, shape.PtrToΔshapeDyn<ж<elem.Item>, elem.Item>>(i); }

public static (nint, @string) SlotName(elem.Item i) {
    ref var s = ref heap<shape.Slot<elem.Item, ж<elem.Item>>>(new shape.Slot<elem.Item, ж<elem.Item>>(V: i), out var Ꮡs);
    return (s.Size(), Ꮡs.Ptr().Name());
}

} // end inst1_package
