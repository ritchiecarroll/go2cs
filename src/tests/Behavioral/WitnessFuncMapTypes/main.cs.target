namespace go;

using context = context_package;
using errors = errors_package;
using fmt = fmt_package;
using Δio = io_package;
using fs = go.io.fs_package;
using os = os_package;
using strings = strings_package;
using time = time_package;
using @unsafe = unsafe_package;
using geom = WitnessFuncMapTypes.geom_package;
using loc = WitnessFuncMapTypes.loc_package;
using mem = WitnessFuncMapTypes.mem_package;
using store = WitnessFuncMapTypes.store_package;
using System.Runtime.CompilerServices;
using WitnessFuncMapTypes;
using go.io;
using ꓸꓸꓸioꓸReader = variadic<io_package.Reader>;
using ꓸꓸꓸunsafeꓸPointer = variadic<unsafe_package.Pointer>;

partial class main_package {

partial interface Repository {
    @string Name();
    error WithTx(context.Context ctx, Func<context.Context, error> fn);
    map<@string, Func<context.Context, error>> Steps();
}

partial struct Service<R, RΔRepository>
    where RΔRepository : struct, RepositoryΔshape<R>
{
    internal R repo;
}

public static partial error Run<R, RΔRepository>(this ж<Service<R, RΔRepository>> Ꮡs, context.Context ctx)
    where RΔRepository : struct, RepositoryΔshape<R>
{
    ref var s = ref Ꮡs.DerefOrNull();

    return RΔRepository.WithTx(s.repo, ctx, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*Service[...]).Run.func1")] (context.Context ctxΔ1) => {
        fmt.Println("in", RΔRepository.Name(Ꮡs.Value.repo), len(RΔRepository.Steps(Ꮡs.Value.repo)), ctxΔ1.Err());
        return ctxΔ1.Err();
    });
}

partial struct memory {
    internal nint calls;
}

internal static @string Name(this ref memory m) { return fmt.Sprint("memory ", m.calls); }

internal static partial error WithTx(this ref memory m, context.Context ctx, Func<context.Context, error> fn) {
    m.calls++;
    return fn(ctx);
}

internal static map<@string, Func<context.Context, error>> Steps(this ref memory m) {
    return new map<@string, Func<context.Context, error>>{["one"] = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*memory).Steps.func1")] (context.Context ctx) => ctx.Err()};
}

internal static error show(Δio.Reader rd) {
    var (b, err) = Δio.ReadAll(rd);
    fmt.Printf("%q\n"u8, b);
    return err;
}

