namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct pointer {
    internal @unsafe.Pointer p;
}

internal static pointer Apply(this pointer p, uintptr offset) {
    return new pointer(p: @unsafe.Add(p.p, offset));
}

internal static reflect.Value AsValueOf(this pointer p, reflect.Type t) {
    return reflect.NewAt(t, p.p);
}

partial struct message {
    internal @string name;
    internal int64 count;
    internal slice<@string> tags;
}

internal static pointer pointer⁔(/*this*/ ж<message> Ꮡm) {
    ref var m = ref Ꮡm.DerefOrNull();

    return new pointer(p: (uintptr)@unsafe.Pointer.FromRef(ref m));
}

internal static @unsafe.Pointer raw⁔(/*this*/ ж<message> Ꮡm) {
    ref var m = ref Ꮡm.DerefOrNull();

    return (uintptr)@unsafe.Pointer.FromRef(ref m);
}

internal static ж<message> use(@unsafe.Pointer p) {
    return @unsafe.Pointer.To<message>(p);
}

internal static ж<message> handed⁔(/*this*/ ж<message> Ꮡm) {
    ref var m = ref Ꮡm.DerefOrNull();

    return use((uintptr)@unsafe.Pointer.FromRef(ref m));
}

internal static pointer pointerOf(ж<message> m) {
    return new pointer(p: @unsafe.Pointer.FromPinnedBox(m));
}

internal static uintptr offsetOf(@string name) {
    var (field, _) = reflect.TypeOf(new message()).FieldByName(name);
    return field.Offset;
}

internal static void main() {
    var m = Ꮡ(new message(name: "hello", count: 7, tags: ["a", "b"]));
    var p = m.pointer();
    runtime.GC();

    fmt.Println("name", p.Apply(offsetOf("name")).AsValueOf(reflect.TypeOf("")).Elem().String());
    fmt.Println("count", ~@unsafe.Pointer.To<int64>(p.Apply(offsetOf("count")).p));

    (@unsafe.Pointer.To<int64>(p.Apply(offsetOf("count")).p)).Value = 9;
    fmt.Println("write", m.count);

    var tags = p.Apply(offsetOf("tags")).AsValueOf(reflect.TypeOf(slice<@string>(default))).Elem();
    fmt.Println("tags", tags.Len(), tags.Index(1).String());

    var q = @unsafe.Pointer.To<message>(m.raw());
    runtime.GC();
    q.count++;
    fmt.Println("return", m.count, q == m);

    fmt.Println("argument", m.handed() == m);

    var r = pointerOf(m);
    runtime.GC();
    fmt.Println("param", (@unsafe.Pointer.To<message>(r.p)).Value.name, @unsafe.Pointer.To<message>(r.p) == m);
}

} // end main_package
