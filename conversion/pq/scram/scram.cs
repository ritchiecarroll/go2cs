// Copyright (c) 2014 - Gustavo Niemeyer <gustavo@niemeyer.net>
//
// All rights reserved.
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are met:
//
// 1. Redistributions of source code must retain the above copyright notice, this
//    list of conditions and the following disclaimer.
// 2. Redistributions in binary form must reproduce the above copyright notice,
//    this list of conditions and the following disclaimer in the documentation
//    and/or other materials provided with the distribution.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS" AND
// ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
// WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
// DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT OWNER OR CONTRIBUTORS BE LIABLE FOR
// ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES
// (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND
// ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS
// SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

namespace go.github.com.lib.pq;

using bytes = bytes_package;
using hmac = crypto.hmac_package;
using rand = crypto.rand_package;
using base64 = encoding.base64_package;
using fmt = fmt_package;
using hash = hash_package;
using strconv = strconv_package;
using strings = strings_package;
using crypto;
using encoding;
using io = io_package;

partial class scram_package {

partial struct Client {
    internal Func<hash.Hash> newHash;
    internal @string user;
    internal @string pass;
    internal nint step;
    internal bytes.Buffer @out;
    internal error err;
    internal slice<byte> clientNonce;
    internal slice<byte> serverNonce;
    internal slice<byte> saltedPass;
    internal bytes.Buffer authMsg;
}

public static ж<Client> NewClient(Func<hash.Hash> newHash, @string user, @string pass) {
    var c = Ꮡ(new Client(
        newHash: newHash,
        user: user,
        pass: pass
    ));
    c.Ꮡout.Grow(256);
    c.ᏑauthMsg.Grow(256);
    return c;
}

internal static slice<byte> Out⁔(/*this*/ ref Client c) {
    if (c.@out.Len() == 0) {
        return default;
    }
    return c.@out.Bytes();
}

internal static error Err⁔(/*this*/ ref Client c) {
    return c.err;
}

internal static void SetNonce⁔(/*this*/ ref Client c, slice<byte> nonce) {
    c.clientNonce = nonce;
}

internal static ж<strings.Replacer> escaper = strings.NewReplacer("=", "=3D", ",", "=2C");

internal static bool Step⁔(/*this*/ ж<Client> Ꮡc, slice<byte> @in) {
    ref var c = ref Ꮡc.DerefOrNull();

    c.@out.Reset();
    if (c.step > 2 || c.err != nil) {
        return false;
    }
    c.step++;
    switch (c.step) {
    case 1: {
        c.err = Ꮡc.step1(@in);
        break;
    }
    case 2: {
        c.err = c.step2(@in);
        break;
    }
    case 3: {
        c.err = c.step3(@in);
        break;
    }}

    return c.step > 2 || c.err != nil;
}

internal static error step1⁔(/*this*/ ж<Client> Ꮡc, slice<byte> @in) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (len(c.clientNonce) == 0) {
        const nint nonceLen = 16;
        var buf = new slice<byte>(nonceLen + b64.EncodedLen(nonceLen));
        var (_, err) = rand.Read(buf[..(int)(nonceLen)]); if (err != nil) {
            return fmt.Errorf("cannot read random SCRAM-SHA-256 nonce from operating system: %w"u8, err);
        }
        c.clientNonce = buf[(int)(nonceLen)..];
        b64.Encode(c.clientNonce, buf[..(int)(nonceLen)]);
    }
    c.authMsg.WriteString("n=");
    escaper.WriteString(new bytes_BufferжWriter(Ꮡc.ᏑauthMsg), c.user);
    c.authMsg.WriteString(",r=");
    c.authMsg.Write(c.clientNonce);

    c.@out.WriteString("n,,");
    c.@out.Write(c.authMsg.Bytes());
    return default;
}

internal static ж<base64.Encoding> b64 = base64.StdEncoding;

