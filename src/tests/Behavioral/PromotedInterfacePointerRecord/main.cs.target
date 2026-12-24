namespace go;

using tar = archive.tar_package;
using fmt = fmt_package;
using fs = io.fs_package;
using time = time_package;
using infoalias = PromotedInterfacePointerRecord.infoalias_package;
using PromotedInterfacePointerRecord;
using archive;
using io;

partial class main_package {

internal static tar.FileInfoNames _ᴛ1ʗ = new nosysFileInfoжFileInfoNames(((ж<nosysFileInfo>)nil));

partial struct nosysFileInfo {
    /*embed*/ public infoaliasꓸFileInfo FileInfo;
}

internal static (@string, error) Uname(this nosysFileInfo fi) { return ("", default); }

internal static (@string, error) Gname(this nosysFileInfo fi) { return ("", default); }

internal static any Sys(this nosysFileInfo fi) { return default; }

partial struct fakeInfo {
}

internal static @string Name(this fakeInfo _) { return "f.txt"; }
internal static int64 Size(this fakeInfo _) { return 3; }
internal static fs.FileMode Mode(this fakeInfo _) { return 420; }
internal static time.Time ModTime(this fakeInfo _) { return time.Unix(0, 0).UTC(); }
internal static bool IsDir(this fakeInfo _) { return false; }
// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object fakeSysˢ = (@string)"fake sys"u8;

internal static any Sys(this fakeInfo _) { return fakeSysˢ; }

partial struct renamedInfo {
    /*embed*/ public infoaliasꓸFileInfo FileInfo;
    internal nint asked;
}

// Go method set entry for the promoted 'FileInfo.IsDir()' - provided ONLY by the embedded
// interface field in *renamedInfo's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static bool IsDir(this renamedInfo recvᴛ) => recvᴛ.FileInfo.IsDir();

// Go method set entry for the promoted 'FileInfo.ModTime()' - provided ONLY by the embedded
// interface field in *renamedInfo's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static time.Time ModTime(this renamedInfo recvᴛ) => recvᴛ.FileInfo.ModTime();

// Go method set entry for the promoted 'FileInfo.Mode()' - provided ONLY by the embedded
// interface field in *renamedInfo's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static fs.FileMode Mode(this renamedInfo recvᴛ) => recvᴛ.FileInfo.Mode();

// Go method set entry for the promoted 'FileInfo.Size()' - provided ONLY by the embedded
// interface field in *renamedInfo's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static int64 Size(this renamedInfo recvᴛ) => recvᴛ.FileInfo.Size();

// Go method set entry for the promoted 'FileInfo.Sys()' - provided ONLY by the embedded
// interface field in *renamedInfo's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static any Sys(this renamedInfo recvᴛ) => recvᴛ.FileInfo.Sys();

internal static partial @string Name(this ref renamedInfo r) {
    r.asked++;
    return "renamed "u8 + r.FileInfo.Name();
}

internal static fs.FileInfo _ᴛ2ʗ = new renamedInfoжFileInfo(Ꮡ(new renamedInfo()));

internal static partial @string nameOf(fs.FileInfo fi) { return fi.Name(); }

internal static partial void main() {
    fs.FileInfo fi = new nosysFileInfo(new fakeInfo());
    fmt.Println(fi.Name(), fi.Size(), fi.Mode(), fi.IsDir(), fi.Sys() == nil);

    var (h, err) = tar.FileInfoHeader(fi, "");
    fmt.Println(h.Name, h.Size, h.Uname == ""u8, err);

    var r = Ꮡ(new renamedInfo(FileInfo: fi));
    fmt.Println(nameOf(new renamedInfoжFileInfo(r)), (~r).FileInfo.Size(), r.asked);
}

} // end main_package
