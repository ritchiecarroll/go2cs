namespace go.github.com.BurntSushi.toml;

using time = time_package;

partial class internal_package {

internal static nint localOffset = func([GoFunc("init.func1")] nint () => {
    var (_, o) = time.Now().Zone();
    return o;
})();
public static ж<time.Location> LocalDatetime = time.FixedZone("datetime-local", localOffset);
public static ж<time.Location> LocalDate = time.FixedZone("date-local", localOffset);
public static ж<time.Location> LocalTime = time.FixedZone("time-local", localOffset);

} // end internal_package
