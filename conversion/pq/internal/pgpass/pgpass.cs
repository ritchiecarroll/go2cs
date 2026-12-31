namespace go.github.com.lib.pq.@internal;

using bufio = bufio_package;
using os = os_package;
using filepath = path.filepath_package;
using strings = strings_package;
using pqutil = go.github.com.lib.pq.@internal.pqutil_package;
using go.github.com.lib.pq.@internal;
using io = io_package;
using path;

partial class pgpass_package {

public static @string PasswordFromPgpass(@string passfile, @string user, @string password, @string host, @string port, @string dbname) { GoFrame ᒐ = default; try {
    if (password != ""u8) {
        return password;
    }

    @string filename = pqutil.Pgpass(passfile);
    if (filename == ""u8) {
        return "";
    }

    var (fp, err) = os.Open(filename);
    if (err != nil) {
        return "";
    }
    var fpʗ1 = fp;
    defer(() => fpʗ1.Close(), ref ᒐ);

    var scan = bufio.NewScanner(new os_FileжReader(fp));
    while (scan.Scan()) {
        @string line = scan.Text();
        if (len(line) == 0 || line[0] == '#') {
            continue;
        }
        var split = splitFields(line);
        if (len(split) != 5) {
            continue;
        }

        var socket = host == ""u8 || filepath.IsAbs(host) || strings.HasPrefix(host, "@");
        if ((split[0] == "*" || split[0] == host || (split[0] == "localhost" && socket)) && (split[1] == "*" || split[1] == port) && (split[2] == "*" || split[2] == dbname) && (split[3] == "*" || split[3] == user)) {
            return split[4];
        }
    }

    return "";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static slice<@string> splitFields(@string s) {
    slice<@string> fs = new slice<@string>(0, 5);
    slice<rune> f = new slice<rune>(0, len(s));
    bool esc = default;
    foreach (var (_, c) in s) {
        switch (ᐧ) {
        case {} when esc: {
            (f, esc) = (append(f, c), false);
            break;
        }
        case {} when c is '\\': {
            esc = true;
            break;
        }
        case {} when c is ':': {
            (fs, f) = (append(fs, (@string)f), f[..0]);
            break;
        }
        default: {
            f = append(f, c);
            break;
        }}

    }
    return append(fs, (@string)f);
}

} // end pgpass_package
