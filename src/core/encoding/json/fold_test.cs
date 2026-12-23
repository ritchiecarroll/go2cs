// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//go:build !goexperiment.jsonv2
namespace go.encoding;

using bytes = bytes_package;
using testing = testing_package;
using static go.encoding.json_package;

partial class json_internal_test_package {

public static void FuzzEqualFold(ж<testing.F> Ꮡf) {
    ref var f = ref Ꮡf.DerefOrNull();

    foreach (var (_, vᴛ1) in range(GoReflect.WithElemDims(new array<@string>[]{
        array<@string>(["", ""]),
        array<@string>(["123abc", "123ABC"]),
        array<@string>(["αβδ", "ΑΒΔ"]),
        array<@string>(["abc", "xyz"]),
        array<@string>(["abc", "XYZ"]),
        array<@string>(["1", "2"]),
        array<@string>(["hello, world!", "hello, world!"]),
        array<@string>(["hello, world!", "Hello, World!"]),
        array<@string>(["hello, world!", "HELLO, WORLD!"]),
        array<@string>(["hello, world!", "jello, world!"]),
        array<@string>(["γειά, κόσμε!", "γειά, κόσμε!"]),
        array<@string>(["γειά, κόσμε!", "Γειά, Κόσμε!"]),
        array<@string>(["γειά, κόσμε!", "ΓΕΙΆ, ΚΌΣΜΕ!"]),
        array<@string>(["γειά, κόσμε!", "ΛΕΙΆ, ΚΌΣΜΕ!"]),
        array<@string>(["AESKey", "aesKey"]),
        array<@string>(["AESKEY", "aes_key"]),
        array<@string>(["aes_key", "AES_KEY"]),
        array<@string>(["AES_KEY", "aes-key"]),
        array<@string>(["aes-key", "AES-KEY"]),
        array<@string>(["AES-KEY", "aesKey"]),
        array<@string>(["aesKey", "AesKey"]),
        array<@string>(["AesKey", "AESKey"]),
        array<@string>(["AESKey", "aeskey"]),
        array<@string>(["DESKey", "aeskey"]),
        array<@string>(["AES Key", "aeskey"])
    }.slice(), 2))) {
        var ss = vᴛ1.Clone();

        f.Add(slice<byte>(ss[0]), slice<byte>(ss[1]));
    }
    [GoFunc("FuzzEqualFold.func1")] bool equalFold(slice<byte> x, slice<byte> y) {
        var evalᴛ1 = foldName(x);
        var evalᴛ2 = foldName(y);
        return ((sstring)evalᴛ1) == ((sstring)evalᴛ2);
    }
    var equalFoldʗ1 = equalFold;
    Ꮡf.Fuzz([GoFunc("FuzzEqualFold.func2")] (ж<testing.T> t, slice<byte> x, slice<byte> y) => {
        var got = equalFoldʗ1(x, y);
        var want = bytes.EqualFold(x, y);
        if (got != want) {
            t.Errorf("equalFold(%q, %q) = %v, want %v", x, y, got, want);
        }
    });
}

} // end json_internal_test_package
