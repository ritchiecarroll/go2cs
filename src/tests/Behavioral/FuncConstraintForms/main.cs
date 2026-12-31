namespace go;

using fmt = fmt_package;
using across = FuncConstraintForms.across_package;
using inplace = FuncConstraintForms.inplace_package;
using methods = FuncConstraintForms.methods_package;
using nils = FuncConstraintForms.nils_package;
using several = FuncConstraintForms.several_package;
using unions = FuncConstraintForms.unions_package;
using unnamed = FuncConstraintForms.unnamed_package;
using FuncConstraintForms;

partial class main_package {

internal static void main() {
    fmt.Println("methods");
    methods.Run();
    fmt.Println("nils");
    nils.Run();
    fmt.Println("unions");
    unions.Run();
    fmt.Println("unnamed");
    unnamed.Run();
    fmt.Println("several");
    several.Run();
    fmt.Println("across");
    across.Run();
    fmt.Println("in place");
    inplace.Run();
}

} // end main_package
