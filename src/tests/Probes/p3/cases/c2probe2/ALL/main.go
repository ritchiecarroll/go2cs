package main

import "fmt"

type message interface{ describe() string }

type AccessViolationException struct{ v int }
func (x AccessViolationException) describe() string { return fmt.Sprint("AccessViolationException ", x.v) }

type Action struct{ v int }
func (x *Action) describe() string { return fmt.Sprint("Action ", x.v) }

type Activator struct{ v int }
func (x Activator) describe() string { return fmt.Sprint("Activator ", x.v) }

type AggregateException struct{ v int }
func (x *AggregateException) describe() string { return fmt.Sprint("AggregateException ", x.v) }

type AppContext struct{ v int }
func (x AppContext) describe() string { return fmt.Sprint("AppContext ", x.v) }

type AppDomain struct{ v int }
func (x *AppDomain) describe() string { return fmt.Sprint("AppDomain ", x.v) }

type AppDomainSetup struct{ v int }
func (x AppDomainSetup) describe() string { return fmt.Sprint("AppDomainSetup ", x.v) }

type AppDomainUnloadedException struct{ v int }
func (x *AppDomainUnloadedException) describe() string { return fmt.Sprint("AppDomainUnloadedException ", x.v) }

type ApplicationException struct{ v int }
func (x ApplicationException) describe() string { return fmt.Sprint("ApplicationException ", x.v) }

type ApplicationId struct{ v int }
func (x *ApplicationId) describe() string { return fmt.Sprint("ApplicationId ", x.v) }

type ArgIterator struct{ v int }
func (x ArgIterator) describe() string { return fmt.Sprint("ArgIterator ", x.v) }

type ArgumentException struct{ v int }
func (x *ArgumentException) describe() string { return fmt.Sprint("ArgumentException ", x.v) }

type ArgumentNullException struct{ v int }
func (x ArgumentNullException) describe() string { return fmt.Sprint("ArgumentNullException ", x.v) }

type ArgumentOutOfRangeException struct{ v int }
func (x *ArgumentOutOfRangeException) describe() string { return fmt.Sprint("ArgumentOutOfRangeException ", x.v) }

type ArithmeticException struct{ v int }
func (x ArithmeticException) describe() string { return fmt.Sprint("ArithmeticException ", x.v) }

type Array struct{ v int }
func (x *Array) describe() string { return fmt.Sprint("Array ", x.v) }

type ArraySegment struct{ v int }
func (x ArraySegment) describe() string { return fmt.Sprint("ArraySegment ", x.v) }

type ArrayTypeMismatchException struct{ v int }
func (x *ArrayTypeMismatchException) describe() string { return fmt.Sprint("ArrayTypeMismatchException ", x.v) }

type AssemblyLoadEventArgs struct{ v int }
func (x AssemblyLoadEventArgs) describe() string { return fmt.Sprint("AssemblyLoadEventArgs ", x.v) }

type AssemblyLoadEventHandler struct{ v int }
func (x *AssemblyLoadEventHandler) describe() string { return fmt.Sprint("AssemblyLoadEventHandler ", x.v) }

type AsyncCallback struct{ v int }
func (x AsyncCallback) describe() string { return fmt.Sprint("AsyncCallback ", x.v) }

type Attribute struct{ v int }
func (x *Attribute) describe() string { return fmt.Sprint("Attribute ", x.v) }

type AttributeTargets struct{ v int }
func (x AttributeTargets) describe() string { return fmt.Sprint("AttributeTargets ", x.v) }

type AttributeUsageAttribute struct{ v int }
func (x *AttributeUsageAttribute) describe() string { return fmt.Sprint("AttributeUsageAttribute ", x.v) }

type BadImageFormatException struct{ v int }
func (x BadImageFormatException) describe() string { return fmt.Sprint("BadImageFormatException ", x.v) }

type Base64FormattingOptions struct{ v int }
func (x *Base64FormattingOptions) describe() string { return fmt.Sprint("Base64FormattingOptions ", x.v) }

type BigInteger struct{ v int }
func (x BigInteger) describe() string { return fmt.Sprint("BigInteger ", x.v) }

type BitConverter struct{ v int }
func (x *BitConverter) describe() string { return fmt.Sprint("BitConverter ", x.v) }

type BitOperations struct{ v int }
func (x BitOperations) describe() string { return fmt.Sprint("BitOperations ", x.v) }

type Boolean struct{ v int }
func (x *Boolean) describe() string { return fmt.Sprint("Boolean ", x.v) }

type Buffer struct{ v int }
func (x Buffer) describe() string { return fmt.Sprint("Buffer ", x.v) }

type Byte struct{ v int }
func (x *Byte) describe() string { return fmt.Sprint("Byte ", x.v) }

type CLSCompliantAttribute struct{ v int }
func (x CLSCompliantAttribute) describe() string { return fmt.Sprint("CLSCompliantAttribute ", x.v) }

type CannotUnloadAppDomainException struct{ v int }
func (x *CannotUnloadAppDomainException) describe() string { return fmt.Sprint("CannotUnloadAppDomainException ", x.v) }

type Char struct{ v int }
func (x Char) describe() string { return fmt.Sprint("Char ", x.v) }

type CharEnumerator struct{ v int }
func (x *CharEnumerator) describe() string { return fmt.Sprint("CharEnumerator ", x.v) }

type Comparison struct{ v int }
func (x Comparison) describe() string { return fmt.Sprint("Comparison ", x.v) }

type Complex struct{ v int }
func (x *Complex) describe() string { return fmt.Sprint("Complex ", x.v) }

type Console struct{ v int }
func (x Console) describe() string { return fmt.Sprint("Console ", x.v) }

type ConsoleCancelEventArgs struct{ v int }
func (x *ConsoleCancelEventArgs) describe() string { return fmt.Sprint("ConsoleCancelEventArgs ", x.v) }

type ConsoleCancelEventHandler struct{ v int }
func (x ConsoleCancelEventHandler) describe() string { return fmt.Sprint("ConsoleCancelEventHandler ", x.v) }

type ConsoleColor struct{ v int }
func (x *ConsoleColor) describe() string { return fmt.Sprint("ConsoleColor ", x.v) }

type ConsoleKey struct{ v int }
func (x ConsoleKey) describe() string { return fmt.Sprint("ConsoleKey ", x.v) }

