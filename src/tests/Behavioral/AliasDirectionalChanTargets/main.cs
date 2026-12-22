global using Senders = go.slice<go.channel/*<-*/<go.main_package.Job>>;
global using Receivers = go.slice<go./*<-*/channel<go.main_package.Job>>;
global using Pair = go.array<go.channel/*<-*/<go.main_package.Job>>;
global using Outbox = go.main_package.Box<go.channel/*<-*/<go.main_package.Job>>;
global using Duo = go.main_package.Two<go.channel/*<-*/<go.main_package.Job>, go./*<-*/channel<go.main_package.Job>>;
global using Outboxes = go.map<go.@string, go.main_package.Box<go.channel/*<-*/<go.main_package.Job>>>;
global using Inboxes = go.map<go.@string, go.slice<go./*<-*/channel<go.main_package.Job>>>;

namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Job {
    internal nint id;
}

partial struct Box<T> {
    internal T v;
}

partial struct Two<A, B> {
    internal A a;
    internal B b;
}

internal static void fill(Senders s, nint n) {
    foreach (var (i, c) in range(s)) {
        c.ᐸꟷ(new Job(n + i));
    }
}

internal static void main() {
    var chans = slice<channel<Job>>([new channel<Job>(1), new channel<Job>(1)]);

    Senders s = default;
    Receivers r = default;

    foreach (var (_, c) in range(chans)) {
        s = append(s, c.AsSendOnly());
        r = append(r, c.AsRecvOnly());
    }

    fill(s, 10);

    foreach (var (_, c) in range(r)) {
        fmt.Println("receivers:", (ᐸꟷ(c)).id);
    }

    var p = array<channel/*<-*/<Job>>([chans[0].AsSendOnly(), chans[1].AsSendOnly()]);
    p[0].ᐸꟷ(new Job(20));
    p[1].ᐸꟷ(new Job(21));
    fmt.Println("pair:", (ᐸꟷ(chans[0])).id, (ᐸꟷ(chans[1])).id);

    var @out = new Outbox(v: chans[0].AsSendOnly());
    @out.v.ᐸꟷ(new Job(30));
    fmt.Println("outbox:", (ᐸꟷ(chans[0])).id);

    var d = new Duo(a: chans[0].AsSendOnly(), b: chans[1].AsRecvOnly());
    d.a.ᐸꟷ(new Job(40));
    chans[1].ᐸꟷ(new Job(41));
    fmt.Println("duo:", (ᐸꟷ(chans[0])).id, (ᐸꟷ(d.b)).id);

    var boxes = new Outboxes{["a"] = new(v: chans[1].AsSendOnly())};
    boxes["a"].v.ᐸꟷ(new Job(50));
    fmt.Println("outboxes:", (ᐸꟷ(chans[1])).id, len(boxes));

    var @in = new Inboxes{["r"] = r};
    chans[0].ᐸꟷ(new Job(60));
    fmt.Println("inboxes:", (ᐸꟷ(@in["r"][0])).id, len(@in["r"]));
}

} // end main_package
