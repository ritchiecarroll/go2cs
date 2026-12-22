namespace go;

using fmt = fmt_package;
using sub = PackageBelowCommand.mw.sub_package;
using PackageBelowCommand.mw;

partial class main_package {

internal static void main() { fmt.Println(sub.Greet("from the command")); }

} // end main_package
