namespace go;

using fmt = fmt_package;
using elem = WitnessDynCrossAssembly.elem_package;
using made = WitnessDynCrossAssembly.made_package;
using typed = WitnessDynCrossAssembly.typed_package;
using user = WitnessDynCrossAssembly.user_package;
using WitnessDynCrossAssembly;

partial class main_package {

internal static void main() {
    fmt.Println(typed.Run());
    fmt.Println(user.Run());
    fmt.Println(user.Fill());

    ж<made.Shelf<elem.Val, made.NamedΔshapeDyn<elem.Val>>> shelf = default;
    slice<@string> labels = default;
    (shelf, labels) = made.Make();
    shelf.Add(new elem.Val(N: "main"));
    fmt.Println(shelf.Labels(), labels);
    var (_, same) = ((any)(shelf.Value))._<made.Shelf<elem.Val, made.NamedΔshapeDyn<elem.Val>>>(ᐧ);
    fmt.Println(same);
}

} // end main_package
