namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using lateshapes = global::go.go.lateshapes_package;
using structofinit = global::go.go.structofinit_package;
using zinit = global::go.go.zinit_package;
using global::go.go;

partial class main_package {

internal static partial void main() {
    fmt.Println("main");
    var st = reflect.StructOf(slice<reflect.StructField>([new(Name: "LateField7", Type: reflect.TypeOf((nint)0))]));
    var pt = reflect.StructOf(slice<reflect.StructField>([
        new(Name: "A", Type: reflect.TypeOf(""), Tag: (@string)@"json:""a"""),
        new(Name: "b", PkgPath: "go/lateshapes", Type: reflect.TypeOf((nint)0))
    ]));
    fmt.Println("before the call:", st.String());
    fmt.Println("make:", late(st));
    fmt.Println("pair:", latePair(pt));
    fmt.Println("init order:", AreEqual(reflect.TypeOf(zinit.Make()), structofinit.Built));
}

internal static partial @string late(reflect.Type st) {
    var v = lateshapes.Make();
    return fmt.Sprint(AreEqual(reflect.TypeOf(v), st), " ", v.LateField7);
}

internal static partial @string latePair(reflect.Type pt) {
    var v = lateshapes.Pair();
    return fmt.Sprint(AreEqual(reflect.TypeOf(v), pt), " ", v.A);
}

} // end main_package
