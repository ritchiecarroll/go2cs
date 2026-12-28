namespace go;

using fmt = fmt_package;
using forms = ForeignPromotionAtRunTime.forms_package;
using trees = ForeignPromotionAtRunTime.trees_package;
using ForeignPromotionAtRunTime;

partial class main_package {

internal static void main() {
    fmt.Println("forms");
    forms.Run();
    fmt.Println("trees");
    trees.Run();
}

} // end main_package
