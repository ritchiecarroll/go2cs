namespace go.github.com.lib.pq.@internal;

using bufio = bufio_package;
using fmt = fmt_package;
using os = os_package;
using strings = strings_package;
using pqutil = go.github.com.lib.pq.@internal.pqutil_package;
using go.github.com.lib.pq.@internal;
using io = io_package;

partial class pgservice_package {

public static (map<@string, @string>, error) FindService(@string path, @string service) { GoFrame ᒐ = default; try {
    var (fp, err) = os.Open(path);
    if (err != nil) {
        if (pqutil.ErrNotExists(err)) {
            return (default, fmt.Errorf("service file %q not found"u8, path));
        }
        return (default, err);
    }
    var fpʗ1 = fp;
    defer(() => fpʗ1.Close(), ref ᒐ);

    ж<bufio.Scanner> scan = bufio.NewScanner(new os_FileжReader(fp));
    nint i = default;
    while (scan.Scan()) {
        i++;
        @string line = strings.TrimSpace(scan.Text());
        if (line == ""u8 || line[0] == '#') {
            continue;
        }

        if (line[0] == '[' && line[len(line) - 1] == ']' && strings.TrimSpace(line.slice(1, len(line) - 1)) == service) {
            var opts = new map<@string, @string>();
            while (scan.Scan()) {
                i++;
                @string lineΔ1 = strings.TrimSpace(scan.Text());
                if (lineΔ1 == ""u8 || lineΔ1[0] == '#') {
                    continue;
                }
                if (lineΔ1[0] == '[' && lineΔ1[len(lineΔ1) - 1] == ']') {
                    return (opts, default);
                }

                var (k, v, ok) = strings.Cut(lineΔ1, "=");
                if (!ok) {
                    return (default, fmt.Errorf("line %d: missing '=' in %q"u8, i, lineΔ1));
                }
                (k, v) = (strings.TrimSpace(k), strings.TrimSpace(v));
                if (k == ""u8) {
                    return (default, fmt.Errorf("line %d: no value before '=' in %q"u8, i, lineΔ1));
                }
                opts[k] = v;
            }
            if (scan.Err() != nil) {
                return (default, scan.Err());
            }
            return (opts, default);
        }
    }
    if (scan.Err() != nil) {
        return (default, scan.Err());
    }

    return (default, fmt.Errorf("definition of service %q not found"u8, service));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

} // end pgservice_package
