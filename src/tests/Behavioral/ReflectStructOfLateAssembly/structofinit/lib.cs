namespace go.go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class structofinit_package {

public static reflect.Type Built;

internal static void init() {
    Built = reflect.StructOf(slice<reflect.StructField>([new(Name: "ZField", Type: reflect.TypeOf((nint)0))]));
    fmt.Println("structofinit init:", Built.String());
}

} // end structofinit_package
