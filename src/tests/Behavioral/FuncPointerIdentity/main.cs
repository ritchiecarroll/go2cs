global using anything = object;
global using @short = go.map<go.@string, go.FuncPointerIdentity.other_package.Label>;

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using strings = strings_package;
using time = time_package;
using @unsafe = unsafe_package;
using other = FuncPointerIdentity.other_package;
using FuncPointerIdentity;

partial class main_package {

partial struct server {
    internal @string name;
}

internal static @string Open(this ref server s) { return s.name + " open"u8; }
internal static @string Close(this ref server s) { return s.name + " close"u8; }
internal static @string Name(this server s) { return s.name; }

partial interface opener {
    @string Open();
}

internal delegate @string handler();

internal static @string start() { return "start"; }
internal static @string stop() { return "stop"; }

internal static @string begin() { return "start"; }

internal static T same<T>(T x) {
    x = x.ΔCopy();

    return x;
}

internal static partial Func<nint> counter(nint n) {
    return [GoFunc("counter.func1")] () => {
        n++;
        return n;
    };
}

internal static partial Func<nint, nint> adder() { return [GoFunc("adder.func1")] (nint x) => x + 1; }

internal static uintptr pc(any f) { return reflect.ValueOf(f).Pointer(); }

internal static @string name(any f) { return runtime.FuncForPC(pc(f)).Name(); }

internal static uintptr word(Func<@string> fʗp) {
    ref var f = ref heap(fʗp, out var Ꮡf);

    return (uintptr)GoFuncCookie.Of(f);
}

partial struct cell<X> {
    internal X x;
}

internal static X Get<X>(this cell<X> c) { return c.x.ΔCopy(); }
internal static void Reset<X>(this ref cell<X> c) { }

partial struct node {
    /*embed*/ internal server server;
    /*embed*/ internal cell<nint> cell;
}

partial interface namer {
    @string Name();
}

internal static uintptr elsewhere(server s) {
    var sʗ1 = s;
    return pc([GoWrapper("server.Name-fm")] () => sʗ1.Name());
}

internal static partial void methodValues() {
    ref var a = ref heap<server>(out var Ꮡa);
    a = new server("a");
    var b = new server("b");
    ref var n = ref heap<node>(new node(a, new cell<nint>(1)), out var Ꮡn);
    var aʗ2 = a;
    var recvʗ1 = a;
    
    var aʗ1 = a;
    var f = [GoWrapper("server.Name-fm")] () => recvʗ1.Name();
    var aʗ3 = a;
    var evalᴛ1 = pc([GoWrapper("server.Name-fm")] () => aʗ3.Name());
    var aʗ4 = a;
    var evalᴛ2 = evalᴛ1 == pc([GoWrapper("server.Name-fm")] () => aʗ4.Name());
    var aʗ5 = a;
    var evalᴛ3 = pc([GoWrapper("server.Name-fm")] () => aʗ5.Name());
    var bʗ1 = b;
    var evalᴛ4 = evalᴛ3 == pc([GoWrapper("server.Name-fm")] () => bʗ1.Name());
    var evalᴛ5 = pc((f).OrTypedNilFunc()) == elsewhere(b);
    var recvʗ2 = ~(Ꮡa);
    var evalᴛ6 = pc([GoWrapper("server.Name-fm")] () => recvʗ2.Name()) == pc((f).OrTypedNilFunc());
    var aʗ6 = a;
    fmt.Println("value receiver:", evalᴛ2, evalᴛ4, evalᴛ5, evalᴛ6, pc([GoWrapper("server.Name-fm")] () => aʗ6.Name()) == pc(((Func<server, @string>)(main_package.Name))));
    var nʗ1 = n;
    var evalᴛ7 = pc([GoWrapper("server.Name-fm")] () => nʗ1.Name());
    var aʗ7 = a;
    fmt.Println("promoted:", evalᴛ7 == pc([GoWrapper("server.Name-fm")] () => aʗ7.Name()), pc(Ꮡn.Open) == pc(Ꮡa.Open), pc(Ꮡn.Open) == pc(Ꮡa.Close), pc(Ꮡn.Reset) == pc(Ꮡn.Ꮡcell.Reset));

    ref var s = ref heap<cell<nint>>(out var Ꮡs);
    s = new cell<nint>(1);
    ref var t = ref heap<cell<nint>>(out var Ꮡt);
    t = new cell<nint>(2);
    ref var u = ref heap<cell<@string>>(out var Ꮡu);
    u = new cell<@string>("s");
    var sʗ1 = s;
    var evalᴛ8 = pc([GoWrapper("cell[...].Get-fm", TypeArguments = "int")] () => sʗ1.Get());
    var tʗ1 = t;
    var evalᴛ9 = evalᴛ8 == pc([GoWrapper("cell[...].Get-fm", TypeArguments = "int")] () => tʗ1.Get());
    var nʗ2 = n;
    var evalᴛ10 = pc([GoWrapper("cell[...].Get-fm", TypeArguments = "int")] () => nʗ2.Get());
    var sʗ2 = s;
    var evalᴛ11 = evalᴛ10 == pc([GoWrapper("cell[...].Get-fm", TypeArguments = "int")] () => sʗ2.Get());
    var sʗ3 = s;
    var evalᴛ12 = pc([GoWrapper("cell[...].Get-fm", TypeArguments = "int")] () => sʗ3.Get());
    var uʗ1 = u;
    fmt.Println("generic:", evalᴛ9, evalᴛ11, evalᴛ12 == pc([GoWrapper("cell[...].Get-fm", TypeArguments = "string")] () => uʗ1.Get()), pc(Ꮡs.Reset) == pc(Ꮡt.Reset), pc(Ꮡs.Reset) == pc(Ꮡu.Reset));
    fmt.Println("expression:", pc(((Func<namer, @string>)([GoWrapper("namer.Name")] (p0) => builtin.wrapperRecv(p0).Name()))) == pc(((Func<namer, @string>)([GoWrapper("namer.Name")] (p0) => builtin.wrapperRecv(p0).Name()))), pc(((Func<ж<server>, @string>)([GoWrapper("(*server).Name")] (p0) => main_package.Name(builtin.panicwrapRecv(p0, "value method main.server.Name called using nil *server pointer").Value)))) == pc(((Func<ж<server>, @string>)([GoWrapper("(*server).Name")] (p0) => main_package.Name(builtin.panicwrapRecv(p0, "value method main.server.Name called using nil *server pointer").Value)))), pc(((Func<ж<server>, @string>)([GoWrapper("(*server).Name")] (p0) => main_package.Name(builtin.panicwrapRecv(p0, "value method main.server.Name called using nil *server pointer").Value)))) == pc(((Func<server, @string>)(main_package.Name))), pc(((Func<cell<nint>, nint>)(main_package.Get))) == pc(((Func<cell<@string>, @string>)(main_package.Get))));
    var aʗ8 = a;
    var evalᴛ13 = name([GoWrapper("server.Name-fm")] () => aʗ8.Name());
    var nʗ3 = n;
    var evalᴛ14 = name([GoWrapper("server.Name-fm")] () => nʗ3.Name());
    var sʗ4 = s;
    var evalᴛ15 = name([GoWrapper("cell[...].Get-fm", TypeArguments = "int")] () => sʗ4.Get());
    var uʗ2 = u;
    fmt.Println("names:", evalᴛ13, evalᴛ14, evalᴛ15, name([GoWrapper("cell[...].Get-fm", TypeArguments = "string")] () => uʗ2.Get()), name(((Func<namer, @string>)([GoWrapper("namer.Name")] (p0) => builtin.wrapperRecv(p0).Name()))));
    var aʗ9 = a;
    var evalᴛ16 = fmt.Sprintf("%p"u8, [GoWrapper("server.Name-fm")] () => aʗ9.Name());
    var bʗ2 = b;
    fmt.Println("printed:", evalᴛ16 == fmt.Sprintf("%p"u8, [GoWrapper("server.Name-fm")] () => bʗ2.Name()), f(), n.Name(), t.Get());

    var aʗ10 = a;
    var bʗ3 = b;
    var list = new Func<@string>[]{[GoWrapper("server.Name-fm")] () => aʗ10.Name(), [GoWrapper("server.Name-fm")] () => bʗ3.Name(), f}.slice();
    fmt.Println("in a list:", pc((list[0]).OrTypedNilFunc()) == pc((list[1]).OrTypedNilFunc()), pc((list[0]).OrTypedNilFunc()) == pc((list[2]).OrTypedNilFunc()), list[0](), list[1]());

    var (d, e) = (time.Second, time.Minute);
    other.Label g = (other.Label)(@string)"x";
    var dʗ1 = d;
    var evalᴛ17 = pc([GoWrapper("Duration.String-fm", "time")] () => dʗ1.String());
    var eʗ1 = e;
    var evalᴛ18 = evalᴛ17 == pc([GoWrapper("Duration.String-fm", "time")] () => eʗ1.String());
    var gʗ1 = g;
    var evalᴛ19 = pc([GoWrapper("Label.Text-fm", "FuncPointerIdentity/other")] () => gʗ1.Text()) == other.TextOf((@string)"y");
    var dʗ2 = d;
    var evalᴛ20 = name([GoWrapper("Duration.String-fm", "time")] () => dʗ2.String());
    var gʗ2 = g;
    fmt.Println("another package's:", evalᴛ18, evalᴛ19, evalᴛ20, name([GoWrapper("Label.Text-fm", "FuncPointerIdentity/other")] () => gʗ2.Text()));
}

partial struct pair {
    /*embed*/ internal cell<byte> cell;
    /*embed*/ public FuncPointerIdentity.other_package.Pub Pub;
}

partial struct tag<X> {
}

internal static void Get<X>(this tag<X> _) { }

internal partial struct localA_key /*num:nint*/;

internal static (uintptr, uintptr) localA() {
    var (k, l) = (new cell<localA_key>(1), new cell<localA_key>(2));
    var kʗ1 = k;
    var evalᴛ1 = pc([GoWrapper("cell[...].Get-fm", TypeArguments = "FuncPointerIdentity.localA_key")] () => kʗ1.Get());
    var lʗ1 = l;
    return (evalᴛ1, pc([GoWrapper("cell[...].Get-fm", TypeArguments = "FuncPointerIdentity.localA_key")] () => lʗ1.Get()));
}

internal partial struct localB_key /*num:nint*/;

internal partial struct localB_keyᴛ1 /*num:nint*/;

internal static uintptr localB(bool nested) {
    if (nested) {
        return pc([GoWrapper("cell[...].Get-fm", TypeArguments = "FuncPointerIdentity.localB_keyᴛ1")] () => new cell<localB_keyᴛ1>(1).Get());
    }
    return pc([GoWrapper("cell[...].Get-fm", TypeArguments = "FuncPointerIdentity.localB_key")] () => new cell<localB_key>(1).Get());
}

internal partial struct inside_key<T> /*dyn*/ {
    internal T x;
}

internal static (uintptr, @string) inside<T>(T x) {
    var c = new cell<inside_key<T>>(new inside_key<T>(x.ΔCopy()));
    var cʗ1 = c.ΔClone();
    return (pc([GoWrapper("inside[...].func1")] () => cʗ1.Get()), fmt.Sprint(c.Get()));
}

internal partial struct instances_type /*dyn*/ {
    internal nint a;
}

internal partial struct instances_typeᴛ1 /*dyn*/ {
    internal nint b;
}

internal static partial void instances() {
    fmt.Println("arrays:", pc([GoWrapper("tag[...].Get-fm", TypeArguments = "[3]int")] () => new tag<array<nint>>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "[4]int")] () => new tag<array<nint>>().Get()), pc([GoWrapper("tag[...].Get-fm", TypeArguments = "[3]int")] () => new tag<array<nint>>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "[3]int")] () => new tag<array<nint>>().Get()), pc([GoWrapper("tag[...].Get-fm", TypeArguments = "*[3]int")] () => new tag<ж<array<nint>>>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "*[4]int")] () => new tag<ж<array<nint>>>().Get()));
    fmt.Println("channels:", pc([GoWrapper("tag[...].Get-fm", TypeArguments = "chan int")] () => new tag<channel<nint>>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "<-chan int")] () => new tag</*<-*/channel<nint>>().Get()), pc([GoWrapper("tag[...].Get-fm", TypeArguments = "chan int")] () => new tag<channel<nint>>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "chan<- int")] () => new tag<channel/*<-*/<nint>>().Get()), pc([GoWrapper("tag[...].Get-fm", TypeArguments = "<-chan int")] () => new tag</*<-*/channel<nint>>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "<-chan int")] () => new tag</*<-*/channel<nint>>().Get()),
        pc([GoWrapper("tag[...].Get-fm", TypeArguments = "chan (<-chan int)")] () => new tag<channel</*<-*/channel<nint>>>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "chan<- chan int")] () => new tag<channel/*<-*/<channel<nint>>>().Get()));
    fmt.Println("empty interfaces:", pc([GoWrapper("tag[...].Get-fm", TypeArguments = "interface {}")] () => new tag<any>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "FuncPointerIdentity.anything")] () => new tag<anything>().Get()), pc([GoWrapper("tag[...].Get-fm", TypeArguments = "interface {}")] () => new tag<any>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "interface {}")] () => new tag<any>().Get()));
    fmt.Println("two spellings:", pc([GoWrapper("tag[...].Get-fm", TypeArguments = "uint8")] () => new tag<byte>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "uint8")] () => new tag<uint8>().Get()), pc([GoWrapper("tag[...].Get-fm", TypeArguments = "[]int32")] () => new tag<slice<rune>>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "[]int32")] () => new tag<slice<int32>>().Get()), pc([GoWrapper("tag[...].Get-fm", TypeArguments = "map[string]FuncPointerIdentity/other.Label")] () => new tag<@short>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "map[string]FuncPointerIdentity/other.Label")] () => new tag<map<@string, other.Label>>().Get()),
        pc([GoWrapper("cell[...].Get-fm", TypeArguments = "uint8")] () => new pair().Get()) == pc([GoWrapper("cell[...].Get-fm", TypeArguments = "uint8")] () => new cell<uint8>().Get()));
    fmt.Println("funcs:", pc([GoWrapper("tag[...].Get-fm", TypeArguments = "func(int) error")] () => new tag<Func<nint, error>>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "func(int) error")] () => new tag<Func<nint, error>>().Get()), pc([GoWrapper("tag[...].Get-fm", TypeArguments = "func(...int)")] () => new tag<Actionꓸꓸꓸ<nint>>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "func([]int)")] () => new tag<Action<slice<nint>>>().Get()),
        pc([GoWrapper("tag[...].Get-fm", TypeArguments = "func([3]int)")] () => new tag<Action<array<nint>>>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "func([4]int)")] () => new tag<Action<array<nint>>>().Get()));
    fmt.Println("structs:", pc([GoWrapper("tag[...].Get-fm", TypeArguments = "struct { FuncPointerIdentity.a int }")] () => new tag<instances_type>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "struct { FuncPointerIdentity.a int }")] () => new tag<instances_type>().Get()), pc([GoWrapper("tag[...].Get-fm", TypeArguments = "struct { FuncPointerIdentity.a int }")] () => new tag<instances_type>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "struct { FuncPointerIdentity.b int }")] () => new tag<instances_typeᴛ1>().Get()), pc([GoWrapper("tag[...].Get-fm", TypeArguments = "FuncPointerIdentity.tag[[3]int]")] () => new tag<tag<array<nint>>>().Get()) == pc([GoWrapper("tag[...].Get-fm", TypeArguments = "FuncPointerIdentity.tag[[4]int]")] () => new tag<tag<array<nint>>>().Get()));

    var (a, b) = localA();
    fmt.Println("local types:", a == b, a == localB(false), localB(false) == localB(true), localB(true) == localB(true));
    var (_, x) = inside<nint>(1);
    var (_, y) = inside((@string)"s");
    fmt.Println("a generic function's local type:", x, y);

    var (p, q) = (new other.Pub(), new pair());
    
    var pʗ1 = p;
    var h = [GoWrapper("hidden[...].H-fm", "FuncPointerIdentity/other", TypeArguments = "int")] () => pʗ1.H();
    var evalᴛ1 = h();
    var pʗ2 = p;
    var evalᴛ2 = pc([GoWrapper("hidden[...].H-fm", "FuncPointerIdentity/other", TypeArguments = "int")] () => pʗ2.H());
    var qʗ1 = q;
    var evalᴛ3 = evalᴛ2 == pc([GoWrapper("hidden[...].H-fm", "FuncPointerIdentity/other", TypeArguments = "int")] () => qʗ1.Pub.H());
    var pʗ3 = p;
    var evalᴛ4 = pc([GoWrapper("hidden[...].H-fm", "FuncPointerIdentity/other", TypeArguments = "int")] () => pʗ3.H()) == pc([GoWrapper("hidden[...].H-fm", "FuncPointerIdentity/other", TypeArguments = "string")] () => new other.Second().H());
    var pʗ4 = p;
    var evalᴛ5 = pc([GoWrapper("plain.Plain-fm", "FuncPointerIdentity/other")] () => pʗ4.Plain());
    var qʗ2 = q;
    var evalᴛ6 = evalᴛ5 == pc([GoWrapper("plain.Plain-fm", "FuncPointerIdentity/other")] () => qʗ2.Pub.Plain());
    var evalᴛ7 = q.Pub.Plain();
    var pʗ5 = p;
    var evalᴛ8 = name([GoWrapper("hidden[...].H-fm", "FuncPointerIdentity/other", TypeArguments = "int")] () => pʗ5.H());
    var pʗ6 = p;
    fmt.Println("another package's unexported type:", evalᴛ1, evalᴛ3, evalᴛ4, evalᴛ6, evalᴛ7, evalᴛ8, name([GoWrapper("plain.Plain-fm", "FuncPointerIdentity/other")] () => pʗ6.Plain()));
}

