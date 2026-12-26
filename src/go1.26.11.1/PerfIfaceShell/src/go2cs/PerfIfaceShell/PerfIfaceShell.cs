namespace go;

using fmt = fmt_package;
using time = time_package;
using static main_package;

partial class main_package {

partial struct counter /*num:nint*/;

} partial class mainᴛcounter {

internal static nint Len(this counter c) { return (nint)c; }

} partial class main_package {

partial struct box {
    internal nint n;
}

} partial class mainᴛbox {

internal static nint Len(this ref box b) { return b.n; }

} partial class main_package {

internal partial interface run_type /*dyn*/ {
    nint Len();
}

internal static nint run(nint n) {
    var values = slice<any>([(counter)3, Ꮡ(new box(n: 5))]);
    nint total = 0;

    for (nint i = 0; i < n; i++) {
        {
            var (v, ok) = values[0]._<run_type>(ᐧ); if (ok) {
                total += v.Len();
            }
        }

        {
            var (v, ok) = values[1]._<run_type>(ᐧ); if (ok) {
                total += v.Len();
            }
        }
    }

    return total;
}

internal static void main() {
    var start = time.Now().UnixNano();

    nint total = run(5000000);

    var elapsed = time.Now().UnixNano() - start;
    fmt.Println("checksum:", total);
    fmt.Println("elapsed_ns:", elapsed);
}

} // end main_package
