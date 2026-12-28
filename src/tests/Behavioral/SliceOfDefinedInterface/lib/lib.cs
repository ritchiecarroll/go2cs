global using Any = object;

namespace go.SliceOfDefinedInterface;

using fmt = fmt_package;

partial class lib_package {

partial struct Args /*[]Any*/;

public static @string IsArgs(any v) {
    var (_, plain) = v.AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>(ᐧ);
    var (_, named) = v._<Args>(ᐧ);
    return fmt.Sprint(plain, named);
}

} // end lib_package