internal static error step2⁔(/*this*/ ref Client c, slice<byte> @in) {
    c.authMsg.WriteByte((byte)',');
    c.authMsg.Write(@in);

    var fields = bytes.Split(@in, slice<byte>(","u8));
    if (len(fields) != 3) {
        return fmt.Errorf("expected 3 fields in first SCRAM-SHA-256 server message, got %d: %q"u8, len(fields), @in);
    }
    if (!bytes.HasPrefix(fields[0], slice<byte>("r="u8)) || len(fields[0]) < 2) {
        return fmt.Errorf("server sent an invalid SCRAM-SHA-256 nonce: %q"u8, fields[0]);
    }
    if (!bytes.HasPrefix(fields[1], slice<byte>("s="u8)) || len(fields[1]) < 6) {
        return fmt.Errorf("server sent an invalid SCRAM-SHA-256 salt: %q"u8, fields[1]);
    }
    if (!bytes.HasPrefix(fields[2], slice<byte>("i="u8)) || len(fields[2]) < 6) {
        return fmt.Errorf("server sent an invalid SCRAM-SHA-256 iteration count: %q"u8, fields[2]);
    }

    c.serverNonce = fields[0][2..];
    if (!bytes.HasPrefix(c.serverNonce, c.clientNonce)) {
        return fmt.Errorf("server SCRAM-SHA-256 nonce is not prefixed by client nonce: got %q, want %q+\"...\""u8, c.serverNonce, c.clientNonce);
    }

    var salt = new slice<byte>(b64.DecodedLen(len(fields[1][2..])));
    var (n, err) = b64.Decode(salt, fields[1][2..]);
    if (err != nil) {
        return fmt.Errorf("cannot decode SCRAM-SHA-256 salt sent by server: %q"u8, fields[1]);
    }
    salt = salt.slice(0, n);
    (var iterCount, err) = strconv.Atoi((@string)(fields[2][2..]));
    if (err != nil) {
        return fmt.Errorf("server sent an invalid SCRAM-SHA-256 iteration count: %q"u8, fields[2]);
    }
    c.saltPassword(salt, iterCount);

    c.authMsg.WriteString(",c=biws,r=");
    c.authMsg.Write(c.serverNonce);

    c.@out.WriteString("c=biws,r=");
    c.@out.Write(c.serverNonce);
    c.@out.WriteString(",p=");
    c.@out.Write(c.clientProof());
    return default;
}

internal static error step3⁔(/*this*/ ref Client c, slice<byte> @in) {
    bool isv = default, ise = default;
    slice<slice<byte>> fields = bytes.Split(@in, slice<byte>(","u8));
    if (len(fields) == 1) {
        isv = bytes.HasPrefix(fields[0], slice<byte>("v="u8));
        ise = bytes.HasPrefix(fields[0], slice<byte>("e="u8));
    }
    if (ise) {
        return fmt.Errorf("SCRAM-SHA-256 authentication error: %s"u8, fields[0][2..]);
    } else if (!isv) {
        return fmt.Errorf("unsupported SCRAM-SHA-256 final message from server: %q"u8, @in);
    }
    if (!bytes.Equal(c.serverSignature(), fields[0][2..])) {
        return fmt.Errorf("cannot authenticate SCRAM-SHA-256 server signature: %q"u8, fields[0][2..]);
    }
    return default;
}

internal static void saltPassword⁔(/*this*/ ref Client c, slice<byte> salt, nint iterCount) {
    var mac = hmac.New(c.newHash, slice<byte>(c.pass));
    mac.Write(salt);
    mac.Write([0, 0, 0, 1]);
    var ui = mac.Sum(default);
    var hi = new slice<byte>(len(ui));
    copy(hi, ui);
    for (nint i = 1; i < iterCount; i++) {
        mac.Reset();
        mac.Write(ui);
        mac.Sum(ui[..0]);
        foreach (var (j, b) in range(ui)) {
            hi[j] ^= (byte)(b);
        }
    }
    c.saltedPass = hi;
}

internal static slice<byte> clientProof⁔(/*this*/ ref Client c) {
    var mac = hmac.New(c.newHash, c.saltedPass);
    mac.Write(slice<byte>("Client Key"u8));
    var clientKey = mac.Sum(default);
    var hash = c.newHash();
    hash.Write(clientKey);
    var storedKey = hash.Sum(default);
    mac = hmac.New(c.newHash, storedKey);
    mac.Write(c.authMsg.Bytes());
    var clientProof = mac.Sum(default);
    foreach (var (i, b) in range(clientKey)) {
        clientProof[i] ^= (byte)(b);
    }
    var clientProof64 = new slice<byte>(b64.EncodedLen(len(clientProof)));
    b64.Encode(clientProof64, clientProof);
    return clientProof64;
}

internal static partial slice<byte> serverSignature⁔(/*this*/ ref Client c) {
    var mac = hmac.New(c.newHash, c.saltedPass);
    mac.Write(slice<byte>("Server Key"u8));
    var serverKey = mac.Sum(default);

    mac = hmac.New(c.newHash, serverKey);
    mac.Write(c.authMsg.Bytes());
    var serverSignature = mac.Sum(default);

    var encoded = new slice<byte>(b64.EncodedLen(len(serverSignature)));
    b64.Encode(encoded, serverSignature);
    return encoded;
}

} // end scram_package
