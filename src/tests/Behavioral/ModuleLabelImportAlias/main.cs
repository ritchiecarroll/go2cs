namespace go;

using fmt = fmt_package;
using Δmisc = go.beta.io.x_package;
using Δbeta = go.misc.dev.beta_package;
using Δwidgets = go.widgets.org.widgets_package;
using go.misc.dev;
using go.widgets.org;

partial class main_package {

internal static void main() {
    var w = new Δwidgets.Widget(N: 21);
    fmt.Println("self", w.Double(), Δwidgets.Count(w, w));
    fmt.Println("cross", Δbeta.Greek(1));
    fmt.Println("alias", Δmisc.Twice(4));
    slice<Δwidgets.Widget> ws = default;
    ws = append(ws, new Δwidgets.Widget(N: 1));
    fmt.Printf("%T %v\n"u8, ws[0], ws);
}

} // end main_package
