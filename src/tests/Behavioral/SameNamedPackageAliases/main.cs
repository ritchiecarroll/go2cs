namespace go;

using fmt = fmt_package;
using first = SameNamedPackageAliases.a.util_package;
using second = SameNamedPackageAliases.b.util_package;
using third = SameNamedPackageAliases.c.util_package;
using flags = SameNamedPackageAliases.flags_package;
using tags = SameNamedPackageAliases.tags_package;
using SameNamedPackageAliases;

partial class main_package {

internal static void main() {
    var b = (flags.Bools)3;
    var k1 = b.First((first.Kind)5);
    var k2 = b.Second((second.Kind)5);
    var (m1, m2) = b.Mix((first.Kind)10, (second.Kind)10);
    fmt.Printf("%v %T\n"u8, k1, k1);
    fmt.Printf("%v %T\n"u8, k2, k2);
    fmt.Printf("%v %T %v %T\n"u8, m1, m1, m2, m2);
    var (k3, m3) = b.Third((first.Kind)7, (third.Mode)2);
    fmt.Printf("%v %T %v %T\n"u8, k3, k3, m3, m3);
    var (k4, zero) = new tags.Tagger().With((first.Kind)4);
    fmt.Printf("%v %T %v\n"u8, k4, k4, zero);
    fmt.Println(tags.Count(), tags.Third());
}

} // end main_package
