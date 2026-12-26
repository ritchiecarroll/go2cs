namespace go.github.com.pkg;

using fmt = fmt_package;
using io = io_package;
using ꓸꓸꓸany = variadic<any>;

partial class errors_package {

public static partial error New(@string message) {
    return new fundamentalжerror(Ꮡ(new fundamental(
        msg: message,
        stack: callers()
    )));
}

public static partial error Errorf(@string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    return new fundamentalжerror(Ꮡ(new fundamental(
        msg: fmt.Sprintf(format, args.ꓸꓸꓸ),
        stack: callers()
    )));
}

partial struct fundamental {
    internal @string msg;
    /*embed*/ internal ж<stack> stack;
}

internal static @string Error⁔(/*this*/ ref fundamental f) { return f.msg; }

internal static void Format⁔(/*this*/ ref fundamental f, fmt.State s, rune verb) {
    var matchᴛ1 = false;
    if (verb is 'v') { matchᴛ1 = true;
        if (s.Flag('+')) {
            io.WriteString(fmt_StateᴠWriter.ᐧFrom(s), f.msg);
            f.stack.Format(s, verb);
            return;
        }
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && verb is 's') {
        io.WriteString(fmt_StateᴠWriter.ᐧFrom(s), f.msg);
    }
    else if (verb is 'q') { matchᴛ1 = true;
        fmt.Fprintf(fmt_StateᴠWriter.ᐧFrom(s), "%q"u8, f.msg);
    }

}

public static partial error WithStack(error err) {
    if (err == nil) {
        return default;
    }
    return new withStackжerror(Ꮡ(new withStack(
        err,
        callers()
    )));
}

partial struct withStack {
    /*embed*/ internal error error;
    /*embed*/ internal ж<stack> stack;
}

internal static error Cause⁔(/*this*/ ref withStack w) { return w.error; }

internal static error Unwrap⁔(/*this*/ ref withStack w) { return w.error; }

internal static void Format⁔(/*this*/ ref withStack w, fmt.State s, rune verb) {
    var matchᴛ1 = false;
    if (verb is 'v') { matchᴛ1 = true;
        if (s.Flag('+')) {
            fmt.Fprintf(fmt_StateᴠWriter.ᐧFrom(s), "%+v"u8, w.Cause());
            w.stack.Format(s, verb);
            return;
        }
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && verb is 's') {
        io.WriteString(fmt_StateᴠWriter.ᐧFrom(s), w.error.Error());
    }
    else if (verb is 'q') { matchᴛ1 = true;
        fmt.Fprintf(fmt_StateᴠWriter.ᐧFrom(s), "%q"u8, w.error.Error());
    }

}

public static partial error Wrap(error err, @string message) {
    if (err == nil) {
        return default;
    }
    err = new withMessageжerror(Ꮡ(new withMessage(
        cause: err,
        msg: message
    )));
    return new withStackжerror(Ꮡ(new withStack(
        err,
        callers()
    )));
}

public static partial error Wrapf(error err, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    if (err == nil) {
        return default;
    }
    err = new withMessageжerror(Ꮡ(new withMessage(
        cause: err,
        msg: fmt.Sprintf(format, args.ꓸꓸꓸ)
    )));
    return new withStackжerror(Ꮡ(new withStack(
        err,
        callers()
    )));
}

public static error WithMessage(error err, @string message) {
    if (err == nil) {
        return default;
    }
    return new withMessageжerror(Ꮡ(new withMessage(
        cause: err,
        msg: message
    )));
}

public static error WithMessagef(error err, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    if (err == nil) {
        return default;
    }
    return new withMessageжerror(Ꮡ(new withMessage(
        cause: err,
        msg: fmt.Sprintf(format, args.ꓸꓸꓸ)
    )));
}

partial struct withMessage {
    internal error cause;
    internal @string msg;
}

internal static partial @string Error⁔(/*this*/ ref withMessage w) {
    var evalᴛ1 = w.cause.Error();
    return w.msg + ": "u8 + evalᴛ1;
}

internal static error Cause⁔(/*this*/ ref withMessage w) { return w.cause; }

internal static error Unwrap⁔(/*this*/ ref withMessage w) { return w.cause; }

internal static void Format⁔(/*this*/ ref withMessage w, fmt.State s, rune verb) {
    var matchᴛ1 = false;
    if (verb is 'v') {
        if (s.Flag('+')) {
            fmt.Fprintf(fmt_StateᴠWriter.ᐧFrom(s), "%+v\n"u8, w.Cause());
            io.WriteString(fmt_StateᴠWriter.ᐧFrom(s), w.msg);
            return;
        }
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && (verb is 's' or 'q')) { matchᴛ1 = true;
        io.WriteString(fmt_StateᴠWriter.ᐧFrom(s), w.Error());
    }

}

internal partial interface Cause_causer /*dyn*/ {
    error Cause();
}

public static error Cause(error err) {
    while (err != nil) {
        var (cause, ok) = err._<Cause_causer>(ᐧ);
        if (!ok) {
            break;
        }
        err = cause.Cause();
    }
    return err;
}

} // end errors_package
