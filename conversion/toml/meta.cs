namespace go.github.com.BurntSushi;

using strings = strings_package;
using ꓸꓸꓸstring = variadic<@string>;

partial class toml_package {

partial struct MetaData {
    internal Key context;
    internal map<@string, keyInfo> keyInfo;
    internal map<@string, any> mapping;
    internal slice<Key> keys;
    internal map<@string, EmptyStruct> decoded;
    internal slice<byte> data;
}

internal static bool IsDefined⁔(/*this*/ ref MetaData md, params ꓸꓸꓸstring keyʗp) {
    var key = keyʗp.sslice();

    if (len(key) == 0) {
        return false;
    }

    map<@string, any> hash = default;
    bool ok = default;
    any hashOrVal = md.mapping;
    foreach (var (_, k) in range(key)) {
        (hash, ok) = hashOrVal._<map<@string, any>>(ᐧ); if (!ok) {
            return false;
        }
        (hashOrVal, ok) = hash[k, ꟷ]; if (!ok) {
            return false;
        }
    }
    return true;
}

internal static partial @string Type⁔(/*this*/ ref MetaData md, params ꓸꓸꓸstring keyʗp) {
    var key = keyʗp.slice();

    var evalᴛ1 = ((Key)key).String();
    var (ki, ok) = md.keyInfo[evalᴛ1, ꟷ]; if (ok) {
        return ki.tomlType.typeString();
    }
    return "";
}

internal static slice<Key> Keys⁔(/*this*/ ref MetaData md) {
    return md.keys;
}

internal static slice<Key> Undecoded⁔(/*this*/ ref MetaData md) {
    var undecoded = new slice<Key>(0, len(md.keys));
    foreach (var (_, key) in range(md.keys)) {
        var evalᴛ1 = key.String();
        var (_, ok) = md.decoded[evalᴛ1, ꟷ]; if (!ok) {
            undecoded = append(undecoded, key);
        }
    }
    return undecoded;
}

partial struct Key /*[]@string*/;

internal static @string String⁔(/*this*/ Key k) {
    ref var b = ref heap(new strings.Builder(), out var Ꮡb);
    Ꮡb.Grow(len(k) * 25);
outer:
    foreach (var (i, kk) in range<@string>(k)) {
        if (i > 0) {
            Ꮡb.WriteByte((byte)'.');
        }
        if (kk == ""u8) {
            Ꮡb.WriteString(@"""""");
        } else {
            foreach (var (_, r) in kk) {
                if (!((r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-')) {
                    Ꮡb.WriteByte((byte)'"');
                    Ꮡb.WriteString(dblQuotedReplacer.Replace(kk));
                    Ꮡb.WriteByte((byte)'"');
                    goto continue_outer;
                }
            }
            Ꮡb.WriteString(kk);
        }
continue_outer:;
    }
break_outer:;
    return b.String();
}

internal static @string maybeQuoted⁔(/*this*/ Key k, nint i) {
    if (k[i] == "") {
        return @"""""";
    }
    foreach (var (_, r) in k[i]) {
        if ((r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-') {
            continue;
        }
        return @""""u8 + dblQuotedReplacer.Replace(k[i]) + @""""u8;
    }
    return k[i];
}

internal static Key add⁔(/*this*/ Key k, @string piece) {
    var newKey = new Key(len(k) + 1);
    copy(newKey, k);
    newKey[len(k)] = piece;
    return newKey;
}

internal static Key parent⁔(/*this*/ Key k) { return k.slice(0, len(k) - 1); }
internal static @string last⁔(/*this*/ Key k) { return k[len(k) - 1]; }

} // end toml_package
