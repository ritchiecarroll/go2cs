// Copyright (c) 2016-2022 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

namespace go.go.uber.org;

using errors = errors_package;
using fmt = fmt_package;
using io = io_package;
using url = net.url_package;
using os = os_package;
using filepath = path.filepath_package;
using strings = strings_package;
using sync = sync_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using fs = global::go.io.fs_package;
using global::go.go.uber.org.zap;
using net;
using path;

partial class zap_package {

internal static readonly @string schemeFile = "file"u8;

internal static ж<sinkRegistry> _sinkRegistry;
internal static void initᴛ_sinkRegistry() { _sinkRegistry = newSinkRegistry(); }

partial interface Sink :
    zapcore.WriteSyncer,
    io.Closer,
    io.WriteCloser
{
}

partial struct errSinkNotFound {
    internal @string scheme;
}

internal static @string Error⁔(/*this*/ ref errSinkNotFound e) {
    return fmt.Sprintf("no sink found for scheme %q"u8, e.scheme);
}

partial struct nopCloserSink {
    /*embed*/ public global::go.go.uber.org.zap.zapcore_package.WriteSyncer WriteSyncer;
}

internal static error Close⁔(/*this*/ nopCloserSink _) { return default; }

partial struct sinkRegistry {
    internal sync.Mutex mu;
    internal map<@string, Func<ж<url.URL>, (Sink, error)>> factories;
    internal Func<@string, nint, fs.FileMode, (ж<os.File>, error)> openFile;
}

internal static ж<sinkRegistry> newSinkRegistry() {
    var sr = Ꮡ(new sinkRegistry(
        factories: new map<@string, Func<ж<url.URL>, (Sink, error)>>(),
        openFile: os.OpenFile
    ));
    _ = sr.RegisterSink(schemeFile, sr.newFileSinkFromURL);
    return sr;
}

internal static error RegisterSink⁔(/*this*/ ж<sinkRegistry> Ꮡsr, @string scheme, Func<ж<url.URL>, (Sink, error)> factory) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var sr = ref Ꮡsr.DerefOrNull();

    sr.mu.Lock();
    /* defer sr.mu.Unlock() */ ᒐd1 = true;

    if (scheme == ""u8) {
        return errors.New("can't register a sink factory for empty string");
    }
    var (normalized, err) = normalizeScheme(scheme);
    if (err != nil) {
        return fmt.Errorf("%q is not a valid scheme: %v"u8, scheme, err);
    }
    var (_, ok) = sr.factories[normalized, ꟷ]; if (ok) {
        return fmt.Errorf("sink factory already registered for scheme %q"u8, normalized);
    }
    sr.factories[normalized] = factory;
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡsr.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static partial (Sink, error) newSink⁔(/*this*/ ж<sinkRegistry> Ꮡsr, @string rawURL) {
    ref var sr = ref Ꮡsr.DerefOrNull();

    if (filepath.IsAbs(rawURL)) {
        return sr.newFileSinkFromPath(rawURL);
    }

    var (u, err) = url.Parse(rawURL);
    if (err != nil) {
        return (default, fmt.Errorf("can't parse %q as a URL: %v"u8, rawURL, err));
    }
    if (u.Scheme == ""u8) {
        u.Scheme = schemeFile;
    }

    sr.mu.Lock();
    var (factory, ok) = sr.factories[u.Scheme, ꟷ];
    sr.mu.Unlock();
    if (!ok) {
        return (default, new errSinkNotFoundжerror(Ꮡ(new errSinkNotFound(u.Scheme))));
    }
    return factory(u);
}

public static error RegisterSink(@string scheme, Func<ж<url.URL>, (Sink, error)> factory) {
    return _sinkRegistry.RegisterSink(scheme, factory);
}

internal static (Sink, error) newFileSinkFromURL⁔(/*this*/ ref sinkRegistry sr, ж<url.URL> Ꮡu) {
    ref var u = ref Ꮡu.DerefOrNull();

    if (u.User != nil) {
        return (default, fmt.Errorf("user and password not allowed with file URLs: got %v"u8, Ꮡu.OrTypedNil()));
    }
    if (u.Fragment != ""u8) {
        return (default, fmt.Errorf("fragments not allowed with file URLs: got %v"u8, Ꮡu.OrTypedNil()));
    }
    if (u.RawQuery != ""u8) {
        return (default, fmt.Errorf("query parameters not allowed with file URLs: got %v"u8, Ꮡu.OrTypedNil()));
    }
    if (u.Port() != ""u8) {
        return (default, fmt.Errorf("ports not allowed with file URLs: got %v"u8, Ꮡu.OrTypedNil()));
    }
    @string hn = u.Hostname(); if (hn != ""u8 && hn != "localhost"u8) {
        return (default, fmt.Errorf("file URLs must leave host empty or use localhost: got %v"u8, Ꮡu.OrTypedNil()));
    }

    return sr.newFileSinkFromPath(u.Path);
}

internal static (Sink, error) newFileSinkFromPath⁔(/*this*/ ref sinkRegistry sr, @string path) {
    switch (ᐧ) {
    case {} when path == "stdout"u8: {
        return (new nopCloserSink(new os_FileжWriteSyncer(os.Stdout)), default);
    }
    case {} when path == "stderr"u8: {
        return (new nopCloserSink(new os_FileжWriteSyncer(os.Stderr)), default);
    }}

    var (ᴛ1, ᴛ2) = sr.openFile(path, (nint)((nint)(nint)(os.O_WRONLY | os.O_APPEND) | os.O_CREATE), 438);
    return (new os_FileжSink(ᴛ1), ᴛ2);
}

internal static (@string, error) normalizeScheme(@string s) {
    s = strings.ToLower(s);
    var first = s[0]; if ('a' > first || 'z' < first) {
        return ("", errors.New("must start with a letter"));
    }
    for (nint i = 1; i < len(s); i++) {
        var c = s[i];
        switch (ᐧ) {
        case {} when (byte)'a' <= c && c <= (byte)'z': {
            continue;
            break;
        }
        case {} when (byte)'0' <= c && c <= (byte)'9': {
            continue;
            break;
        }
        case {} when c == (byte)'.' || c == (byte)'+' || c == (byte)'-': {
            continue;
            break;
        }}

        return ("", fmt.Errorf("may not contain %q"u8, c));
    }
    return (s, default);
}

} // end zap_package
