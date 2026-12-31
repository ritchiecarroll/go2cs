namespace go.github.com.joho;

using bytes = bytes_package;
using fmt = fmt_package;
using io = io_package;
using os = os_package;
using exec = go.os.exec_package;
using sort = sort_package;
using strconv = strconv_package;
using strings = strings_package;
using go.os;
using ꓸꓸꓸstring = variadic<@string>;

partial class godotenv_package {

internal static readonly @string doubleQuoteSpecialChars = "\\\n\r\"!$`"u8;

public static (map<@string, @string>, error) Parse(io.Reader r) {
    ref var buf = ref heap(new bytes.Buffer(), out var Ꮡbuf);
    var (_, err) = io.Copy(new bytes_BufferжWriter(Ꮡbuf), r);
    if (err != nil) {
        return (default, err);
    }

    return UnmarshalBytes(buf.Bytes());
}

public static error /*err*/ Load(params ꓸꓸꓸstring filenamesʗp) {
    error err = default;
    var filenames = filenamesʗp.slice();

    filenames = filenamesOrDefault(filenames);

    foreach (var (_, filename) in range(filenames)) {
        err = loadFile(filename, false);
        if (err != nil) {
            return err;
        }
    }
    return err;
}

public static error /*err*/ Overload(params ꓸꓸꓸstring filenamesʗp) {
    error err = default;
    var filenames = filenamesʗp.slice();

    filenames = filenamesOrDefault(filenames);

    foreach (var (_, filename) in range(filenames)) {
        err = loadFile(filename, true);
        if (err != nil) {
            return err;
        }
    }
    return err;
}

public static (map<@string, @string> envMap, error err) Read(params ꓸꓸꓸstring filenamesʗp) {
    map<@string, @string> envMap = default;
    error err = default;
    var filenames = filenamesʗp.slice();

    filenames = filenamesOrDefault(filenames);
    envMap = new map<@string, @string>();

    foreach (var (_, filename) in range(filenames)) {
        var (individualEnvMap, individualErr) = readFile(filename);

        if (individualErr != nil) {
            err = individualErr;
            return (envMap, err);
        }

        foreach (var (key, value) in individualEnvMap) {
            envMap[key] = value;
        }
    }

    return (envMap, err);
}

public static (map<@string, @string> envMap, error err) Unmarshal(@string str) {
    return UnmarshalBytes(slice<byte>(str));
}

public static (map<@string, @string>, error) UnmarshalBytes(slice<byte> src) {
    var @out = new map<@string, @string>();
    var err = parseBytes(src, @out);

    return (@out, err);
}

public static partial error Exec(slice<@string> filenames, @string cmd, slice<@string> cmdArgs, bool overload) {
    Funcꓸꓸꓸ<@string, error> op = Load;
    if (overload) {
        op = Overload;
    }
    var err = op(filenames.ꓸꓸꓸ); if (err != nil) {
        return err;
    }

    var command = exec.Command(cmd, cmdArgs.ꓸꓸꓸ);
    command.Stdin = new os_FileжReader(os.Stdin);
    command.Stdout = new os.FileжWriter(os.Stdout);
    command.Stderr = new os.FileжWriter(os.Stderr);
    return command.Run();
}

public static error Write(map<@string, @string> envMap, @string filename) { GoFrame ᒐ = default; try {
    var (content, err) = Marshal(envMap);
    if (err != nil) {
        return err;
    }
    (var @file, err) = os.Create(filename);
    if (err != nil) {
        return err;
    }
    var fileʗ1 = @file;
    defer(() => fileʗ1.Close(), ref ᒐ);
    (_, err) = @file.WriteString(content + "\n"u8);
    if (err != nil) {
        return err;
    }
    return @file.Sync();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

public static (@string, error) Marshal(map<@string, @string> envMap) {
    var linesᴷ = new stackAppend<@string>();

    var lines = new slice<@string>(0, len(envMap));
    foreach (var (k, v) in envMap) {
        var (d, err) = strconv.Atoi(v); if (err == nil) {
            lines = append(linesᴷ, lines, fmt.Sprintf(@"%s=%d"u8, k, d));
        } else {
            lines = append(lines, fmt.Sprintf(@"%s=""%s"""u8, k, doubleQuoteEscape(v)));
        }
    }
    sort.Strings(lines);
    return (strings.Join(lines, "\n"), default);
}

internal static slice<@string> filenamesOrDefault(slice<@string> filenames) {
    if (len(filenames) == 0) {
        return [".env"];
    }
    return filenames;
}

internal static error loadFile(@string filename, bool overload) {
    var (envMap, err) = readFile(filename);
    if (err != nil) {
        return err;
    }

    var currentEnv = new map<@string, bool>{};
    var rawEnv = os.Environ();
    foreach (var (_, rawEnvLine) in range(rawEnv)) {
        @string key = strings.Split(rawEnvLine, "=")[0];
        currentEnv[key] = true;
    }

    foreach (var (key, value) in envMap) {
        if (!currentEnv[key] || overload) {
            _ = os.Setenv(key, value);
        }
    }

    return default;
}

internal static (map<@string, @string> envMap, error err) readFile(@string filename) { map<@string, @string> envMap = default; error err = default; GoFrame ᒐ = default; try {
    (var @file, err) = os.Open(filename);
    if (err != nil) {
        goto ᒐdone;
    }
    var fileʗ1 = @file;
    defer(() => fileʗ1.Close(), ref ᒐ);

    (envMap, err) = Parse(new os_FileжReader(@file));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (envMap, err); }

internal static @string doubleQuoteEscape(@string line) {
    foreach (var (_, c) in (@string)doubleQuoteSpecialChars) {
        @string toReplace = "\\"u8 + ((@string)c);
        if (c == '\n') {
            toReplace = @"\n";
        }
        if (c == '\r') {
            toReplace = @"\r";
        }
        line = strings.Replace(line, (@string)c, toReplace, -1);
    }
    return line;
}

} // end godotenv_package
