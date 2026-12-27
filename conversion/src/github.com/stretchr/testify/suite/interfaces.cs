namespace go.github.com.stretchr.testify;

using testing = testing_package;

partial class suite_package {

partial interface TestingSuite {
    ж<testing.T> T();
    void SetT(ж<testing.T> _);
    void SetS(TestingSuite suite);
}

partial interface SetupAllSuite {
    void SetupSuite();
}

partial interface SetupTestSuite {
    void SetupTest();
}

partial interface TearDownAllSuite {
    void TearDownSuite();
}

partial interface TearDownTestSuite {
    void TearDownTest();
}

partial interface BeforeTest {
    void BeforeTest(@string suiteName, @string testName);
}

partial interface AfterTest {
    void AfterTest(@string suiteName, @string testName);
}

partial interface WithStats {
    void HandleStats(@string suiteName, ж<SuiteInformation> stats);
}

partial interface SetupSubTest {
    void SetupSubTest();
}

partial interface TearDownSubTest {
    void TearDownSubTest();
}

} // end suite_package