type ConsoleKeyInfo struct{ v int }
func (x *ConsoleKeyInfo) describe() string { return fmt.Sprint("ConsoleKeyInfo ", x.v) }

type ConsoleModifiers struct{ v int }
func (x ConsoleModifiers) describe() string { return fmt.Sprint("ConsoleModifiers ", x.v) }

type ConsoleSpecialKey struct{ v int }
func (x *ConsoleSpecialKey) describe() string { return fmt.Sprint("ConsoleSpecialKey ", x.v) }

type ContextBoundObject struct{ v int }
func (x ContextBoundObject) describe() string { return fmt.Sprint("ContextBoundObject ", x.v) }

type ContextMarshalException struct{ v int }
func (x *ContextMarshalException) describe() string { return fmt.Sprint("ContextMarshalException ", x.v) }

type ContextStaticAttribute struct{ v int }
func (x ContextStaticAttribute) describe() string { return fmt.Sprint("ContextStaticAttribute ", x.v) }

type Convert struct{ v int }
func (x *Convert) describe() string { return fmt.Sprint("Convert ", x.v) }

type Converter struct{ v int }
func (x Converter) describe() string { return fmt.Sprint("Converter ", x.v) }

type CultureAwareComparer struct{ v int }
func (x *CultureAwareComparer) describe() string { return fmt.Sprint("CultureAwareComparer ", x.v) }

type DBNull struct{ v int }
func (x DBNull) describe() string { return fmt.Sprint("DBNull ", x.v) }

type DataMisalignedException struct{ v int }
func (x *DataMisalignedException) describe() string { return fmt.Sprint("DataMisalignedException ", x.v) }

type DateOnly struct{ v int }
func (x DateOnly) describe() string { return fmt.Sprint("DateOnly ", x.v) }

type DateTime struct{ v int }
func (x *DateTime) describe() string { return fmt.Sprint("DateTime ", x.v) }

type DateTimeKind struct{ v int }
func (x DateTimeKind) describe() string { return fmt.Sprint("DateTimeKind ", x.v) }

type DateTimeOffset struct{ v int }
func (x *DateTimeOffset) describe() string { return fmt.Sprint("DateTimeOffset ", x.v) }

type DayOfWeek struct{ v int }
func (x DayOfWeek) describe() string { return fmt.Sprint("DayOfWeek ", x.v) }

type Decimal struct{ v int }
func (x *Decimal) describe() string { return fmt.Sprint("Decimal ", x.v) }

type Delegate struct{ v int }
func (x Delegate) describe() string { return fmt.Sprint("Delegate ", x.v) }

type DivideByZeroException struct{ v int }
func (x *DivideByZeroException) describe() string { return fmt.Sprint("DivideByZeroException ", x.v) }

type DllNotFoundException struct{ v int }
func (x DllNotFoundException) describe() string { return fmt.Sprint("DllNotFoundException ", x.v) }

type Double struct{ v int }
func (x *Double) describe() string { return fmt.Sprint("Double ", x.v) }

type DuplicateWaitObjectException struct{ v int }
func (x DuplicateWaitObjectException) describe() string { return fmt.Sprint("DuplicateWaitObjectException ", x.v) }

type EntryPointNotFoundException struct{ v int }
func (x *EntryPointNotFoundException) describe() string { return fmt.Sprint("EntryPointNotFoundException ", x.v) }

type Enum struct{ v int }
func (x Enum) describe() string { return fmt.Sprint("Enum ", x.v) }

type Environment struct{ v int }
func (x *Environment) describe() string { return fmt.Sprint("Environment ", x.v) }

type EnvironmentVariableTarget struct{ v int }
func (x EnvironmentVariableTarget) describe() string { return fmt.Sprint("EnvironmentVariableTarget ", x.v) }

type EventArgs struct{ v int }
func (x *EventArgs) describe() string { return fmt.Sprint("EventArgs ", x.v) }

type EventHandler struct{ v int }
func (x EventHandler) describe() string { return fmt.Sprint("EventHandler ", x.v) }

type Exception struct{ v int }
func (x *Exception) describe() string { return fmt.Sprint("Exception ", x.v) }

type ExecutionEngineException struct{ v int }
func (x ExecutionEngineException) describe() string { return fmt.Sprint("ExecutionEngineException ", x.v) }

type FieldAccessException struct{ v int }
func (x *FieldAccessException) describe() string { return fmt.Sprint("FieldAccessException ", x.v) }

type FileStyleUriParser struct{ v int }
func (x FileStyleUriParser) describe() string { return fmt.Sprint("FileStyleUriParser ", x.v) }

type FlagsAttribute struct{ v int }
func (x *FlagsAttribute) describe() string { return fmt.Sprint("FlagsAttribute ", x.v) }

type FormatException struct{ v int }
func (x FormatException) describe() string { return fmt.Sprint("FormatException ", x.v) }

type FormattableString struct{ v int }
func (x *FormattableString) describe() string { return fmt.Sprint("FormattableString ", x.v) }

type FtpStyleUriParser struct{ v int }
func (x FtpStyleUriParser) describe() string { return fmt.Sprint("FtpStyleUriParser ", x.v) }

type Func struct{ v int }
func (x *Func) describe() string { return fmt.Sprint("Func ", x.v) }

type GC struct{ v int }
func (x GC) describe() string { return fmt.Sprint("GC ", x.v) }

type GCCollectionMode struct{ v int }
func (x *GCCollectionMode) describe() string { return fmt.Sprint("GCCollectionMode ", x.v) }

type GCGenerationInfo struct{ v int }
func (x GCGenerationInfo) describe() string { return fmt.Sprint("GCGenerationInfo ", x.v) }

type GCKind struct{ v int }
func (x *GCKind) describe() string { return fmt.Sprint("GCKind ", x.v) }

type GCMemoryInfo struct{ v int }
func (x GCMemoryInfo) describe() string { return fmt.Sprint("GCMemoryInfo ", x.v) }

type GCNotificationStatus struct{ v int }
func (x *GCNotificationStatus) describe() string { return fmt.Sprint("GCNotificationStatus ", x.v) }

type GenericUriParser struct{ v int }
func (x GenericUriParser) describe() string { return fmt.Sprint("GenericUriParser ", x.v) }

