// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2016 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using bytes = bytes_package;
using context = context_package;
using rsa = crypto.rsa_package;
using tls = crypto.tls_package;
using errors = errors_package;
using fmt = fmt_package;
using maps = maps_package;
using big = go.math.big_package;
using net = net_package;
using url = go.net.url_package;
using sort = sort_package;
using strconv = strconv_package;
using strings = strings_package;
using time = time_package;
using crypto;
using go.math;
using go.net;
using iter = iter_package;
using ꓸꓸꓸOption = variadic<mysql_package.Option>;

partial class mysql_package {

internal static error errInvalidDSNUnescaped = errors.New("invalid DSN: did you forget to escape a param value?");
internal static error errInvalidDSNAddr = errors.New("invalid DSN: network address not terminated (missing closing brace)");
internal static error errInvalidDSNNoSlash = errors.New("invalid DSN: missing the slash separating the database name");
internal static error errInvalidDSNUnsafeCollation = errors.New("invalid DSN: interpolateParams can not be used with unsafe collations");

partial struct Config {
    public @string User;
    public @string Passwd;
    public @string Net;
    public @string Addr;
    public @string DBName;
    public map<@string, @string> Params;
    public @string ConnectionAttributes;
    public @string Collation;
    public ж<time.Location> Loc;
    public nint MaxAllowedPacket;
    public @string ServerPubKey;
    public @string TLSConfig;
    public ж<tls.Config> TLS;
    public time.Duration Timeout;
    public time.Duration ReadTimeout;
    public time.Duration WriteTimeout;
    public Logger Logger;
    public Func<context.Context, @string, @string, (net.Conn, error)> DialFunc;
    public bool AllowAllFiles;
    public bool AllowCleartextPasswords;
    public bool AllowFallbackToPlaintext;
    public bool AllowNativePasswords;
    public bool AllowOldPasswords;
    public bool CheckConnLiveness;
    public bool ClientFoundRows;
    public bool ColumnsWithAlias;
    public bool InterpolateParams;
    public bool MultiStatements;
    public bool ParseTime;
    public bool RejectReadOnly;
    internal bool compress;
    internal Func<context.Context, ж<Config>, error> beforeConnect;
    internal ж<rsa.PublicKey> pubKey;
    internal time.Duration timeTruncate;
    internal slice<@string> charsets;
}

public delegate error Option(ж<Config> _);

public static ж<Config> NewConfig() {
    var cfg = Ꮡ(new Config(
        Loc: time.UTC,
        MaxAllowedPacket: defaultMaxAllowedPacket,
        Logger: defaultLogger,
        AllowNativePasswords: true,
        CheckConnLiveness: true
    ));
    return cfg;
}

internal static error Apply⁔(/*this*/ ж<Config> Ꮡc, params ꓸꓸꓸOption optsʗp) {
    var opts = optsʗp.sslice();

    foreach (var (_, opt) in range(opts)) {
        var err = opt(Ꮡc);
        if (err != nil) {
            return err;
        }
    }
    return default;
}

public static Option TimeTruncate(time.Duration d) {
    return [GoFunc("TimeTruncate.func1")] (ж<Config> cfg) => {
        cfg.timeTruncate = d;
        return default;
    };
}

public static Option BeforeConnect(Func<context.Context, ж<Config>, error> fn) {
    return [GoFunc("BeforeConnect.func1")] (ж<Config> cfg) => {
        cfg.beforeConnect = fn;
        return default;
    };
}

public static Option EnableCompression(bool yes) {
    return [GoFunc("EnableCompression.func1")] (ж<Config> cfg) => {
        cfg.compress = yes;
        return default;
    };
}

public static Option Charset(@string charset, @string collation) {
    return [GoFunc("Charset.func1")] (ж<Config> cfg) => {
        cfg.charsets = [charset];
        cfg.Collation = collation;
        return default;
    };
}

internal static ж<Config> Clone⁔(/*this*/ ref Config cfg) {
    ref var cp = ref heap<Config>(cfg, out var Ꮡcp);
    if (cp.TLS != nil) {
        cp.TLS = cfg.TLS.Clone();
    }
    if (len(cp.Params) > 0) {
        cp.Params = new map<@string, @string>(len(cfg.Params));
        maps.Copy<map<@string, @string>, map<@string, @string>, @string, @string>(cp.Params, cfg.Params);
    }
    if (cfg.pubKey != nil) {
        cp.pubKey = Ꮡ(new rsa.PublicKey(
            N: @new<big.Int>().Set(cfg.pubKey.N),
            E: cfg.pubKey.E
        ));
    }
    return Ꮡcp;
}

internal static error normalize⁔(/*this*/ ref Config cfg) {
    if (cfg.InterpolateParams && cfg.Collation != ""u8 && unsafeCollations[cfg.Collation]) {
        return errInvalidDSNUnsafeCollation;
    }

    if (cfg.Net == ""u8) {
        cfg.Net = "tcp";
    }

    if (cfg.Addr == ""u8) {
        var exprᴛ1 = cfg.Net;
        switch (ᐧ) {
        case {} when exprᴛ1 == "tcp"u8: {
            cfg.Addr = "127.0.0.1:3306";
            break;
        }
        case {} when exprᴛ1 == "unix"u8: {
            cfg.Addr = "/tmp/mysql.sock";
            break;
        }
        default: {
            return errors.New("default addr for network '"u8 + cfg.Net + "' unknown"u8);
        }}

    } else if (cfg.Net == "tcp"u8) {
        cfg.Addr = ensureHavePort(cfg.Addr);
    }

    if (cfg.TLS == nil) {
        var exprᴛ2 = cfg.TLSConfig;
        switch (ᐧ) {
        case {} when exprᴛ2 == "false"u8 || exprᴛ2 == ""u8: {
            break;
        }
        case {} when exprᴛ2 == "true"u8: {
            cfg.TLS = Ꮡ(new tls.Config());
            break;
        }
        case {} when exprᴛ2 == "skip-verify"u8: {
            cfg.TLS = Ꮡ(new tls.Config(InsecureSkipVerify: true));
            break;
        }
        case {} when exprᴛ2 == "preferred"u8: {
            cfg.TLS = Ꮡ(new tls.Config(InsecureSkipVerify: true));
            cfg.AllowFallbackToPlaintext = true;
            break;
        }
        default: {
            cfg.TLS = getTLSConfigClone(cfg.TLSConfig);
            if (cfg.TLS == nil) {
                return errors.New("invalid value / unknown config name: "u8 + cfg.TLSConfig);
            }
            break;
        }}

    }

    if (cfg.TLS != nil && cfg.TLS.ServerName == ""u8 && !cfg.TLS.InsecureSkipVerify) {
        var (host, _, err) = net.SplitHostPort(cfg.Addr);
        if (err == nil) {
            cfg.TLS.ServerName = host;
        }
    }

    if (cfg.ServerPubKey != ""u8) {
        cfg.pubKey = getServerPubKey(cfg.ServerPubKey);
        if (cfg.pubKey == nil) {
            return errors.New("invalid value / unknown server pub key name: "u8 + cfg.ServerPubKey);
        }
    }

    if (cfg.Logger == nil) {
        cfg.Logger = defaultLogger;
    }

    return default;
}

internal static void writeDSNParam(ж<bytes.Buffer> Ꮡbuf, ref bool hasParam, @string name, @string value) {
    ref var buf = ref Ꮡbuf.DerefOrNull();

    buf.Grow(1 + len(name) + 1 + len(value));
    if (!hasParam) {
        hasParam = true;
        buf.WriteByte((byte)'?');
    } else {
        buf.WriteByte((byte)'&');
    }
    buf.WriteString(name);
    buf.WriteByte((byte)'=');
    buf.WriteString(value);
}

internal static @string FormatDSN⁔(/*this*/ ref Config cfg) {
    var paramsᴷ = new stackAppend<@string>();

    ref var buf = ref heap(new bytes.Buffer(), out var Ꮡbuf);

    if (len(cfg.User) > 0) {
        buf.WriteString(cfg.User);
        if (len(cfg.Passwd) > 0) {
            buf.WriteByte((byte)':');
            buf.WriteString(cfg.Passwd);
        }
        buf.WriteByte((byte)'@');
    }

    if (len(cfg.Net) > 0) {
        buf.WriteString(cfg.Net);
        if (len(cfg.Addr) > 0) {
            buf.WriteByte((byte)'(');
            buf.WriteString(cfg.Addr);
            buf.WriteByte((byte)')');
        }
    }

    buf.WriteByte((byte)'/');
    buf.WriteString(url.PathEscape(cfg.DBName));

    var hasParam = false;

    if (cfg.AllowAllFiles) {
        hasParam = true;
        buf.WriteString("?allowAllFiles=true");
    }

    if (cfg.AllowCleartextPasswords) {
        writeDSNParam(Ꮡbuf, ref hasParam, "allowCleartextPasswords", "true");
    }

    if (cfg.AllowFallbackToPlaintext) {
        writeDSNParam(Ꮡbuf, ref hasParam, "allowFallbackToPlaintext", "true");
    }

    if (!cfg.AllowNativePasswords) {
        writeDSNParam(Ꮡbuf, ref hasParam, "allowNativePasswords", "false");
    }

    if (cfg.AllowOldPasswords) {
        writeDSNParam(Ꮡbuf, ref hasParam, "allowOldPasswords", "true");
    }

    if (!cfg.CheckConnLiveness) {
        writeDSNParam(Ꮡbuf, ref hasParam, "checkConnLiveness", "false");
    }

    if (cfg.ClientFoundRows) {
        writeDSNParam(Ꮡbuf, ref hasParam, "clientFoundRows", "true");
    }

    var charsets = cfg.charsets; if (len(charsets) > 0) {
        writeDSNParam(Ꮡbuf, ref hasParam, "charset", strings.Join(charsets, ","));
    }

    @string col = cfg.Collation; if (col != ""u8) {
        writeDSNParam(Ꮡbuf, ref hasParam, "collation", col);
    }

    if (cfg.ColumnsWithAlias) {
        writeDSNParam(Ꮡbuf, ref hasParam, "columnsWithAlias", "true");
    }

    if (cfg.ConnectionAttributes != ""u8) {
        writeDSNParam(Ꮡbuf, ref hasParam, "connectionAttributes", url.QueryEscape(cfg.ConnectionAttributes));
    }

    if (cfg.compress) {
        writeDSNParam(Ꮡbuf, ref hasParam, "compress", "true");
    }

    if (cfg.InterpolateParams) {
        writeDSNParam(Ꮡbuf, ref hasParam, "interpolateParams", "true");
    }

    if (cfg.Loc != time.UTC && cfg.Loc != nil) {
        writeDSNParam(Ꮡbuf, ref hasParam, "loc", url.QueryEscape(cfg.Loc.String()));
    }

    if (cfg.MultiStatements) {
        writeDSNParam(Ꮡbuf, ref hasParam, "multiStatements", "true");
    }

    if (cfg.ParseTime) {
        writeDSNParam(Ꮡbuf, ref hasParam, "parseTime", "true");
    }

    if (cfg.timeTruncate > 0) {
        writeDSNParam(Ꮡbuf, ref hasParam, "timeTruncate", cfg.timeTruncate.String());
    }

    if (cfg.ReadTimeout > 0) {
        writeDSNParam(Ꮡbuf, ref hasParam, "readTimeout", cfg.ReadTimeout.String());
    }

    if (cfg.RejectReadOnly) {
        writeDSNParam(Ꮡbuf, ref hasParam, "rejectReadOnly", "true");
    }

    if (len(cfg.ServerPubKey) > 0) {
        writeDSNParam(Ꮡbuf, ref hasParam, "serverPubKey", url.QueryEscape(cfg.ServerPubKey));
    }

    if (cfg.Timeout > 0) {
        writeDSNParam(Ꮡbuf, ref hasParam, "timeout", cfg.Timeout.String());
    }

    if (len(cfg.TLSConfig) > 0) {
        writeDSNParam(Ꮡbuf, ref hasParam, "tls", url.QueryEscape(cfg.TLSConfig));
    }

    if (cfg.WriteTimeout > 0) {
        writeDSNParam(Ꮡbuf, ref hasParam, "writeTimeout", cfg.WriteTimeout.String());
    }

    if (cfg.MaxAllowedPacket != defaultMaxAllowedPacket) {
        writeDSNParam(Ꮡbuf, ref hasParam, "maxAllowedPacket", strconv.Itoa(cfg.MaxAllowedPacket));
    }

    if (cfg.Params != nil) {
        slice<@string> @params = default;
        foreach (var (param, _) in cfg.Params) {
            @params = append(paramsᴷ, @params, param);
        }
        sort.Strings(@params);
        foreach (var (_, param) in range(@params)) {
            writeDSNParam(Ꮡbuf, ref hasParam, param, url.QueryEscape(cfg.Params[param]));
        }
    }

    return Ꮡbuf.String();
}

public static (ж<Config> cfg, error err) ParseDSN(@string dsn) {
    ж<Config> cfg = default;
    error err = default;

    cfg = NewConfig();

    var foundSlash = false;
    for (nint i = len(dsn) - 1; i >= 0; i--) {
        if (dsn[i] == '/') {
            foundSlash = true;
            nint j = default, k = default;

            if (i > 0) {
                for (j = i; j >= 0; j--) {
                    if (dsn[j] == '@') {
                        for (k = 0; k < j; k++) {
                            if (dsn[k] == ':') {
                                cfg.Passwd = dsn.slice(k + 1, j);
                                break;
                            }
                        }
                        cfg.User = dsn.slice(0, k);

                        break;
                    }
                }

                for (k = j + 1; k < i; k++) {
                    if (dsn[k] == '(') {
                        if (dsn[i - 1] != ')') {
                            if (strings.ContainsRune(dsn.slice(k + 1, i), ')')) {
                                return (default, errInvalidDSNUnescaped);
                            }
                            return (default, errInvalidDSNAddr);
                        }
                        cfg.Addr = dsn.slice(k + 1, i - 1);
                        break;
                    }
                }
                cfg.Net = dsn.slice(j + 1, k);
            }

            for (j = i + 1; j < len(dsn); j++) {
                if (dsn[j] == '?') {
                    err = parseDSNParams(cfg, dsn.slice(j + 1)); if (err != nil) {
                        return (cfg, err);
                    }
                    break;
                }
            }

            @string dbname = dsn.slice(i + 1, j);
            (cfg.DBName, err) = url.PathUnescape(dbname); if (err != nil) {
                return (default, fmt.Errorf("invalid dbname %q: %w"u8, dbname, err));
            }

            break;
        }
    }

    if (!foundSlash && len(dsn) > 0) {
        return (default, errInvalidDSNNoSlash);
    }

    err = cfg.normalize(); if (err != nil) {
        return (default, err);
    }
    return (cfg, err);
}

internal static error /*err*/ parseDSNParams(ж<Config> cfg, @string @params) {
    error err = default;

    // for v := range strings.SplitSeq(params, "&")
    var seqᴛ1 = strings.SplitSeq(@params, "&");
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("parseDSNParams-range1")] (@string v) => {
        rangeᴛ1.Enter();
        var (key, value, found) = strings.Cut(v, "=");
        if (!found) {
            return rangeᴛ1.Continue();
        }

        switch (ᐧ) {
        case {} when key == "allowAllFiles"u8: {
            bool isBool = default;
            (cfg.Value.AllowAllFiles, isBool) = readBool(value);
            if (!isBool) {
                err = errors.New("invalid bool value: "u8 + value);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "allowCleartextPasswords"u8: {
            bool isBool = default;
            (cfg.Value.AllowCleartextPasswords, isBool) = readBool(value);
            if (!isBool) {
                err = errors.New("invalid bool value: "u8 + value);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "allowFallbackToPlaintext"u8: {
            bool isBool = default;
            (cfg.Value.AllowFallbackToPlaintext, isBool) = readBool(value);
            if (!isBool) {
                err = errors.New("invalid bool value: "u8 + value);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "allowNativePasswords"u8: {
            bool isBool = default;
            (cfg.Value.AllowNativePasswords, isBool) = readBool(value);
            if (!isBool) {
                err = errors.New("invalid bool value: "u8 + value);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "allowOldPasswords"u8: {
            bool isBool = default;
            (cfg.Value.AllowOldPasswords, isBool) = readBool(value);
            if (!isBool) {
                err = errors.New("invalid bool value: "u8 + value);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "checkConnLiveness"u8: {
            bool isBool = default;
            (cfg.Value.CheckConnLiveness, isBool) = readBool(value);
            if (!isBool) {
                err = errors.New("invalid bool value: "u8 + value);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "clientFoundRows"u8: {
            bool isBool = default;
            (cfg.Value.ClientFoundRows, isBool) = readBool(value);
            if (!isBool) {
                err = errors.New("invalid bool value: "u8 + value);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "charset"u8: {
            cfg.Value.charsets = strings.Split(value, ",");
            break;
        }
        case {} when key == "collation"u8: {
            cfg.Value.Collation = value;
            break;
        }
        case {} when key == "columnsWithAlias"u8: {
            bool isBool = default;
            (cfg.Value.ColumnsWithAlias, isBool) = readBool(value);
            if (!isBool) {
                err = errors.New("invalid bool value: "u8 + value);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "compress"u8: {
            bool isBool = default;
            (cfg.Value.compress, isBool) = readBool(value);
            if (!isBool) {
                err = errors.New("invalid bool value: "u8 + value);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "interpolateParams"u8: {
            bool isBool = default;
            (cfg.Value.InterpolateParams, isBool) = readBool(value);
            if (!isBool) {
                err = errors.New("invalid bool value: "u8 + value);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "loc"u8: {
            (value, err) = url.QueryUnescape(value); if (err != nil) {
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            (cfg.Value.Loc, err) = time.LoadLocation(value);
            if (err != nil) {
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "multiStatements"u8: {
            bool isBool = default;
            (cfg.Value.MultiStatements, isBool) = readBool(value);
            if (!isBool) {
                err = errors.New("invalid bool value: "u8 + value);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "parseTime"u8: {
            bool isBool = default;
            (cfg.Value.ParseTime, isBool) = readBool(value);
            if (!isBool) {
                err = errors.New("invalid bool value: "u8 + value);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "timeTruncate"u8: {
            (cfg.Value.timeTruncate, err) = time.ParseDuration(value);
            if (err != nil) {
                err = fmt.Errorf("invalid timeTruncate value: %v, error: %w"u8, value, err);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "readTimeout"u8: {
            (cfg.Value.ReadTimeout, err) = time.ParseDuration(value);
            if (err != nil) {
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "rejectReadOnly"u8: {
            bool isBool = default;
            (cfg.Value.RejectReadOnly, isBool) = readBool(value);
            if (!isBool) {
                err = errors.New("invalid bool value: "u8 + value);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "serverPubKey"u8: {
            var (name, errΔ3) = url.QueryUnescape(value);
            if (errΔ3 != nil) {
                err = fmt.Errorf("invalid value for server pub key name: %v"u8, errΔ3);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            cfg.Value.ServerPubKey = name;
            break;
        }
        case {} when key == "strict"u8: {
            throw panic("strict mode has been removed. See https://github.com/go-sql-driver/mysql/wiki/strict-mode");
            break;
        }
        case {} when key == "timeout"u8: {
            (cfg.Value.Timeout, err) = time.ParseDuration(value);
            if (err != nil) {
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "tls"u8: {
            var (boolValue, isBool) = readBool(value);
            if (isBool) {
                if (boolValue) {
                    cfg.Value.TLSConfig = "true";
                } else {
                    cfg.Value.TLSConfig = "false";
                }
            } else {
                @string vl = strings.ToLower(value); if (vl == "skip-verify"u8 || vl == "preferred"u8) {
                    cfg.Value.TLSConfig = vl;
                } else {
                    var (name, errΔ4) = url.QueryUnescape(value);
                    if (errΔ4 != nil) {
                        err = fmt.Errorf("invalid value for TLS config name: %v"u8, errΔ4);
                        nextᴛ1 = -1;
                        return rangeᴛ1.Break();
                    }
                    cfg.Value.TLSConfig = name;
                }
            }
            break;
        }
        case {} when key == "writeTimeout"u8: {
            (cfg.Value.WriteTimeout, err) = time.ParseDuration(value);
            if (err != nil) {
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "maxAllowedPacket"u8: {
            (cfg.Value.MaxAllowedPacket, err) = strconv.Atoi(value);
            if (err != nil) {
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }
        case {} when key == "connectionAttributes"u8: {
            var (connectionAttributes, errΔ5) = url.QueryUnescape(value);
            if (errΔ5 != nil) {
                err = fmt.Errorf("invalid connectionAttributes value: %v"u8, errΔ5);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            cfg.Value.ConnectionAttributes = connectionAttributes;
            break;
        }
        default: {
            if (cfg.Value.Params == nil) {
                cfg.Value.Params = new map<@string, @string>();
            }

            var (ᴛ1, ᴛ2) = url.QueryUnescape(value);
            (cfg.Value.Params[key], err) = (ᴛ1, ᴛ2); if (err != nil) {
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            break;
        }}

        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (nextᴛ1 == -1) {
        return err;
    }

    return err;
}

internal static @string ensureHavePort(@string addr) {
    var (_, _, err) = net.SplitHostPort(addr); if (err != nil) {
        return net.JoinHostPort(addr, "3306");
    }
    return addr;
}

} // end mysql_package
