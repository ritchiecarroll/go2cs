// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2018 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using rand = crypto.rand_package;
using rsa = crypto.rsa_package;
using sha1 = crypto.sha1_package;
using sha256 = crypto.sha256_package;
using sha512 = crypto.sha512_package;
using x509 = crypto.x509_package;
using pem = encoding.pem_package;
using fmt = fmt_package;
using sync = sync_package;
using edwards25519 = filippo.io.edwards25519_package;
using crypto;
using encoding;
using filippo.io;
using hash = hash_package;
using io = io_package;

partial class mysql_package {

internal static readonly ж<sync.RWMutex> ᏑserverPubKeyLock = new StaticBox<sync.RWMutex>(default(sync.RWMutex));
internal static ref sync.RWMutex serverPubKeyLock => ref ((StaticBox<sync.RWMutex>)ᏑserverPubKeyLock).ValueSlot;
internal static map<@string, ж<rsa.PublicKey>> serverPubKeyRegistry;

public static void RegisterServerPubKey(@string name, ж<rsa.PublicKey> pubKey) {
    ᏑserverPubKeyLock.Lock();
    if (serverPubKeyRegistry == nil) {
        serverPubKeyRegistry = new map<@string, ж<rsa.PublicKey>>();
    }

    serverPubKeyRegistry[name] = pubKey;
    ᏑserverPubKeyLock.Unlock();
}

public static void DeregisterServerPubKey(@string name) {
    ᏑserverPubKeyLock.Lock();
    if (serverPubKeyRegistry != nil) {
        delete(serverPubKeyRegistry, name);
    }
    ᏑserverPubKeyLock.Unlock();
}

internal static ж<rsa.PublicKey> /*pubKey*/ getServerPubKey(@string name) {
    ж<rsa.PublicKey> pubKey = default;

    ᏑserverPubKeyLock.RLock();
    var (v, ok) = serverPubKeyRegistry[name, ꟷ]; if (ok) {
        pubKey = v;
    }
    ᏑserverPubKeyLock.RUnlock();
    return pubKey;
}

partial struct myRnd {
    internal uint32 seed1, seed2;
}

internal static UntypedInt myRndMaxVal => 0x3FFFFFFF;

internal static ж<myRnd> newMyRnd(uint32 seed1, uint32 seed2) {
    return Ꮡ(new myRnd(
        seed1: seed1 % (uint32)myRndMaxVal,
        seed2: seed2 % (uint32)myRndMaxVal
    ));
}

internal static byte NextByte⁔(/*this*/ ref myRnd r) {
    r.seed1 = (r.seed1 * 3 + r.seed2) % (uint32)myRndMaxVal;
    r.seed2 = (r.seed1 + r.seed2 + 33) % (uint32)myRndMaxVal;

    return (byte)((uint64)r.seed1 * 31 / (uint64)myRndMaxVal);
}

internal static /*[2]*/ array<uint32> /*result*/ pwHash(slice<byte> password) {
    array<uint32> result = new(2);

    uint32 add = 7;
    uint32 tmp = default;

    result[0] = 1345345333;
    result[1] = 0x12345671;

    foreach (var (_, c) in range(password)) {
        if (c == ' ' || c == '\t') {
            continue;
        }

        tmp = (uint32)c;
        result[0] ^= (uint32)((((result[0] & 63) + add) * tmp) + (result[0] << 8));
        result[1] += ((result[1] << 8) ^ result[0]);
        add += tmp;
    }

    result[0] &= (uint32)(0x7FFFFFFF);
    result[1] &= (uint32)(0x7FFFFFFF);

    return result;
}

internal static slice<byte> scrambleOldPassword(slice<byte> scramble, @string password) {
    scramble = scramble[..8];

    var hashPw = pwHash(slice<byte>(password));
    var hashSc = pwHash(scramble);

    var r = newMyRnd(hashPw[0] ^ hashSc[0], hashPw[1] ^ hashSc[1]);

    array<byte> @out = new(8);
    foreach (var i in range(len(@out))) {
        @out[i] = (byte)(r.NextByte() + 64);
    }

    var mask = r.NextByte();
    foreach (var i in range(len(@out))) {
        @out[i] ^= (byte)(mask);
    }

    return @out[..];
}

internal static slice<byte> scramblePassword(slice<byte> scramble, @string password) {
    if (len(password) == 0) {
        return default;
    }

    var crypt = sha1.New();
    crypt.Write(slice<byte>(password));
    var stage1 = crypt.Sum(default);

    crypt.Reset();
    crypt.Write(stage1);
    var hash = crypt.Sum(default);

    crypt.Reset();
    crypt.Write(scramble);
    crypt.Write(hash);
    scramble = crypt.Sum(default);

    foreach (var i in range(len(scramble))) {
        scramble[i] ^= (byte)(stage1[i]);
    }
    return scramble;
}

internal static slice<byte> scrambleSHA256Password(slice<byte> scramble, @string password) {
    if (len(password) == 0) {
        return default;
    }

    var crypt = sha256.New();
    crypt.Write(slice<byte>(password));
    var message1 = crypt.Sum(default);

    crypt.Reset();
    crypt.Write(message1);
    var message1Hash = crypt.Sum(default);

    crypt.Reset();
    crypt.Write(message1Hash);
    crypt.Write(scramble);
    var message2 = crypt.Sum(default);

    foreach (var i in range(len(message1))) {
        message1[i] ^= (byte)(message2[i]);
    }

    return message1;
}

internal static (slice<byte>, error) encryptPassword(@string password, slice<byte> seed, ж<rsa.PublicKey> pub) {
    var plain = new slice<byte>(len(password) + 1);
    copy(plain, password);
    foreach (var i in range(len(plain))) {
        nint j = i % len(seed);
        plain[i] ^= (byte)(seed[j]);
    }
    var sha1Δ1 = sha1.New();
    return rsa.EncryptOAEP(sha1Δ1, rand.Reader, pub, plain, default);
}

internal static partial (slice<byte>, error) authEd25519(slice<byte> scramble, @string password) {
    var h = sha512.Sum512(slice<byte>(password));

    var (s, err) = edwards25519.NewScalar().SetBytesWithClamping(h[..32]);
    if (err != nil) {
        return (default, err);
    }
    var A = (Ꮡ(new edwards25519.Point())).ScalarBaseMult(s);

    var mh = sha512.New();
    mh.Write(h[32..]);
    mh.Write(scramble);
    var messageDigest = mh.Sum(default);
    (var r, err) = edwards25519.NewScalar().SetUniformBytes(messageDigest);
    if (err != nil) {
        return (default, err);
    }

    var R = (Ꮡ(new edwards25519.Point())).ScalarBaseMult(r);

    var kh = sha512.New();
    kh.Write(R.Bytes());
    kh.Write(A.Bytes());
    kh.Write(scramble);
    var hramDigest = kh.Sum(default);
    (var k, err) = edwards25519.NewScalar().SetUniformBytes(hramDigest);
    if (err != nil) {
        return (default, err);
    }

    var S = k.MultiplyAdd(k, s, r);

    return (appendꓸꓸꓸ(R.Bytes(), S.Bytes()), default);
}

internal static error sendEncryptedPassword⁔(/*this*/ ж<mysqlConn> Ꮡmc, slice<byte> seed, ж<rsa.PublicKey> pub) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    var (enc, err) = encryptPassword(mc.cfg.Passwd, seed, pub);
    if (err != nil) {
        return err;
    }
    return Ꮡmc.writeAuthSwitchPacket(enc);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object unknownAuthPluginˢ = (@string)"unknown auth plugin:"u8;

internal static (slice<byte>, error) auth⁔(/*this*/ ref mysqlConn mc, slice<byte> authData, @string plugin) {
    switch (ᐧ) {
    case {} when plugin == "caching_sha2_password"u8: {
        var authResp = scrambleSHA256Password(authData, mc.cfg.Passwd);
        return (authResp, default);
    }
    case {} when plugin == "mysql_old_password"u8: {
        if (!mc.cfg.AllowOldPasswords) {
            return (default, ErrOldPassword);
        }
        if (len(mc.cfg.Passwd) == 0) {
            return (default, default);
        }
        var authResp = append(scrambleOldPassword(authData[..8], mc.cfg.Passwd), (byte)0);
        return (authResp, default);
    }
    case {} when plugin == "mysql_clear_password"u8: {
        if (!mc.cfg.AllowCleartextPasswords) {
            return (default, ErrCleartextPassword);
        }
        return (append(slice<byte>(mc.cfg.Passwd), (byte)0), default);
    }
    case {} when plugin == "mysql_native_password"u8: {
        if (!mc.cfg.AllowNativePasswords) {
            return (default, ErrNativePassword);
        }
        var authResp = scramblePassword(authData[..20], mc.cfg.Passwd);
        return (authResp, default);
    }
    case {} when plugin == "sha256_password"u8: {
        if (len(mc.cfg.Passwd) == 0) {
            return (slice<byte>([0]), default);
        }
        if (mc.cfg.TLS != nil) {
            return (append(slice<byte>(mc.cfg.Passwd), (byte)0), default);
        }

        var pubKey = mc.cfg.pubKey;
        if (pubKey == nil) {
            return (slice<byte>([1]), default);
        }

        var (enc, err) = encryptPassword(mc.cfg.Passwd, authData, pubKey);
        return (enc, err);
    }
    case {} when plugin == "client_ed25519"u8: {
        if (len(authData) != 32) {
            return (default, ErrMalformPkt);
        }
        return authEd25519(authData, mc.cfg.Passwd);
    }
    default: {
        mc.log(unknownAuthPluginˢ, plugin);
        return (default, ErrUnknownPlugin);
    }}

}

internal static error handleAuthResult⁔(/*this*/ ж<mysqlConn> Ꮡmc, slice<byte> oldAuthData, @string plugin) {
    ref var mc = ref Ꮡmc.DerefOrNull();

    var (authData, newPlugin, err) = Ꮡmc.readAuthResult();
    if (err != nil) {
        return err;
    }

    if (newPlugin != ""u8) {
        if (authData == nil) {
            authData = oldAuthData;
        } else {
            copy(oldAuthData, authData);
        }

        plugin = newPlugin;

        var (authResp, errΔ1) = mc.auth(authData, plugin);
        if (errΔ1 != nil) {
            return errΔ1;
        }
        errΔ1 = Ꮡmc.writeAuthSwitchPacket(authResp); if (errΔ1 != nil) {
            return errΔ1;
        }

        (authData, newPlugin, errΔ1) = Ꮡmc.readAuthResult();
        if (errΔ1 != nil) {
            return errΔ1;
        }

        if (newPlugin != ""u8) {
            return ErrMalformPkt;
        }
    }

    switch (ᐧ) {
    case {} when plugin == "caching_sha2_password"u8: {
        switch (len(authData)) {
        case 0: {
            return default;
        }
        case 1: {
            switch (authData[0]) {
            case var ᴛ when ᴛ == cachingSha2PasswordFastAuthSuccess: {
                err = Ꮡmc.resultUnchanged().readResultOK(); if (err == nil) {
                    return default;
                }
                break;
            }
            case var ᴛ when ᴛ == cachingSha2PasswordPerformFullAuthentication: {
                if (mc.cfg.TLS != nil || mc.cfg.Net == "unix"u8) {
                    err = Ꮡmc.writeAuthSwitchPacket(append(slice<byte>(mc.cfg.Passwd), (byte)0));
                    if (err != nil) {
                        return err;
                    }
                } else {
                    var pubKey = mc.cfg.pubKey;
                    if (pubKey == nil) {
                        var (dataΔ7, errΔ11) = mc.buf.takeSmallBuffer(4 + 1);
                        if (errΔ11 != nil) {
                            return errΔ11;
                        }
                        dataΔ7[4] = cachingSha2PasswordRequestPublicKey;
                        errΔ11 = Ꮡmc.writePacket(dataΔ7);
                        if (errΔ11 != nil) {
                            return errΔ11;
                        }

                        (dataΔ7, errΔ11) = Ꮡmc.readPacket(); if (errΔ11 != nil) {
                            return errΔ11;
                        }

                        if (dataΔ7[0] != iAuthMoreData) {
                            return fmt.Errorf("unexpected resp from server for caching_sha2_password, perform full authentication"u8);
                        }

                        var (block, rest) = pem.Decode(dataΔ7[1..]);
                        if (block == nil) {
                            return fmt.Errorf("no pem data found, data: %s"u8, rest);
                        }
                        (var pkix, errΔ11) = x509.ParsePKIXPublicKey(block.Bytes);
                        if (errΔ11 != nil) {
                            return errΔ11;
                        }
                        pubKey = pkix._<ж<rsa.PublicKey>>();
                    }

                    err = Ꮡmc.sendEncryptedPassword(oldAuthData, pubKey);
                    if (err != nil) {
                        return err;
                    }
                }
                return Ꮡmc.resultUnchanged().readResultOK();
            }
            default: {
                return ErrMalformPkt;
            }}

            break;
        }
        default: {
            return ErrMalformPkt;
        }}

        break;
    }
    case {} when plugin == "sha256_password"u8: {
        switch (len(authData)) {
        case 0: {
            return default;
        }
        default: {
            var (block, _) = pem.Decode(authData);
            if (block == nil) {
                return fmt.Errorf("no Pem data found, data: %s"u8, authData);
            }

            var (pub, errΔ13) = x509.ParsePKIXPublicKey(block.Bytes);
            if (errΔ13 != nil) {
                return errΔ13;
            }

            errΔ13 = Ꮡmc.sendEncryptedPassword(oldAuthData, pub._<ж<rsa.PublicKey>>());
            if (errΔ13 != nil) {
                return errΔ13;
            }
            return Ꮡmc.resultUnchanged().readResultOK();
        }}

        break;
    }
    default: {
        return default;
    }}

    return err;
}

} // end mysql_package
