namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using other = ReflectStructOfUnexported.other_package;
using sub = ReflectStructOfUnexported.sub_package;
using ReflectStructOfUnexported;
using encoding;

partial class main_package {

partial struct route {
    public @string Path;
}

internal static @string Pattern(this route r) { return r.Path; }

partial interface pattern {
    @string Pattern();
}
partial struct kind /*num:nint*/;
partial struct Pub {
    public nint A;
}

internal static reflect.StructField field(@string name, reflect.Type t, @string tag) {
    return new reflect.StructField(Name: name, Type: t, Tag: ((reflect.StructTag)tag));
}

internal static partial void main() {
    var t = reflect.StructOf(slice<reflect.StructField>([field("R", reflect.TypeOf(new route()), @"json:""r"""), field("K", reflect.TypeOf((kind)0), ""), field("L", reflect.TypeFor<slice<ж<route>>>(), ""), field("I", reflect.TypeFor<pattern>(), "")]));
    fmt.Println(t, t.NumField(), t.Field(0).Tag);
    var v = reflect.New(t).Elem();
    v.Field(0).Set(reflect.ValueOf(new route("/a")));
    v.Field(1).SetInt(7);
    v.Field(3).Set(reflect.ValueOf(new route("/i")));
    fmt.Printf("%+v %v\n"u8, v.Interface(), v.Field(0).Interface()._<route>().Pattern());
    var (j, err) = json.Marshal(v.Interface());
    fmt.Println((@string)j, err);

    var u = reflect.StructOf(slice<reflect.StructField>([field("H", sub.Type(), ""), field("R", reflect.TypeOf(new route()), "")]));
    var w = reflect.New(u).Elem();
    w.Field(0).Set(reflect.ValueOf(sub.New(3)));
    fmt.Printf("%v %+v\n"u8, u, w);
    fmt.Println(reflect.StructOf(slice<reflect.StructField>([field("O", other.Type(), "")])));
    fmt.Println(reflect.StructOf(slice<reflect.StructField>([field("P", reflect.TypeOf(new Pub()), "")])));
    fmt.Println(AreEqual(u, reflect.StructOf(slice<reflect.StructField>([field("H", sub.Type(), ""), field("R", reflect.TypeOf(new route()), "")]))), AreEqual(u, t));

    var e = reflect.StructOf(slice<reflect.StructField>([new(Name: "Route", Type: reflect.TypeFor<Route>(), Anonymous: true), field("H", sub.Type(), "")]));
    var x = reflect.New(e).Elem();
    x.Field(0).Set(reflect.ValueOf(new Route("/e")));
    fmt.Println(e, e.NumMethod(), x.Method(0).Call(default)[0]);

    var f = reflect.FuncOf(slice<reflect.Type>([reflect.TypeOf(new route()), sub.Type()]), slice<reflect.Type>([reflect.TypeFor<pattern>(), reflect.TypeOf((kind)0)]), false);
    var g = reflect.MakeFunc(f, [GoFunc("main.func1")] (slice<reflect.Value> args) => {
        var evalᴛ1 = reflect.TypeFor<pattern>();
        return slice<reflect.Value>([args[0].Convert(evalᴛ1), reflect.ValueOf((kind)(nint)args[1].Field(0).Int())]);
    });
    var r = g.Call(slice<reflect.Value>([reflect.ValueOf(new route("/f")), reflect.ValueOf(sub.New(4))]));
    fmt.Println(f, r[0], r[1]);
    var h = reflect.FuncOf(slice<reflect.Type>([reflect.TypeFor<slice<route>>()]), slice<reflect.Type>([reflect.TypeOf(new route())]), true);
    fmt.Println(h);
    fmt.Println(reflect.MakeFunc(h, [GoFunc("main.func2")] (slice<reflect.Value> a) => slice<reflect.Value>([a[0].Index(1)])).Call(slice<reflect.Value>([reflect.ValueOf(new route("1")), reflect.ValueOf(new route("2"))]))[0]);
    fmt.Println(reflect.New(reflect.ArrayOf(2, reflect.TypeOf(new route()))).Elem());
}

partial struct Route {
    public @string Path;
}

public static @string Pattern(this Route r) { return r.Path; }

} // end main_package
