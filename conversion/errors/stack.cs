namespace go.github.com.pkg;

using fmt = fmt_package;
using io = io_package;
using path = path_package;
using runtime = runtime_package;
using strconv = strconv_package;
using strings = strings_package;

partial class errors_package {

partial struct Frame /*num:uintptr*/;

internal static uintptr pc⁔(/*this*/ Frame f) { return (uintptr)f - 1; }

internal static @string file⁔(/*this*/ Frame f) {
    var fn = runtime.FuncForPC(f.pc());
    if (fn == nil) {
        return "unknown";
    }
    var (@file, _) = fn.FileLine(f.pc());
    return @file;
}

internal static nint line⁔(/*this*/ Frame f) {
    var fn = runtime.FuncForPC(f.pc());
    if (fn == nil) {
        return 0;
    }
    var (_, line) = fn.FileLine(f.pc());
    return line;
}

internal static @string name⁔(/*this*/ Frame f) {
    var fn = runtime.FuncForPC(f.pc());
    if (fn == nil) {
        return "unknown";
    }
    return fn.Name();
}

internal static void Format⁔(/*this*/ Frame f, fmt.State s, rune verb) {
    switch (verb) {
    case 's': {
        switch (ᐧ) {
        case {} when s.Flag('+'): {
            io.WriteString(fmt_StateᴠWriter.ᐧFrom(s), f.name());
            io.WriteString(fmt_StateᴠWriter.ᐧFrom(s), "\n\t");
            io.WriteString(fmt_StateᴠWriter.ᐧFrom(s), f.@file());
            break;
        }
        default: {
            io.WriteString(fmt_StateᴠWriter.ᐧFrom(s), path.Base(f.@file()));
            break;
        }}

        break;
    }
    case 'd': {
        io.WriteString(fmt_StateᴠWriter.ᐧFrom(s), strconv.Itoa(f.line()));
        break;
    }
    case 'n': {
        io.WriteString(fmt_StateᴠWriter.ᐧFrom(s), funcname(f.name()));
        break;
    }
    case 'v': {
        f.Format(s, 's');
        io.WriteString(fmt_StateᴠWriter.ᐧFrom(s), ":");
        f.Format(s, 'd');
        break;
    }}

}

internal static (slice<byte>, error) MarshalText⁔(/*this*/ Frame f) {
    @string name = f.name();
    if (name == "unknown"u8) {
        return (slice<byte>(name), default);
    }
    return (slice<byte>(fmt.Sprintf("%s %s:%d"u8, name, f.@file(), f.line())), default);
}

partial struct StackTrace /*[]Frame*/;

internal static void Format⁔(/*this*/ StackTrace st, fmt.State s, rune verb) {
    switch (verb) {
    case 'v': {
        switch (ᐧ) {
        case {} when s.Flag('+'): {
            foreach (var (_, f) in range<Frame>(st)) {
                io.WriteString(fmt_StateᴠWriter.ᐧFrom(s), "\n");
                f.Format(s, verb);
            }
            break;
        }
        case {} when s.Flag('#'): {
            fmt.Fprintf(fmt_StateᴠWriter.ᐧFrom(s), "%#v"u8, (slice<Frame>)st);
            break;
        }
        default: {
            st.formatSlice(s, verb);
            break;
        }}

        break;
    }
    case 's': {
        st.formatSlice(s, verb);
        break;
    }}

}

internal static void formatSlice⁔(/*this*/ StackTrace st, fmt.State s, rune verb) {
    io.WriteString(fmt_StateᴠWriter.ᐧFrom(s), "[");
    foreach (var (i, f) in range<Frame>(st)) {
        if (i > 0) {
            io.WriteString(fmt_StateᴠWriter.ᐧFrom(s), " ");
        }
        f.Format(s, verb);
    }
    io.WriteString(fmt_StateᴠWriter.ᐧFrom(s), "]");
}

partial struct stack /*[]uintptr*/;

internal static void Format⁔(/*this*/ ref stack s, fmt.State st, rune verb) {
    switch (verb) {
    case 'v': {
        switch (ᐧ) {
        case {} when st.Flag('+'): {
            foreach (var (_, pc) in range<uintptr>(s)) {
                var f = (Frame)pc;
                fmt.Fprintf(fmt_StateᴠWriter.ᐧFrom(st), "\n%+v"u8, f);
            }
            break;
        }}

        break;
    }}

}

internal static StackTrace StackTrace⁔(/*this*/ ref stack s) {
    var f = new slice<Frame>(len(s));
    for (nint i = 0; i < len(f); i++) {
        f[i] = (Frame)(s)[i];
    }
    return f;
}

internal static partial ж<stack> callers() {
    UntypedInt depth = 32;
    array<uintptr> pcs = new(32); /* depth */
    nint n = runtime.Callers(3, pcs[..]);
    ref var st = ref heap<stack>(out var Ꮡst);

    st = pcs.slice(0, n);
    return Ꮡst;
}

internal static @string funcname(@string name) {
    nint i = strings.LastIndex(name, "/");
    name = name.slice(i + 1);
    i = strings.Index(name, ".");
    return name.slice(i + 1);
}

} // end errors_package
