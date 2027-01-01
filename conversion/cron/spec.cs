namespace go.github.com.robfig.cron.v3;

using time = time_package;

partial class cron_package {

partial struct SpecSchedule {
    public uint64 Second, Minute, Hour, Dom, Month, Dow;
    public ж<time.Location> Location;
}

partial struct bounds {
    internal nuint min, max;
    internal map<@string, nuint> names;
}

internal static bounds seconds = new bounds(0, 59, default);
internal static bounds minutes = new bounds(0, 59, default);
internal static bounds hours = new bounds(0, 23, default);
internal static bounds dom = new bounds(1, 31, default);
[GoLazy] partial class lazyᴛmonths { internal static bounds months = new bounds(1, 12, new map<@string, nuint>{
    ["jan"] = 1,
    ["feb"] = 2,
    ["mar"] = 3,
    ["apr"] = 4,
    ["may"] = 5,
    ["jun"] = 6,
    ["jul"] = 7,
    ["aug"] = 8,
    ["sep"] = 9,
    ["oct"] = 10,
    ["nov"] = 11,
    ["dec"] = 12
}
); }
[GoLazy] partial class lazyᴛdow { internal static bounds dow = new bounds(0, 6, new map<@string, nuint>{
    ["sun"] = 0,
    ["mon"] = 1,
    ["tue"] = 2,
    ["wed"] = 3,
    ["thu"] = 4,
    ["fri"] = 5,
    ["sat"] = 6
}
); }

internal static UntypedInt starBit => /* 1 << 63 */ 9223372036854775808;

internal static time.Time Next⁔(/*this*/ ж<SpecSchedule> Ꮡs, time.Time t) {
    ref var s = ref Ꮡs.DerefOrNull();

    var origLocation = t.Location();
    var loc = s.Location;
    if (loc == time.Local) {
        loc = t.Location();
    }
    if (s.Location != time.Local) {
        t = t.In(s.Location);
    }

    t = t.Add(1 * time.Second - ((time.Duration)(int64)t.Nanosecond()) * time.Nanosecond);

    var added = false;

    nint yearLimit = t.Year() + 5;

WRAP:
    if (t.Year() > yearLimit) {
        return new time.Time();
    }

    while ((((uint64)1).Lsh((nuint)t.Month()) & s.Month) == 0) {
        if (!added) {
            added = true;
            t = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, loc);
        }
        t = t.AddDate(0, 1, 0);

        if (t.Month() == time.January) {
            goto WRAP;
        }
    }

    while (!dayMatches(ref (Ꮡs).DerefOrNull(), t)) {
        if (!added) {
            added = true;
            t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc);
        }
        t = t.AddDate(0, 0, 1);
        if (t.Hour() != 0) {
            if (t.Hour() > 12) {
                t = t.Add(((time.Duration)(int64)(24 - t.Hour())) * time.Hour);
            } else {
                t = t.Add(((time.Duration)(int64)(-t.Hour())) * time.Hour);
            }
        }

        if (t.Day() == 1) {
            goto WRAP;
        }
    }

    while ((((uint64)1).Lsh((nuint)t.Hour()) & s.Hour) == 0) {
        if (!added) {
            added = true;
            t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, loc);
        }
        t = t.Add((time.Duration)(3600000000000L));

        if (t.Hour() == 0) {
            goto WRAP;
        }
    }

    while ((((uint64)1).Lsh((nuint)t.Minute()) & s.Minute) == 0) {
        if (!added) {
            added = true;
            t = t.Truncate(time.Minute);
        }
        t = t.Add((time.Duration)(60000000000L));

        if (t.Minute() == 0) {
            goto WRAP;
        }
    }

    while ((((uint64)1).Lsh((nuint)t.Second()) & s.Second) == 0) {
        if (!added) {
            added = true;
            t = t.Truncate(time.Second);
        }
        t = t.Add(1 * time.Second);

        if (t.Second() == 0) {
            goto WRAP;
        }
    }

    return t.In(origLocation);
}

internal static bool dayMatches(ref SpecSchedule s, time.Time t) {
    bool domMatch = (((uint64)1).Lsh((nuint)t.Day()) & s.Dom) > 0;
    bool dowMatch = (((uint64)1).Lsh((nuint)t.Weekday()) & s.Dow) > 0;
    if ((s.Dom & (uint64)starBit) > 0 || (s.Dow & (uint64)starBit) > 0) {
        return domMatch && dowMatch;
    }
    return domMatch || dowMatch;
}

} // end cron_package
