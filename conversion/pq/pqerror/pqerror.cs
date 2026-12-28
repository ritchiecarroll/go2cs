namespace go.github.com.lib.pq;

partial class pqerror_package {

partial struct Code /*@string*/;

internal static @string Name⁔(/*this*/ Code ec) { return errorCodeNames[ec]; }

internal static Class Class⁔(/*this*/ Code ec) { return (Class)(@string)(ec[..2]); }

partial struct Class /*@string*/;

internal static @string Name⁔(/*this*/ Class ec) { return errorCodeNames[((Code)(@string)(ec + "000"u8))]; }

public static readonly @string SeverityFatal = "FATAL"u8;
public static readonly @string SeverityPanic = "PANIC"u8;
public static readonly @string SeverityWarning = "WARNING"u8;
public static readonly @string SeverityNotice = "NOTICE"u8;
public static readonly @string SeverityDebug = "DEBUG"u8;
public static readonly @string SeverityInfo = "INFO"u8;
public static readonly @string SeverityLog = "LOG"u8;

} // end pqerror_package
