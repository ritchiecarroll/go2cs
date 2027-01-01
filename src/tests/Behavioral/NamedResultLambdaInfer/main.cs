namespace go;

using errors = errors_package;
using fmt = fmt_package;

partial class main_package {

internal static partial (slice<nint> evens, slice<nint> odds, error err) parse(slice<nint> items) {
    [GoFunc("parse.func1")] (slice<nint> e, slice<nint> o, error err) classify(slice<nint> vals) {
        slice<nint> e = default;
        slice<nint> o = default;
        foreach (var (_, v) in range(vals)) {
            if (v < 0) {
                return (default, default, errors.New("negative value"));
            }
            if (v % 2 == 0) {
                e = append(e, v);
            } else {
                o = append(o, v);
            }
        }
        return (e, o, default);
    }

    return classify(items);
}

internal static void main() {
    var (e, o, err) = parse([1, 2, 3, 4, 5, 6]);
    fmt.Println(e, o, err);
}

} // end main_package
