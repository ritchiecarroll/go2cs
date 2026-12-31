namespace go.github.com.lib.pq.@internal;

using fmt = fmt_package;
using fs = go.io.fs_package;
using os = os_package;
using filepath = path.filepath_package;
using regexp = regexp_package;
using strings = strings_package;
using testing = testing_package;
using go.io;
using path;
using ꓸꓸꓸstring = variadic<@string>;

partial class pqtest_package {

public static bool ErrorContains(error have, @string want) {
    if (have == nil) {
        return want == ""u8;
    }
    if (want == ""u8) {
        return false;
    }
    if (strings.HasPrefix(want, "re:")) {
        var (m, err) = regexp.MatchString(want[3..], have.Error());
        if (err != nil) {
            throw panic(fmt.Errorf("pqtest.ErrorContains: %w"u8, err));
        }
        return m;
    }
    if (strings.HasPrefix(want, "or:")) {
        foreach (var (_, w) in range(strings.Split(want[3..], "|"))) {
            if (strings.Contains(have.Error(), w)) {
                return true;
            }
        }
        return false;
    }
    return strings.Contains(have.Error(), want);
}

public static slice<byte> Read(ж<testing.T> t, params ꓸꓸꓸstring pathsʗp) {
    var paths = pathsʗp;

    t.Helper();
    @string path = filepath.Join(paths.ꓸꓸꓸ);
    var (@file, err) = os.ReadFile(path);
    if (err != nil) {
        t.Fatalf("ztest.Read: cannot read %v: %v", path, err);
    }
    return @file;
}

public static void Write(ж<testing.T> t, slice<byte> data, params ꓸꓸꓸstring pathsʗp) {
    var paths = pathsʗp;

    t.Helper();
    @string path = filepath.Join(paths.ꓸꓸꓸ);
    var err = os.WriteFile(path, data, 511); if (err != nil) {
        t.Fatalf("ztest.Write: cannot write to %v: %v", path, err);
    }
}

public static void Chmod(ж<testing.T> t, fs.FileMode mode, params ꓸꓸꓸstring pathsʗp) {
    var paths = pathsʗp;

    t.Helper();
    @string path = filepath.Join(paths.ꓸꓸꓸ);
    var err = os.Chmod(path, mode); if (err != nil) {
        t.Fatalf("ztest.Chmod(%q): %s", path, err);
    }
}

public static @string TempFile(ж<testing.T> t, @string name, @string data) {
    t.Helper();
    if (name == ""u8) {
        name = "ztest";
    }
    name = filepath.Join(t.TempDir(), name);
    tempFile(t, name, data);
    return name;
}

internal static void tempFile(ж<testing.T> t, @string path, @string data) {
    t.Helper();
    var err = os.WriteFile(path, slice<byte>(data), 438);
    if (err != nil) {
        t.Fatalf("ztest.TempFile: %s", err);
    }
}

public static @string NormalizeIndent(@string @in) {
    nint indent = 0;
    foreach (var (_, c) in strings.TrimLeft(@in, "\n")) {
        if (c != '\t') {
            break;
        }
        indent++;
    }

    ref var r = ref heap(new strings.Builder(), out var Ꮡr);
    foreach (var (_, line) in range(strings.Split(@in, "\n"))) {
        Ꮡr.WriteString(strings.Replace(line, "\t", "", indent) + "\n"u8);
    }

    return strings.TrimSpace(r.String());
}

} // end pqtest_package
