global using tHelper = go.github.com.stretchr.testify.require_package.tHelperᴛ1;
global using ComparisonAssertionFunc = go.Actionꓸꓸꓸ<go.github.com.stretchr.testify.require_package.TestingT, object, object, object>;
global using ValueAssertionFunc = go.Actionꓸꓸꓸ<go.github.com.stretchr.testify.require_package.TestingT, object, object>;
global using BoolAssertionFunc = go.Actionꓸꓸꓸ<go.github.com.stretchr.testify.require_package.TestingT, bool, object>;
global using ErrorAssertionFunc = go.Actionꓸꓸꓸ<go.github.com.stretchr.testify.require_package.TestingT, go.error, object>;

namespace go.github.com.stretchr.testify;

using Δassert = global::go.github.com.stretchr.testify.assert_package;

partial class require_package {

partial interface TestingT :
    Δassert.TestingT
{
    void FailNow();
}

partial interface tHelperᴛ1 /*dyn*/ {
    void Helper();
}

} // end require_package
