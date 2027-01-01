namespace go.github.com.go_chi.chi.v5;

using fmt = fmt_package;
using io = io_package;
using os = os_package;
using fs = go.io.fs_package;
using go.io;
using ꓸꓸꓸany = variadic<any>;

partial class middleware_package {

internal static slice<byte> nBlack = [(byte)'\u001b', (byte)'[', (byte)'3', (byte)'0', (byte)'m'];
internal static slice<byte> nRed = [(byte)'\u001b', (byte)'[', (byte)'3', (byte)'1', (byte)'m'];
internal static slice<byte> nGreen = [(byte)'\u001b', (byte)'[', (byte)'3', (byte)'2', (byte)'m'];
internal static slice<byte> nYellow = [(byte)'\u001b', (byte)'[', (byte)'3', (byte)'3', (byte)'m'];
internal static slice<byte> nBlue = [(byte)'\u001b', (byte)'[', (byte)'3', (byte)'4', (byte)'m'];
internal static slice<byte> nMagenta = [(byte)'\u001b', (byte)'[', (byte)'3', (byte)'5', (byte)'m'];
internal static slice<byte> nCyan = [(byte)'\u001b', (byte)'[', (byte)'3', (byte)'6', (byte)'m'];
internal static slice<byte> nWhite = [(byte)'\u001b', (byte)'[', (byte)'3', (byte)'7', (byte)'m'];
internal static slice<byte> bBlack = [(byte)'\u001b', (byte)'[', (byte)'3', (byte)'0', (byte)';', (byte)'1', (byte)'m'];
internal static slice<byte> bRed = [(byte)'\u001b', (byte)'[', (byte)'3', (byte)'1', (byte)';', (byte)'1', (byte)'m'];
internal static slice<byte> bGreen = [(byte)'\u001b', (byte)'[', (byte)'3', (byte)'2', (byte)';', (byte)'1', (byte)'m'];
internal static slice<byte> bYellow = [(byte)'\u001b', (byte)'[', (byte)'3', (byte)'3', (byte)';', (byte)'1', (byte)'m'];
internal static slice<byte> bBlue = [(byte)'\u001b', (byte)'[', (byte)'3', (byte)'4', (byte)';', (byte)'1', (byte)'m'];
internal static slice<byte> bMagenta = [(byte)'\u001b', (byte)'[', (byte)'3', (byte)'5', (byte)';', (byte)'1', (byte)'m'];
internal static slice<byte> bCyan = [(byte)'\u001b', (byte)'[', (byte)'3', (byte)'6', (byte)';', (byte)'1', (byte)'m'];
internal static slice<byte> bWhite = [(byte)'\u001b', (byte)'[', (byte)'3', (byte)'7', (byte)';', (byte)'1', (byte)'m'];
internal static slice<byte> reset = [(byte)'\u001b', (byte)'[', (byte)'0', (byte)'m'];

public static readonly ж<bool> ᏑIsTTY = new StaticBox<bool>(default(bool));
public static ref bool IsTTY => ref ((StaticBox<bool>)ᏑIsTTY).ValueSlot;

internal static void initΔ2() {
    var (fi, err) = os.Stdout.Stat();
    if (err == nil) {
        var m = (fs.FileMode)(os.ModeDevice | os.ModeCharDevice);
        IsTTY = (fs.FileMode)(fi.Mode() & m) == m;
    }
}

internal static partial void cW(io.Writer w, bool useColor, slice<byte> color, @string s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    if (IsTTY && useColor) {
        w.Write(color);
    }
    fmt.Fprintf(w, s, args.ꓸꓸꓸ);
    if (IsTTY && useColor) {
        w.Write(reset);
    }
}

} // end middleware_package
