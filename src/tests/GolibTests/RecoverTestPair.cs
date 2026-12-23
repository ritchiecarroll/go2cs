using System;
using go.golib;

// The namespace go2cs-gen writes its func-value pairs in (TwinGenerator.Pairs): golib knows a pair's Invoke by it.
namespace go2cs.TwinPairs;

internal sealed class RecoverTestPair(Action plain) : GoFuncPair
{
    public override Delegate Plain => plain;

    public override Delegate Twin => () => { plain(); return new GoTask(); };

    public void Invoke() => plain();
}
