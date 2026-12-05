namespace go;

using fmt = fmt_package;
using codec = GoSegmentRoot.go.codec_package;
using GoSegmentRoot.go;

partial class main_package {

internal static void main() {
    foreach (var (_, k) in range(slice<nuint>([0, 10, 1100]))) {
        var (s, fits) = codec.Scale(3, k);
        if (len(s) > 20) {
            s = s[..20] + "...";
        }

        fmt.Println(k, s, fits);
    }
}

} // end main_package
