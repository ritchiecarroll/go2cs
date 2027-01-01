namespace go;

using fmt = fmt_package;
using forms = ForeignPromotionAtRunTime.forms_package;
using tail = ForeignPromotionAtRunTime.tail_package;
using trees = ForeignPromotionAtRunTime.trees_package;
using whose = ForeignPromotionAtRunTime.whose_package;
using ForeignPromotionAtRunTime;

partial class main_package {

internal static void main() {
    fmt.Println("forms");
    forms.Run();
    fmt.Println("trees");
    trees.Run();
    fmt.Println("whose");
    whose.Run();
    fmt.Println("tail");
    tail.Run();
}

} // end main_package
