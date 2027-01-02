namespace go;

using @in = ChannelDirectionInTypes.@internal.inner_package;
using lib = ChannelDirectionInTypes.lib_package;
using fmt = fmt_package;
using fs = io.fs_package;
using os = os_package;
using reflect = reflect_package;
using clock = time_package;
using @unsafe = unsafe_package;
using ChannelDirectionInTypes;
using inner = ChannelDirectionInTypes.@internal.inner_package;
using io;
using time = time_package;

partial class main_package {

partial struct board_unnamed /*dyn*/ {
    public clock.Time At;
}

partial struct board {
    internal slice<channel/*<-*/<os.Signal>> list;
    internal map</*<-*/channel<os.Signal>, nint> by;
    internal array</*<-*/channel<clock.Time>> ticks = new(2);
    internal ж<slice<channel/*<-*/<fs.FileInfo>>> files;
    internal Func</*<-*/channel<clock.Duration>, slice<channel/*<-*/<os.Signal>>> run;
    internal map<clock.Month, slice<channel/*<-*/<map<@string, ж<os.File>>>>> deep;
    internal slice</*<-*/channel</*<-*/channel<clock.Time>>> twice;
    internal slice<channel/*<-*/<@unsafe.Pointer>> raw;
    internal slice</*<-*/channel<board_unnamed>> unnamed;
    internal slice<channel/*<-*/<boardKey>> own;
    internal map<@string, channel/*<-*/<lib.Msg>> mail;
    internal slice<channel/*<-*/<lib.Box<clock.Time>>> boxes;
    internal map</*<-*/channel<libꓸIntBox>, channel/*<-*/<ж<lib.Box<@in.Event>>>> ints;
    internal array<channel/*<-*/<@in.Event>> inner = new(1);
    internal ж<slice</*<-*/channel<@in.Pair<os.Signal, ж<libꓸIntBox>>>>> pairs;
    internal Funcꓸꓸꓸ<slice</*<-*/channel<innerꓸEvents>>, (map<@string, channel/*<-*/<fs.FileMode>>, error)> events;
}

partial struct boardKey {
    public nint N;
}

[GoType("[]/*<-*/channel<global::go.os_package.Signal>")] partial struct Signals;
[GoType("map[clock.Weekday, channel/*<-*/<clock.Time>]")] partial struct Ticks;
[GoDescriptorType(Self = typeof(Func<slice<global::go.golib.RecvChanᴅ<os.Signal>>, map<@string, global::go.golib.SendChanᴅ<clock.Duration>>>))] public delegate map<@string, channel/*<-*/<clock.Duration>> Waiter(slice</*<-*/channel<os.Signal>> _);
[GoType("[2]channel/*<-*/<ж<global::go.os_package.File>>")] partial struct Pairs;
[GoType("map[/*<-*/channel<@in.Event>, slice<channel/*<-*/<lib.Box<@in.Pair<libꓸIntBox, os.Signal>>>>]")] partial struct Inner;
[GoType("ж<slice</*<-*/channel<libꓸIntBox>>>")] partial struct Boxes;
partial struct boards {
    /*embed*/ public Signals Signals;
    public Ticks Ticks;
    /*embed*/ internal board board;
}

internal static partial void foreign() {
    var c = new channel<os.Signal>(1);
    var h = new board(list: [c.AsSendOnly()], by: new map</*<-*/channel<os.Signal>, nint>{[c.AsRecvOnly()] = 3});

    foreach (var (_, xΔ1) in range(slice<any>([h.ΔClone(), new boards()]))) {
        var t = reflect.TypeOf(xΔ1);
        foreach (var i in range(t.NumField())) {
            fmt.Println(t.Field(i).Name, t.Field(i).Type);
        }
    }
    foreach (var (_, xΔ2) in range(slice<any>([new Signals(new /*<-*/channel<os.Signal>[]{}.slice()), new Ticks(new map<clock.Weekday, channel/*<-*/<clock.Time>>{}), new Pairs(new channel/*<-*/<ж<os.File>>[2].array()), new Inner(new map</*<-*/channel<@in.Event>, slice<channel/*<-*/<lib.Box<@in.Pair<libꓸIntBox, os.Signal>>>>>{}), (Boxes)nil]))) {
        var t = reflect.TypeOf(xΔ2);
        fmt.Println(t, t.Kind(), t.Elem());
    }
    var w = reflect.TypeOf((default(Waiter)!).OrTypedNilFunc());
    fmt.Println(w, w.In(0), w.Out(0));
    h.list[0].ᐸꟷ(os.Interrupt);
    var evalᴛ1 = len(c);
    var evalᴛ2 = ᐸꟷ(c);
    fmt.Println(evalᴛ1, h.by[c], evalᴛ2);
    any x = global::go.golib.DeclaredType.Of(h.list, typeof(slice<global::go.golib.SendChanᴅ<os.Signal>>));
    var (_, same) = x.AsGoType(typeof(slice<global::go.golib.SendChanᴅ<os.Signal>>))._<slice<channel/*<-*/<os.Signal>>>(ᐧ);
    var (_, other) = x.AsGoType(typeof(slice<global::go.golib.RecvChanᴅ<os.Signal>>))._<slice</*<-*/channel<os.Signal>>>(ᐧ);
    fmt.Println(same, other);
    x = global::go.golib.DeclaredType.Of(slice<channel/*<-*/<@in.Pair<os.Signal, libꓸIntBox>>>([default]), typeof(slice<global::go.golib.SendChanᴅ<@in.Pair<os.Signal, libꓸIntBox>>>));
    (_, same) = x.AsGoType(typeof(slice<global::go.golib.SendChanᴅ<@in.Pair<os.Signal, libꓸIntBox>>>))._<slice<channel/*<-*/<@in.Pair<os.Signal, libꓸIntBox>>>>(ᐧ);
    (_, other) = x.AsGoType(typeof(slice<global::go.golib.RecvChanᴅ<@in.Pair<os.Signal, libꓸIntBox>>>))._<slice</*<-*/channel<@in.Pair<os.Signal, libꓸIntBox>>>>(ᐧ);
    fmt.Printf("%T %v %v\n"u8, x, same, other);
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0.AsGoType(typeof(slice<global::go.golib.RecvChanᴅ<@in.Pair<os.Signal, libꓸIntBox>>>))._<slice</*<-*/channel<@in.Pair<os.Signal, libꓸIntBox>>>>(out var _): {
        fmt.Println("receive");
        break;
    }
    case {} ᴛ0 when ᴛ0.AsGoType(typeof(slice<global::go.golib.SendChanᴅ<@in.Pair<os.Signal, libꓸIntBox>>>))._<slice<channel/*<-*/<@in.Pair<os.Signal, libꓸIntBox>>>>(out var _): {
        fmt.Println("send");
        break;
    }}

}

} // end main_package