type GenericUriParserOptions struct{ v int }
func (x *GenericUriParserOptions) describe() string { return fmt.Sprint("GenericUriParserOptions ", x.v) }

type GopherStyleUriParser struct{ v int }
func (x GopherStyleUriParser) describe() string { return fmt.Sprint("GopherStyleUriParser ", x.v) }

type Guid struct{ v int }
func (x *Guid) describe() string { return fmt.Sprint("Guid ", x.v) }

type Half struct{ v int }
func (x Half) describe() string { return fmt.Sprint("Half ", x.v) }

type HashCode struct{ v int }
func (x *HashCode) describe() string { return fmt.Sprint("HashCode ", x.v) }

type HttpStyleUriParser struct{ v int }
func (x HttpStyleUriParser) describe() string { return fmt.Sprint("HttpStyleUriParser ", x.v) }

type IAdditionOperators struct{ v int }
func (x *IAdditionOperators) describe() string { return fmt.Sprint("IAdditionOperators ", x.v) }

type IAdditiveIdentity struct{ v int }
func (x IAdditiveIdentity) describe() string { return fmt.Sprint("IAdditiveIdentity ", x.v) }

type IAsyncDisposable struct{ v int }
func (x *IAsyncDisposable) describe() string { return fmt.Sprint("IAsyncDisposable ", x.v) }

type IAsyncResult struct{ v int }
func (x IAsyncResult) describe() string { return fmt.Sprint("IAsyncResult ", x.v) }

type IBinaryFloatingPointIeee754 struct{ v int }
func (x *IBinaryFloatingPointIeee754) describe() string { return fmt.Sprint("IBinaryFloatingPointIeee754 ", x.v) }

type IBinaryInteger struct{ v int }
func (x IBinaryInteger) describe() string { return fmt.Sprint("IBinaryInteger ", x.v) }

type IBinaryNumber struct{ v int }
func (x *IBinaryNumber) describe() string { return fmt.Sprint("IBinaryNumber ", x.v) }

type IBitwiseOperators struct{ v int }
func (x IBitwiseOperators) describe() string { return fmt.Sprint("IBitwiseOperators ", x.v) }

type ICloneable struct{ v int }
func (x *ICloneable) describe() string { return fmt.Sprint("ICloneable ", x.v) }

type IComparable struct{ v int }
func (x IComparable) describe() string { return fmt.Sprint("IComparable ", x.v) }

type IComparisonOperators struct{ v int }
func (x *IComparisonOperators) describe() string { return fmt.Sprint("IComparisonOperators ", x.v) }

type IConvertible struct{ v int }
func (x IConvertible) describe() string { return fmt.Sprint("IConvertible ", x.v) }

type ICustomFormatter struct{ v int }
func (x *ICustomFormatter) describe() string { return fmt.Sprint("ICustomFormatter ", x.v) }

type IDecrementOperators struct{ v int }
func (x IDecrementOperators) describe() string { return fmt.Sprint("IDecrementOperators ", x.v) }

type IDisposable struct{ v int }
func (x *IDisposable) describe() string { return fmt.Sprint("IDisposable ", x.v) }

type IDivisionOperators struct{ v int }
func (x IDivisionOperators) describe() string { return fmt.Sprint("IDivisionOperators ", x.v) }

type IEqualityOperators struct{ v int }
func (x *IEqualityOperators) describe() string { return fmt.Sprint("IEqualityOperators ", x.v) }

type IEquatable struct{ v int }
func (x IEquatable) describe() string { return fmt.Sprint("IEquatable ", x.v) }

type IExponentialFunctions struct{ v int }
func (x *IExponentialFunctions) describe() string { return fmt.Sprint("IExponentialFunctions ", x.v) }

type IFloatingPoint struct{ v int }
func (x IFloatingPoint) describe() string { return fmt.Sprint("IFloatingPoint ", x.v) }

type IFloatingPointConstants struct{ v int }
func (x *IFloatingPointConstants) describe() string { return fmt.Sprint("IFloatingPointConstants ", x.v) }

type IFloatingPointIeee754 struct{ v int }
func (x IFloatingPointIeee754) describe() string { return fmt.Sprint("IFloatingPointIeee754 ", x.v) }

type IFormatProvider struct{ v int }
func (x *IFormatProvider) describe() string { return fmt.Sprint("IFormatProvider ", x.v) }

type IFormattable struct{ v int }
func (x IFormattable) describe() string { return fmt.Sprint("IFormattable ", x.v) }

type IHyperbolicFunctions struct{ v int }
func (x *IHyperbolicFunctions) describe() string { return fmt.Sprint("IHyperbolicFunctions ", x.v) }

type IIncrementOperators struct{ v int }
func (x IIncrementOperators) describe() string { return fmt.Sprint("IIncrementOperators ", x.v) }

type ILogarithmicFunctions struct{ v int }
func (x *ILogarithmicFunctions) describe() string { return fmt.Sprint("ILogarithmicFunctions ", x.v) }

type IMinMaxValue struct{ v int }
func (x IMinMaxValue) describe() string { return fmt.Sprint("IMinMaxValue ", x.v) }

type IModulusOperators struct{ v int }
func (x *IModulusOperators) describe() string { return fmt.Sprint("IModulusOperators ", x.v) }

type IMultiplicativeIdentity struct{ v int }
func (x IMultiplicativeIdentity) describe() string { return fmt.Sprint("IMultiplicativeIdentity ", x.v) }

type IMultiplyOperators struct{ v int }
func (x *IMultiplyOperators) describe() string { return fmt.Sprint("IMultiplyOperators ", x.v) }

type INumber struct{ v int }
func (x INumber) describe() string { return fmt.Sprint("INumber ", x.v) }

type INumberBase struct{ v int }
func (x *INumberBase) describe() string { return fmt.Sprint("INumberBase ", x.v) }

type IObservable struct{ v int }
func (x IObservable) describe() string { return fmt.Sprint("IObservable ", x.v) }

type IObserver struct{ v int }
func (x *IObserver) describe() string { return fmt.Sprint("IObserver ", x.v) }

type IParsable struct{ v int }
func (x IParsable) describe() string { return fmt.Sprint("IParsable ", x.v) }

type IPowerFunctions struct{ v int }
func (x *IPowerFunctions) describe() string { return fmt.Sprint("IPowerFunctions ", x.v) }

