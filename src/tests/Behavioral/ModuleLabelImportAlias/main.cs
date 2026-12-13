namespace go;

using fmt = fmt_package;
using Δast = global::go.go.ast_package;
using y = global::go.ast.dev.y_package;
using Δmisc = global::go.beta.io.x_package;
using Δbeta = global::go.misc.dev.beta_package;
using Δwidgets = global::go.widgets.org.widgets_package;
using global::go.ast.dev;
using global::go.go;
using global::go.misc.dev;
using global::go.widgets.org;

partial class main_package {

internal static void main() {
    var w = new Δwidgets.Widget(N: 21);
    fmt.Println("self", w.Double(), Δwidgets.Count(w, w));
    fmt.Println("cross", Δbeta.Greek(1));
    fmt.Println("alias", Δmisc.Twice(4));
    slice<Δwidgets.Widget> ws = default;
    ws = append(ws, new Δwidgets.Widget(N: 1));
    fmt.Printf("%T %v\n"u8, ws[0], ws);

    var evalᴛ1 = Δast.NewIdent("a");
    var evalᴛ2 = y.Name("b");
    fmt.Println("stdlib", evalᴛ1.Name, evalᴛ2);
}

} // end main_package