internal static partial void main() {
    var f = start;
    var g = start;
    fmt.Println("plain:", pc((f).OrTypedNilFunc()) == pc((g).OrTypedNilFunc()), pc(start) == pc(start), pc(start) != 0);
    fmt.Println("different:", pc(start) == pc(stop), pc(start) == pc(begin), pc(stop) == pc(begin));

    var (a, b) = (Ꮡ(new server("a")), Ꮡ(new server("b")));
    fmt.Println("method value:", pc(a.Open) == pc(a.Open), pc(a.Open) == pc(b.Open));
    fmt.Println("methods differ:", pc(a.Open) == pc(a.Close), pc(a.Open) == pc(((Func<ж<server>, @string>)(main_package.Open))));
    fmt.Println("method expression:", pc(((Func<ж<server>, @string>)(main_package.Open))) == pc(((Func<ж<server>, @string>)(main_package.Open))), pc(((Func<ж<server>, @string>)(main_package.Open))) == pc(((Func<ж<server>, @string>)(main_package.Close))), pc(((Func<server, @string>)(main_package.Name))) == pc(((Func<server, @string>)(main_package.Name))));

    opener i = new serverжopener(a), j = new serverжopener(b);
    fmt.Println("through an interface:", pc(i.Open) == pc(j.Open));

    methodValues();
    instances();

    var (open, inst) = other.Taken();
    fmt.Println("another package:", pc((open).OrTypedNilFunc()) == pc(other.Open), pc(strings.ToUpper) == pc(strings.ToUpper), pc(strings.ToUpper) == pc(strings.ToLower));
    fmt.Println("instantiation:", pc((inst).OrTypedNilFunc()) == pc(other.Same<nint>), pc(same<nint>) == pc(same<nint>), pc(same<@string>) == pc(same<@string>), pc(same<nint>) == pc(same<@string>));

    var (c, d) = (counter(1), counter(10));
    fmt.Println("closure:", pc((c).OrTypedNilFunc()) == pc((d).OrTypedNilFunc()), pc((adder()).OrTypedNilFunc()) == pc((adder()).OrTypedNilFunc()), c(), d(), c());

    var h = new handler(start);
    fmt.Println("defined func type:", pc((h).OrTypedNilFunc()) == pc(start), pc(new handler(stop)) == pc((h).OrTypedNilFunc()));

    var table = new map<uintptr, @string>{};
    foreach (var (_, fΔ1) in range(slice<Func<@string>>([start, stop, begin, other.Open, a.Open, a.Close]))) {
        table[pc((fΔ1).OrTypedNilFunc())] = name((fΔ1).OrTypedNilFunc());
    }
    var evalᴛ1 = len(table);
    var evalᴛ2 = pc(start);
    var evalᴛ3 = pc(stop);
    var evalᴛ4 = pc(begin);
    var evalᴛ5 = pc(other.Open);
    var evalᴛ6 = pc(b.Open);
    var evalᴛ7 = pc(b.Close);
    fmt.Println("table:", evalᴛ1, table[evalᴛ2], table[evalᴛ3], table[evalᴛ4], table[evalᴛ5], table[evalᴛ6], table[evalᴛ7]);

    var first = pc(start);
    var stable = true;
    foreach (var k in range(200)) {
        if (k % 50 == 0) {
            runtime.GC();
        }
        stable = stable && pc(start) == first && pc(b.Close) == pc(a.Close);
    }
    fmt.Println("stable:", stable, runtime.FuncForPC(first).Name(), runtime.FuncForPC(first) == runtime.FuncForPC(pc(start)));

    fmt.Println("names:", name(start), name(a.Open), name(((Func<ж<server>, @string>)(main_package.Open))), name(((Func<server, @string>)(main_package.Name))), name(other.Open), name(strings.ToUpper));

    var v = reflect.ValueOf(start);
    fmt.Println("printed:", fmt.Sprintf("%p"u8, start) == fmt.Sprintf("%p"u8, (f).OrTypedNilFunc()), fmt.Sprintf("%p"u8, start) == fmt.Sprintf("%#x"u8, pc(start)), (uintptr)v.UnsafePointer() == v.Pointer());

    var m = reflect.ValueOf(a.OrTypedNil());
    fmt.Println("reflect method:", m.Method(1).Pointer() == reflect.ValueOf(b.OrTypedNil()).Method(1).Pointer(), m.MethodByName("Open").Pointer() == m.MethodByName("Open").Pointer());

    fmt.Println("word:", word(start) == word(f), word(start) == word(stop), word(start) == word(begin));

    Action none = default;
    fmt.Println("nil:", pc((none).OrTypedNilFunc()));
}

} // end main_package
