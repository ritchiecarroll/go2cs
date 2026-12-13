namespace go;

using fmt = fmt_package;
using lib = global::go.go.example.org.lib_package;
using global::go.go.example.org;

partial class main_package {

partial struct objects<T> /*[]T*/
    where T : lib.Marshaler;

internal static void push<T>(this ref objects<T> os, T v)
    where T : lib.Marshaler
{ os = append(os, v.ΔCopy()); }

internal static @string marks<T>(this objects<T> os)
    where T : lib.Marshaler
{
    @string s = "";
    foreach (var (_, v) in range<T>(os)) {
        s += v.Mark();
    }
    return s;
}

partial struct level /*num:nint*/;
partial struct other /*num:nint*/;

partial struct wide /*num:uint64*/;
partial struct narrow /*num:int64*/;

internal static void main() {
    var os = Ꮡ(new objects<lib.Tag>(new lib.Tag[]{}.slice()));
    os.push((lib.Tag)((@string)"a"));
    os.push((lib.Tag)(@string)"b");
    fmt.Println(os.marks(), len(os.ValueSlot));

    level l = 7;
    other o = (other)(nint)l;
    fmt.Println(o + 1);

    wide w = 40;
    var n = (narrow)(int64)w;
    fmt.Println(n + 2);
}

} // end main_package
