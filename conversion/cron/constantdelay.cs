namespace go.github.com.robfig.cron.v3;

using time = time_package;

partial class cron_package {

partial struct ConstantDelaySchedule {
    public time.Duration Delay;
}

public static ConstantDelaySchedule Every(time.Duration duration) {
    if (duration < time.Second) {
        duration = time.Second;
    }
    return new ConstantDelaySchedule(
        Delay: duration - ((time.Duration)duration.Nanoseconds()) % time.Second
    );
}

internal static time.Time Next⁔(/*this*/ ConstantDelaySchedule schedule, time.Time t) {
    return t.Add(schedule.Delay - ((time.Duration)(int64)t.Nanosecond()) * time.Nanosecond);
}

} // end cron_package
