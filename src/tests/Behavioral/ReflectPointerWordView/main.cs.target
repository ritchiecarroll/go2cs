namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct T {
    public nint N;
}

internal static void main() {
    elementWords();
    variableWords();
    mapAndChanWords();
    funcWords();
    fieldWords();
    sliceWords();
}

internal static void elementWords() {
    var (x, y) = (Ꮡ(new T(1)), Ꮡ(new T(2)));
    ref var a = ref heap<array<ж<T>>>(array<ж<T>>([x, default, y]), out var Ꮡa);
    var v = reflect.ValueOf(Ꮡa).Elem();
    @unsafe.Pointer w0 = @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(v.Index(0).Addr().UnsafePointer()));
    @unsafe.Pointer w1 = @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(v.Index(1).Addr().UnsafePointer()));
    fmt.Println("elem read:", (@unsafe.Pointer.To<T>(w0)).N, w0 == @unsafe.Pointer.FromPinnedBox(x), w1 == nil);

    @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(v.Index(1).Addr().UnsafePointer()), @unsafe.Pointer.FromPinnedBox(y));
    @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(v.Index(2).Addr().UnsafePointer()), default);
    fmt.Println("elem written:", a[1].N, a[1] == y, a[2] == nil);
}

internal static void variableWords() {
    ref var b = ref heap<nint>(7, out var Ꮡb);
    var p = reflect.New(reflect.TypeOf(Ꮡb));
    @unsafe.Pointer tok = p.UnsafePointer();
    fmt.Println("var nil:", @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(tok)) == nil);

    @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(tok), @unsafe.Pointer.FromPinnedBox(Ꮡb));
    var got = p.Elem().Interface()._<ж<nint>>();
    fmt.Println("var written:", got.Value, got == Ꮡb);

    (@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(tok)))).Value = 8;
    fmt.Println("var through:", b);

    @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(tok), default);
    fmt.Println("var cleared:", p.Elem().IsNil());
}

internal static void mapAndChanWords() {
    var m = reflect.New(reflect.TypeOf(new map<@string, nint>{}));
    fmt.Println("map nil:", @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(m.UnsafePointer())) == nil);
    m.Elem().Set(reflect.ValueOf(new map<@string, nint>{["a"] = 1}));
    fmt.Println("map set:", @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(m.UnsafePointer())) != nil);

    var c = reflect.New(reflect.TypeOf(new channel<nint>(0)));
    fmt.Println("chan nil:", @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(c.UnsafePointer())) == nil);
    c.Elem().Set(reflect.ValueOf(new channel<nint>(1)));
    fmt.Println("chan set:", @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(c.UnsafePointer())) != nil);
}

internal static void funcWords() {
    var f = reflect.New(reflect.TypeOf([GoFunc("funcWords.func1")] nint () => 0));
    fmt.Println("func nil:", @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(f.UnsafePointer())) == nil);
    f.Elem().Set(reflect.ValueOf([GoFunc("funcWords.func2")] nint () => 3));
    fmt.Println("func set:", @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(f.UnsafePointer())) != nil);
}

partial struct Rec {
    public ж<T> P;
    public int64 N;
    public ж<T> Q;
    public map<@string, nint> M;
    public Func<nint> F;
}

