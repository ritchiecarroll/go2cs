namespace go;

using fmt = fmt_package;
using Δmath = math_package;
using time = time_package;
using lib = ForeignValueConstraintBody.lib_package;
using ForeignValueConstraintBody;

partial class main_package {

partial struct own /*num:nint*/;

internal static @string String(this own o) { return fmt.Sprint("own", (nint)o); }

internal delegate @string label();

internal static partial @string String(this label l) { return "label "u8 + l(); }

internal static void main() {
    fmt.Println(lib.Strings<lib.Stringer>(new time_DurationᴠStringer(time.Second), new time_DurationᴠStringer((time.Duration)(120000000000L))), lib.Strings((lib.ID)1), lib.Strings((own)3));
    fmt.Println(lib.Strings<lib.Stringer>(new lib_NamerᴠStringer(new lib.Namer([GoFunc("main.func1")] () => "named"))), lib.Strings<lib.Stringer>());
    fmt.Println(lib.Longest<lib.Stringer>(builtin.widen<time.Duration, lib.Stringer>(slice<time.Duration>([time.Second, 1500 * time.Millisecond, time.Hour]), elemᴛ0 => new time_DurationᴠStringer(elemᴛ0))));

    fmt.Println(lib.Count<lib.Keyed>(new lib_IDᴠKeyed(((lib.ID)1)), new lib_IDᴠKeyed(((lib.ID)1)), new lib_IDᴠKeyed(((lib.ID)2))), lib.Count<lib.Keyed>(new time_DurationᴠKeyed(time.Second), new time_DurationᴠKeyed(time.Second), new time_DurationᴠKeyed(time.Minute)), lib.Count((own)1, (own)1));
    fmt.Println(lib.Count<lib.Keyed>(new lib_PointᴠKeyed(new lib.Point(X: 1)), new lib_PointᴠKeyed(new lib.Point(Y: 1)), new lib_PointᴠKeyed(new lib.Point(X: 1))), lib.Count<lib.Keyed>(new time_TimeᴠKeyed(time.Unix(1, 0).UTC()), new time_TimeᴠKeyed(time.Unix(1, 0).UTC())));

    var (nan, zero) = ((lib.Reading)Δmath.NaN(), 0.0D);
    fmt.Println(lib.Count<lib.Keyed>(new lib_ReadingᴠKeyed(nan), new lib_ReadingᴠKeyed(nan)), lib.Count<lib.Keyed>(new lib_ReadingᴠKeyed(((lib.Reading)zero)), new lib_ReadingᴠKeyed(((lib.Reading)(-zero)))));

    var (ᴛ1, ᴛ2) = lib.Most<lib.Keyed>(builtin.widen<time.Weekday, lib.Keyed>(slice<time.Weekday>([time.Monday, time.Friday, time.Friday]), elemᴛ0 => new time_WeekdayᴠKeyed(elemᴛ0)));
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(lib.Distinct<lib.Keyed>(builtin.widen<time.Month, lib.Keyed>(slice<time.Month>([3, 1, 3]), elemᴛ0 => new time_MonthᴠKeyed(elemᴛ0))), lib.Distinct<lib.Keyed>(builtin.widen<lib.ID, lib.Keyed>(slice<lib.ID>([2, 2]), elemᴛ0 => new lib_IDᴠKeyed(elemᴛ0))), lib.Distinct<lib.Keyed>(builtin.widen<lib.Reading, lib.Keyed>(slice<lib.Reading>([nan, nan]), elemᴛ0 => new lib_ReadingᴠKeyed(elemᴛ0))));

    var last = lib.Last<lib.Keyed>(new time_DurationᴠKeyed(time.Second), new time_DurationᴠKeyed((time.Duration)(90000000000L)))._<time.Duration>();
    fmt.Println(last.Minutes(), lib.Last<lib.Keyed>(new lib_PointᴠKeyed(new lib.Point(X: 1)), new lib_PointᴠKeyed(new lib.Point(Y: 2)))._<lib.Point>().Y, lib.Last((own)1, (own)2) + 1);

    fmt.Println(lib.Spelled<lib.Stringer>(builtin.widen<time.Duration, lib.Stringer>(slice<time.Duration>([time.Second, 1500 * time.Millisecond]), elemᴛ0 => new time_DurationᴠStringer(elemᴛ0))), lib.Spelled(slice<own>([4])));
    fmt.Println(lib.IndexEqual<lib.ID, lib.EqualerΔshapeOf<lib.ID, lib.ID>>(slice<lib.ID>([1, 2]), (lib.ID)12), lib.IndexEqual<time.Time, lib.EqualerΔshapeDyn<time.Time, time.Time>>(slice<time.Time>([time.Unix(1, 0), time.Unix(2, 0).UTC()]), time.Unix(2, 0)));

    @string name = "a";
    var next = [GoFunc("main.func2")] @string () => {
        name += "b"u8;
        return name;
    };
    fmt.Println(lib.Strings<lib.Stringer>(new lib_NamerᴠStringer(new lib.Namer([GoFunc("main.func3")] () => name)), new lib_NamerᴠStringer((next is {} fnᴛ1 ? new lib.Namer(fnᴛ1) : null)), new lib_NamerᴠStringer((next is {} fnᴛ2 ? new lib.Namer(fnᴛ2) : null))), lib.Strings<lib.Stringer>(new labelᴠStringer((next is {} fnᴛ3 ? new label(fnᴛ3) : null))), name);
    fmt.Println(lib.Strings<lib.Marks>(slice<nint>([1, 2]), (lib.Marks)(default)), lib.Strings<lib.Stringer>(new lib_PipeᴠStringer<@string>(new lib.Pipe<@string>([GoFunc("main.func4")] (@string s) => s))));
}

} // end main_package