type IProgress struct{ v int }
func (x IProgress) describe() string { return fmt.Sprint("IProgress ", x.v) }

type IRootFunctions struct{ v int }
func (x *IRootFunctions) describe() string { return fmt.Sprint("IRootFunctions ", x.v) }

type IServiceProvider struct{ v int }
func (x IServiceProvider) describe() string { return fmt.Sprint("IServiceProvider ", x.v) }

type IShiftOperators struct{ v int }
func (x *IShiftOperators) describe() string { return fmt.Sprint("IShiftOperators ", x.v) }

type ISignedNumber struct{ v int }
func (x ISignedNumber) describe() string { return fmt.Sprint("ISignedNumber ", x.v) }

type ISpanFormattable struct{ v int }
func (x *ISpanFormattable) describe() string { return fmt.Sprint("ISpanFormattable ", x.v) }

type ISpanParsable struct{ v int }
func (x ISpanParsable) describe() string { return fmt.Sprint("ISpanParsable ", x.v) }

type ISubtractionOperators struct{ v int }
func (x *ISubtractionOperators) describe() string { return fmt.Sprint("ISubtractionOperators ", x.v) }

type ITrigonometricFunctions struct{ v int }
func (x ITrigonometricFunctions) describe() string { return fmt.Sprint("ITrigonometricFunctions ", x.v) }

type IUnaryNegationOperators struct{ v int }
func (x *IUnaryNegationOperators) describe() string { return fmt.Sprint("IUnaryNegationOperators ", x.v) }

type IUnaryPlusOperators struct{ v int }
func (x IUnaryPlusOperators) describe() string { return fmt.Sprint("IUnaryPlusOperators ", x.v) }

type IUnsignedNumber struct{ v int }
func (x *IUnsignedNumber) describe() string { return fmt.Sprint("IUnsignedNumber ", x.v) }

type IUtf8SpanFormattable struct{ v int }
func (x IUtf8SpanFormattable) describe() string { return fmt.Sprint("IUtf8SpanFormattable ", x.v) }

type IUtf8SpanParsable struct{ v int }
func (x *IUtf8SpanParsable) describe() string { return fmt.Sprint("IUtf8SpanParsable ", x.v) }

type Index struct{ v int }
func (x Index) describe() string { return fmt.Sprint("Index ", x.v) }

type IndexOutOfRangeException struct{ v int }
func (x *IndexOutOfRangeException) describe() string { return fmt.Sprint("IndexOutOfRangeException ", x.v) }

type InsufficientExecutionStackException struct{ v int }
func (x InsufficientExecutionStackException) describe() string { return fmt.Sprint("InsufficientExecutionStackException ", x.v) }

type InsufficientMemoryException struct{ v int }
func (x *InsufficientMemoryException) describe() string { return fmt.Sprint("InsufficientMemoryException ", x.v) }

type Int128 struct{ v int }
func (x Int128) describe() string { return fmt.Sprint("Int128 ", x.v) }

type Int16 struct{ v int }
func (x *Int16) describe() string { return fmt.Sprint("Int16 ", x.v) }

type Int32 struct{ v int }
func (x Int32) describe() string { return fmt.Sprint("Int32 ", x.v) }

type Int64 struct{ v int }
func (x *Int64) describe() string { return fmt.Sprint("Int64 ", x.v) }

type IntPtr struct{ v int }
func (x IntPtr) describe() string { return fmt.Sprint("IntPtr ", x.v) }

type InvalidCastException struct{ v int }
func (x *InvalidCastException) describe() string { return fmt.Sprint("InvalidCastException ", x.v) }

type InvalidOperationException struct{ v int }
func (x InvalidOperationException) describe() string { return fmt.Sprint("InvalidOperationException ", x.v) }

type InvalidProgramException struct{ v int }
func (x *InvalidProgramException) describe() string { return fmt.Sprint("InvalidProgramException ", x.v) }

type InvalidTimeZoneException struct{ v int }
func (x InvalidTimeZoneException) describe() string { return fmt.Sprint("InvalidTimeZoneException ", x.v) }

type Lazy struct{ v int }
func (x *Lazy) describe() string { return fmt.Sprint("Lazy ", x.v) }

type LdapStyleUriParser struct{ v int }
func (x LdapStyleUriParser) describe() string { return fmt.Sprint("LdapStyleUriParser ", x.v) }

type LoaderOptimization struct{ v int }
func (x *LoaderOptimization) describe() string { return fmt.Sprint("LoaderOptimization ", x.v) }

type LoaderOptimizationAttribute struct{ v int }
func (x LoaderOptimizationAttribute) describe() string { return fmt.Sprint("LoaderOptimizationAttribute ", x.v) }

type LocalDataStoreSlot struct{ v int }
func (x *LocalDataStoreSlot) describe() string { return fmt.Sprint("LocalDataStoreSlot ", x.v) }

type MTAThreadAttribute struct{ v int }
func (x MTAThreadAttribute) describe() string { return fmt.Sprint("MTAThreadAttribute ", x.v) }

type MarshalByRefObject struct{ v int }
func (x *MarshalByRefObject) describe() string { return fmt.Sprint("MarshalByRefObject ", x.v) }

type Math struct{ v int }
func (x Math) describe() string { return fmt.Sprint("Math ", x.v) }

type MathF struct{ v int }
func (x *MathF) describe() string { return fmt.Sprint("MathF ", x.v) }

type Matrix3x2 struct{ v int }
func (x Matrix3x2) describe() string { return fmt.Sprint("Matrix3x2 ", x.v) }

type Matrix4x4 struct{ v int }
func (x *Matrix4x4) describe() string { return fmt.Sprint("Matrix4x4 ", x.v) }

type MemberAccessException struct{ v int }
func (x MemberAccessException) describe() string { return fmt.Sprint("MemberAccessException ", x.v) }

type Memory struct{ v int }
func (x *Memory) describe() string { return fmt.Sprint("Memory ", x.v) }

type MemoryExtensions struct{ v int }
func (x MemoryExtensions) describe() string { return fmt.Sprint("MemoryExtensions ", x.v) }

type MethodAccessException struct{ v int }
func (x *MethodAccessException) describe() string { return fmt.Sprint("MethodAccessException ", x.v) }

