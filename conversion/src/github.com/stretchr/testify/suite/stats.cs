namespace go.github.com.stretchr.testify;

using time = time_package;

partial class suite_package {

partial struct SuiteInformation {
    public time.Time Start, End;
    public map<@string, ж<TestInformation>> TestStats;
}

partial struct TestInformation {
    public @string TestName;
    public time.Time Start, End;
    public bool Passed;
}

internal static ж<SuiteInformation> newSuiteInformation() {
    return Ꮡ(new SuiteInformation(
        TestStats: new map<@string, ж<TestInformation>>()
    ));
}

internal static void start⁔(/*this*/ ж<SuiteInformation> Ꮡs, @string testName) {
    ref var s = ref Ꮡs.DerefOrNull();

    if (Ꮡs == nil) {
        return;
    }
    var evalᴛ1 = time.Now();
    s.TestStats[testName] = Ꮡ(new TestInformation(
        TestName: testName,
        Start: evalᴛ1
    ));
}

internal static void end⁔(/*this*/ ж<SuiteInformation> Ꮡs, @string testName, bool passed) {
    ref var s = ref Ꮡs.DerefOrNull();

    if (Ꮡs == nil) {
        return;
    }
    var evalᴛ1 = time.Now();
    s.TestStats[testName].End = evalᴛ1;
    s.TestStats[testName].Passed = passed;
}

internal static bool Passed⁔(/*this*/ ref SuiteInformation s) {
    foreach (var (_, stats) in s.TestStats) {
        if (!stats.Passed) {
            return false;
        }
    }

    return true;
}

} // end suite_package
