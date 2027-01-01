namespace go.github.com.stretchr;

partial class objx_package {

internal static Map Exclude⁔(/*this*/ Map m, slice<@string> exclude) {
    var excluded = new Map(0);
    foreach (var (k, v) in m) {
        if (!contains(exclude, k)) {
            excluded[k] = v;
        }
    }
    return excluded;
}

internal static Map Copy⁔(/*this*/ Map m) {
    var copied = new Map(new map<@string, any>{});
    foreach (var (k, v) in m) {
        copied[k] = v;
    }
    return copied;
}

internal static Map Merge⁔(/*this*/ Map m, Map merge) {
    return m.Copy().MergeHere(merge);
}

internal static Map MergeHere⁔(/*this*/ Map m, Map merge) {
    foreach (var (k, v) in merge) {
        m[k] = v;
    }
    return m;
}

internal static Map Transform⁔(/*this*/ Map m, Func<@string, any, (@string, any)> transformer) {
    var newMap = new Map(new map<@string, any>{});
    foreach (var (k, v) in m) {
        var (modifiedKey, modifiedVal) = transformer(k, v);
        newMap[modifiedKey] = modifiedVal;
    }
    return newMap;
}

internal static Map TransformKeys⁔(/*this*/ Map m, map<@string, @string> mapping) {
    var mappingʗ1 = mapping;
    return m.Transform([GoFunc("Map.TransformKeys.func1")] (@string key, any value) => {
        var (newKey, ok) = mappingʗ1[key, ꟷ]; if (ok) {
            return (newKey, value);
        }
        return (key, value);
    });
}

internal static bool contains(slice<@string> s, @string e) {
    foreach (var (_, a) in range(s)) {
        if (a == e) {
            return true;
        }
    }
    return false;
}

} // end objx_package