type MidpointRounding struct{ v int }
func (x MidpointRounding) describe() string { return fmt.Sprint("MidpointRounding ", x.v) }

type MissingFieldException struct{ v int }
func (x *MissingFieldException) describe() string { return fmt.Sprint("MissingFieldException ", x.v) }

type MissingMemberException struct{ v int }
func (x MissingMemberException) describe() string { return fmt.Sprint("MissingMemberException ", x.v) }

type MissingMethodException struct{ v int }
func (x *MissingMethodException) describe() string { return fmt.Sprint("MissingMethodException ", x.v) }

type ModuleHandle struct{ v int }
func (x ModuleHandle) describe() string { return fmt.Sprint("ModuleHandle ", x.v) }

type MulticastDelegate struct{ v int }
func (x *MulticastDelegate) describe() string { return fmt.Sprint("MulticastDelegate ", x.v) }

type MulticastNotSupportedException struct{ v int }
func (x MulticastNotSupportedException) describe() string { return fmt.Sprint("MulticastNotSupportedException ", x.v) }

type NetPipeStyleUriParser struct{ v int }
func (x *NetPipeStyleUriParser) describe() string { return fmt.Sprint("NetPipeStyleUriParser ", x.v) }

type NetTcpStyleUriParser struct{ v int }
func (x NetTcpStyleUriParser) describe() string { return fmt.Sprint("NetTcpStyleUriParser ", x.v) }

type NewsStyleUriParser struct{ v int }
func (x *NewsStyleUriParser) describe() string { return fmt.Sprint("NewsStyleUriParser ", x.v) }

type NonSerializedAttribute struct{ v int }
func (x NonSerializedAttribute) describe() string { return fmt.Sprint("NonSerializedAttribute ", x.v) }

type NotFiniteNumberException struct{ v int }
func (x *NotFiniteNumberException) describe() string { return fmt.Sprint("NotFiniteNumberException ", x.v) }

type NotImplementedException struct{ v int }
func (x NotImplementedException) describe() string { return fmt.Sprint("NotImplementedException ", x.v) }

type NotSupportedException struct{ v int }
func (x *NotSupportedException) describe() string { return fmt.Sprint("NotSupportedException ", x.v) }

type NullReferenceException struct{ v int }
func (x NullReferenceException) describe() string { return fmt.Sprint("NullReferenceException ", x.v) }

type Nullable struct{ v int }
func (x *Nullable) describe() string { return fmt.Sprint("Nullable ", x.v) }

type Object struct{ v int }
func (x Object) describe() string { return fmt.Sprint("Object ", x.v) }

type ObjectDisposedException struct{ v int }
func (x *ObjectDisposedException) describe() string { return fmt.Sprint("ObjectDisposedException ", x.v) }

type ObsoleteAttribute struct{ v int }
func (x ObsoleteAttribute) describe() string { return fmt.Sprint("ObsoleteAttribute ", x.v) }

type OperatingSystem struct{ v int }
func (x *OperatingSystem) describe() string { return fmt.Sprint("OperatingSystem ", x.v) }

type OperationCanceledException struct{ v int }
func (x OperationCanceledException) describe() string { return fmt.Sprint("OperationCanceledException ", x.v) }

type OrdinalComparer struct{ v int }
func (x *OrdinalComparer) describe() string { return fmt.Sprint("OrdinalComparer ", x.v) }

type OutOfMemoryException struct{ v int }
func (x OutOfMemoryException) describe() string { return fmt.Sprint("OutOfMemoryException ", x.v) }

type OverflowException struct{ v int }
func (x *OverflowException) describe() string { return fmt.Sprint("OverflowException ", x.v) }

type ParamArrayAttribute struct{ v int }
func (x ParamArrayAttribute) describe() string { return fmt.Sprint("ParamArrayAttribute ", x.v) }

type Plane struct{ v int }
func (x *Plane) describe() string { return fmt.Sprint("Plane ", x.v) }

type PlatformID struct{ v int }
func (x PlatformID) describe() string { return fmt.Sprint("PlatformID ", x.v) }

type PlatformNotSupportedException struct{ v int }
func (x *PlatformNotSupportedException) describe() string { return fmt.Sprint("PlatformNotSupportedException ", x.v) }

type Predicate struct{ v int }
func (x Predicate) describe() string { return fmt.Sprint("Predicate ", x.v) }

type Progress struct{ v int }
func (x *Progress) describe() string { return fmt.Sprint("Progress ", x.v) }

type Quaternion struct{ v int }
func (x Quaternion) describe() string { return fmt.Sprint("Quaternion ", x.v) }

type Random struct{ v int }
func (x *Random) describe() string { return fmt.Sprint("Random ", x.v) }

type Range struct{ v int }
func (x Range) describe() string { return fmt.Sprint("Range ", x.v) }

type RankException struct{ v int }
func (x *RankException) describe() string { return fmt.Sprint("RankException ", x.v) }

type ReadOnlyMemory struct{ v int }
func (x ReadOnlyMemory) describe() string { return fmt.Sprint("ReadOnlyMemory ", x.v) }

type ReadOnlySpan struct{ v int }
func (x *ReadOnlySpan) describe() string { return fmt.Sprint("ReadOnlySpan ", x.v) }

type ResolveEventArgs struct{ v int }
func (x ResolveEventArgs) describe() string { return fmt.Sprint("ResolveEventArgs ", x.v) }

type ResolveEventHandler struct{ v int }
func (x *ResolveEventHandler) describe() string { return fmt.Sprint("ResolveEventHandler ", x.v) }

type RuntimeArgumentHandle struct{ v int }
func (x RuntimeArgumentHandle) describe() string { return fmt.Sprint("RuntimeArgumentHandle ", x.v) }

type RuntimeFieldHandle struct{ v int }
func (x *RuntimeFieldHandle) describe() string { return fmt.Sprint("RuntimeFieldHandle ", x.v) }

type RuntimeMethodHandle struct{ v int }
func (x RuntimeMethodHandle) describe() string { return fmt.Sprint("RuntimeMethodHandle ", x.v) }

type RuntimeTypeHandle struct{ v int }
func (x *RuntimeTypeHandle) describe() string { return fmt.Sprint("RuntimeTypeHandle ", x.v) }

type SByte struct{ v int }
func (x SByte) describe() string { return fmt.Sprint("SByte ", x.v) }

