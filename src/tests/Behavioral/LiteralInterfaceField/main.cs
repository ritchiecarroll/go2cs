namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δio = io_package;
using strings = strings_package;

partial class main_package {

partial interface Obj {
    @string Name();
}

partial interface Dep {
    @string Name();
    void Dep();
}

partial interface DepEmbeds :
    Obj
{
    void Dep();
}

public partial interface closer {
    error Close();
}

partial struct node {
    internal @string name;
}

internal static @string Name⁔(/*this*/ ref node n) { return n.name; }
internal static void Dep⁔(/*this*/ ref node n) { }

public partial struct holder {
    public Obj O;
}

partial struct mixed {
    public @string S;
    public Obj O;
    public any A;
}

partial struct outer {
    public holder H;
}

partial struct generic<T> {
    public T V;
    public Obj O;
}

partial struct embedded {
    /*embed*/ public Obj Obj;
}

partial struct defined /*holder*/;

partial interface errorLike {
    @string Error();
}

partial struct closers {
    public closer C;
    public Δio.Reader R;
}

partial struct failure {
    public error Err;
}

partial interface coded :
    error
{
    nint Code();
}

partial struct code /*num:nint*/;

internal static @string Error(this code c) { return fmt.Sprint("code ", (nint)c); }
internal static nint Code(this code c) { return (nint)c; }

internal static Dep dep(@string name) { return new nodeжDep(Ꮡ(new node(name))); }

internal static (Dep, error) pair() { return (new nodeжDep(Ꮡ(new node("pair"))), default); }

internal static partial @string use(Obj o, error err) { return fmt.Sprint(o.Name(), " ", err); }

internal static Obj open(Dep r) { return DepᴠObj.ᐧFrom(r); }

internal static generic<T> inGeneric<T>(T v, Dep d) { return new generic<T>(v.ΔCopy(), DepᴠObj.ᐧFrom(d)); }

internal partial struct main_type /*dyn*/ {
    internal Obj o;
}

internal partial struct main_typeᴛ1 /*dyn*/ {
    internal @string s;
    internal Obj o;
}

internal partial interface main_unnamed_I /*dyn*/ {
    @string Error();
}

internal partial struct main_unnamed /*dyn*/ {
    public main_unnamed_I I;
}

internal static partial void main() {
    var dp = dep("c");
    DepEmbeds de = new nodeжDepEmbeds(Ꮡ(new node("e")));
    var c = Ꮡ(new node("n"));

    var h = new holder(DepᴠObj.ᐧFrom(dp));
    fmt.Println("positional:", h.O.Name());
    fmt.Println("pointer:", (Ꮡ(new holder(DepᴠObj.ᐧFrom(dp)))).O.Name());
    var m = new mixed("s", DepᴠObj.ᐧFrom(dp), dp);
    fmt.Println("beside any:", m.S, m.O.Name(), m.A._<Dep>().Name());
    fmt.Println("nested:", new outer(new holder(DepᴠObj.ᐧFrom(dp))).H.O.Name());
    fmt.Println("generic:", new generic<nint>(1, DepᴠObj.ᐧFrom(dp)).O.Name(), inGeneric<@string>((@string)"v", dp).O.Name());
    fmt.Println("generic field:", new generic<Obj>(DepᴠObj.ᐧFrom(dp), DepᴠObj.ᐧFrom(dp)).V.Name(), new generic<any>(dp, DepᴠObj.ᐧFrom(dp)).V._<Dep>().Name());
    fmt.Println("defined:", new defined(new holder(DepᴠObj.ᐧFrom(dp))).O.Name());
    errorLike el = ((code)3);
    fmt.Println("error-like:", new failure(errorLikeᴠerror.ᐧFrom(el)).Err);
    fmt.Println("call:", new holder(DepᴠObj.ᐧFrom(dep("called"))).O.Name());
    fmt.Println("elided:", slice<holder>([new(DepᴠObj.ᐧFrom(dp))])[0].O.Name(), slice<ж<holder>>([Ꮡ(new holder(DepᴠObj.ᐧFrom(dp)))])[0].O.Name(), new map<@string, holder>{["a"] = new(DepᴠObj.ᐧFrom(dp))}["a"].O.Name());
    fmt.Println("anonymous:", new main_type(DepᴠObj.ᐧFrom(dp)).o.Name(), slice<main_typeᴛ1>([new("x", DepᴠObj.ᐧFrom(dp))])[0].o.Name());
    var unnamed = new main_unnamed(errorᴠmain_unnamed_I.ᐧFrom(errors.New("x")));
    fmt.Println("anonymous interface:", unnamed.I.Error());
    var rc = Δio.NopCloser(new strings_ReaderжReader(strings.NewReader("text")));
    var cl = new closers(io_ReadCloserᴠcloser.ᐧFrom(rc), rc);
    var (text, err) = Δio.ReadAll(cl.R);
    var evalᴛ1 = cl.C.Close();
    fmt.Println("from another package:", (@string)text, err, evalᴛ1);

    Dep none = default;
    fmt.Println("nil:", new holder(DepᴠObj.ᐧFrom(none)).O == nil, new holder((Obj)(default)).O == nil);
    var (back, ok) = h.O._<Dep>(ᐧ);
    fmt.Println("back:", ok, AreEqual(back, dp), AreEqual(h.O, DepᴠObj.ᐧFrom(dp)), h == new holder(DepᴠObj.ᐧFrom(dp)), h.O._<ж<node>>() == dp._<ж<node>>());

    fmt.Println("keyed:", new holder(O: DepᴠObj.ᐧFrom(dp)).O.Name());
    fmt.Println("converted:", new holder(DepᴠObj.ᐧFrom(dp)).O.Name());
    fmt.Println("same type:", new holder(h.O).O.Name());
    fmt.Println("concrete:", new holder(new nodeжObj(c)).O.Name());
    fmt.Println("embeds:", new holder(de).O.Name(), new embedded(DepᴠObj.ᐧFrom(dp)).Obj.Name());
    coded cd = ((code)7);
    fmt.Println("error:", new failure(cd).Err);
    fmt.Println("elements:", slice<Obj>([DepᴠObj.ᐧFrom(dp), de, new nodeжObj(c)])[0].Name(), array<Obj>([DepᴠObj.ᐧFrom(dp)])[0].Name(), new map<@string, Obj>{["a"] = DepᴠObj.ᐧFrom(dp)}["a"].Name(), new map<Obj, nint>{[DepᴠObj.ᐧFrom(dp)] = 3}[DepᴠObj.ᐧFrom(dp)]);
    var ch = new channel<Obj>(1);
    ch.ᐸꟷ(DepᴠObj.ᐧFrom(dp));
    fmt.Println("send:", (ᐸꟷ(ch)).Name());
    var (ᴛ1, ᴛ2) = pair();
    fmt.Println("two results:", use(DepᴠObj.ᐧFrom(ᴛ1), ᴛ2), open(dp).Name());
}

} // end main_package
