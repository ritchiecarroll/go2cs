namespace go.ForeignValueEmbedBoxReceiver;

partial class meta_package {

partial interface ObjectKind {
    @string Kind();
}

partial interface Object {
    ObjectKind GetObjectKind();
}

partial interface KindedObject {
    ObjectKind GetObjectKind();
    @string Kind();
}

partial interface Describer {
    @string Describe();
}

partial struct TypeMeta {
    public @string K;
}

internal static ObjectKind GetObjectKind⁔(/*this*/ ж<TypeMeta> Ꮡo) { return new TypeMetaжObjectKind(Ꮡo); }

internal static @string Kind⁔(/*this*/ ref TypeMeta o) { return o.K; }

partial struct Label {
    public @string Text;
}

internal static @string Describe⁔(/*this*/ Label l) { return "label:"u8 + l.Text; }

} // end meta_package