type STAThreadAttribute struct{ v int }
func (x *STAThreadAttribute) describe() string { return fmt.Sprint("STAThreadAttribute ", x.v) }

type SequencePosition struct{ v int }
func (x SequencePosition) describe() string { return fmt.Sprint("SequencePosition ", x.v) }

type SerializableAttribute struct{ v int }
func (x *SerializableAttribute) describe() string { return fmt.Sprint("SerializableAttribute ", x.v) }

type Single struct{ v int }
func (x Single) describe() string { return fmt.Sprint("Single ", x.v) }

type Span struct{ v int }
func (x *Span) describe() string { return fmt.Sprint("Span ", x.v) }

type StackOverflowException struct{ v int }
func (x StackOverflowException) describe() string { return fmt.Sprint("StackOverflowException ", x.v) }

type String struct{ v int }
func (x *String) describe() string { return fmt.Sprint("String ", x.v) }

type StringComparer struct{ v int }
func (x StringComparer) describe() string { return fmt.Sprint("StringComparer ", x.v) }

type StringComparison struct{ v int }
func (x *StringComparison) describe() string { return fmt.Sprint("StringComparison ", x.v) }

type StringNormalizationExtensions struct{ v int }
func (x StringNormalizationExtensions) describe() string { return fmt.Sprint("StringNormalizationExtensions ", x.v) }

type StringSplitOptions struct{ v int }
func (x *StringSplitOptions) describe() string { return fmt.Sprint("StringSplitOptions ", x.v) }

type SystemException struct{ v int }
func (x SystemException) describe() string { return fmt.Sprint("SystemException ", x.v) }

type ThreadStaticAttribute struct{ v int }
func (x *ThreadStaticAttribute) describe() string { return fmt.Sprint("ThreadStaticAttribute ", x.v) }

type TimeOnly struct{ v int }
func (x TimeOnly) describe() string { return fmt.Sprint("TimeOnly ", x.v) }

type TimeProvider struct{ v int }
func (x *TimeProvider) describe() string { return fmt.Sprint("TimeProvider ", x.v) }

type TimeSpan struct{ v int }
func (x TimeSpan) describe() string { return fmt.Sprint("TimeSpan ", x.v) }

type TimeZone struct{ v int }
func (x *TimeZone) describe() string { return fmt.Sprint("TimeZone ", x.v) }

type TimeZoneInfo struct{ v int }
func (x TimeZoneInfo) describe() string { return fmt.Sprint("TimeZoneInfo ", x.v) }

type TimeZoneNotFoundException struct{ v int }
func (x *TimeZoneNotFoundException) describe() string { return fmt.Sprint("TimeZoneNotFoundException ", x.v) }

type TimeoutException struct{ v int }
func (x TimeoutException) describe() string { return fmt.Sprint("TimeoutException ", x.v) }

type TotalOrderIeee754Comparer struct{ v int }
func (x *TotalOrderIeee754Comparer) describe() string { return fmt.Sprint("TotalOrderIeee754Comparer ", x.v) }

type Tuple struct{ v int }
func (x Tuple) describe() string { return fmt.Sprint("Tuple ", x.v) }

type TupleExtensions struct{ v int }
func (x *TupleExtensions) describe() string { return fmt.Sprint("TupleExtensions ", x.v) }

type Type struct{ v int }
func (x Type) describe() string { return fmt.Sprint("Type ", x.v) }

type TypeAccessException struct{ v int }
func (x *TypeAccessException) describe() string { return fmt.Sprint("TypeAccessException ", x.v) }

type TypeCode struct{ v int }
func (x TypeCode) describe() string { return fmt.Sprint("TypeCode ", x.v) }

type TypeInitializationException struct{ v int }
func (x *TypeInitializationException) describe() string { return fmt.Sprint("TypeInitializationException ", x.v) }

type TypeLoadException struct{ v int }
func (x TypeLoadException) describe() string { return fmt.Sprint("TypeLoadException ", x.v) }

type TypeUnloadedException struct{ v int }
func (x *TypeUnloadedException) describe() string { return fmt.Sprint("TypeUnloadedException ", x.v) }

type TypedReference struct{ v int }
func (x TypedReference) describe() string { return fmt.Sprint("TypedReference ", x.v) }

type UInt128 struct{ v int }
func (x *UInt128) describe() string { return fmt.Sprint("UInt128 ", x.v) }

type UInt16 struct{ v int }
func (x UInt16) describe() string { return fmt.Sprint("UInt16 ", x.v) }

type UInt32 struct{ v int }
func (x *UInt32) describe() string { return fmt.Sprint("UInt32 ", x.v) }

type UInt64 struct{ v int }
func (x UInt64) describe() string { return fmt.Sprint("UInt64 ", x.v) }

type UIntPtr struct{ v int }
func (x *UIntPtr) describe() string { return fmt.Sprint("UIntPtr ", x.v) }

type UnauthorizedAccessException struct{ v int }
func (x UnauthorizedAccessException) describe() string { return fmt.Sprint("UnauthorizedAccessException ", x.v) }

type UnhandledExceptionEventArgs struct{ v int }
func (x *UnhandledExceptionEventArgs) describe() string { return fmt.Sprint("UnhandledExceptionEventArgs ", x.v) }

type UnhandledExceptionEventHandler struct{ v int }
func (x UnhandledExceptionEventHandler) describe() string { return fmt.Sprint("UnhandledExceptionEventHandler ", x.v) }

type UnitySerializationHolder struct{ v int }
func (x *UnitySerializationHolder) describe() string { return fmt.Sprint("UnitySerializationHolder ", x.v) }

type Uri struct{ v int }
func (x Uri) describe() string { return fmt.Sprint("Uri ", x.v) }

type UriBuilder struct{ v int }
func (x *UriBuilder) describe() string { return fmt.Sprint("UriBuilder ", x.v) }

type UriComponents struct{ v int }
func (x UriComponents) describe() string { return fmt.Sprint("UriComponents ", x.v) }

type UriCreationOptions struct{ v int }
func (x *UriCreationOptions) describe() string { return fmt.Sprint("UriCreationOptions ", x.v) }

type UriFormat struct{ v int }
func (x UriFormat) describe() string { return fmt.Sprint("UriFormat ", x.v) }

