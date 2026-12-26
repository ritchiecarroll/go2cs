namespace go.github.com.lib;

using bytes = bytes_package;
using tls = crypto.tls_package;
using x509 = crypto.x509_package;
using pem = encoding.pem_package;
using errors = errors_package;
using fmt = fmt_package;
using net = net_package;
using os = os_package;
using filepath = path.filepath_package;
using slices = slices_package;
using strings = strings_package;
using sync = sync_package;
using pqutil = go.github.com.lib.pq.@internal.pqutil_package;
using crypto;
using encoding;
using fs = go.io.fs_package;
using go.github.com.lib.pq.@internal;
using path;

partial class pq_package {

internal static map<@string, ж<tls.Config>> tlsConfs = new map<@string, ж<tls.Config>>();
internal static readonly ж<sync.RWMutex> ᏑtlsConfsMu = new StaticBox<sync.RWMutex>(default(sync.RWMutex));
internal static ref sync.RWMutex tlsConfsMu => ref ((StaticBox<sync.RWMutex>)ᏑtlsConfsMu).ValueSlot;

public static error RegisterTLSConfig(@string key, ж<tls.Config> config) {
    key = strings.TrimPrefix(key, "pqgo-");
    if (config == nil) {
        ᏑtlsConfsMu.Lock();
        delete(tlsConfs, key);
        ᏑtlsConfsMu.Unlock();
        return default;
    }

    ᏑtlsConfsMu.Lock();
    tlsConfs[key] = config;
    ᏑtlsConfsMu.Unlock();
    return default;
}

internal static bool hasTLSConfig(@string key) { GoFrame ᒐ = default; try {
    ᏑtlsConfsMu.RLock();
    defer(ᏑtlsConfsMu.RUnlock, ref ᒐ);
    var (_, ok) = tlsConfs[key, ꟷ];
    return ok;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static ж<tls.Config> getTLSConfigClone(@string key) { GoFrame ᒐ = default; try {
    ᏑtlsConfsMu.RLock();
    defer(ᏑtlsConfsMu.RUnlock, ref ᒐ);
    var (v, ok) = tlsConfs[key, ꟷ]; if (ok) {
        return v.Clone();
    }
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static (Func<net.Conn, (net.Conn, error)>, error) ssl(Config cfg, SSLMode mode) {
    @string home = pqutil.Home(true);
    ж<tls.Config> tlsConf = Ꮡ(new tls.Config());
    bool verifyCaOnly = false;
    if (mode.useSSL() && !cfg.SSLInline && cfg.SSLRootCert == ""u8 && home != ""u8) {
        @string f = filepath.Join(home, "root.crt");
        var (_, errΔ1) = os.Stat(f); if (errΔ1 == nil) {
            cfg.SSLRootCert = f;
        }
    }
    switch (ᐧ) {
    case {} when mode == SSLModeDisable || mode == SSLModeAllow: {
        return (default, default);
    }
    case {} when mode == ""u8 || mode == SSLModeRequire || mode == SSLModePrefer: {
        tlsConf.InsecureSkipVerify = true;

        if (cfg.SSLRootCert != ""u8) {
            if (cfg.SSLInline) {
                verifyCaOnly = true;
            } else if (os.Stat(cfg.SSLRootCert) is var (_, errΔ3) && errΔ3 == nil) {
                verifyCaOnly = true;
            } else if (cfg.SSLRootCert != "system"u8) {
                cfg.SSLRootCert = "";
            }
        }
        break;
    }
    case {} when mode == SSLModeVerifyCA: {
        tlsConf.InsecureSkipVerify = true;
        verifyCaOnly = true;
        break;
    }
    case {} when mode == SSLModeVerifyFull: {
        tlsConf.ServerName = cfg.Host;
        break;
    }
    case {} when strings.HasPrefix((@string)mode, "pqgo-"): {
        tlsConf = getTLSConfigClone((@string)(mode[5..]));
        if (tlsConf == nil) {
            return (default, fmt.Errorf(@"pq: unknown custom sslmode %q"u8, mode));
        }
        break;
    }
    default: {
        throw panic("unreachable");
        break;
    }}

    var evalᴛ1 = cfg.SSLMinProtocolVersion.tlsconf();
    tlsConf.MinVersion = evalᴛ1;
    var evalᴛ2 = cfg.SSLMaxProtocolVersion.tlsconf();
    tlsConf.MaxVersion = evalᴛ2;

    if (cfg.SSLSNI) {
        tlsConf.ServerName = cfg.Host;
    }

    var err = sslClientCertificates(ref (tlsConf).DerefOrNull(), cfg, home);
    if (err != nil) {
        return (default, err);
    }
    (var rootPem, err) = sslCertificateAuthority(ref (tlsConf).DerefOrNull(), cfg);
    if (err != nil) {
        return (default, err);
    }
    sslAppendIntermediates(ref (tlsConf).DerefOrNull(), cfg, rootPem);

    tlsConf.Renegotiation = tls.RenegotiateFreelyAsClient;

    var tlsConfʗ1 = tlsConf;
    return ([GoFunc("ssl.func1")] (net.Conn conn) => {
        var client = tls.Client(conn, tlsConfʗ1);
        if (verifyCaOnly) {
            var errΔ4 = client.Handshake();
            if (errΔ4 != nil) {
                return (new tls.ConnжConn(client), errΔ4);
            }
            slice<ж<x509.Certificate>> certs = client.ConnectionState().PeerCertificates;
            x509.VerifyOptions opts = new x509.VerifyOptions(Intermediates: x509.NewCertPool(), Roots: tlsConfʗ1.RootCAs);
            foreach (var (_, cert) in range(certs[1..])) {
                opts.Intermediates.AddCert(cert);
            }
            (_, errΔ4) = certs[0].Verify(opts);
            return (new tls.ConnжConn(client), errΔ4);
        }
        return (new tls.ConnжConn(client), default);
    }, default);
}

internal static error sslClientCertificates(ref tls.Config tlsConf, Config cfg, @string home) {
    if (cfg.SSLInline) {
        ref var certΔ1 = ref heap<tls.Certificate>(out var ᏑcertΔ1);
        (certΔ1, var errΔ1) = tls.X509KeyPair(slice<byte>(cfg.SSLCert), slice<byte>(cfg.SSLKey));
        if (errΔ1 != nil) {
            return errΔ1;
        }
        tlsConf.GetClientCertificate = [GoFunc("sslClientCertificates.func1")] (ж<tls.Certificate>, error) (ж<tls.CertificateRequestInfo> _Δp0) => (ᏑcertΔ1, default);
        return default;
    }

    if (cfg.SSLCert == ""u8 && home != ""u8) {
        cfg.SSLCert = filepath.Join(home, "postgresql.crt");
    }
    if (cfg.SSLCert == ""u8) {
        return default;
    }
    var (_, err) = os.Stat(cfg.SSLCert);
    if (err != nil) {
        if (pqutil.ErrNotExists(err)) {
            return default;
        }
        return err;
    }

    if (cfg.SSLKey == ""u8 && home != ""u8) {
        cfg.SSLKey = filepath.Join(home, "postgresql.key");
    }
    if (cfg.SSLKey != ""u8) {
        var errΔ2 = pqutil.SSLKeyPermissions(cfg.SSLKey);
        if (errΔ2 != nil) {
            return errΔ2;
        }
    }

    ref var cert = ref heap<tls.Certificate>(out var Ꮡcert);
    (cert, err) = tls.LoadX509KeyPair(cfg.SSLCert, cfg.SSLKey);
    if (err != nil) {
        return err;
    }

    tlsConf.GetClientCertificate = [GoFunc("sslClientCertificates.func2")] (ж<tls.Certificate>, error) (ж<tls.CertificateRequestInfo> _Δp0) => (Ꮡcert, default);
    return default;
}

internal static ж<x509.CertPool> testSystemRoots;

internal static (slice<byte>, error) sslCertificateAuthority(ref tls.Config tlsConf, Config cfg) {
    if (cfg.SSLRootCert == ""u8) {
        return (default, default);
    }

    if (cfg.SSLRootCert == "system"u8) {
        tlsConf.RootCAs = testSystemRoots;
        return (default, default);
    }

    tlsConf.RootCAs = x509.NewCertPool();

    slice<byte> cert = default;
    if (cfg.SSLInline) {
        cert = slice<byte>(cfg.SSLRootCert);
    } else {
        error err = default;
        (cert, err) = os.ReadFile(cfg.SSLRootCert);
        if (err != nil) {
            return (default, err);
        }
    }

    if (!tlsConf.RootCAs.AppendCertsFromPEM(cert)) {
        return (default, errors.New("pq: couldn't parse pem from sslrootcert"));
    }
    return (cert, default);
}

internal static void sslAppendIntermediates(ref tls.Config tlsConf, Config cfg, slice<byte> rootPem) {
    if (cfg.SSLRootCert == ""u8 || tlsConf.GetClientCertificate == nil || len(rootPem) == 0) {
        return;
    }

    slice<byte> pemData = slices.Clone<slice<byte>, byte>(rootPem);
    slice<slice<byte>> intermediates = default;
    for (;;) {
        ж<pem.Block> block = default;
        (block, pemData) = pem.Decode(pemData);
        if (block == nil) {
            break;
        }
        if (block.Type != "CERTIFICATE"u8) {
            continue;
        }
        var (cert, err) = x509.ParseCertificate(block.Bytes);
        if (err != nil) {
            continue;
        }
        if (cert.IsCA && !bytes.Equal(cert.RawIssuer, cert.RawSubject)) {
            intermediates = append(intermediates, block.Bytes);
        }
    }
    if (len(intermediates) == 0) {
        return;
    }

    var origGetCert = tlsConf.GetClientCertificate;
    var intermediatesʗ1 = intermediates;
    var origGetCertʗ1 = origGetCert;
    tlsConf.GetClientCertificate = [GoFunc("sslAppendIntermediates.func1")] (ж<tls.CertificateRequestInfo> info) => {
        var (cert, err) = origGetCertʗ1(info);
        if (err != nil) {
            return (cert, err);
        }
        cert.ΔCertificate = appendꓸꓸꓸ(cert.ΔCertificate, intermediatesʗ1);
        return (cert, default);
    };
}

} // end pq_package
