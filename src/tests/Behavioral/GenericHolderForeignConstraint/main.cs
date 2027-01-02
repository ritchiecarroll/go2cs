namespace go;

using fmt = fmt_package;
using iterators = GenericHolderForeignConstraint.iterators_package;
using GenericHolderForeignConstraint;

partial class main_package {

internal static void main() {
    var it = Ꮡ(new iterators.Iterator<@string>());
    it.SetText((@string)"gopher");

    nint steps = 0;
    while (it.Next()) {
        steps++;
    }

    fmt.Println("string steps:", steps, "pos:", it.Pos());

    var bytes = new iterators.Iterator<slice<byte>>();
    bytes.SetText(slice<byte>("go"u8));
    bytes.Next();
    fmt.Println("bytes pos:", bytes.Pos());

    var w = iterators.NewWindow<nint, slice<byte>>(7, slice<byte>("abc"u8));
    fmt.Println("window:", w.Key(), w.Len());

    var named = iterators.NewWindow<@string, @string>((@string)"k", (@string)"hello");
    fmt.Println("named window:", named.Key(), named.Len());
    readers();
}

} // end main_package
