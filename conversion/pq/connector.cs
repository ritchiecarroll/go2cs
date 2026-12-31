namespace go.github.com.lib;

using context = context_package;
using tls = crypto.tls_package;
using driver = database.sql.driver_package;
using fmt = fmt_package;
using rand = go.math.rand_package;
using net = net_package;
using netip = go.net.netip_package;
using neturl = go.net.url_package;
using os = os_package;
using filepath = path.filepath_package;
using reflect = reflect_package;
using slices = slices_package;
using sort = sort_package;
using strconv = strconv_package;
using strings = strings_package;
using time = time_package;
using unicode = unicode_package;
using pgservice = go.github.com.lib.pq.@internal.pgservice_package;
using pqutil = go.github.com.lib.pq.@internal.pqutil_package;
using proto = go.github.com.lib.pq.@internal.proto_package;
using crypto;
using database.sql;
using go.github.com.lib.pq.@internal;
using go.math;
using go.net;
using path;
using url = go.net.url_package;

partial class pq_package {

partial struct SSLMode /*@string*/;

partial struct SSLNegotiation /*@string*/;

partial struct TargetSessionAttrs /*@string*/;

partial struct LoadBalanceHosts /*@string*/;

partial struct ProtocolVersion /*@string*/;

partial struct SSLProtocolVersion /*@string*/;

public static readonly SSLMode SSLModeDisable = "disable"u8;
public static readonly SSLMode SSLModeAllow = "allow"u8;
public static readonly SSLMode SSLModePrefer = "prefer"u8;
public static readonly SSLMode SSLModeRequire = "require"u8;
public static readonly SSLMode SSLModeVerifyCA = "verify-ca"u8;
public static readonly SSLMode SSLModeVerifyFull = "verify-full"u8;

internal static slice<SSLMode> sslModes = [SSLModeDisable, SSLModeAllow, SSLModePrefer, SSLModeRequire,
    SSLModeVerifyFull, SSLModeVerifyCA];

internal static bool useSSL⁔(/*this*/ SSLMode s) {
    switch (ᐧ) {
    case {} when s == SSLModePrefer || s == SSLModeRequire || s == SSLModeVerifyCA || s == SSLModeVerifyFull: {
        return true;
    }}

    return false;
}

public static readonly SSLNegotiation SSLNegotiationPostgres = "postgres"u8;
public static readonly SSLNegotiation SSLNegotiationDirect = "direct"u8;

internal static slice<SSLNegotiation> sslNegotiations = [SSLNegotiationPostgres, SSLNegotiationDirect];

public static readonly TargetSessionAttrs TargetSessionAttrsAny = "any"u8;
public static readonly TargetSessionAttrs TargetSessionAttrsReadWrite = "read-write"u8;
public static readonly TargetSessionAttrs TargetSessionAttrsReadOnly = "read-only"u8;
public static readonly TargetSessionAttrs TargetSessionAttrsPrimary = "primary"u8;
public static readonly TargetSessionAttrs TargetSessionAttrsStandby = "standby"u8;
public static readonly TargetSessionAttrs TargetSessionAttrsPreferStandby = "prefer-standby"u8;

internal static slice<TargetSessionAttrs> targetSessionAttrs = [TargetSessionAttrsAny,
    TargetSessionAttrsReadWrite, TargetSessionAttrsReadOnly, TargetSessionAttrsPrimary,
    TargetSessionAttrsStandby, TargetSessionAttrsPreferStandby];

public static readonly LoadBalanceHosts LoadBalanceHostsDisable = "disable"u8;
public static readonly LoadBalanceHosts LoadBalanceHostsRandom = "random"u8;

internal static slice<LoadBalanceHosts> loadBalanceHosts = [LoadBalanceHostsDisable, LoadBalanceHostsRandom];

public static readonly ProtocolVersion ProtocolVersion30 = "3.0"u8;
public static readonly ProtocolVersion ProtocolVersion32 = "3.2"u8;
public static readonly ProtocolVersion ProtocolVersionLatest = "latest"u8;

internal static slice<ProtocolVersion> protocolVersions = [ProtocolVersion30, ProtocolVersion32, ProtocolVersionLatest];

public static readonly SSLProtocolVersion SSLProtocolVersionTLS10 = "TLSv1.0"u8;
public static readonly SSLProtocolVersion SSLProtocolVersionTLS11 = "TLSv1.1"u8;
public static readonly SSLProtocolVersion SSLProtocolVersionTLS12 = "TLSv1.2"u8;
public static readonly SSLProtocolVersion SSLProtocolVersionTLS13 = "TLSv1.3"u8;

internal static slice<SSLProtocolVersion> sslProtocolVersions = [SSLProtocolVersionTLS10, SSLProtocolVersionTLS11,
    SSLProtocolVersionTLS12, SSLProtocolVersionTLS13];

internal static uint16 tlsconf⁔(/*this*/ SSLProtocolVersion s) {
    switch (ᐧ) {
    case {} when s == SSLProtocolVersionTLS10: {
        return tls.VersionTLS10;
    }
    case {} when s == SSLProtocolVersionTLS11: {
        return tls.VersionTLS11;
    }
    case {} when s == SSLProtocolVersionTLS12: {
        return tls.VersionTLS12;
    }
    case {} when s == SSLProtocolVersionTLS13: {
        return tls.VersionTLS13;
    }
    default: {
        return 0;
    }}

}

partial struct Connector {
    internal Config cfg;
    internal Dialer dialer;
}

public static (ж<Connector>, error) NewConnector(@string dsn) {
    var (cfg, err) = NewConfig(dsn);
    if (err != nil) {
        return (default, err);
    }
    return NewConnectorConfig(cfg);
}

public static (ж<Connector>, error) NewConnectorConfig(Config cfg) {
    return (Ꮡ(new Connector(cfg: cfg, dialer: new defaultDialer())), default);
}

internal static (driver.Conn, error) Connect⁔(/*this*/ ref Connector c, context.Context ctx) {
    var (ᴛ1, ᴛ2) = c.open(ctx);
    return (new connжConn(ᴛ1), ᴛ2);
}

internal static void Dialer⁔(/*this*/ ref Connector c, Dialer dialer) { c.dialer = dialer; }

internal static driver.Driver Driver⁔(/*this*/ ref Connector c) { return new DriverжDriver(Ꮡ(new Driver())); }

internal static nint proto⁔(/*this*/ ProtocolVersion p) {
    switch (ᐧ) {
    default: {
        return proto.ProtocolVersion30;
    }
    case {} when p == ProtocolVersion32 || p == ProtocolVersionLatest: {
        return proto.ProtocolVersion32;
    }}

}

partial struct Config {
    public @string Host; /*`postgres:"host" env:"PGHOST"`*/
    public netip.Addr Hostaddr; /*`postgres:"hostaddr" env:"PGHOSTADDR"`*/
    public uint16 Port; /*`postgres:"port" env:"PGPORT"`*/
    public @string Database; /*`postgres:"dbname" env:"PGDATABASE"`*/
    public @string User; /*`postgres:"user" env:"PGUSER"`*/
    public @string Password; /*`postgres:"password" env:"PGPASSWORD"`*/
    public @string Passfile; /*`postgres:"passfile" env:"PGPASSFILE"`*/
    public @string Options; /*`postgres:"options" env:"PGOPTIONS"`*/
    public @string ApplicationName; /*`postgres:"application_name" env:"PGAPPNAME"`*/
    public @string FallbackApplicationName; /*`postgres:"fallback_application_name" env:"-"`*/
    public SSLMode SSLMode; /*`postgres:"sslmode" env:"PGSSLMODE"`*/
    public SSLNegotiation SSLNegotiation; /*`postgres:"sslnegotiation" env:"PGSSLNEGOTIATION"`*/
    public @string SSLCert; /*`postgres:"sslcert" env:"PGSSLCERT"`*/
    public @string SSLKey; /*`postgres:"sslkey" env:"PGSSLKEY"`*/
    public @string SSLRootCert; /*`postgres:"sslrootcert" env:"PGSSLROOTCERT"`*/
    public bool SSLSNI; /*`postgres:"sslsni" env:"PGSSLSNI"`*/
    public SSLProtocolVersion SSLMinProtocolVersion; /*`postgres:"ssl_min_protocol_version" env:"SSLPGMINPROTOCOLVERSION"`*/
    public SSLProtocolVersion SSLMaxProtocolVersion; /*`postgres:"ssl_max_protocol_version" env:"SSLPGMAXPROTOCOLVERSION"`*/
    public bool SSLInline; /*`postgres:"sslinline" env:"-"`*/
    public @string KrbSrvname; /*`postgres:"krbsrvname" env:"PGKRBSRVNAME"`*/
    public @string KrbSpn; /*`postgres:"krbspn" env:"-"`*/
    public time.Duration ConnectTimeout; /*`postgres:"connect_timeout" env:"PGCONNECT_TIMEOUT"`*/
    public bool BinaryParameters; /*`postgres:"binary_parameters" env:"-"`*/
    public bool DisablePreparedBinaryResult; /*`postgres:"disable_prepared_binary_result" env:"-"`*/
    public @string ClientEncoding; /*`postgres:"client_encoding" env:"PGCLIENTENCODING"`*/
    public @string Datestyle; /*`postgres:"datestyle" env:"PGDATESTYLE"`*/
    public @string TZ; /*`postgres:"tz" env:"PGTZ"`*/
    public @string Geqo; /*`postgres:"geqo" env:"PGGEQO"`*/
    public TargetSessionAttrs TargetSessionAttrs; /*`postgres:"target_session_attrs" env:"PGTARGETSESSIONATTRS"`*/
    public LoadBalanceHosts LoadBalanceHosts; /*`postgres:"load_balance_hosts" env:"PGLOADBALANCEHOSTS"`*/
    public ProtocolVersion MinProtocolVersion; /*`postgres:"min_protocol_version" env:"PGMINPROTOCOLVERSION"`*/
    public ProtocolVersion MaxProtocolVersion; /*`postgres:"max_protocol_version" env:"PGMAXPROTOCOLVERSION"`*/
    public @string Service; /*`postgres:"service" env:"PGSERVICE"`*/
    public @string ServiceFile; /*`postgres:"-" env:"PGSERVICEFILE"`*/
    public map<@string, @string> Runtime; /*`postgres:"-" env:"-"`*/
    public slice<ConfigMultihost> Multi;
    internal slice<@string> set; /*`env:"set"`*/
    internal slice<@string> multiHost;
    internal slice<netip.Addr> multiHostaddr;
    internal slice<uint16> multiPort;
}

partial struct ConfigMultihost {
    public @string Host;
    public netip.Addr Hostaddr;
    public uint16 Port;
}

public static (Config, error) NewConfig(@string dsn) {
    return newConfig(dsn, os.Environ());
}

internal static Config Clone⁔(/*this*/ Config cfg) {
    var rt = new map<@string, @string>();
    foreach (var (k, v) in cfg.Runtime) {
        rt[k] = v;
    }
    var c = cfg;
    c.Runtime = rt;
    c.set = appendꓸꓸꓸ(slice<@string>([]), cfg.set);
    return c;
}

internal static slice<Config> hosts⁔(/*this*/ Config cfg) {
    var cfgs = new slice<Config>(1, len(cfg.Multi) + 1);
    var evalᴛ1 = cfg.Clone();
    cfgs[0] = evalᴛ1;
    foreach (var (_, m) in range(cfg.Multi)) {
        var c = cfg.Clone();
        (c.Host, c.Hostaddr, c.Port) = (m.Host, m.Hostaddr, m.Port);
        cfgs = append(cfgs, c);
    }

    if (cfg.LoadBalanceHosts == LoadBalanceHostsRandom) {
        var cfgsʗ1 = cfgs;
        rand.Shuffle(len(cfgs), [GoFunc("Config.hosts.func1")] (nint i, nint j) => {
            (cfgsʗ1[i], cfgsʗ1[j]) = (cfgsʗ1[j], cfgsʗ1[i]);
        });
    }

    return cfgs;
}

internal static (Config, error) newConfig(@string dsn, slice<@string> env) {
    ref var cfg = ref heap<Config>(new Config(
        Host: "localhost",
        Port: 5432,
        SSLSNI: true,
        MinProtocolVersion: (@string)"3.0",
        MaxProtocolVersion: (@string)"3.0"
    ), out var Ꮡcfg);
    {
        var err = Ꮡcfg.fromEnv(env); if (err != nil) {
            return (new Config(), err);
        }
    }
    {
        var err = Ꮡcfg.fromDSN(dsn); if (err != nil) {
            return (new Config(), err);
        }
    }
    {
        var err = Ꮡcfg.fromService(); if (err != nil) {
            return (new Config(), err);
        }
    }

    if (cfg.isset("host") && cfg.Host != ""u8 && cfg.Hostaddr != (new netip.Addr()) && len(cfg.multiHost) != len(cfg.multiHostaddr)) {
        return (new Config(), fmt.Errorf("pq: could not match %d host names to %d hostaddr values"u8,
            len(cfg.multiHost) + 1, len(cfg.multiHostaddr) + 1));
    }
    nint l = max(len(cfg.multiHost), len(cfg.multiHostaddr));
    nint ll = len(cfg.multiPort);
    if (l > 0 && ll > 0 && l != ll) {
        return (new Config(), fmt.Errorf("pq: could not match %d port numbers to %d hosts"u8, ll + 1, l + 1));
    }

    if (len(cfg.multiHostaddr) > len(cfg.multiHost)) {
        cfg.multiHost = new slice<@string>(len(cfg.multiHostaddr));
    }
    foreach (var (i, h) in range(cfg.multiHost)) {
        var p = cfg.Port;
        if (len(cfg.multiPort) > 0) {
            p = cfg.multiPort[i];
        }
        netip.Addr addr = default;
        if (len(cfg.multiHostaddr) > 0) {
            addr = cfg.multiHostaddr[i];
        }
        cfg.Multi = append(cfg.Multi, new ConfigMultihost(
            Host: h,
            Port: p,
            Hostaddr: addr
        ));
    }

    if (cfg.isset("fallback_application_name") && !cfg.isset("application_name")) {
        cfg.ApplicationName = cfg.FallbackApplicationName;
    }

    if (cfg.isset("client_encoding") && !isUTF8(cfg.ClientEncoding)) {
        return (new Config(), fmt.Errorf(@"pq: unsupported client_encoding %q: must be absent or ""UTF8"""u8, cfg.ClientEncoding));
    }
    if (cfg.isset("datestyle") && cfg.Datestyle != "ISO, MDY"u8) {
        return (new Config(), fmt.Errorf(@"pq: unsupported datestyle %q: must be absent or ""ISO, MDY"""u8, cfg.Datestyle));
    }
    (cfg.ClientEncoding, cfg.Datestyle) = ("UTF8", "ISO, MDY");

    if (!cfg.isset("user")) {
        var (u, err) = pqutil.User();
        if (err != nil) {
            return (new Config(), err);
        }
        cfg.User = u;
    }

    var (nw, _) = cfg.network(); if (nw == "unix"u8) {
        cfg.SSLMode = SSLModeDisable;
    }

    if (cfg.MinProtocolVersion > cfg.MaxProtocolVersion) {
        return (new Config(), fmt.Errorf("pq: min_protocol_version %q cannot be greater than max_protocol_version %q"u8,
            cfg.MinProtocolVersion, cfg.MaxProtocolVersion));
    }
    if (cfg.SSLNegotiation == SSLNegotiationDirect) {
        var exprᴛ1 = cfg.SSLMode;
        switch (ᐧ) {
        case {} when exprᴛ1 == SSLModeDisable || exprᴛ1 == SSLModeAllow || exprᴛ1 == SSLModePrefer: {
            return (new Config(), fmt.Errorf(
                @"pq: weak sslmode %q may not be used with sslnegotiation=direct (use ""require"", ""verify-ca"", or ""verify-full"")"u8,
                cfg.SSLMode));
        }}

    }
    if (cfg.SSLRootCert == "system"u8) {
        if (!cfg.isset("sslmode")) {
            cfg.SSLMode = SSLModeVerifyFull;
        }
        if (cfg.SSLMode != SSLModeVerifyFull) {
            return (new Config(), fmt.Errorf(
                @"pq: weak sslmode %q may not be used with sslrootcert=system (use ""verify-full"")"u8,
                cfg.SSLMode));
        }
    }

    return (cfg, default);
}

internal static (@string, @string) network⁔(/*this*/ Config cfg) {
    if (cfg.Hostaddr != (new netip.Addr())) {
        return ("tcp", net.JoinHostPort(cfg.Hostaddr.String(), strconv.Itoa((nint)cfg.Port)));
    }
    if (filepath.IsAbs(cfg.Host) || strings.HasPrefix(cfg.Host, "@")) {
        @string sockPath = filepath.Join(cfg.Host, ".s.PGSQL." + strconv.Itoa((nint)cfg.Port));
        return ("unix", sockPath);
    }
    return ("tcp", net.JoinHostPort(cfg.Host, strconv.Itoa((nint)cfg.Port)));
}

internal static error fromEnv⁔(/*this*/ ж<Config> Ꮡcfg, slice<@string> env) {
    var e = new map<@string, @string>();
    foreach (var (_, v) in range(env)) {
        var (k, vΔ1, ok) = strings.Cut(v, "=");
        if (!ok) {
            continue;
        }
        switch (ᐧ) {
        case {} when k == "PGREQUIRESSL"u8 || k == "PGSSLCOMPRESSION"u8 || k == "PGREALM"u8 || k == "PGGSSENCMODE"u8 || k == "PGGSSDELEGATION"u8 || k == "PGGSSLIB"u8 || k == "PGREQUIREAUTH"u8 || k == "PGCHANNELBINDING"u8 || k == "PGSSLCERTMODE"u8 || k == "PGSSLCRL"u8 || k == "PGSSLCRLDIR"u8 || k == "PGREQUIREPEER"u8: {
            return fmt.Errorf("pq: environment variable $%s is not supported"u8, k);
        }
        case {} when k == "PGKRBSRVNAME"u8: {
            if (newGss == nil) {
                return fmt.Errorf("pq: environment variable $%s is not supported as Kerberos is not enabled"u8, k);
            }
            break;
        }}

        e[k] = vΔ1;
    }
    return Ꮡcfg.setFromTag(e, "env", false);
}

internal static error fromDSN⁔(/*this*/ ж<Config> Ꮡcfg, @string dsn) {
    var keyRunesᴷ = new stackAppend<rune>();
    var valRunesᴷ = new stackAppend<rune>();

    if (strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://")) {
        error err = default;
        (dsn, err) = convertURL(dsn);
        if (err != nil) {
            return err;
        }
    }

    map<@string, @string> opt = new map<@string, @string>();
    slice<rune> s = slice<rune>(dsn);
    nint i = default;

    var sʗ1 = s;
    Func<(rune, bool)> next = [GoFunc("(*Config).fromDSN.func1")] () => {
        if (i >= len(sʗ1)) {
            return (0, false);
        }
        var r = sʗ1[i];
        i++;
        return (r, true);
    };

    var nextʗ1 = next;
    Func<(rune, bool)> skipSpaces = [GoFunc("(*Config).fromDSN.func2")] () => {
        var (r, ok) = nextʗ1();
        while (unicode.IsSpace(r) && ok) {
            (r, ok) = nextʗ1();
        }
        return (r, ok);
    };

    for (;;) {
        slice<rune> keyRunes = default, valRunes = default;
        rune r = default;
        bool ok = default;

        (r, ok) = skipSpaces(); if (!ok) {
            break;
        }

        while (!unicode.IsSpace(r) && r != '=') {
            keyRunes = append(keyRunesᴷ, keyRunes, r);
            (r, ok) = next(); if (!ok) {
                break;
            }
        }

        if (r != '=') {
            (r, ok) = skipSpaces();
        }

        if (r != '=' || !ok) {
            return fmt.Errorf(@"missing ""="" after %q in connection info string"u8, (@string)keyRunes);
        }

        (r, ok) = skipSpaces(); if (!ok) {
            opt[((@string)keyRunes)] = "";
            break;
        }

        if (r != '\'') {
            while (!unicode.IsSpace(r)) {
                if (r == '\\') {
                    (r, ok) = next(); if (!ok) {
                        return fmt.Errorf(@"missing character after backslash"u8);
                    }
                }
                valRunes = append(valRunesᴷ, valRunes, r);

                (r, ok) = next(); if (!ok) {
                    break;
                }
            }
        } else {
quote:
            for (;;) {
                (r, ok) = next(); if (!ok) {
                    return fmt.Errorf(@"unterminated quoted string literal in connection string"u8);
                }
                var rᴛ1 = r;
                var matchᴛ1 = false;
                if (rᴛ1 is '\'') { matchᴛ1 = true;
                    goto break_quote;
                }
                else if (rᴛ1 is '\\') { matchᴛ1 = true;
                    (r, _) = next();
                    fallthrough = true;
                }
                if (fallthrough || !matchᴛ1) { /* default: */
                    valRunes = append(valRunes, r);
                }

continue_quote:;
            }
break_quote:;
        }

        opt[((@string)keyRunes)] = (@string)valRunes;
    }

    return Ꮡcfg.setFromTag(opt, "postgres", false);
}

internal static error fromService⁔(/*this*/ ж<Config> Ꮡcfg) {
    ref var cfg = ref Ꮡcfg.DerefOrNull();

    if (cfg.Service == ""u8) {
        return default;
    }

    if (!Ꮡcfg.isset("PGSERVICEFILE")) {
        @string home = pqutil.Home(false); if (home != ""u8) {
            cfg.ServiceFile = filepath.Join(home, ".pg_service.conf");
        }
    }

    var (opts, err) = pgservice.FindService(cfg.ServiceFile, cfg.Service);
    if (err != nil) {
        return fmt.Errorf("pq: %w"u8, err);
    }
    return Ꮡcfg.setFromTag(opts, "postgres", true);
}

internal static error setFromTag⁔(/*this*/ ж<Config> Ꮡcfg, map<@string, @string> o, @string tag, bool service) {
    ref var cfg = ref Ꮡcfg.DerefOrNull();

    @string f = "pq: wrong value for %q: ";
    if (tag == "env"u8) {
        f = "pq: wrong value for $%s: ";
    }
    reflect.Type types = reflect.TypeOf(Ꮡcfg.OrTypedNil()).Elem();
    reflect.Value values = reflect.ValueOf(Ꮡcfg.OrTypedNil()).Elem();
    for (nint i = 0; i < types.NumField(); i++) {
        reflect.StructField rt = types.Field(i);
        reflect.Value rv = values.Field(i);
        @string k = rt.Tag.Get(tag);
        bool connectTimeout = (tag == "postgres"u8 && k == "connect_timeout"u8) || (tag == "env"u8 && k == "PGCONNECT_TIMEOUT"u8);
        bool host = (tag == "postgres"u8 && k == "host"u8) || (tag == "env"u8 && k == "PGHOST"u8);
        bool hostaddr = (tag == "postgres"u8 && k == "hostaddr"u8) || (tag == "env"u8 && k == "PGHOSTADDR"u8);
        bool port = (tag == "postgres"u8 && k == "port"u8) || (tag == "env"u8 && k == "PGPORT"u8);
        bool sslmode = (tag == "postgres"u8 && k == "sslmode"u8) || (tag == "env"u8 && k == "PGSSLMODE"u8);
        bool sslnegotiation = (tag == "postgres"u8 && k == "sslnegotiation"u8) || (tag == "env"u8 && k == "PGSSLNEGOTIATION"u8);
        bool targetsessionattrs = (tag == "postgres"u8 && k == "target_session_attrs"u8) || (tag == "env"u8 && k == "PGTARGETSESSIONATTRS"u8);
        bool loadbalancehosts = (tag == "postgres"u8 && k == "load_balance_hosts"u8) || (tag == "env"u8 && k == "PGLOADBALANCEHOSTS"u8);
        bool minprotocolversion = (tag == "postgres"u8 && k == "min_protocol_version"u8) || (tag == "env"u8 && k == "PGMINPROTOCOLVERSION"u8);
        bool maxprotocolversion = (tag == "postgres"u8 && k == "max_protocol_version"u8) || (tag == "env"u8 && k == "PGMAXPROTOCOLVERSION"u8);
        bool sslminprotocolversion = (tag == "postgres"u8 && k == "ssl_min_protocol_version"u8) || (tag == "env"u8 && k == "SSLPGMINPROTOCOLVERSION"u8);
        bool sslmaxprotocolversion = (tag == "postgres"u8 && k == "ssl_max_protocol_version"u8) || (tag == "env"u8 && k == "SSLPGMAXPROTOCOLVERSION"u8);
        if (k == ""u8 || k == "-"u8) {
            continue;
        }

        var (v, ok) = o[k, ꟷ];
        delete(o, k);
        if (ok) {
            var (t, okΔ1) = rt.Tag.Lookup("postgres");
            if (!okΔ1 || t == ""u8 || t == "-"u8) {
                (t, okΔ1) = rt.Tag.Lookup("env");
            }
            if (okΔ1 && t != ""u8 && t != "-"u8) {
                cfg.set = append(cfg.set, t);
            }
            switch (rt.Type.Kind()) {
            default: {
                return fmt.Errorf("don't know how to set %s: unknown type %s"u8, rt.Name, rt.Type.Kind());
            }
            case var ᴛ when ᴛ == reflect.Struct: {
                if (AreEqual(rt.Type, reflect.TypeOf(new netip.Addr()))) {
                    if (hostaddr) {
                        var vv = strings.Split(v, ",");
                        v = vv[0];
                        foreach (var (_, vvv) in range(vv[1..])) {
                            if (vvv == ""u8) {
                                cfg.multiHostaddr = append(cfg.multiHostaddr, new netip.Addr());
                            } else {
                                var (ipΔ1, errΔ2) = netip.ParseAddr(vvv);
                                if (errΔ2 != nil) {
                                    return fmt.Errorf(f + "%w"u8, k, errΔ2);
                                }
                                cfg.multiHostaddr = append(cfg.multiHostaddr, ipΔ1);
                            }
                        }
                    }
                    var (ip, err) = netip.ParseAddr(v);
                    if (err != nil) {
                        return fmt.Errorf(f + "%w"u8, k, err);
                    }
                    rv.Set(reflect.ValueOf(ip));
                } else {
                    return fmt.Errorf("don't know how to set %s: unknown type %s"u8, rt.Name, rt.Type);
                }
                break;
            }
            case var ᴛ when ᴛ == reflect.String: {
                if (sslmode && !slices.Contains(sslModes, (SSLMode)v) && !(strings.HasPrefix(v, "pqgo-") && hasTLSConfig(v[5..]))) {
                    return fmt.Errorf(f + @"%q is not supported; supported values are %s"u8, k, v, pqutil.Join<slice<SSLMode>, SSLMode>(sslModes));
                }
                if (sslnegotiation && !slices.Contains(sslNegotiations, (SSLNegotiation)v)) {
                    return fmt.Errorf(f + @"%q is not supported; supported values are %s"u8, k, v, pqutil.Join<slice<SSLNegotiation>, SSLNegotiation>(sslNegotiations));
                }
                if (targetsessionattrs && !slices.Contains(targetSessionAttrs, (TargetSessionAttrs)v)) {
                    return fmt.Errorf(f + @"%q is not supported; supported values are %s"u8, k, v, pqutil.Join<slice<TargetSessionAttrs>, TargetSessionAttrs>(targetSessionAttrs));
                }
                if (loadbalancehosts && !slices.Contains(loadBalanceHosts, (LoadBalanceHosts)v)) {
                    return fmt.Errorf(f + @"%q is not supported; supported values are %s"u8, k, v, pqutil.Join<slice<LoadBalanceHosts>, LoadBalanceHosts>(loadBalanceHosts));
                }
                if ((minprotocolversion || maxprotocolversion) && !slices.Contains(protocolVersions, (ProtocolVersion)v)) {
                    return fmt.Errorf(f + @"%q is not supported; supported values are %s"u8, k, v, pqutil.Join<slice<ProtocolVersion>, ProtocolVersion>(protocolVersions));
                }
                if ((sslminprotocolversion || sslmaxprotocolversion) && !slices.Contains(sslProtocolVersions, (SSLProtocolVersion)v)) {
                    return fmt.Errorf(f + @"%q is not supported; supported values are %s"u8, k, v, pqutil.Join<slice<SSLProtocolVersion>, SSLProtocolVersion>(sslProtocolVersions));
                }
                if (host) {
                    var vv = strings.Split(v, ",");
                    v = vv[0];
                    foreach (var (iΔ2, vvv) in range(vv[1..])) {
                        if (vvv == ""u8) {
                            vv[iΔ2 + 1] = "localhost";
                        }
                    }
                    cfg.multiHost = appendꓸꓸꓸ(cfg.multiHost, vv[1..]);
                }
                rv.SetString(v);
                break;
            }
            case var ᴛ when ᴛ == reflect.Int64: {
                var (n, err) = strconv.ParseInt(v, 10, 64);
                if (err != nil) {
                    return fmt.Errorf(f + "%w"u8, k, err);
                }
                if (connectTimeout) {
                    n = (int64)(((time.Duration)n) * time.Second);
                }
                rv.SetInt(n);
                break;
            }
            case var ᴛ when ᴛ == reflect.Uint16: {
                if (port) {
                    var vv = strings.Split(v, ",");
                    v = vv[0];
                    foreach (var (_, vᴛ1) in range(vv[1..])) {
                        var vvv = vᴛ1;

                        if (vvv == ""u8) {
                            vvv = "5432";
                        }
                        var (nΔ1, errΔ1) = strconv.ParseUint(vvv, 10, 16);
                        if (errΔ1 != nil) {
                            return fmt.Errorf(f + "%w"u8, k, errΔ1);
                        }
                        cfg.multiPort = append(cfg.multiPort, (uint16)nΔ1);
                    }
                }
                var (n, err) = strconv.ParseUint(v, 10, 16);
                if (err != nil) {
                    return fmt.Errorf(f + "%w"u8, k, err);
                }
                rv.SetUint(n);
                break;
            }
            case var ᴛ when ᴛ == reflect.Bool: {
                var (b, err) = pqutil.ParseBool(v);
                if (err != nil) {
                    return fmt.Errorf(f + "%w"u8, k, err);
                }
                rv.SetBool(b);
                break;
            }}

        }
    }

    if (service && len(o) > 0) {
        @string key = default;
        foreach (var (k, _) in o) {
            key = k;
            break;
        }
        return fmt.Errorf("pq: unknown setting %q in service file for service %q"u8, key, cfg.Service);
    }

    if (!service && tag == "postgres"u8) {
        var (d, ok) = o["database", ꟷ]; if (ok) {
            cfg.Database = d;
            delete(o, "database"u8);
        }
        cfg.Runtime = o;
    }

    return default;
}

internal static bool isset⁔(/*this*/ Config cfg, @string name) {
    return slices.Contains(cfg.set, name);
}

internal static map<@string, @string> tomap⁔(/*this*/ Config cfg) {
    map<@string, @string> o = new map<@string, @string>();
    reflect.Value values = reflect.ValueOf(cfg);
    reflect.Type types = reflect.TypeOf(cfg);
    for (nint i = 0; i < types.NumField(); i++) {
        reflect.StructField rt = types.Field(i);
        reflect.Value rv = values.Field(i);
        @string k = rt.Tag.Get("postgres");
        if (k == ""u8 || k == "-"u8) {
            continue;
        }
        if (!rv.IsZero() || slices.Contains(cfg.set, k)) {
            switch (rt.Type.Kind()) {
            default: {
                var (s, ok) = rv.Interface()._<fmt.Stringer>(ᐧ); if (ok) {
                    o[k] = s.String();
                } else {
                    o[k] = rv.String();
                }
                break;
            }
            case var ᴛ when ᴛ == reflect.Uint16: {
                var n = rv.Uint();
                o[k] = strconv.FormatUint(n, 10);
                break;
            }
            case var ᴛ when ᴛ == reflect.Int64: {
                var n = rv.Int();
                if (k == "connect_timeout"u8) {
                    n = (int64)(((time.Duration)n) / time.Second);
                }
                o[k] = strconv.FormatInt(n, 10);
                break;
            }
            case var ᴛ when ᴛ == reflect.Bool: {
                if (rv.Bool()) {
                    o[k] = "yes";
                } else {
                    o[k] = "no";
                }
                break;
            }}

        }
    }
    foreach (var (k, v) in cfg.Runtime) {
        o[k] = v;
    }
    return o;
}

internal static @string string⁔(/*this*/ Config cfg) {
    var keysᴷ = new stackAppend<@string>();
    var nvᴷ = new stackAppend<rune>();

    map<@string, @string> m = cfg.tomap();
    slice<@string> keys = new slice<@string>(0, len(m));
    foreach (var (k, _) in m) {
        switch (ᐧ) {
        case {} when k == "datestyle"u8 || k == "client_encoding"u8: {
            continue;
            break;
        }
        case {} when k == "host"u8 || k == "port"u8 || k == "user"u8 || k == "sslsni"u8 || k == "min_protocol_version"u8 || k == "max_protocol_version"u8: {
            if (!cfg.isset(k)) {
                continue;
            }
            break;
        }}

        if (k == "application_name"u8 && m[k] == "pqgo") {
            continue;
        }
        if (k == "host"u8 && len(cfg.multiHost) > 0) {
            var evalᴛ1 = strings.Join(cfg.multiHost, ",");
            m[k] += ","u8 + evalᴛ1;
        }
        if (k == "hostaddr"u8 && len(cfg.multiHostaddr) > 0) {
            foreach (var (_, ha) in range(cfg.multiHostaddr)) {
                m[k] += ","u8;
                if (ha != (new netip.Addr())) {
                    var evalᴛ2 = ha.String();
                    m[k] += evalᴛ2;
                }
            }
        }
        if (k == "port"u8 && len(cfg.multiPort) > 0) {
            foreach (var (_, p) in range(cfg.multiPort)) {
                var evalᴛ3 = strconv.Itoa((nint)p);
                m[k] += ","u8 + evalᴛ3;
            }
        }
        keys = append(keysᴷ, keys, k);
    }
    sort.Strings(keys);

    ref var b = ref heap(new strings.Builder(), out var Ꮡb);
    foreach (var (i, k) in range(keys)) {
        if (i > 0) {
            Ꮡb.WriteByte((byte)' ');
        }
        Ꮡb.WriteString(k);
        Ꮡb.WriteByte((byte)'=');
        @string v = m[k];
        slice<rune> nv = new slice<rune>(0, len(v) + 2);
        bool quote = v == ""u8;
        foreach (var (_, c) in v) {
            if (c == ' ') {
                quote = true;
            }
            if (c == '\'') {
                nv = append(nvᴷ, nv, (rune)'\\');
            }
            nv = append(nv, c);
        }
        if (quote) {
            Ꮡb.WriteByte((byte)'\'');
        }
        Ꮡb.WriteString((@string)nv);
        if (quote) {
            Ꮡb.WriteByte((byte)'\'');
        }
    }
    return b.String();
}

internal static bool isUTF8(@string name) {
    @string s = strings.Map([GoFunc("isUTF8.func1")] (rune c) => {
        if ('A' <= c && c <= 'Z') {
            return c + ((rune)'a' - (rune)'A');
        }
        if ('a' <= c && c <= 'z' || '0' <= c && c <= '9') {
            return c;
        }
        return -1;
    }, name);
    return s == "utf8"u8 || s == "unicode"u8;
}

internal static (@string, error) convertURL(@string url) {
    var (u, err) = neturl.Parse(url);
    if (err != nil) {
        return ("", err);
    }

    if (u.Scheme != "postgres"u8 && u.Scheme != "postgresql"u8) {
        return ("", fmt.Errorf("invalid connection protocol: %s"u8, u.Scheme));
    }

    ref var kvs = ref heap<slice<@string>>(out var Ꮡkvs);
    var escaper = strings.NewReplacer(@"'", @"\'", @"\", @"\\");
    var escaperʗ1 = escaper;
    [GoFunc("convertURL.func1")] void accrue(@string k, @string v) {
        if (v != ""u8) {
            var evalᴛ1 = escaperʗ1.Replace(v);
            Ꮡkvs.ValueSlot = append(Ꮡkvs.ValueSlot, k + "='"u8 + evalᴛ1 + "'"u8);
        }
    }

    if (u.User != nil) {
        var (pw, _) = u.User.Password();
        accrue("user", u.User.Username());
        accrue("password", pw);
    }

    var (host, port, errΔ1) = net.SplitHostPort(u.Host); if (errΔ1 != nil) {
        accrue("host", u.Host);
    } else {
        accrue("host", host);
        accrue("port", port);
    }

    if (u.Path != ""u8) {
        accrue("dbname", u.Path[1..]);
    }

    var q = u.Query();
    foreach (var (k, _) in q) {
        accrue(k, q.Get(k));
    }

    sort.Strings(kvs);
    return (strings.Join(kvs, " "), default);
}

} // end pq_package