internal static partial void backend() {
    var f = loc.New<ж<mem.Mem>, loc.storeꓸBackendΔshapeDyn<ж<mem.Mem>>>([GoFunc("backend.func1")] (ж<mem.Mem>, error) () => (Ꮡ(new mem.Mem(Text: "hello")), default));
    fmt.Println(f.Describe());

    var (b, err) = f.Create();
    fmt.Println(b.Name(), err);
    fmt.Println(b.Load(1, show));
    fmt.Println(b.Save(new strings_ReaderжReader(strings.NewReader("other"))), b.Name());
    fmt.Println(b.LoadNamed(new store.LoadFunc(show)));
    fmt.Println(b.List([GoFunc("backend.func2")] (store.Info info) => fmt.Errorf("info %d"u8, info.N)));

    (var rd, err) = b.Open()();
    fmt.Println(show(rd), err);

    var parts = b.Parts();
    fmt.Println(show(parts["head"]), show(parts["tail"]));
    var (ᴛ1, ᴛ2) = b.Hooks()[0](new strings_ReaderжReader(strings.NewReader("abc")), (time.Duration)(4000000000L));
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(b.Each([GoFunc("backend.func3")] (params ꓸꓸꓸioꓸReader rdsʗp) => {
        var rds = rdsʗp.sslice();
        return len(rds);
    }));
    fmt.Println(b.Handlers()["save"](new strings_ReaderжReader(strings.NewReader("handled"))), b.Name());
    fmt.Println(b.Visit([GoFunc("backend.func4")] (map<@string, Δio.Reader> partsΔ1, map<time.Duration, nint> sizes) => len(partsΔ1) + sizes[time.Second]));
    fmt.Println(b.Files([GoFunc("backend.func5")] (fs.File fΔ1, Δio.Reader rdΔ1, fs.FileMode mode) => fmt.Sprint(fΔ1 == nil, show(rdΔ1), " ", mode)));
    fmt.Println(b.Stat([GoFunc("backend.func6")] (@string name, fs.FileInfo info) => name == "handled"u8 && info == nil));

    fmt.Println(b.Size(default));

    ref var n = ref heap<int32>((int32)30, out var Ꮡn);
    fmt.Println(b.Peek(@unsafe.Pointer.FromPinnedBox(Ꮡn), [GoFunc("backend.func7")] (params ꓸꓸꓸunsafeꓸPointer psʗp) => {
        var ps = psʗp.sslice();
        return new map<@string, @unsafe.Pointer>{["last"] = ps[len(ps) - 1]};
    }));
    fmt.Println(b.Nest([GoFunc("backend.func8")] (Func<store.Info, slice<store.Info>> next, map<@string, fs.FileMode> modes, slice<fs.FileMode> all) => {
        fmt.Println(modes["handled"], all);
        var allʗ1 = all;
        return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("backend.func8.1")] () => next(new store.Info(N: len(allʗ1)))[1];
    }).Value);

    fmt.Println(loc.New<ж<mem.Mem>, loc.storeꓸBackendΔshapeDyn<ж<mem.Mem>>>([GoFunc("backend.func9")] (ж<mem.Mem>, error) () => (default, errors.New("no store"))).Describe());
}

internal static partial void codec() {
    var r = Ꮡ(new loc.Reader<nint, ж<mem.Ints>, loc.storeꓸCodecΔshapeDyn<ж<mem.Ints>, nint>>(Codec: Ꮡ(new mem.Ints(Base: 5))));
    fmt.Println(r.Names(), r.Held().All()["sum"](slice<nint>([1, 2]), new os.FileжWriter(os.Stdout)));
    var (ᴛ3, ᴛ4) = r.Held().Decode([GoFunc("codec.func1")] (nint e, Δio.Reader rd) => {
        ref var n = ref heap<nint>(0, out var Ꮡn);
        var (_, err) = fmt.Fscan(rd, Ꮡn);
        return (e + n, err);
    });
    fmt.Println(ᴛ3, ᴛ4);
}

internal static void surface() {
    ref var plane = ref heap<mem.Plane>(new mem.Plane(Point: new geomꓸPoint(X: 2, Y: 3)), out var Ꮡplane);
    var moving = Ꮡ(new mem.Moving(Plane: plane));
    var (ᴛ5, ᴛ6) = new loc.Held<mem.Plane, loc.storeꓸSurfaceΔshapeDyn<mem.Plane>>(Surface: plane).Walk();
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = new loc.Held<ж<mem.Moving>, loc.storeꓸSurfaceΔshapeDyn<ж<mem.Moving>>>(Surface: moving).Walk();
    fmt.Println(ᴛ7, ᴛ8);
    var (ᴛ9, ᴛ10) = new loc.Held<store.Surface, loc.storeꓸSurfaceΔshapeOf<store.Surface>>(Surface: new mem_MovingжSurface(moving)).Walk();
    fmt.Println(ᴛ9, ᴛ10);
    fmt.Println(plane.Point, moving.Point);
}

internal static partial void main() {
    backend();
    codec();
    surface();

    var s = Ꮡ(new Service<ж<memory>, memoryжRepositoryΔshape>(repo: Ꮡ(new memory())));
    var (ctx, cancel) = context.WithCancel(context.Background());
    fmt.Println(s.Run(ctx));
    cancel();
    fmt.Println(s.Run(ctx));
}

} // end main_package
