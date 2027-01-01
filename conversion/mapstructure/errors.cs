namespace go.github.com.go_viper.mapstructure.v2;

using errors = errors_package;
using fmt = fmt_package;
using net = net_package;
using url = go.net.url_package;
using reflect = reflect_package;
using strconv = strconv_package;
using strings = strings_package;
using time = time_package;
using go.net;

partial class mapstructure_package {

partial interface Error :
    error
{
    void mapstructure();
}

partial struct DecodeError {
    internal @string name;
    internal error err;
}

internal static ж<DecodeError> newDecodeError(@string name, error err) {
    return Ꮡ(new DecodeError(
        name: name,
        err: err
    ));
}

internal static @string Name⁔(/*this*/ ref DecodeError e) {
    return e.name;
}

internal static error Unwrap⁔(/*this*/ ref DecodeError e) {
    return e.err;
}

internal static @string Error⁔(/*this*/ ref DecodeError e) {
    return fmt.Sprintf("'%s' %s"u8, e.name, e.err);
}

internal static void mapstructure⁔(/*this*/ ref DecodeError _) { }

partial struct ParseError {
    public reflect.Value Expected;
    public any Value;
    public error Err;
}

internal static @string Error⁔(/*this*/ ref ParseError e) {
    return fmt.Sprintf("cannot parse value as '%s': %s"u8, e.Expected.Type(), e.Err);
}

internal static void mapstructure⁔(/*this*/ ref ParseError _) { }

partial struct UnconvertibleTypeError {
    public reflect.Value Expected;
    public any Value;
}

internal static @string Error⁔(/*this*/ ref UnconvertibleTypeError e) {
    return fmt.Sprintf(
        "expected type '%s', got unconvertible type '%s'"u8,
        e.Expected.Type(),
        reflect.TypeOf(e.Value));
}

internal static void mapstructure⁔(/*this*/ ref UnconvertibleTypeError _) { }

internal static error wrapStrconvNumError(error err) {
    if (err == nil) {
        return default;
    }

    var (errΔ1, ok) = err._<ж<strconv.NumError>>(ᐧ); if (ok) {
        return new strconvNumErrorжerror(Ꮡ(new strconvNumError(Err: errΔ1)));
    }

    return err;
}

partial struct strconvNumError {
    public ж<strconv.NumError> Err;
}

internal static partial @string Error⁔(/*this*/ ref strconvNumError e) {
    var evalᴛ1 = e.Err.Err.Error();
    return "strconv."u8 + e.Err.Func + ": "u8 + evalᴛ1;
}

internal static error Unwrap⁔(/*this*/ ref strconvNumError e) { return new strconv.NumErrorжerror(e.Err); }

internal static error wrapUrlError(error err) {
    if (err == nil) {
        return default;
    }

    var (errΔ1, ok) = err._<ж<url.Error>>(ᐧ); if (ok) {
        return new urlErrorжerror(Ꮡ(new urlError(Err: errΔ1)));
    }

    return err;
}

partial struct urlError {
    public ж<url.Error> Err;
}

internal static @string Error⁔(/*this*/ ref urlError e) {
    return fmt.Sprintf("%s"u8, e.Err.Err);
}

internal static error Unwrap⁔(/*this*/ ref urlError e) { return new url.Errorжerror(e.Err); }

internal static error wrapNetParseError(error err) {
    if (err == nil) {
        return default;
    }

    var (errΔ1, ok) = err._<ж<net.ParseError>>(ᐧ); if (ok) {
        return new netParseErrorжerror(Ꮡ(new netParseError(Err: errΔ1)));
    }

    return err;
}

partial struct netParseError {
    public ж<net.ParseError> Err;
}

internal static @string Error⁔(/*this*/ ref netParseError e) {
    return "invalid "u8 + e.Err.Type;
}

internal static error Unwrap⁔(/*this*/ ref netParseError e) { return new net.ParseErrorжerror(e.Err); }

internal static error wrapTimeParseError(error err) {
    if (err == nil) {
        return default;
    }

    var (errΔ1, ok) = err._<ж<time.ParseError>>(ᐧ); if (ok) {
        return new timeParseErrorжerror(Ꮡ(new timeParseError(Err: errΔ1)));
    }

    return err;
}

partial struct timeParseError {
    public ж<time.ParseError> Err;
}

internal static @string Error⁔(/*this*/ ref timeParseError e) {
    if (e.Err.Message == ""u8) {
        return fmt.Sprintf("parsing time as %q: cannot parse as %q"u8, e.Err.Layout, e.Err.LayoutElem);
    }

    return "parsing time "u8 + e.Err.Message;
}

internal static error Unwrap⁔(/*this*/ ref timeParseError e) { return new time.ParseErrorжerror(e.Err); }

internal static partial error wrapNetIPParseAddrError(error err) {
    if (err == nil) {
        return default;
    }

    @string errMsg = err.Error(); if (strings.HasPrefix(errMsg, "ParseAddr")) {
        var errPieces = strings.Split(errMsg, ": ");

        return fmt.Errorf("ParseAddr: %s"u8, errPieces[len(errPieces) - 1]);
    }

    return err;
}

internal static partial error wrapNetIPParseAddrPortError(error err) {
    if (err == nil) {
        return default;
    }

    @string errMsg = err.Error();
    if (strings.HasPrefix(errMsg, "invalid port ")) {
        return errors.New("invalid port");
    } else if (strings.HasPrefix(errMsg, "invalid ip:port ")) {
        return errors.New("invalid ip:port");
    }

    return err;
}

internal static partial error wrapNetIPParsePrefixError(error err) {
    if (err == nil) {
        return default;
    }

    @string errMsg = err.Error(); if (strings.HasPrefix(errMsg, "netip.ParsePrefix")) {
        var errPieces = strings.Split(errMsg, ": ");

        return fmt.Errorf("netip.ParsePrefix: %s"u8, errPieces[len(errPieces) - 1]);
    }

    return err;
}

internal static partial error wrapTimeParseDurationError(error err) {
    if (err == nil) {
        return default;
    }

    @string errMsg = err.Error();
    if (strings.HasPrefix(errMsg, "time: unknown unit ")) {
        return errors.New("time: unknown unit");
    } else if (strings.HasPrefix(errMsg, "time: ")) {
        nint idx = strings.LastIndex(errMsg, " ");

        return errors.New(errMsg.slice(0, idx));
    }

    return err;
}

internal static partial error wrapTimeParseLocationError(error err) {
    if (err == nil) {
        return default;
    }
    @string errMsg = err.Error();
    if (strings.Contains(errMsg, "unknown time zone") || strings.HasPrefix(errMsg, "time: unknown format")) {
        return fmt.Errorf("invalid time zone format: %w"u8, err);
    }

    return err;
}

} // end mapstructure_package
