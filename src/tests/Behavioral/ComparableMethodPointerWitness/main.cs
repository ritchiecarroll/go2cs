namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Object {
    @string GetName();
}

partial struct Meta {
    public @string Name;
}

public static @string GetName(this ref Meta m) { return m.Name; }

partial struct Tag /*@string*/;

public static @string GetName(this Tag t) { return "tag:"u8 + ((@string)t); }

partial struct Handler<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    internal slice<T> items;
}

public static void Add<T, TΔObject>(this ref Handler<T, TΔObject> h, any obj)
    where TΔObject : struct, ObjectΔshape<T>
{
    h.items = append(h.items, obj._<T>());
}

public static slice<@string> Names<T, TΔObject>(this ref Handler<T, TΔObject> h)
    where TΔObject : struct, ObjectΔshape<T>
{
    slice<@string> names = default;
    foreach (var (_, item) in range(h.items)) {
        names = append(names, new Deleted<T, TΔObject>(Obj: item.ΔCopy()).Name());
    }
    return names;
}

partial struct Deleted<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    public T Obj;
}

public static partial @string Name<T, TΔObject>(this Deleted<T, TΔObject> d)
    where TΔObject : struct, ObjectΔshape<T>
{
    T @null = builtin.GoZero<T>();
    if (AreEqual(d.Obj, @null)) {
        return "<none>";
    }
    return TΔObject.GetName(d.Obj);
}

internal static void main() {
    var h = Ꮡ(new Handler<ж<Meta>, MetaжObjectΔshape>());
    var a = Ꮡ(new Meta(Name: "a"));
    h.Add(a.OrTypedNil());
    h.Add((ж<Meta>)nil);
    h.Add(a.OrTypedNil());
    fmt.Println(h.Names(), h.items[0] == h.items[2], h.items[1] == nil);

    a.Name = "b";
    fmt.Println(h.Names());

    h.items[2].Name = "c";
    var evalᴛ1 = h.Names();
    fmt.Println(a.Name, evalᴛ1);

    var t = Ꮡ(new Handler<Tag, ObjectΔshapeOf<Tag>>());
    t.Add((Tag)(@string)"x");
    t.Add((Tag)(@string)""u8);
    fmt.Println(t.Names(), t.items[0] == ((Tag)(@string)"x"));
}

} // end main_package
