namespace go;

using binary = encoding.binary_package;
using fmt = fmt_package;
using encoding;

partial class main_package {

partial interface Indexer<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: int | int8 | int16 | int32 | int64 | uint | uint8 | uint16 | uint32 | uint64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

public static byte Load8<I>(slice<byte> b, I i)
    where I : /* Indexer */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{ return b[(nint)(builtin.ConvertToUInt64<I>(i))]; }

public static uint16 Load16<I>(slice<byte> b, I i)
    where I : /* Indexer */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{ return binary.LittleEndian.Uint16(b.slice((nint)(builtin.ConvertToUInt64<I>(i)))); }

public static slice<byte> Window<I>(slice<byte> b, I lo, I hi)
    where I : /* Indexer */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{ return b.slice((nint)(builtin.ConvertToUInt64<I>(lo)), (nint)(builtin.ConvertToUInt64<I>(hi))); }

public static slice<byte> Capped<I>(slice<byte> b, I lo, I hi, I max)
    where I : /* Indexer */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{ return b.slice((nint)(builtin.ConvertToUInt64<I>(lo)), (nint)(builtin.ConvertToUInt64<I>(hi)), (nint)(builtin.ConvertToUInt64<I>(max))); }

internal static void main() {
    var b = slice<byte>([1, 2, 3, 4, 5, 6]);
    fmt.Println(Load8(b, (uint8)2), Load16(b, (int64)1), Load16(b, (uint32)4));
    fmt.Println(Window<nint>(b, 1, 4), Window(b, (uint16)0, (uint16)2));
    var c = Capped(b, (int8)1, (int8)3, (int8)5);
    fmt.Println(c, len(c), cap(c));
}

} // end main_package