type UriFormatException struct{ v int }
func (x *UriFormatException) describe() string { return fmt.Sprint("UriFormatException ", x.v) }

type UriHostNameType struct{ v int }
func (x UriHostNameType) describe() string { return fmt.Sprint("UriHostNameType ", x.v) }

type UriKind struct{ v int }
func (x *UriKind) describe() string { return fmt.Sprint("UriKind ", x.v) }

type UriParser struct{ v int }
func (x UriParser) describe() string { return fmt.Sprint("UriParser ", x.v) }

type UriPartial struct{ v int }
func (x *UriPartial) describe() string { return fmt.Sprint("UriPartial ", x.v) }

type UriTypeConverter struct{ v int }
func (x UriTypeConverter) describe() string { return fmt.Sprint("UriTypeConverter ", x.v) }

type ValueTuple struct{ v int }
func (x *ValueTuple) describe() string { return fmt.Sprint("ValueTuple ", x.v) }

type ValueType struct{ v int }
func (x ValueType) describe() string { return fmt.Sprint("ValueType ", x.v) }

type Vector struct{ v int }
func (x *Vector) describe() string { return fmt.Sprint("Vector ", x.v) }

type Vector2 struct{ v int }
func (x Vector2) describe() string { return fmt.Sprint("Vector2 ", x.v) }

type Vector3 struct{ v int }
func (x *Vector3) describe() string { return fmt.Sprint("Vector3 ", x.v) }

type Vector4 struct{ v int }
func (x Vector4) describe() string { return fmt.Sprint("Vector4 ", x.v) }

type Version struct{ v int }
func (x *Version) describe() string { return fmt.Sprint("Version ", x.v) }

type Void struct{ v int }
func (x Void) describe() string { return fmt.Sprint("Void ", x.v) }

type WeakReference struct{ v int }
func (x *WeakReference) describe() string { return fmt.Sprint("WeakReference ", x.v) }

