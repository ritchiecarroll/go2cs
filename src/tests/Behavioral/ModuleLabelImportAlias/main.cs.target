namespace go;

using fmt = fmt_package;
using misc = go.beta.io.x_package;
using beta = go.misc.dev.beta_package;
using widgets = go.widgets.org.widgets_package;
using go.misc.dev;
using go.widgets.org;

partial class main_package {

internal static void main() {
    var w = new widgets.Widget(N: 21);
    fmt.Println("self", w.Double(), widgets.Count(w, w));
    fmt.Println("cross", beta.Greek(1));
    fmt.Println("alias", misc.Twice(4));
    slice<widgets.Widget> ws = default;
    ws = append(ws, new widgets.Widget(N: 1));
    fmt.Printf("%T %v\n"u8, ws[0], ws);
}

} // end main_package