internal static void fieldWords() {
    var t = reflect.TypeOf(new Rec());
    var r = reflect.New(t);
    @unsafe.Pointer @base = r.UnsafePointer();
    var tʗ1 = t;
    [GoFunc("fieldWords.func1")] ж<@unsafe.Pointer> word(@string name) {
        var (f, _) = tʗ1.FieldByName(name);
        return @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Add(@base, f.Offset));
    }
    var rec = r.Interface()._<ж<Rec>>();

    fmt.Println("field nil:", @unsafe.Pointer.LoadWord(word("P")) == nil, @unsafe.Pointer.LoadWord(word("Q")) == nil, @unsafe.Pointer.LoadWord(word("M")) == nil, @unsafe.Pointer.LoadWord(word("F")) == nil);

    var (x, y) = (Ꮡ(new T(4)), Ꮡ(new T(5)));
    @unsafe.Pointer.StoreWord(word("P"), @unsafe.Pointer.FromPinnedBox(x));
    @unsafe.Pointer.StoreWord(word("Q"), @unsafe.Pointer.FromPinnedBox(y));
    fmt.Println("field written:", rec.P.N, rec.Q.N, rec.P == x, rec.Q == y);

    (@unsafe.Pointer.To<T>(@unsafe.Pointer.LoadWord(word("Q")))).N = 6;
    var evalᴛ1 = word("P");
    fmt.Println("field through:", y.N, (@unsafe.Pointer.To<T>(@unsafe.Pointer.LoadWord(evalᴛ1))).N);

    rec.M = new map<@string, nint>{["k"] = 1};
    rec.F = [GoFunc("fieldWords.func2")] nint () => 2;
    fmt.Println("field set:", @unsafe.Pointer.LoadWord(word("M")) != nil, @unsafe.Pointer.LoadWord(word("F")) != nil);

    @unsafe.Pointer.StoreWord(word("Q"), default);
    fmt.Println("field cleared:", rec.Q == nil, rec.P == x, rec.N);
}

partial struct Names /*[]@string*/;

partial struct Lists {
    public slice<byte> B;
    public int64 N;
    public slice<int32> L;
    public slice<ж<T>> P;
    public Names S;
    public T T;
}

internal static void sliceWords() {
    var t = reflect.TypeOf(new Lists());
    var r = reflect.New(t);
    @unsafe.Pointer @base = r.UnsafePointer();
    var tʗ1 = t;
    [GoFunc("sliceWords.func1")] ж<@unsafe.Pointer> word(@string name) {
        var (f, _) = tʗ1.FieldByName(name);
        return @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Add(@base, f.Offset));
    }
    var wordʗ1 = word;
    [GoFunc("sliceWords.func2")] void show(@string label) {
        fmt.Println(label, @unsafe.Pointer.LoadWord(wordʗ1("B")) == nil, @unsafe.Pointer.LoadWord(wordʗ1("L")) == nil, @unsafe.Pointer.LoadWord(wordʗ1("P")) == nil, @unsafe.Pointer.LoadWord(wordʗ1("S")) == nil);
    }
    var lists = r.Interface()._<ж<Lists>>();

    show("slice nil:");

    (lists.B, lists.L, lists.P, lists.S) = (slice<byte>([]), slice<int32>([]), slice<ж<T>>([]), new Names(new @string[]{}.slice()));
    show("slice empty:");

    var x = Ꮡ(new T(9));
    (lists.B, lists.L, lists.P, lists.S) = (slice<byte>("xyz"u8)[1..], slice<int32>([4, 5]), slice<ж<T>>([x]), new Names(new @string[]{"s"}.slice()));
    show("slice set:");

    var evalᴛ1 = word("B");
    var evalᴛ2 = ~@unsafe.Pointer.To<byte>(@unsafe.Pointer.LoadWord(evalᴛ1)) == 'y';
    var evalᴛ3 = word("L");
    var evalᴛ4 = word("L");
    var evalᴛ5 = @unsafe.Pointer.LoadWord(evalᴛ4) == @unsafe.Pointer.FromPinnedBox(Ꮡ(lists.L, 0));
    var evalᴛ6 = word("P");
    fmt.Println("slice data:", evalᴛ2, ~@unsafe.Pointer.To<int32>(@unsafe.Pointer.LoadWord(evalᴛ3)), evalᴛ5, (~@unsafe.Pointer.To<ж<T>>(@unsafe.Pointer.LoadWord(evalᴛ6))).N);
    (@unsafe.Pointer.To<int32>(@unsafe.Pointer.LoadWord(word("L")))).Value = 6;
    fmt.Println("slice through:", lists.L);

    lists.L = default;
    show("slice cleared:");

    var v = reflect.New(reflect.TypeOf(slice<nint>(default)));
    fmt.Println("slice var nil:", @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(v.UnsafePointer())) == nil);
    v.Elem().Set(reflect.ValueOf(slice<nint>([3])));
    fmt.Println("slice var set:", ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(v.UnsafePointer()))));
}

} // end main_package
