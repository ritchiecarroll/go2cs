namespace go.PackageBelowCommand.mw.sub;

using sub = go.PackageBelowCommand.mw.sub_package;
using go.PackageBelowCommand.mw;

partial class deep_package {

public static nint Depth() { return 2; }

public static nint Twice(sub.Counter c) { return c.N * 2; }

} // end deep_package