func main() {
	all := []message{
		AccessViolationException{v: 0},
		&Action{v: 1},
		Activator{v: 2},
		&AggregateException{v: 3},
		AppContext{v: 4},
		&AppDomain{v: 5},
		AppDomainSetup{v: 6},
		&AppDomainUnloadedException{v: 7},
		ApplicationException{v: 8},
		&ApplicationId{v: 9},
		ArgIterator{v: 10},
		&ArgumentException{v: 11},
		ArgumentNullException{v: 12},
		&ArgumentOutOfRangeException{v: 13},
		ArithmeticException{v: 14},
		&Array{v: 15},
		ArraySegment{v: 16},
		&ArrayTypeMismatchException{v: 17},
		AssemblyLoadEventArgs{v: 18},
		&AssemblyLoadEventHandler{v: 19},
		AsyncCallback{v: 20},
		&Attribute{v: 21},
		AttributeTargets{v: 22},
		&AttributeUsageAttribute{v: 23},
		BadImageFormatException{v: 24},
		&Base64FormattingOptions{v: 25},
		BigInteger{v: 26},
		&BitConverter{v: 27},
		BitOperations{v: 28},
		&Boolean{v: 29},
		Buffer{v: 30},
		&Byte{v: 31},
		CLSCompliantAttribute{v: 32},
		&CannotUnloadAppDomainException{v: 33},
		Char{v: 34},
		&CharEnumerator{v: 35},
		Comparison{v: 36},
		&Complex{v: 37},
		Console{v: 38},
		&ConsoleCancelEventArgs{v: 39},
		ConsoleCancelEventHandler{v: 40},
		&ConsoleColor{v: 41},
		ConsoleKey{v: 42},
		&ConsoleKeyInfo{v: 43},
		ConsoleModifiers{v: 44},
		&ConsoleSpecialKey{v: 45},
		ContextBoundObject{v: 46},
		&ContextMarshalException{v: 47},
		ContextStaticAttribute{v: 48},
		&Convert{v: 49},
		Converter{v: 50},
		&CultureAwareComparer{v: 51},
		DBNull{v: 52},
		&DataMisalignedException{v: 53},
		DateOnly{v: 54},
		&DateTime{v: 55},
		DateTimeKind{v: 56},
		&DateTimeOffset{v: 57},
		DayOfWeek{v: 58},
		&Decimal{v: 59},
		Delegate{v: 60},
		&DivideByZeroException{v: 61},
		DllNotFoundException{v: 62},
		&Double{v: 63},
		DuplicateWaitObjectException{v: 64},
		&EntryPointNotFoundException{v: 65},
		Enum{v: 66},
		&Environment{v: 67},
		EnvironmentVariableTarget{v: 68},
		&EventArgs{v: 69},
		EventHandler{v: 70},
		&Exception{v: 71},
		ExecutionEngineException{v: 72},
		&FieldAccessException{v: 73},
		FileStyleUriParser{v: 74},
		&FlagsAttribute{v: 75},
		FormatException{v: 76},
		&FormattableString{v: 77},
		FtpStyleUriParser{v: 78},
		&Func{v: 79},
		GC{v: 80},
		&GCCollectionMode{v: 81},
		GCGenerationInfo{v: 82},
		&GCKind{v: 83},
		GCMemoryInfo{v: 84},
		&GCNotificationStatus{v: 85},
		GenericUriParser{v: 86},
		&GenericUriParserOptions{v: 87},
		GopherStyleUriParser{v: 88},
		&Guid{v: 89},
		Half{v: 90},
		&HashCode{v: 91},
		HttpStyleUriParser{v: 92},
		&IAdditionOperators{v: 93},
		IAdditiveIdentity{v: 94},
		&IAsyncDisposable{v: 95},
		IAsyncResult{v: 96},
		&IBinaryFloatingPointIeee754{v: 97},
		IBinaryInteger{v: 98},
		&IBinaryNumber{v: 99},
		IBitwiseOperators{v: 100},
		&ICloneable{v: 101},
		IComparable{v: 102},
		&IComparisonOperators{v: 103},
		IConvertible{v: 104},
		&ICustomFormatter{v: 105},
		IDecrementOperators{v: 106},
		&IDisposable{v: 107},
		IDivisionOperators{v: 108},
		&IEqualityOperators{v: 109},
		IEquatable{v: 110},
		&IExponentialFunctions{v: 111},
		IFloatingPoint{v: 112},
		&IFloatingPointConstants{v: 113},
		IFloatingPointIeee754{v: 114},
		&IFormatProvider{v: 115},
		IFormattable{v: 116},
		&IHyperbolicFunctions{v: 117},
		IIncrementOperators{v: 118},
		&ILogarithmicFunctions{v: 119},
		IMinMaxValue{v: 120},
		&IModulusOperators{v: 121},
		IMultiplicativeIdentity{v: 122},
		&IMultiplyOperators{v: 123},
		INumber{v: 124},
		&INumberBase{v: 125},
		IObservable{v: 126},
		&IObserver{v: 127},
		IParsable{v: 128},
		&IPowerFunctions{v: 129},
		IProgress{v: 130},
		&IRootFunctions{v: 131},
		IServiceProvider{v: 132},
		&IShiftOperators{v: 133},
		ISignedNumber{v: 134},
		&ISpanFormattable{v: 135},
		ISpanParsable{v: 136},
		&ISubtractionOperators{v: 137},
		ITrigonometricFunctions{v: 138},
		&IUnaryNegationOperators{v: 139},
		IUnaryPlusOperators{v: 140},
		&IUnsignedNumber{v: 141},
		IUtf8SpanFormattable{v: 142},
		&IUtf8SpanParsable{v: 143},
		Index{v: 144},
		&IndexOutOfRangeException{v: 145},
		InsufficientExecutionStackException{v: 146},
		&InsufficientMemoryException{v: 147},
		Int128{v: 148},
		&Int16{v: 149},
		Int32{v: 150},
		&Int64{v: 151},
		IntPtr{v: 152},
		&InvalidCastException{v: 153},
		InvalidOperationException{v: 154},
		&InvalidProgramException{v: 155},
		InvalidTimeZoneException{v: 156},
		&Lazy{v: 157},
		LdapStyleUriParser{v: 158},
		&LoaderOptimization{v: 159},
		LoaderOptimizationAttribute{v: 160},
		&LocalDataStoreSlot{v: 161},
		MTAThreadAttribute{v: 162},
		&MarshalByRefObject{v: 163},
		Math{v: 164},
		&MathF{v: 165},
		Matrix3x2{v: 166},
		&Matrix4x4{v: 167},
		MemberAccessException{v: 168},
		&Memory{v: 169},
		MemoryExtensions{v: 170},
		&MethodAccessException{v: 171},
		MidpointRounding{v: 172},
		&MissingFieldException{v: 173},
		MissingMemberException{v: 174},
		&MissingMethodException{v: 175},
		ModuleHandle{v: 176},
		&MulticastDelegate{v: 177},
		MulticastNotSupportedException{v: 178},
		&NetPipeStyleUriParser{v: 179},
		NetTcpStyleUriParser{v: 180},
		&NewsStyleUriParser{v: 181},
		NonSerializedAttribute{v: 182},
		&NotFiniteNumberException{v: 183},
		NotImplementedException{v: 184},
		&NotSupportedException{v: 185},
		NullReferenceException{v: 186},
		&Nullable{v: 187},
		Object{v: 188},
		&ObjectDisposedException{v: 189},
		ObsoleteAttribute{v: 190},
		&OperatingSystem{v: 191},
		OperationCanceledException{v: 192},
		&OrdinalComparer{v: 193},
		OutOfMemoryException{v: 194},
		&OverflowException{v: 195},
		ParamArrayAttribute{v: 196},
		&Plane{v: 197},
		PlatformID{v: 198},
		&PlatformNotSupportedException{v: 199},
		Predicate{v: 200},
		&Progress{v: 201},
		Quaternion{v: 202},
		&Random{v: 203},
		Range{v: 204},
		&RankException{v: 205},
		ReadOnlyMemory{v: 206},
		&ReadOnlySpan{v: 207},
		ResolveEventArgs{v: 208},
		&ResolveEventHandler{v: 209},
		RuntimeArgumentHandle{v: 210},
		&RuntimeFieldHandle{v: 211},
		RuntimeMethodHandle{v: 212},
		&RuntimeTypeHandle{v: 213},
		SByte{v: 214},
		&STAThreadAttribute{v: 215},
		SequencePosition{v: 216},
		&SerializableAttribute{v: 217},
		Single{v: 218},
		&Span{v: 219},
		StackOverflowException{v: 220},
		&String{v: 221},
		StringComparer{v: 222},
		&StringComparison{v: 223},
		StringNormalizationExtensions{v: 224},
		&StringSplitOptions{v: 225},
		SystemException{v: 226},
		&ThreadStaticAttribute{v: 227},
		TimeOnly{v: 228},
		&TimeProvider{v: 229},
		TimeSpan{v: 230},
		&TimeZone{v: 231},
		TimeZoneInfo{v: 232},
		&TimeZoneNotFoundException{v: 233},
		TimeoutException{v: 234},
		&TotalOrderIeee754Comparer{v: 235},
		Tuple{v: 236},
		&TupleExtensions{v: 237},
		Type{v: 238},
		&TypeAccessException{v: 239},
		TypeCode{v: 240},
		&TypeInitializationException{v: 241},
		TypeLoadException{v: 242},
		&TypeUnloadedException{v: 243},
		TypedReference{v: 244},
		&UInt128{v: 245},
		UInt16{v: 246},
		&UInt32{v: 247},
		UInt64{v: 248},
		&UIntPtr{v: 249},
		UnauthorizedAccessException{v: 250},
		&UnhandledExceptionEventArgs{v: 251},
		UnhandledExceptionEventHandler{v: 252},
		&UnitySerializationHolder{v: 253},
		Uri{v: 254},
		&UriBuilder{v: 255},
		UriComponents{v: 256},
		&UriCreationOptions{v: 257},
		UriFormat{v: 258},
		&UriFormatException{v: 259},
		UriHostNameType{v: 260},
		&UriKind{v: 261},
		UriParser{v: 262},
		&UriPartial{v: 263},
		UriTypeConverter{v: 264},
		&ValueTuple{v: 265},
		ValueType{v: 266},
		&Vector{v: 267},
		Vector2{v: 268},
		&Vector3{v: 269},
		Vector4{v: 270},
		&Version{v: 271},
		Void{v: 272},
		&WeakReference{v: 273},
	}
	for _, m := range all {
		fmt.Println(m.describe())
	}
}
