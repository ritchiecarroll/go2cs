namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Sizer {
    nint Len();
}

internal static partial void main() {
    Table t = default;
    t.Add("a");
    t.Add("b");

    Sizer s = t;
    fmt.Println(s.Len(), t.Rows);
}

} // end main_package
