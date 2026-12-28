namespace go.github.com.lib.pq.@internal;

partial class pqsql_package {

public static bool StartsWithCopy(@string query) {
    if (len(query) < 4) {
        return false;
    }
    bool linecmt = default, blockcmt = default;
    for (nint i = 0; i < len(query); i++) {
        var c = query[i];
        if (linecmt) {
            linecmt = c != '\n';
            continue;
        }
        if (blockcmt) {
            blockcmt = !(c == '/' && query[i - 1] == '*');
            continue;
        }
        if (c == '-' && len(query) > i + 1 && query[i + 1] == '-') {
            linecmt = true;
            continue;
        }
        if (c == '/' && len(query) > i + 1 && query[i + 1] == '*') {
            blockcmt = true;
            continue;
        }
        if (c == ' ' || c == '\t' || c == '\r' || c == '\n') {
            continue;
        }

        return len(query) > i + 3 && (byte)(c | 0x20) == 'c' && (byte)(query[i + 1] | 0x20) == 'o' && (byte)(query[i + 2] | 0x20) == 'p' && (byte)(query[i + 3] | 0x20) == 'y';
    }
    return false;
}

} // end pqsql_package
