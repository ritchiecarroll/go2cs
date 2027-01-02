namespace go;

using fmt = fmt_package;
using ꓸꓸꓸsizer = variadic<main_package.sizer>;

partial class main_package {

partial interface sizer {
    nint size();
}

partial interface grower {
    void grow(nint by);
}

public partial struct @file {
    internal nint n;
}

internal static nint size(this @file f) { return f.n; }

internal static void grow(this ref @file f, nint by) { f.n += by; }

partial struct folder {
    /*embed*/ internal @file @file;
    internal @string name;
}

public partial struct @required<T> {
    internal slice<T> items;
}

internal static nint size<T>(this @required<T> r) { return len(r.items); }

partial struct @scoped /*num:int16*/;
partial struct width /*num:uint32*/;

internal static nint size(this @scoped s) { return (nint)s * 2; }

internal static @scoped toScoped(width w) { return (@scoped)(int16)w; }

internal static width toWidth(@scoped s) { return (width)(uint32)s; }

partial struct Width /*num:uint32*/;

internal static @scoped scopedOf(Width w) { return (@scoped)(int16)w; }

partial struct table {
    internal array<@file> cells = new(3);
}

partial struct File /*@file*/;
partial struct Part /*File*/;
partial struct Strings /*@required<@string>*/;
partial struct wrapped<T> /*@required<T>*/;
partial struct Files /*[]@file*/;

partial struct cabinet {
    /*embed*/ public File File;
    internal Part spare;
}

internal static partial nint total(params ꓸꓸꓸsizer itemsʗp) {
    var items = itemsʗp.sslice();

    nint sum = 0;
    foreach (var (_, item) in range(items)) {
        sum += item.size();
    }
    return sum;
}

internal static partial void main() {
    ref var f = ref heap<@file>(new @file(n: 2), out var Ꮡf);
    grower g = new fileжgrower(Ꮡf);
    g.grow(3);
    fmt.Println("file:", f.size(), f.n);

    var d = new folder(@file: new @file(n: 7), name: "docs");
    d.@file.grow(1);
    var evalᴛ1 = d.size();
    fmt.Println("folder:", d.name, evalᴛ1);

    var r = new @required<@string>(items: ["a", "b", "c"]);
    fmt.Println("required:", r.size());

    var s = toScoped((width)21);
    fmt.Println("scoped:", s, s.size(), toWidth((@scoped)(s + 1)));
    fmt.Println("Width:", scopedOf((Width)5), scopedOf((Width)5).size());

    var t = new table(cells: array<@file>([new(n: 1), new(n: 2), new(n: 3)]));
    var u = t.ΔClone();
    u.cells[0].n = 10;
    fmt.Println("table:", t.cells[0].n, u.cells[0].n);

    fmt.Println("total:", total(f, d, r, s, t.cells[2]));

    ref var c = ref heap<cabinet>(new cabinet(File: new File(new @file(n: 40)), spare: new Part(new @file(n: 1))), out var Ꮡc);
    c.n++;
    var p = Ꮡc.ᏑFile.of(File.Ꮡn);
    p.Value++;
    c.spare.n = c.n * 2;
    var evalᴛ2 = ((@file)c.File).size();
    fmt.Println("File:", c.File.n, c.spare.n, evalᴛ2, ((File)c.spare).n);

    var ss = new Strings(new @required<@string>(items: ["x"]));
    ss.items = append(ss.items, (@string)"y");
    var w = new wrapped<nint>(new @required<nint>(items: [7, 8, 9]));
    w.items[0]--;
    fmt.Println("over an instantiation:", len(ss.items), ((@required<@string>)ss).size(), w.items);

    var fs = new Files(new @file[]{new(n: 1), new(n: 2)}.slice());
    fs[1].n = 20;
    fmt.Println("Files:", fs[1].size(), len(fs));

    patterns();
}

} // end main_package
