namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct pair<T> /*[2]T*/;

partial struct quad /*[4]int32*/;

internal static void main() {
    var z = reflect.Zero(reflect.TypeOf(new pair<int32>(new int32[2].array())));
    fmt.Println("zero pair:", z.Len(), z.Type());
    var n = reflect.New(reflect.TypeOf(new pair<int32>(new int32[2].array()))).Elem();
    n.Index(1).SetInt(7);
    fmt.Println("new pair:", n.Len(), n.Interface());
    var a = reflect.Zero(reflect.TypeOf(new pair<int32>[]{}.array(2)));
    fmt.Println("zero [2]pair:", a.Len(), a.Index(1).Len(), a.Type());
    var b = reflect.New(reflect.ArrayOf(2, reflect.TypeOf(new pair<int32>(new int32[2].array())))).Elem();
    b.Index(1).Index(0).SetInt(5);
    fmt.Println("new ArrayOf(2,pair):", b.Len(), b.Index(1).Len(), b.Interface());
    var q = reflect.Zero(reflect.TypeOf(new quad(new int32[4].array())));
    fmt.Println("zero quad:", q.Len(), q.Type());
}

} // end main_package
