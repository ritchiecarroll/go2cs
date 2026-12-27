namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Counter /*num:nint*/;

public static @string String(this Counter c) {
    return fmt.Sprint((nint)c);
}

internal static partial void main() {
    Counter c = 5;
    var recvʗ1 = c;
    var f = [GoWrapper("Counter.String-fm")] () => recvʗ1.String();
    fmt.Println(f());
}

} // end main_package
