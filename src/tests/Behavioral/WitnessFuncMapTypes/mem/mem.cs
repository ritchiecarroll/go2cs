namespace go.WitnessFuncMapTypes;

using fmt = fmt_package;
using io = io_package;
using fs = go.io.fs_package;
using os = os_package;
using strings = strings_package;
using time = time_package;
using @unsafe = unsafe_package;
using store = go.WitnessFuncMapTypes.store_package;
using go.WitnessFuncMapTypes;
using go.io;

partial class mem_package {

partial struct Mem {
    public @string Text;
}

internal static io.Reader reader⁔(/*this*/ ref Mem m) { return new strings_ReaderжReader(strings.NewReader(m.Text)); }

internal static @string Name⁔(/*this*/ ref Mem m) { return "mem "u8 + m.Text; }

internal static error Save⁔(/*this*/ ref Mem m, io.Reader rd) {
    var (b, err) = io.ReadAll(rd);
    m.Text = (@string)b;
    return err;
}

internal static partial error Load⁔(/*this*/ ref Mem m, nint offset, Func<io.Reader, error> fn) {
    return fn(new strings_ReaderжReader(strings.NewReader(m.Text.slice(offset))));
}

internal static partial error LoadNamed⁔(/*this*/ ref Mem m, store.LoadFunc fn) { return fn(m.reader()); }

internal static partial error List⁔(/*this*/ ref Mem m, Func<store.Info, error> fn) { return fn(new store.Info(N: len(m.Text))); }

internal static Func<(io.Reader, error)> Open⁔(/*this*/ ж<Mem> Ꮡm) {
    return [GoFunc("(*Mem).Open.func1")] () => (Ꮡm.Value.reader(), default);
}

internal static map<@string, io.Reader> Parts⁔(/*this*/ ref Mem m) {
    return new map<@string, io.Reader>{["head"] = new strings_ReaderжReader(strings.NewReader(m.Text[..1])), ["tail"] = new strings_ReaderжReader(strings.NewReader(m.Text[1..]))};
}

internal static slice<Func<io.Reader, time.Duration, (int64, error)>> Hooks⁔(/*this*/ ref Mem m) {
    return new Func<io.Reader, time.Duration, (int64, error)>[]{
        [GoFunc("(*Mem).Hooks.func1")] (io.Reader rd, time.Duration d) => {
            var (n, err) = io.Copy(io.Discard, rd);
            return (n + (int64)(d / time.Second), err);
        }
    }.slice();
}

internal static partial nint Each⁔(/*this*/ ref Mem m, Funcꓸꓸꓸ<io.Reader, nint> fn) { return fn(m.reader(), m.reader()); }

internal static map<@string, Func<io.Reader, error>> Handlers⁔(/*this*/ ж<Mem> Ꮡm) {
    return new map<@string, Func<io.Reader, error>>{["save"] = Ꮡm.Save};
}

internal static partial nint Visit⁔(/*this*/ ref Mem m, Func<map<@string, io.Reader>, map<time.Duration, nint>, nint> fn) {
    return fn(m.Parts(), new map<time.Duration, nint>{[time.Second] = len(m.Text)});
}

internal static partial @string Files⁔(/*this*/ ref Mem m, Func<fs.File, io.Reader, fs.FileMode, @string> fn) {
    return fn(default, m.reader(), 420);
}

internal static partial bool Stat⁔(/*this*/ ref Mem m, Func<@string, fs.FileInfo, bool> fn) { return fn(m.Text, default); }

internal static partial int64 Size⁔(/*this*/ ref Mem m, fs.FileInfo info) {
    if (info == nil) {
        return (int64)len(m.Text);
    }

    return info.Size();
}

internal static partial int32 Peek⁔(/*this*/ ref Mem m, @unsafe.Pointer p, Funcꓸꓸꓸ<@unsafe.Pointer, map<@string, @unsafe.Pointer>> fn) {
    ref var n = ref heap<int32>((int32)len(m.Text), out var Ꮡn);
    var evalᴛ1 = fn(p, @unsafe.Pointer.FromPinnedBox(Ꮡn));
    return ~@unsafe.Pointer.To<int32>(p) + ~@unsafe.Pointer.To<int32>(evalᴛ1["last"]);
}

internal static ж<store.Info> Nest⁔(/*this*/ ref Mem m, Func<Func<store.Info, slice<store.Info>>, map<@string, fs.FileMode>, slice<fs.FileMode>, Func<store.Info>> fn) {
    var twice = [GoFunc("(*Mem).Nest.func1")] (store.Info i) => slice<store.Info>([i, new(N: 2 * i.N)]);
    ref var info = ref heap<store.Info>(fn(twice, new map<@string, fs.FileMode>{[m.Text] = 384}, [493, fs.ModeDir])(), out var Ꮡinfo);
    return Ꮡinfo;
}

partial struct Ints {
    public nint Base;
}

internal static partial (nint, error) Decode⁔(/*this*/ ref Ints c, Func<nint, io.Reader, (nint, error)> fn) {
    var evalᴛ1 = strings.NewReader("12");
    return fn(c.Base, new strings_ReaderжReader(evalᴛ1));
}

internal static map<@string, Func<slice<nint>, io.Writer, nint>> All⁔(/*this*/ ж<Ints> Ꮡc) {
    return new map<@string, Func<slice<nint>, io.Writer, nint>>{["sum"] = [GoFunc("(*Ints).All.func1")] (slice<nint> v, io.Writer w) => {
        nint n = Ꮡc.Value.Base;

        foreach (var (_, x) in range(v)) {
            n += x;
        }

        fmt.Fprintln(w, "sum", n);
        return n;
    }
    };
}

} // end mem_package
