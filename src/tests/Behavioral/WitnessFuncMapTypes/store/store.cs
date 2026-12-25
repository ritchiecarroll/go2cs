namespace go.WitnessFuncMapTypes;

using io = io_package;
using fs = go.io.fs_package;
using os = os_package;
using time = time_package;
using @unsafe = unsafe_package;
using alt = go.WitnessFuncMapTypes.alt_package;
using geom = go.WitnessFuncMapTypes.geom_package;
using go.WitnessFuncMapTypes;
using go.io;
using ꓸꓸꓸstring = variadic<@string>;

partial class store_package {

partial struct Info {
    public nint N;
}

public delegate error LoadFunc(io.Reader rd);

partial interface Backend {
    @string Name();
    error Save(io.Reader rd);
    error Load(nint offset, Func<io.Reader, error> fn);
    error LoadNamed(LoadFunc fn);
    error List(Func<Info, error> fn);
    Func<(io.Reader, error)> Open();
    map<@string, io.Reader> Parts();
    slice<Func<io.Reader, time.Duration, (int64, error)>> Hooks();
    nint Each(Funcꓸꓸꓸ<io.Reader, nint> fn);
    map<@string, Func<io.Reader, error>> Handlers();
    nint Visit(Func<map<@string, io.Reader>, map<time.Duration, nint>, nint> fn);
    @string Files(Func<fs.File, io.Reader, fs.FileMode, @string> fn);
    bool Stat(Func<@string, fs.FileInfo, bool> fn);
    int64 Size(fs.FileInfo info);
    int32 Peek(@unsafe.Pointer p, Funcꓸꓸꓸ<@unsafe.Pointer, map<@string, @unsafe.Pointer>> fn);
    ж<Info> Nest(Func<Func<Info, slice<Info>>, map<@string, fs.FileMode>, slice<fs.FileMode>, Func<Info>> fn);
}

partial interface Codec<E> {
    (E, error) Decode(Func<E, io.Reader, (E, error)> fn);
    map<@string, Func<slice<E>, io.Writer, E>> All();
}

partial interface Surface {
    geomꓸPoint At();
    altꓸSpot Move(geomꓸPoint by);
    altꓸSame Turn(altꓸSame p);
    void Grow(ж<geomꓸPoint> p);
    map<@string, slice<geomꓸPoint>> Corners();
    nint Each(Func<geomꓸPoint, geomꓸShape, bool> fn);
    geomꓸShape Shape();
    geomꓸPath Path();
    geomꓸMark Mark(params ꓸꓸꓸstring namesʗp);
}

} // end store_package
