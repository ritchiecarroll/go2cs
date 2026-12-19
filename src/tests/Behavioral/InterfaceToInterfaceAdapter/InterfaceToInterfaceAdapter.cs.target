namespace go;

using fmt = fmt_package;
using CrossPkgLib = CrossPkgLib_package;

partial class main_package {

partial interface localLabel {
    @string Label();
}

internal static partial @string labelOf(localLabel l) {
    return l.Label();
}

internal static partial void main() {
    CrossPkgLib.Labeled foreign = new CrossPkgLib.Sensor(Name: "adapter", Temp: 21D);
    localLabel local = CrossPkgLib_LabeledᴠlocalLabel.ᐧFrom(foreign);

    fmt.Println(labelOf(CrossPkgLib_LabeledᴠlocalLabel.ᐧFrom(foreign)));
    fmt.Println(local.Label());
    fmt.Println(CrossPkgLib.Describe(foreign));
}

} // end main_package
