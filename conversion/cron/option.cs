namespace go.github.com.robfig.cron.v3;

using time = time_package;
using ꓸꓸꓸJobWrapper = variadic<cron_package.JobWrapper>;

partial class cron_package {

public delegate void Option(ж<Cron> _);

public static Option WithLocation(ж<time.Location> loc) {
    return [GoFunc("WithLocation.func1")] (ж<Cron> c) => {
        c.location = loc;
    };
}

public static Option WithSeconds() {
    return WithParser(NewParser(
        (ParseOption)((ParseOption)((ParseOption)((ParseOption)((ParseOption)((ParseOption)(Second | Minute) | Hour) | Dom) | Month) | Dow) | Descriptor)));
}

public static Option WithParser(ScheduleParser p) {
    return [GoFunc("WithParser.func1")] (ж<Cron> c) => {
        c.parser = p;
    };
}

public static Option WithChain(params ꓸꓸꓸJobWrapper wrappersʗp) {
    var wrappers = wrappersʗp.slice();

    var wrappersʗ1 = wrappers;
    return [GoFunc("WithChain.func1")] (ж<Cron> c) => {
        c.chain = NewChain(wrappersʗ1.ꓸꓸꓸ);
    };
}

public static Option WithLogger(Logger logger) {
    return [GoFunc("WithLogger.func1")] (ж<Cron> c) => {
        c.logger = logger;
    };
}

} // end cron_package
