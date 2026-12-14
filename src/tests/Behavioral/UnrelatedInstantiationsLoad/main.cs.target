namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Expected<T> {
    internal @string actualJSONType;
    public bool Null;
    public bool Valid;
    public T Value;
}

public static bool IsPresent<T>(this ref Expected<T> e) {
    return e.Valid && !e.Null;
}

public static (T, bool) GetValue<T>(this ref Expected<T> e) {
    if (!e.IsPresent()) {
        T zero = builtin.GoZero<T>();
        return (zero, false);
    }

    return (e.Value.ΔCopy(), true);
}

internal static Expected<T> present<T>(T v, @string jsonType) {
    return new Expected<T>(actualJSONType: jsonType, Valid: true, Value: v.ΔCopy());
}

partial struct ContentMapperFields {
    public Expected<slice<@string>> Exec;
    public Expected<slice<@string>> CompilerOptions;
    public Expected<bool> DynamicConfig;
}

partial struct Fields {
    public Expected<ContentMapperFields> ContentMapper;
    public Expected<@string> Name;
}

partial struct Tree {
    public @string Label;
    public Expected<slice<Tree>> Kids;
}

partial struct Forest {
    public Expected<Tree> Root;
}

partial struct Inner {
    public Expected<nint> E;
}

partial struct Outer {
    public Expected<Inner> M;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string pkgˢ = "pkg"u8;

internal static void fieldsShape() {
    Fields f = default;
    fmt.Println("zero:", f.Name.IsPresent(), f.ContentMapper.IsPresent(), f.ContentMapper.Value.DynamicConfig.Valid);

    f.Name = present<@string>(pkgˢ, "string");
    f.ContentMapper = present<ContentMapperFields>(new ContentMapperFields(
        Exec: present<slice<@string>>(slice<@string>(["node", "main.js"]), "array"),
        DynamicConfig: present<bool>(true, "boolean")
    ), "object");
    f.ContentMapper.Value.CompilerOptions = new Expected<slice<@string>>(actualJSONType: "null", Valid: true, Null: true);

    var copied = f;
    copied.ContentMapper.Value.DynamicConfig.Value = false;

    var (cm, ok) = f.ContentMapper.GetValue();
    var (exec, execOK) = cm.Exec.GetValue();
    var (opts, optsOK) = cm.CompilerOptions.GetValue();
    var (dyn, _) = cm.DynamicConfig.GetValue();

    fmt.Println("fields:", f.Name.Value, ok, exec, execOK, len(opts), optsOK, cm.CompilerOptions.actualJSONType, dyn);
    fmt.Println("copy:", copied.ContentMapper.Value.DynamicConfig.Value, f.ContentMapper.Value.DynamicConfig.Value);
}

internal static void treeShape() {
    var leaf = new Tree(Label: "leaf");
    var mid = new Tree(Label: "mid", Kids: present<slice<Tree>>(slice<Tree>([leaf, new(Label: "leaf2")]), "array"));
    var forest = new Forest(Root: present<Tree>(new Tree(Label: "root", Kids: present<slice<Tree>>(slice<Tree>([mid]), "array")), "object"));

    var (root, _) = forest.Root.GetValue();
    var (kids, _) = root.Kids.GetValue();
    var (grandkids, _) = kids[0].Kids.GetValue();

    var evalᴛ1 = len(kids);
    var evalᴛ2 = len(grandkids);
    var evalᴛ3 = leaf.Kids.IsPresent();
    fmt.Println("tree:", root.Label, evalᴛ1, kids[0].Label, evalᴛ2, grandkids[1].Label, evalᴛ3);
}

internal static void nestedShape() {
    var o = new Outer(M: present<Inner>(new Inner(E: present<nint>(2, "number")), "object"));
    var (inner, ok) = o.M.GetValue();
    var (n, nOK) = inner.E.GetValue();

    fmt.Println("nested:", n, ok && nOK);
}

internal static void main() {
    fieldsShape();
    treeShape();
    nestedShape();
}

} // end main_package
