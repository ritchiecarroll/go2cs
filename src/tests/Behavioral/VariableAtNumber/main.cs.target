namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

public partial struct point {
    public int32 X, Y;
}

internal static int32 sum(this point p) { return p.X + p.Y; }

internal static void move(this ref point p, int32 d) { p.X += d; }

partial struct Δrecord {
    public uint8 Flags;
    public point At;
    public uintptr Next;
    public float64 Size;
}

partial struct number /*num:int64*/;

partial struct named {
    public @string Name;
    public int32 Count;
}

internal static int32 load(uintptr p) { return @unsafe.Pointer.At<int32>(p); }

internal static void store(uintptr p, int32 v) { @unsafe.Pointer.At<int32>(p) = v; }

internal static int32 bump(uintptr p) {
    @unsafe.Pointer.At<int32>(p)++;
    @unsafe.Pointer.At<int32>(p) += 10;

    return @unsafe.Pointer.At<int32>(p);
}

internal static void show(params ꓸꓸꓸany valuesʗp) {
    var values = valuesʗp;

    fmt.Println(values.ꓸꓸꓸ);
}

internal static void fields(uintptr p) {
    @unsafe.Pointer.At<Δrecord>(p).Flags |= (uint8)(4);
    @unsafe.Pointer.At<Δrecord>(p).At.X = 7;
    @unsafe.Pointer.At<Δrecord>(p).At.Y = 8;
    @unsafe.Pointer.At<Δrecord>(p).Size = (float64)@unsafe.Pointer.At<Δrecord>(p).At.X / 2D;

    var evalᴛ1 = @unsafe.Pointer.At<Δrecord>(p).At.sum();
    fmt.Println(@unsafe.Pointer.At<Δrecord>(p).Flags, @unsafe.Pointer.At<Δrecord>(p).At, evalᴛ1, @unsafe.Pointer.At<Δrecord>(p).Size);
}

internal static int32 chain(uintptr p) {
    return @unsafe.Pointer.At<Δrecord>(@unsafe.Pointer.At<Δrecord>(p).Next).At.X;
}

internal static void copies(uintptr p) {
    var c = @unsafe.Pointer.At<point>(p);
    c.X = 100;
    fmt.Println(c, @unsafe.Pointer.At<point>(p));

    @unsafe.Pointer.At<point>(p) = c;
    c.Y = 200;
    fmt.Println(c, @unsafe.Pointer.At<point>(p));
}

internal static void methods(uintptr p) {
    (@unsafe.Pointer.To<point>((@unsafe.Pointer)p)).move(5);
    fmt.Println(@unsafe.Pointer.At<point>(p).sum(), @unsafe.Pointer.At<point>(p).sum());

    var y = @unsafe.Pointer.To<point>((@unsafe.Pointer)p).ᏑY;
    y.Value = -1;
    fmt.Println(@unsafe.Pointer.At<point>(p));
}

internal static void order(uintptr p) { GoFrame ᒐ = default; try {
    var evalᴛ1 = bump(p);
    show(@unsafe.Pointer.At<int32>(p), evalᴛ1, @unsafe.Pointer.At<int32>(p));

    defer(ᴛ1 => fmt.Println("deferred", ᴛ1), @unsafe.Pointer.At<int32>(p), ref ᒐ);
    store(p, 1);

    [GoFunc("order.func1")] int32 read() => @unsafe.Pointer.At<int32>(p);
    store(p, 2);
    fmt.Println(read());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void swap(uintptr p, uintptr q) {
    (@unsafe.Pointer.At<int32>(p), @unsafe.Pointer.At<int32>(q)) = (@unsafe.Pointer.At<int32>(q), @unsafe.Pointer.At<int32>(p));
}

internal static int32 /*total*/ sumOf(uintptr p, nint n) {
    int32 total = default;

    for (nint i = 0; i < n; i++) {
        total += @unsafe.Pointer.At<int32>(p + (uintptr)i * 4);
    }

    return total;
}

internal static int32 moved(@unsafe.Pointer p, uintptr off) {
    return ~@unsafe.Pointer.To<int32>(@unsafe.Add(p, off));
}

internal static void kinds(uintptr p) {
    @unsafe.Pointer.At<number>(p) = -3;
    fmt.Println(@unsafe.Pointer.At<number>(p), @unsafe.Pointer.At<uint8>(p), @unsafe.Pointer.At<int64>(p) == -3);

    if (@unsafe.Pointer.At<bool>(p + 7)) {
        fmt.Println("the last byte is set");
    }

    switch (@unsafe.Pointer.At<int16>(p)) {
    case var ᴛ when ᴛ == -3: {
        fmt.Println("minus three");
        break;
    }}

}

internal static void recovered(@string what, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("recovered.func1")] () => {
        fmt.Println(what, recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    var values = slice<int32>([1, 2, 3, 4]);
    var p = (uintptr)Ꮡ(values, 0);

    store(p, 5);
    fmt.Println(load(p), bump(p + 4), values);
    swap(p, p + 8);
    fmt.Println(values, sumOf(p, len(values)), moved(@unsafe.Pointer.FromPinnedBox(Ꮡ(values, 0)), 12));
    order(p);
    runtime.KeepAlive(values);

    ref var first = ref heap<Δrecord>(out var Ꮡfirst);
    first = new Δrecord();
    ref var second = ref heap<Δrecord>(out var Ꮡsecond);
    second = new Δrecord(At: new point(X: 42));
    first.Next = (uintptr)Ꮡsecond;
    fields((uintptr)Ꮡfirst);
    fmt.Println(chain((uintptr)Ꮡfirst), first.At, first.Flags);
    runtime.KeepAlive(Ꮡsecond);

    ref var pt = ref heap<point>(new point(1, 2), out var Ꮡpt);
    copies((uintptr)Ꮡpt);
    methods((uintptr)Ꮡpt);
    fmt.Println(pt);

    ref var word = ref heap(new int64(), out var Ꮡword);
    word = 1;
    kinds((uintptr)Ꮡword);
    fmt.Println(word);

    ref var holder = ref heap<named>(new named("a", 3), out var Ꮡholder);
    var n = (uintptr)Ꮡholder;
    (@unsafe.Pointer.To<named>((@unsafe.Pointer)n)).Count++;
    (@unsafe.Pointer.To<named>((@unsafe.Pointer)n)).Name += "b"u8;
    fmt.Println(@unsafe.Pointer.At<named>(n), (@unsafe.Pointer.To<named>((@unsafe.Pointer)n)).Name, holder);
    runtime.KeepAlive(Ꮡholder);

    recovered("read at nil:", [GoFunc("main.func1")] () => {
        fmt.Println(load(0));
    });
    recovered("store at nil:", [GoFunc("main.func2")] () => {
        store(0, 1);
    });
    recovered("field at nil:", [GoFunc("main.func3")] () => {
        fmt.Println(@unsafe.Pointer.At<Δrecord>((uintptr)0).At.Y);
    });
}

} // end main_package
