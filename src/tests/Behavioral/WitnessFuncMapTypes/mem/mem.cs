namespace go.WitnessFuncMapTypes;

using fmt = fmt_package;
using io = io_package;
using fs = go.io.fs_package;
using os = os_package;
using strings = strings_package;
using time = time_package;
using @unsafe = unsafe_package;
using alt = go.WitnessFuncMapTypes.alt_package;
using geom = go.WitnessFuncMapTypes.geom_package;
using store = go.WitnessFuncMapTypes.store_package;
using go.WitnessFuncMapTypes;
using go.io;
using ꓸꓸꓸstring = variadic<@string>;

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
    return [GoFunc("(*Mem).Open.func1")] () => (Ꮡm.reader(), default);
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

internal static partial ж<store.Info> Nest⁔(/*this*/ ref Mem m, Func<Func<store.Info, slice<store.Info>>, map<@string, fs.FileMode>, slice<fs.FileMode>, Func<store.Info>> fn) {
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

partial struct Plane {
    public geomꓸPoint Point;
}

internal static nint Area⁔(/*this*/ Plane p) { return p.Point.X * p.Point.Y; }

internal static geomꓸPoint At⁔(/*this*/ Plane p) { return p.Point; }

internal static altꓸSpot Move⁔(/*this*/ Plane p, geomꓸPoint by) {
    return new geomꓸPoint(X: p.Point.X + by.X, Y: p.Point.Y + by.Y);
}

internal static altꓸSame Turn⁔(/*this*/ Plane p, altꓸSame q) { return alt.Swap(q); }

internal static void Grow⁔(/*this*/ Plane p, ж<geomꓸPoint> Ꮡq) {
    ref var q = ref Ꮡq.DerefOrNull();

    (q.X, q.Y) = (q.X + 1, q.Y + 2);
}

internal static map<@string, slice<geomꓸPoint>> Corners⁔(/*this*/ Plane p) {
    return new map<@string, slice<geomꓸPoint>>{["all"] = [new(X: 0, Y: 0), p.Point]};
}

internal static partial nint Each⁔(/*this*/ Plane p, Func<geomꓸPoint, geomꓸShape, bool> fn) {
    if (fn == nil || fn(p.Point, p)) {
        return 1;
    }

    return 0;
}

internal static geomꓸShape Shape⁔(/*this*/ Plane p) { return p; }

internal static geomꓸPath Path⁔(/*this*/ Plane p) { return [new(Step: p.Point.X), new(Step: 7)]; }

internal static geomꓸMark Mark⁔(/*this*/ Plane p, params ꓸꓸꓸstring namesʗp) {
    var names = namesʗp.slice();

    return new geomꓸMark(Tag: strings.Join(names, "+"));
}

partial struct Moving {
    /*embed*/ public Plane Plane;
}

internal static altꓸSpot Move⁔(/*this*/ ref Moving m, geomꓸPoint by) {
    m.Point.X += by.X;
    m.Point.Y += by.Y;
    return m.Point;
}

} // end mem_package
