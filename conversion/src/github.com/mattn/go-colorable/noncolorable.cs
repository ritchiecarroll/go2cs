namespace go.github.com.mattn.go_colorable;

using bytes = bytes_package;
using io = io_package;

partial class colorable_package {

partial struct NonColorable {
    internal io.Writer @out;
}

public static io.Writer NewNonColorable(io.Writer w) {
    return new NonColorableжWriter(Ꮡ(new NonColorable(@out: w)));
}

internal static (nint n, error err) Write⁔(/*this*/ ref NonColorable w, slice<byte> data) {
    for (nint offset = 0; offset < len(data); ) {
        nint escape = bytes.IndexByte(data.slice(offset), 0x1b);
        if (escape < 0) {
            w.@out.Write(data.slice(offset));
            break;
        }
        if (escape > 0) {
            var (nΔ1, errΔ1) = w.@out.Write(data.slice(offset, offset + escape)); if (errΔ1 != nil || nΔ1 != escape) {
                break;
            }
        }
        offset += escape + 1;
        if (offset == len(data)) {
            break;
        }
        var c2 = data[offset];
        offset++;
        if (c2 != 0x5b) {
            continue;
        }

        while (offset < len(data)) {
            var c = data[offset];
            offset++;
            if (('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || c == '@') {
                break;
            }
        }
    }

    return (len(data), default);
}

} // end colorable_package
