namespace go;

using fmt = fmt_package;
using sort = sort_package;
using time = time_package;

partial class main_package {

internal static Func<bool> onScheduler;

internal static partial bool scheduled() {
    if (onScheduler == nil) {
        return true;
    }

    return onScheduler();
}

internal static readonly @string prefix = "label-"u8;

internal static void labeled(channel<EmptyStruct> gate, @string s, channel/*<-*/<@string> @out) {
    ᐸꟷ(gate);
    @out.ᐸꟷ(fmt.Sprintf("%s on the scheduler: %v"u8, s, scheduled()));
}

internal static void worker(channel<EmptyStruct> gate, time.Duration d, channel/*<-*/<@string> @out) {
    ᐸꟷ(gate);
    @out.ᐸꟷ(fmt.Sprintf("%v on the scheduler: %v"u8, d, scheduled()));
}

internal static partial void main() {
    var gate = new channel<EmptyStruct>(0);
    var @out = new channel<@string>(0);
    var d = 3 * time.Millisecond;

    goǃ((ᴛ1, ᴛ2) => worker(ᴛ1, time.Second, ᴛ2), gate, @out.AsSendOnly());
    goǃ((ᴛ1, ᴛ2) => worker(ᴛ1, 2 * time.Millisecond, ᴛ2), gate, @out.AsSendOnly());
    goǃ(worker, gate, d, @out.AsSendOnly());
    goǃ((ᴛ1, ᴛ2) => labeled(ᴛ1, time.RFC3339, ᴛ2), gate, @out.AsSendOnly());
    goǃ((ᴛ1, ᴛ2) => labeled(ᴛ1, prefix + "x", ᴛ2), gate, @out.AsSendOnly());

    close(gate);

    var lines = slice<@string>([ᐸꟷ(@out), ᐸꟷ(@out), ᐸꟷ(@out), ᐸꟷ(@out), ᐸꟷ(@out)]);
    sort.Strings(lines);

    foreach (var (_, line) in range(lines)) {
        fmt.Println(line);
    }
}

} // end main_package
