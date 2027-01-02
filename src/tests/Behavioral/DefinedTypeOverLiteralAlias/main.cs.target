global using SA = go.slice<go.io.fs_package.FileMode>;
global using AR = go.array<go.io.fs_package.FileMode>;
global using MA = go.map<go.@string, go.io.fs_package.FileMode>;
global using CH = go.channel<go.io.fs_package.FileMode>;
global using FA = System.Func<go.io.fs_package.FileMode, bool>;
global using PA = go.ж<go.io.fs_package.FileMode>;
global using STA = go.main_package.STAᴛ1;
global using IA = go.DefinedTypeOverLiteralAlias.lib_package.IAᴛ1;
global using EIA = go.main_package.EIAᴛ1;
global using EA = object;
global using AA = go.slice<go.io.fs_package.FileMode>;
global using NA = go.array<nint>;
global using DE = object;
global using XE = object;
global using LI = go.DefinedTypeOverLiteralAlias.lib_package.IAᴛ1;

namespace go;

using fmt = fmt_package;
using fs = io.fs_package;
using lib = DefinedTypeOverLiteralAlias.lib_package;
using DefinedTypeOverLiteralAlias;
using io;

partial class main_package {

partial struct STAᴛ1 /*dyn*/ {
    public fs.FileMode M;
}

partial interface EIAᴛ1 /*dyn*/ :
    fs.DirEntry
{
}

public static UntypedInt N => 3;

partial struct DS /*[]global::go.io.fs_package.FileMode*/;
partial struct DAR /*[2]global::go.io.fs_package.FileMode*/;
partial struct DM /*map[@string, fs.FileMode]*/;
partial struct DCH /*chan fs.FileMode*/;
public delegate bool DF(fs.FileMode _);
partial struct DP /*ж<global::go.io.fs_package.FileMode>*/;
partial struct DST {
    public fs.FileMode M;
}
partial interface DI {
    bool IsDir();
}

partial struct DAA /*[]global::go.io.fs_package.FileMode*/;
/* [N]nint */
partial struct DNA /*[3]nint*/;

partial struct XS /*[]global::go.io.fs_package.FileMode*/;
partial struct XAR /*[2]global::go.io.fs_package.FileMode*/;
partial struct XM /*map[@string, fs.FileMode]*/;
partial struct XCH /*chan fs.FileMode*/;
public delegate bool XF(fs.FileMode _);
partial struct XP /*ж<fs.FileMode>*/;
partial struct XST {
    public fs.FileMode M;
}
partial interface XI {
    bool IsDir();
}

partial struct LS /*[]global::go.io.fs_package.FileMode*/;
partial struct LAR /*[2]global::go.io.fs_package.FileMode*/;
partial struct LM /*map[@string, fs.FileMode]*/;
partial struct LCH /*chan fs.FileMode*/;
partial struct LP /*ж<global::go.io.fs_package.FileMode>*/;

partial struct dirent /*@string*/;

internal static @string Name(this dirent d) { return (@string)d; }
internal static bool IsDir(this dirent d) { return true; }
internal static fs.FileMode Type(this dirent d) { return fs.ModeDir; }
internal static (fs.FileInfo, error) Info(this dirent d) { return (default, default); }

internal static nint /*n*/ dirs(this DS d) {
    nint n = default;

    foreach (var (_, m) in range<fs.FileMode>(d)) {
        if (m.IsDir()) {
            n++;
        }
    }
    return n;
}

internal static fs.FileMode take(this DCH d) { return ᐸꟷ<fs.FileMode>(d); }

internal static fs.FileMode last(this LS d) { return d[len(d) - 1]; }

internal static partial void main() {
    var (ds, xs) = (new DS(new fs.FileMode[]{fs.ModeDir, 420}.slice()), new XS(new fs.FileMode[]{fs.ModeDir, 420}.slice()));
    var evalᴛ1 = len(ds);
    var evalᴛ2 = ds.dirs();
    fmt.Println("slice:", evalᴛ1, ds[1], evalᴛ2, len((SA)ds), "|", len(xs), xs[1]);

    var (dar, xar) = (new DAR(new fs.FileMode[]{fs.ModeDir, fs.ModePerm}.array()), new XAR(new fs.FileMode[]{fs.ModeDir, fs.ModePerm}.array()));
    dar[0] = 384;
    xar[0] = 384;
    fmt.Println("array:", len(dar), dar[0], dar[1], "|", len(xar), xar[0], xar[1]);

    var (dm, xm) = (new DM(new map<@string, fs.FileMode>{["d"] = fs.ModeDir}), new XM(new map<@string, fs.FileMode>{["d"] = fs.ModeDir}));
    dm["f"] = 420;
    xm["f"] = 420;
    var evalᴛ3 = len(dm);
    var evalᴛ4 = dm["d"].IsDir();
    var evalᴛ5 = len(xm);
    var evalᴛ6 = xm["d"].IsDir();
    fmt.Println("map:", evalᴛ3, evalᴛ4, dm["f"], "|", evalᴛ5, evalᴛ6, xm["f"]);

    var (dch, xch) = (new DCH(2), new XCH(2));
    dch.ᐸꟷ(fs.ModeSymlink);
    dch.ᐸꟷ(fs.ModeDir);
    xch.ᐸꟷ(fs.ModeSymlink);
    fmt.Println("chan:", len(dch), cap(dch), dch.take().Type() == fs.ModeSymlink, (ᐸꟷ<fs.FileMode>(dch)).IsDir(), "|", (ᐸꟷ<fs.FileMode>(xch)).Type() == fs.ModeSymlink);

    var (df, xf) = (new DF([GoFunc("main.func1")] (fs.FileMode m) => m.IsDir()), new XF([GoFunc("main.func2")] (fs.FileMode m) => m.IsDir()));
    fmt.Println("func:", df(fs.ModeDir), df(420), "|", xf(fs.ModeDir), xf(420));

    ref var m1 = ref heap<fs.FileMode>(out var Ꮡm1);
    m1 = (fs.FileMode)0;
    ref var m2 = ref heap<fs.FileMode>(out var Ꮡm2);
    m2 = (fs.FileMode)0;
    var (dp, xp) = (new DP(Ꮡm1), new XP(Ꮡm2));
    dp.Value = (fs.FileMode)(fs.ModeDir | 493);
    xp.Value = (fs.FileMode)(fs.ModeDir | 493);
    fmt.Println("pointer:", m1, dp.Value == m1, "|", m2, xp.Value == m2);

    var (dst, xst) = (new DST(M: fs.ModeDir), new XST(M: fs.ModeDir));
    dst.M |= (fs.FileMode)(448);
    xst.M |= (fs.FileMode)(448);
    fmt.Println("struct:", dst.M, "|", xst.M);

    DI di = new fs_FileModeᴠDI(((fs.FileMode)fs.ModeDir));
    XI xi = new fs_FileModeᴠXI(((fs.FileMode)fs.ModeDir));
    IA ia = new fs_FileModeᴠIAᴛ1(((fs.FileMode)fs.ModeDir));
    fmt.Println("interface:", di.IsDir(), "|", xi.IsDir(), "| alias:", ia.IsDir());

    any de = (nint)3;
    any xe = (nint)3;
    fmt.Println("empty interface:", de, "|", xe);

    var daa = (DAA)(slice<fs.FileMode>)(ds);
    DNA dna = default;
    dna[2] = 7;
    fmt.Println("alias of alias:", len(daa), daa[0].IsDir(), "constant length:", dna.Clone(), len(dna));

    var ls = new LS(new fs.FileMode[]{420, fs.ModeDir}.slice());
    var lar = new LAR(new fs.FileMode[]{fs.ModeDir, fs.ModePerm}.array());
    var lm = new LM(new map<@string, fs.FileMode>{["d"] = fs.ModeDir});
    var lch = new LCH(1);
    lch.ᐸꟷ(fs.ModeDir);
    ref var m3 = ref heap<fs.FileMode>((fs.FileMode)0, out var Ꮡm3);
    var lp = new LP(Ꮡm3);
    lp.Value = (fs.FileMode)(fs.ModeDir | 457);
    LI li = new fs_FileModeᴠIAᴛ1(((fs.FileMode)fs.ModeDir));
    var evalᴛ7 = len(ls);
    var evalᴛ8 = ls.last();
    var evalᴛ9 = evalᴛ8.IsDir();
    var evalᴛ10 = lm["d"].IsDir();
    var evalᴛ11 = ᐸꟷ<fs.FileMode>(lch);
    var evalᴛ12 = (evalᴛ11).IsDir();
    var evalᴛ13 = lp.Value == m3;
    var evalᴛ14 = li.IsDir();
    fmt.Println("another package's:", evalᴛ7, evalᴛ9, lar[1], evalᴛ10, evalᴛ12, m3, evalᴛ13, evalᴛ14);

    ref var m4 = ref heap<fs.FileMode>((fs.FileMode)0, out var Ꮡm4);
    var (rp, rei) = (new RP(Ꮡm4), ((REI)((dirent)(@string)"d")));
    rp.Value = 416;
    var evalᴛ15 = rp.Value == m4;
    var evalᴛ16 = rei.Name();
    var evalᴛ17 = rei.IsDir();
    var evalᴛ18 = rei.Type();
    var evalᴛ19 = evalᴛ18.IsDir();
    var evalᴛ20 = reboundLib();
    fmt.Println("another file's qualifier:", m4, evalᴛ15, evalᴛ16, evalᴛ17, evalᴛ19, evalᴛ20);
}

} // end main_package
