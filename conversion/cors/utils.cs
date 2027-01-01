namespace go.github.com.rs;

using strings = strings_package;

partial class cors_package {

partial struct wildcard {
    internal @string prefix;
    internal @string suffix;
}

internal static bool match⁔(/*this*/ wildcard w, @string s) {
    return len(s) >= len(w.prefix) + len(w.suffix) && strings.HasPrefix(s, w.prefix) && strings.HasSuffix(s, w.suffix);
}

internal static slice<@string> convert(slice<@string> s, Func<@string, @string> f) {
    var @out = new slice<@string>(len(s));
    foreach (var i in range(len(s))) {
        @out[i] = f(s[i]);
    }
    return @out;
}

} // end cors_package
