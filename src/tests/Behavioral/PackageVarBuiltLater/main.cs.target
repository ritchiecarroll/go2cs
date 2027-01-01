namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δregexp = regexp_package;

partial class main_package {

partial interface codec {
    @string encode(@string s);
}
partial struct plain {
}
partial struct async {
}

internal static @string encode(this plain _, @string s) {
    if (spaces == nil) {
        return s + " (no pattern yet)"u8;
    }

    return spaces.ReplaceAllString(s, "_");
}

internal static partial @string encode(this async _, @string s) {
    var c = new channel<@string>(0);
    var cʗ1 = c;
    goǃ([GoFunc("async.encode.func1")] () => {
        cʗ1.ᐸꟷ(new plain().encode(s));
    });
    return ᐸꟷ(c);
}

internal static partial @string title(codec c) { return c.encode("a b c"); }

internal static map<@string, codec> codecs = new map<@string, codec>{["plain"] = new plain(), ["async"] = new async(), ["state"] = new state()};
internal static @string banner;
internal static void initᴛbanner() { banner = title(codecs["plain"]); }
internal static @string early;
internal static void initᴛearly() { early = title(codecs["state"]); }
internal static ж<Δregexp.Regexp> spaces;
internal static void initᴛspaces() { spaces = Δregexp.MustCompile(@"\s+"); }

partial interface hook {
    nint on(@string k);
}
partial struct counter {
}

internal static nint on(this counter _, @string k) {
    if (seen == nil) {
        seen = new map<@string, nint>{};
    }

    seen[k]++;
    return len(seen);
}

internal static partial nint fire(hook h, @string k) { return h.on(k); }

internal static nint one;
internal static void initᴛone() { one = fire(new counter(), "one"); }
internal static map<@string, nint> seen;
internal static void initᴛseen() { seen = new map<@string, nint>(); }
internal static nint two;
internal static void initᴛtwo() { two = fire(new counter(), "two"); }

partial struct cfg {
    internal nint n;
    internal map<@string, nint> m;
    internal error e;
}
partial struct num /*num:nint*/;
partial struct table /*map[@string, nint]*/;

internal static nint get(this cfg c) { return c.n; }
internal static @string String(this num n) { return "num"; }
internal static nint same() { return 1; }
internal static nint generic<T>() { return 1; }

internal static nint @base = 7;

internal static nint linkedNumber = 5;
internal static @string linkedText = "s";
internal static slice<byte> linkedBytes = slice<byte>("abc"u8);
internal static slice<rune> linkedRunes = slice<rune>((@string)"abc");
internal static num linkedConversion = ((num)3);
internal static error linkedError = errors.New("e");
internal static Func<nint> linkedLiteral = [GoFunc("init.func1")] () => @base;
internal static Func<nint> linkedFunc = same;
internal static Func<nint> linkedInstance = generic<nint>;
internal static Func<cfg, nint> linkedMethodExpr = ((Func<cfg, nint>)(main_package.get));
internal static ж<cfg> linkedPointer = Ꮡ(new cfg(n: 1, e: errors.New("x")));
internal static ж<cfg> linkedEmptyPointer = Ꮡ(new cfg());
internal static slice<nint> linkedSlice = [1, 2];
internal static slice<@string> linkedEmptySlice = [];
internal static slice<ж<cfg>> linkedPointers = [Ꮡ(new cfg(n: 1)), default];
internal static any linkedInterface = (nint)5;
internal static fmt.Stringer linkedNamed = ((num)1);

internal static map<@string, nint> runTimeMap;
internal static void initᴛrunTimeMap() { runTimeMap = new map<@string, nint>(); }
internal static map<@string, nint> runTimeMapLiteral;
internal static void initᴛrunTimeMapLiteral() { runTimeMapLiteral = new map<@string, nint>{["a"] = 1}; }
internal static map<@string, nint> runTimeEmptyMap;
internal static void initᴛrunTimeEmptyMap() { runTimeEmptyMap = new map<@string, nint>{}; }
internal static table runTimeNamedMap;
internal static void initᴛrunTimeNamedMap() { runTimeNamedMap = ((table)new map<@string, nint>{}); }
internal static channel<nint> runTimeChan;
internal static void initᴛrunTimeChan() { runTimeChan = new channel<nint>(0); }
internal static slice<nint> runTimeSlice;
internal static void initᴛrunTimeSlice() { runTimeSlice = new slice<nint>(3); }
internal static ж<cfg> runTimeNew;
internal static void initᴛrunTimeNew() { runTimeNew = @new<cfg>(); }
internal static error runTimeErrorf;
internal static void initᴛrunTimeErrorf() { runTimeErrorf = fmt.Errorf("e %d"u8, (nint)1); }
internal static readonly ж<cfg> ᏑrunTimeStruct = new StaticBox<cfg>(default(cfg));
internal static ref cfg runTimeStruct => ref ((StaticBox<cfg>)ᏑrunTimeStruct).ValueSlot;
internal static void initᴛrunTimeStruct() { runTimeStruct = new cfg(m: new map<@string, nint>()); }
internal static readonly ж<nint> ᏑrunTimeCopy = new StaticBox<nint>(default(nint));
internal static ref nint runTimeCopy => ref ((StaticBox<nint>)ᏑrunTimeCopy).ValueSlot;
internal static void initᴛrunTimeCopy() { runTimeCopy = @base; }
internal static nint runTimeSum;
internal static void initᴛrunTimeSum() { runTimeSum = @base + 1; }
internal static num runTimeConversion;
internal static void initᴛrunTimeConversion() { runTimeConversion = ((num)@base); }
internal static slice<nint> runTimeSliced;
internal static void initᴛrunTimeSliced() { runTimeSliced = bothArray[..]; }
internal static Func<nint> runTimeMethodValue;
internal static void initᴛrunTimeMethodValue() {
    var recvᴛ1 = runTimeStruct;
    runTimeMethodValue = [GoWrapper("cfg.get-fm")] () => recvᴛ1.get();
}
internal static byte runTimeIndex;
internal static void initᴛrunTimeIndex() { runTimeIndex = linkedText[0]; }
internal static @string runTimeString;
internal static void initᴛrunTimeString() { runTimeString = ((@string)linkedBytes); }

internal static array<nint> bothArray = array<nint>([1, @base]);

internal static ж<nint> linkedAddress = ᏑrunTimeCopy;
internal static ж<nint> linkedFieldAddress = ᏑrunTimeStruct.Ꮡn;

partial struct state {
}

internal static @string encode(this state _Δp0, @string _Δp1) {
    return fmt.Sprintln("linked", linkedNumber, linkedText, len(linkedBytes), len(linkedRunes), linkedConversion, linkedError != nil) + fmt.Sprintln("linked funcs", linkedLiteral != nil, linkedFunc != nil, linkedInstance != nil, linkedMethodExpr != nil) + fmt.Sprintln("linked pointers", linkedAddress != nil, linkedFieldAddress != nil, linkedPointer != nil && linkedPointer.e != nil, linkedEmptyPointer != nil) + fmt.Sprintln("linked slices", len(linkedSlice), linkedEmptySlice != nil, len(linkedPointers), linkedInterface != nil, linkedNamed != nil) + fmt.Sprintln("run time maps", runTimeMap != nil, runTimeMapLiteral != nil, runTimeEmptyMap != nil, runTimeNamedMap != nil, runTimeStruct.m != nil) + fmt.Sprintln("run time", runTimeChan != nil, runTimeSlice != nil, runTimeNew != nil, runTimeErrorf != nil, runTimeSliced != nil, runTimeMethodValue != nil) + fmt.Sprintln("run time values", runTimeCopy, runTimeSum, (nint)runTimeConversion, runTimeIndex, runTimeString == ""u8);
}

internal static partial void main() {
    var evalᴛ1 = title(codecs["async"]);
    fmt.Println(banner, "|", evalᴛ1);
    fmt.Println(one, two, len(seen), seen["one"]);
    fmt.Print(early);
    fmt.Print(title(codecs["state"]));

    (linkedAddress.Value, linkedFieldAddress.Value) = (11, 12);
    var evalᴛ2 = runTimeMethodValue();
    fmt.Println(runTimeCopy, runTimeStruct.n, evalᴛ2);
}

} // end main_package
