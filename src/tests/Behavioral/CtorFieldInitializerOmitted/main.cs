namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct Holder {
    public @string Name;
    public /*<-*/channel<EmptyStruct> Done = /*<-*/channel<EmptyStruct>.RecvOnly;
}

internal static void main() {
    var a = new Holder(Name: "a");
    var b = @new<Holder>();
    b.Name = "a";

    fmt.Println(reflect.DeepEqual(a, b.Value));
    fmt.Printf("%T\n"u8, a.Done.AsRecvOnly());
    fmt.Printf("%T\n"u8, b.Done.AsRecvOnly());
}

} // end main_package
