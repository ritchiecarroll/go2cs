namespace go.WitnessForeignMethodHost.client.tools;

using flag = flag_package;
using token = global::go.go.token_package;
using metaflag = global::go.WitnessForeignMethodHost.apimachinery.meta.flag_package;
using metav1 = global::go.WitnessForeignMethodHost.apimachinery.meta.v1_package;
using global::go.go;
using v1 = global::go.WitnessForeignMethodHost.apimachinery.meta.v1_package;

partial class events_package {

partial interface Named {
    @string GetName();
}

partial struct Queue<T, TΔNamed>
    where TΔNamed : struct, NamedΔshape<T>
{
    internal slice<T> items;
}

internal static void Add⁔<T, TΔNamed>(/*this*/ ref Queue<T, TΔNamed> q, T item)
    where TΔNamed : struct, NamedΔshape<T>
{ q.items = append(q.items, item.ΔCopy()); }

internal static partial @string Names⁔<T, TΔNamed>(/*this*/ ref Queue<T, TΔNamed> q)
    where TΔNamed : struct, NamedΔshape<T>
{
    @string s = "";
    foreach (var (_, item) in range(q.items)) {
        s += TΔNamed.GetName(item) + ";"u8;
    }
    return s;
}

public static partial @string Run() {
    var q = Ꮡ(new Queue<ж<metav1.ObjectMeta>, v1ꓸObjectMetaжNamedΔshape>());
    q.Add(Ꮡ(new metav1.ObjectMeta(Name: "x")));
    q.Add(Ꮡ(new metav1.ObjectMeta(Name: "y")));

    var fs = flag.NewFlagSet("events", flag.ContinueOnError);
    var n = fs.Int(metaflag.Long("n"), 3, "");
    var err = fs.Parse(["-name", "7"]); if (err != nil) {
        return err.Error();
    }

    if (n.Value != 7 || !token.IsKeyword("func")) {
        return "?";
    }

    return q.Names() + metaflag.Long("ns");
}

} // end events_package
