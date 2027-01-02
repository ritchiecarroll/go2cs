namespace go;

using fmt = fmt_package;
using Δio = io_package;
using os = os_package;
using strings = strings_package;
using lib = MethodsWithUnnamedTypes.lib_package;
using MethodsWithUnnamedTypes;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct Box<T, TΔBackend>
    where TΔBackend : struct, libꓸBackendΔshape<T>
{
    public T V;
}

public static partial void Run<T, TΔBackend>(this Box<T, TΔBackend> b)
    where TΔBackend : struct, libꓸBackendΔshape<T>
{
    b = b.ΔClone();

    var bʗ1 = b;
    nint n = TΔBackend.Each(b.V, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Box[...].Run.func1")] (MethodsWithUnnamedTypes.lib_package.Each_f s) => {
        var err = s.F(new os.FileжWriter(os.Stdout)); if (err != nil || s.W != nil) {
            return -1;
        }
        return len(TΔBackend.Name(bʗ1.V));
    });
    var (rows, m) = TΔBackend.Rows(b.V, 3);
    rows = append(rows, new MethodsWithUnnamedTypes.lib_package.Backend_r(9));
    var g = TΔBackend.Grow(b.V, new lib.List(new nint[]{1, 2}.slice()));
    var evalᴛ1 = TΔBackend.Add(b.V, new MethodsWithUnnamedTypes.lib_package.Backend_m(1), new MethodsWithUnnamedTypes.lib_package.Backend_m(2), m["k"].Value);
    var evalᴛ2 = g.Len();
    var evalᴛ3 = g.Cap();
    var evalᴛ4 = TΔBackend.Nest(b.V, new lib_ListᴠBackend_xᴛ1(new lib.List(new nint[]{}.slice())));
    fmt.Println(n, rows, (~m["k"]).K, evalᴛ1, evalᴛ2, evalᴛ3, evalᴛ4);
}

internal static partial void through(lib.Backend b) {
    fmt.Println(b.Each([MethodImpl(MethodImplOptions.NoInlining), GoFunc("through.func1")] (MethodsWithUnnamedTypes.lib_package.Each_f s) => {
        s.W = new os.FileжWriter(os.Stdout);
        if (s.F(s.W) != nil) {
            return -1;
        }
        return 1;
    }), b.Add(new MethodsWithUnnamedTypes.lib_package.Backend_m(4)));
}

public partial struct Local_s /*dyn*/ {
public nint A, B;
}

partial interface Local {
    MethodsWithUnnamedTypes.lib_package.Backend_x Take(MethodsWithUnnamedTypes.lib_package.Backend_x x, Local_s s);
}
partial struct own /*num:nint*/;

internal static partial MethodsWithUnnamedTypes.lib_package.Backend_x Take(this own o, MethodsWithUnnamedTypes.lib_package.Backend_x x, Local_s s) {
    return new lib_ListᴠBackend_x(new lib.List(x.Len() * (nint)o + s.A - s.B));
}

partial struct files {
    internal nint closed;
}
partial struct @file {
    internal ж<files> @in;
}

internal static error Close(this ref @file f) {
    f.@in.closed++;
    return default;
}

internal static partial error Walk(this ж<files> Ꮡf, Func<MethodsWithUnnamedTypes.lib_package.Walk_func_c, error> fn) {
    var err = fn(io_ReadCloserᴠWalk_func_c.ᐧFrom(Δio.NopCloser(new strings_ReaderжReader(strings.NewReader("x"))))); if (err != nil) {
        return err;
    }
    return fn(new fileжWalk_func_c(Ꮡ(new @file(Ꮡf))));
}

internal static partial void main() {
    var i = Ꮡ(new lib.Impl(N: "impl"));
    new Box<ж<lib.Impl>, libꓸImplжlibꓸBackendΔshape>(i).Run();
    through(new lib.ImplжBackend(i));
    var (rows, _) = i.Rows(1);
    var evalᴛ1 = i.Add(new MethodsWithUnnamedTypes.lib_package.Backend_m(5));
    var evalᴛ2 = i.Grow(new lib.List(new nint[]{1}.slice()));
    var evalᴛ3 = evalᴛ2.Cap();
    fmt.Println(rows[1].N, evalᴛ1, evalᴛ3);
    var t = lib.NewTable();
    t.P.ΔB["z"] = new MethodsWithUnnamedTypes.lib_package.NewTable_type(6);
    var ps = append(lib.Pairs(), new lib.Pair<MethodsWithUnnamedTypes.lib_package.NewTable_type, MethodsWithUnnamedTypes.lib_package.Backend_x>(ΔA: new MethodsWithUnnamedTypes.lib_package.NewTable_type(2), ΔB: new lib_ListᴠBackend_x(new lib.List(new nint[]{1}.slice()))));
    ps[0].ΔA = t.P.ΔA;
    var evalᴛ4 = t.P.First();
    var evalᴛ5 = ps[0].First();
    var evalᴛ6 = ps[0].ΔB.Len();
    var evalᴛ7 = ps[1].ΔB.Len();
    var evalᴛ8 = lib.Take(new lib.Pair<MethodsWithUnnamedTypes.lib_package.NewTable_type, nint>(ΔA: ps[1].ΔA, ΔB: 5));
    fmt.Println(evalᴛ4.X, t.P.ΔB["k"].X, t.P.ΔB["z"].X, evalᴛ5.X, ps[1].ΔA.X, evalᴛ6, evalᴛ7, evalᴛ8);
    Local l = ((own)2);
    fmt.Println(l.Take(new lib_ListᴠBackend_x(new lib.List(new nint[]{1, 2}.slice())), new Local_s(3, 1)).Len());
    var f = Ꮡ(new files());
    fmt.Println(lib.Walk(new filesжWalker(f)), f.closed);
}

} // end main_package
