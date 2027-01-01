namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct errorString /*@string*/;

internal static @string Error(this errorString e) { return "err: "u8 + ((@string)e); }

partial struct label /*@string*/;

internal static partial void main() {
    error e = ((errorString)(@string)"kaboom");
    fmt.Println(e.Error());

    label l = (label)(@string)"tag";
    fmt.Println(l, len(l));

    label st = (label)(@string)"json,omitempty";
    fmt.Println(st[0], st[4]);
    label name = st[0..4];
    fmt.Println(name, name != ""u8, name == "json"u8);
}

} // end main_package
