namespace go.github.com.BurntSushi;

using reflect = reflect_package;
using sort = sort_package;
using sync = sync_package;

partial class toml_package {

partial struct field {
    internal @string name;
    internal bool tag;
    internal slice<nint> index;
    internal reflect.Type typ;
}

partial struct byName /*[]field*/;

internal static nint Len⁔(/*this*/ byName x) { return len(x); }
internal static void Swap⁔(/*this*/ byName x, nint i, nint j) { (x[i], x[j]) = (x[j], x[i]); }
internal static bool Less⁔(/*this*/ byName x, nint i, nint j) {
    if (x[i].name != x[j].name) {
        return x[i].name < x[j].name;
    }
    if (len(x[i].index) != len(x[j].index)) {
        return len(x[i].index) < len(x[j].index);
    }
    if (x[i].tag != x[j].tag) {
        return x[i].tag;
    }
    return ((byIndex)(slice<field>)(x)).Less(i, j);
}

partial struct byIndex /*[]field*/;

internal static nint Len⁔(/*this*/ byIndex x) { return len(x); }
internal static void Swap⁔(/*this*/ byIndex x, nint i, nint j) { (x[i], x[j]) = (x[j], x[i]); }
internal static bool Less⁔(/*this*/ byIndex x, nint i, nint j) {
    foreach (var (k, xik) in range(x[i].index)) {
        if (k >= len(x[j].index)) {
            return false;
        }
        if (xik != x[j].index[k]) {
            return xik < x[j].index[k];
        }
    }
    return len(x[i].index) < len(x[j].index);
}

internal static slice<field> typeFields(reflect.Type t) {
    var current = slice<field>([]);
    var next = slice<field>([new(typ: t)]);

    map<reflect.Type, nint> count = default;
    map<reflect.Type, nint> nextCount = default;

    var visited = new map<reflect.Type, bool>{};

    slice<field> fields = default;

    while (len(next) > 0) {
        (current, next) = (next, current[..0]);
        (count, nextCount) = (nextCount, new map<reflect.Type, nint>{});

        foreach (var (_, f) in range(current)) {
            if (visited[f.typ]) {
                continue;
            }
            visited[f.typ] = true;

            for (nint i = 0; i < f.typ.NumField(); i++) {
                var sf = f.typ.Field(i);
                if (sf.PkgPath != ""u8 && !sf.Anonymous) {
                    continue;
                }
                var opts = getOptions(sf.Tag);
                if (opts.skip) {
                    continue;
                }
                var index = new slice<nint>(len(f.index) + 1);
                copy(index, f.index);
                index[len(f.index)] = i;

                var ft = sf.Type;
                if (ft.Name() == ""u8 && ft.Kind() == reflect.Ptr) {
                    ft = ft.Elem();
                }

                if (opts.name != ""u8 || !sf.Anonymous || ft.Kind() != reflect.Struct) {
                    var tagged = opts.name != ""u8;
                    @string name = opts.name;
                    if (name == ""u8) {
                        name = sf.Name;
                    }
                    fields = append(fields, new field(name, tagged, index, ft));
                    if (count[f.typ] > 1) {
                        fields = append(fields, fields[len(fields) - 1]);
                    }
                    continue;
                }

                nextCount[ft]++;
                if (nextCount[ft] == 1) {
                    var fΔ1 = new field(name: ft.Name(), index: index, typ: ft);
                    next = append(next, fΔ1);
                }
            }
        }
    }

    sort.Sort((byName)fields);

    var @out = fields[..0];
    for ((nint advance, nint i) = (0, 0); i < len(fields); i += advance) {
        var fi = fields[i];
        @string name = fi.name;
        for (advance = 1; i + advance < len(fields); advance++) {
            var fj = fields[i + advance];
            if (fj.name != name) {
                break;
            }
        }
        if (advance == 1) {
            @out = append(@out, fi);
            continue;
        }
        var (dominant, ok) = dominantField(fields.slice(i, i + advance));
        if (ok) {
            @out = append(@out, dominant);
        }
    }

    fields = @out;
    sort.Sort((byIndex)fields);

    return fields;
}

internal static (field, bool) dominantField(slice<field> fields) {
    nint length = len(fields[0].index);
    nint tagged = -1;
    foreach (var (i, f) in range(fields)) {
        if (len(f.index) > length) {
            fields = fields.slice(0, i);
            break;
        }
        if (f.tag) {
            if (tagged >= 0) {
                return (new field(), false);
            }
            tagged = i;
        }
    }
    if (tagged >= 0) {
        return (fields[tagged], true);
    }
    if (len(fields) > 1) {
        return (new field(), false);
    }
    return (fields[0], true);
}


partial struct fieldCacheᴛ1 /*dyn*/ {
    /*embed*/ public sync_package.RWMutex RWMutex;
    internal map<reflect.Type, slice<field>> m;
}
internal static readonly ж<fieldCacheᴛ1> ᏑfieldCache = new StaticBox<fieldCacheᴛ1>(new fieldCacheᴛ1(nil));
internal static ref fieldCacheᴛ1 fieldCache => ref ((StaticBox<fieldCacheᴛ1>)ᏑfieldCache).ValueSlot;

internal static slice<field> cachedTypeFields(reflect.Type t) {
    ᏑfieldCache.of(fieldCacheᴛ1.ᏑRWMutex).RLock();
    var f = fieldCache.m[t];
    ᏑfieldCache.of(fieldCacheᴛ1.ᏑRWMutex).RUnlock();
    if (f != nil) {
        return f;
    }

    f = typeFields(t);
    if (f == nil) {
        f = [];
    }

    ᏑfieldCache.of(fieldCacheᴛ1.ᏑRWMutex).Lock();
    if (fieldCache.m == nil) {
        fieldCache.m = new map<reflect.Type, slice<field>>{};
    }
    fieldCache.m[t] = f;
    ᏑfieldCache.of(fieldCacheᴛ1.ᏑRWMutex).Unlock();
    return f;
}

} // end toml_package
