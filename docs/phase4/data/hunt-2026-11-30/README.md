# Pre-freeze differential hunt programs (2026-11-30, lane i9)

Go programs from the 2026-11-30 pre-freeze hunt, kept as regression cover (owner, via COORD 20261201T011052Z).
Each is a self-contained `package main` using only the standard library; its name says what it probes.
After .5 they are to be folded into a few multi-file behavioral projects, one per area.

## How they were run

Base: master 4e3850f0b8 (train 21), Go 1.26.11, windows/amd64. Per program: `go build` and run (stdout, stderr,
exit code); convert with that master's converter (`go2cs -go2cspath <repo>/src <dir> <dir>`); one Release
traversal build of every converted project with `-p:go2csPath=<repo>/src/`; run each program; compare stdout and
exit code with Go's. To re-run one here: put the file alone in a directory with a `go.mod` (`module hunt/<Name>`,
`go 1.26`) and apply the same four steps.

Verdicts: MATCH (stdout and exit code equal); `stdout=DIFF`; `exit=DIFF(go=..,cs=..)`; COMPILE-FAIL (the converted
C# does not build); CONVERT-FAIL. A finding names the report in i9's two hunt posts to COORD on 2026-11-30 (S1 to S7, C1 to C5, K1)
and the lane it was assigned to. H00CapControl is the harness's own positive control: its output differs
by construction (it prints `cap` after appends, a disclosed difference), so a MATCH there would mean a broken run. H48FmtMapOrder differs by Go's
implementation-defined map iteration order, not by a defect.

## control

| Program | Base verdict at 4e3850f0b8 | Finding (owner) |
|---|---|---|
| [`H00CapControl`](control/H00CapControl.go) | stdout=DIFF exit=same | CONTROL (-) |

## value-copies

| Program | Base verdict at 4e3850f0b8 | Finding (owner) |
|---|---|---|
| [`H01ArrayAssignCopy`](value-copies/H01ArrayAssignCopy.go) | MATCH | - |
| [`H02StructAssignCopy`](value-copies/H02StructAssignCopy.go) | MATCH | - |
| [`H03RangeArrayCopy`](value-copies/H03RangeArrayCopy.go) | MATCH | - |
| [`H04MapValueCopy`](value-copies/H04MapValueCopy.go) | MATCH | - |
| [`H05ChanValueCopy`](value-copies/H05ChanValueCopy.go) | MATCH | - |
| [`H06IfaceValueCopy`](value-copies/H06IfaceValueCopy.go) | stdout=DIFF exit=same | S1a (P2) |
| [`H07CompositeLitCopy`](value-copies/H07CompositeLitCopy.go) | MATCH | - |
| [`H08ArrayArgReturn`](value-copies/H08ArrayArgReturn.go) | MATCH | - |
| [`H09MethodValueCopy`](value-copies/H09MethodValueCopy.go) | MATCH | - |
| [`H10SliceOfArraysElem`](value-copies/H10SliceOfArraysElem.go) | MATCH | - |
| [`H11StructSwapAssign`](value-copies/H11StructSwapAssign.go) | MATCH | - |
| [`H59IfaceArrayAssertCopy`](value-copies/H59IfaceArrayAssertCopy.go) | stdout=DIFF exit=same | S1a (P2) |
| [`H67RangeMapChanArrayCopy`](value-copies/H67RangeMapChanArrayCopy.go) | stdout=DIFF exit=same | S1a (P2) |
| [`H68ArrayPtrAssignCopy`](value-copies/H68ArrayPtrAssignCopy.go) | MATCH | - |
| [`H69ArrayFromFuncResult`](value-copies/H69ArrayFromFuncResult.go) | MATCH | - |
| [`H70EmbeddedArrayStructCopy`](value-copies/H70EmbeddedArrayStructCopy.go) | stdout=DIFF exit=same | S1b (P2) |
| [`H76MethodValueReceiverArray`](value-copies/H76MethodValueReceiverArray.go) | stdout=DIFF exit=same | S1b (P2) |
| [`H78IfaceConvStructArray`](value-copies/H78IfaceConvStructArray.go) | stdout=DIFF exit=same | S1c (P2) |
| [`H79DeferArgsArray`](value-copies/H79DeferArgsArray.go) | stdout=DIFF exit=same | S1d (P2) |
| [`H80MapKeyArrayMutate`](value-copies/H80MapKeyArrayMutate.go) | MATCH | - |
| [`H81AppendElemArrayCopy`](value-copies/H81AppendElemArrayCopy.go) | stdout=DIFF exit=same | S1e (P2) |
| [`H82NamedResultArray`](value-copies/H82NamedResultArray.go) | MATCH | - |
| [`H94VariadicArrayCopy`](value-copies/H94VariadicArrayCopy.go) | stdout=DIFF exit=same | S1e (P2) |
| [`H97RangeValueArrayElem`](value-copies/H97RangeValueArrayElem.go) | MATCH | - |
| [`H98NamedConversionCopy`](value-copies/H98NamedConversionCopy.go) | MATCH | - |
| [`HA0ValueReceiverCall`](value-copies/HA0ValueReceiverCall.go) | MATCH | - |
| [`HB0ClosureCaptureArray`](value-copies/HB0ClosureCaptureArray.go) | MATCH | - |
| [`HB5SelectStructArrayChan`](value-copies/HB5SelectStructArrayChan.go) | MATCH | - |
| [`HB8MapStructArrayRMW`](value-copies/HB8MapStructArrayRMW.go) | MATCH | - |

## equality

| Program | Base verdict at 4e3850f0b8 | Finding (owner) |
|---|---|---|
| [`H12StructCompare`](equality/H12StructCompare.go) | MATCH | - |
| [`H13ArrayCompare`](equality/H13ArrayCompare.go) | stdout=DIFF exit=same | S2 (G) |
| [`H14IfaceCompare`](equality/H14IfaceCompare.go) | MATCH | - |
| [`H15IfaceCompareUncomparable`](equality/H15IfaceCompareUncomparable.go) | MATCH | - |
| [`H16MapKeyComposite`](equality/H16MapKeyComposite.go) | stdout=DIFF exit=same | S2 (G) |
| [`H17MapIfaceKeyPanic`](equality/H17MapIfaceKeyPanic.go) | MATCH | - |
| [`H32NaNMapKeys`](equality/H32NaNMapKeys.go) | MATCH | - |
| [`H60ArrayNaNEqualKey`](equality/H60ArrayNaNEqualKey.go) | stdout=DIFF exit=same | S2 (G) |
| [`H66StructWithArrayNaN`](equality/H66StructWithArrayNaN.go) | stdout=DIFF exit=same | S2 (G) |
| [`H71IfaceStructArrayEq`](equality/H71IfaceStructArrayEq.go) | MATCH | - |
| [`H93IfaceEqUntypedConst`](equality/H93IfaceEqUntypedConst.go) | MATCH | - |
| [`HA2UncomparableInComposite`](equality/HA2UncomparableInComposite.go) | stdout=DIFF exit=DIFF(go=0,cs=2) | K1 (G) |
| [`HA3StructOfAnyUncomparable`](equality/HA3StructOfAnyUncomparable.go) | MATCH | - |
| [`HA4MapKeyArrayAnyUnhashable`](equality/HA4MapKeyArrayAnyUnhashable.go) | stdout=DIFF exit=same | S7 (G) |
| [`HA5IfaceHoldingStructSlice`](equality/HA5IfaceHoldingStructSlice.go) | MATCH | - |
| [`HA6IfaceDiffDynTypes`](equality/HA6IfaceDiffDynTypes.go) | MATCH | - |
| [`HA7MapKeyAnySliceInStruct`](equality/HA7MapKeyAnySliceInStruct.go) | stdout=DIFF exit=same | S7 (G) |

## switch

| Program | Base verdict at 4e3850f0b8 | Finding (owner) |
|---|---|---|
| [`H18SwitchIfaceValues`](switch/H18SwitchIfaceValues.go) | COMPILE-FAIL(1) | C1 (R) |
| [`H33NaNSwitchCompare`](switch/H33NaNSwitchCompare.go) | MATCH | - |
| [`H57SwitchIfaceIntCase`](switch/H57SwitchIfaceIntCase.go) | stdout=DIFF exit=same | S3 (R) |
| [`H58SwitchIfaceStringCase`](switch/H58SwitchIfaceStringCase.go) | COMPILE-FAIL(2) | C1 (R) |
| [`H87StringSwitchInvalid`](switch/H87StringSwitchInvalid.go) | MATCH | - |
| [`H92IfaceSwitchUntypedVariants`](switch/H92IfaceSwitchUntypedVariants.go) | stdout=DIFF exit=same | S3 (R) |
| [`HA1SwitchStructArrayValue`](switch/HA1SwitchStructArrayValue.go) | stdout=DIFF exit=same | S2 (G) |
| [`HB1NestedLabelledIfaceSwitch`](switch/HB1NestedLabelledIfaceSwitch.go) | MATCH | - |

## nil-and-panics

| Program | Base verdict at 4e3850f0b8 | Finding (owner) |
|---|---|---|
| [`H19NilMap`](nil-and-panics/H19NilMap.go) | MATCH | - |
| [`H20NilSliceEmpty`](nil-and-panics/H20NilSliceEmpty.go) | MATCH | - |
| [`H21NilIfaceTypedNil`](nil-and-panics/H21NilIfaceTypedNil.go) | MATCH | - |
| [`H22NilDerefPanic`](nil-and-panics/H22NilDerefPanic.go) | MATCH | - |
| [`H23NilFuncCall`](nil-and-panics/H23NilFuncCall.go) | MATCH | - |
| [`H24UnrecoveredPanicExit`](nil-and-panics/H24UnrecoveredPanicExit.go) | MATCH | - |
| [`H89ChanNilClosePanics`](nil-and-panics/H89ChanNilClosePanics.go) | MATCH | - |
| [`H90IndexPanicMessages`](nil-and-panics/H90IndexPanicMessages.go) | MATCH | - |
| [`HC5NilArrayPointerLen`](nil-and-panics/HC5NilArrayPointerLen.go) | MATCH | - |
| [`HC7EmbeddingNilPromotion`](nil-and-panics/HC7EmbeddingNilPromotion.go) | MATCH | - |

## integers

| Program | Base verdict at 4e3850f0b8 | Finding (owner) |
|---|---|---|
| [`H25IntOverflowWrap`](integers/H25IntOverflowWrap.go) | MATCH | - |
| [`H26IntDivMod`](integers/H26IntDivMod.go) | MATCH | - |
| [`H27Shifts`](integers/H27Shifts.go) | MATCH | - |
| [`H28IntConversions`](integers/H28IntConversions.go) | MATCH | - |
| [`H63SubIntExprWrap`](integers/H63SubIntExprWrap.go) | MATCH | - |
| [`H64SubIntCompareArgs`](integers/H64SubIntCompareArgs.go) | MATCH | - |
| [`H72UintMaxFormat`](integers/H72UintMaxFormat.go) | MATCH | - |
| [`H84BitOps`](integers/H84BitOps.go) | MATCH | - |
| [`H85IotaConstShift`](integers/H85IotaConstShift.go) | MATCH | - |
| [`HC6IntWrapLoops`](integers/HC6IntWrapLoops.go) | MATCH | - |

## constants-and-floats

| Program | Base verdict at 4e3850f0b8 | Finding (owner) |
|---|---|---|
| [`H29ConstArith`](constants-and-floats/H29ConstArith.go) | stdout=DIFF exit=same | S4 (i9) |
| [`H30UntypedDefaults`](constants-and-floats/H30UntypedDefaults.go) | MATCH | - |
| [`H31ComplexNumbers`](constants-and-floats/H31ComplexNumbers.go) | stdout=DIFF exit=same | S5 (i9) |
| [`H34FloatFormat`](constants-and-floats/H34FloatFormat.go) | MATCH | - |
| [`H35Float32Arith`](constants-and-floats/H35Float32Arith.go) | MATCH | - |
| [`H61ComplexDivZero`](constants-and-floats/H61ComplexDivZero.go) | stdout=DIFF exit=same | S5 (i9) |
| [`H62UntypedComplexConst`](constants-and-floats/H62UntypedComplexConst.go) | stdout=DIFF exit=same | S4 (i9) |
| [`H86FloatEdges`](constants-and-floats/H86FloatEdges.go) | stdout=DIFF exit=same | S6 (i9) |
| [`H95UntypedFloatExact`](constants-and-floats/H95UntypedFloatExact.go) | stdout=DIFF exit=same | S6 (i9) |
| [`HB6ComplexMath`](constants-and-floats/HB6ComplexMath.go) | MATCH | - |
| [`HE0UntypedNamedToAny`](constants-and-floats/HE0UntypedNamedToAny.go) | stdout=DIFF exit=same | - |
| [`HF0ConstantFidelity`](constants-and-floats/HF0ConstantFidelity.go) | stdout=DIFF exit=same | - |
| [`HF1NegImagConst`](constants-and-floats/HF1NegImagConst.go) | not run at base (written after the base sweep, for S6) | - |

## strings

| Program | Base verdict at 4e3850f0b8 | Finding (owner) |
|---|---|---|
| [`H36StringFromRuneInvalid`](strings/H36StringFromRuneInvalid.go) | MATCH | - |
| [`H37RuneSliceInvalid`](strings/H37RuneSliceInvalid.go) | MATCH | - |
| [`H38StringBytesFormat`](strings/H38StringBytesFormat.go) | MATCH | - |
| [`H39StringIndexSlice`](strings/H39StringIndexSlice.go) | MATCH | - |
| [`H40StringConcatRunes`](strings/H40StringConcatRunes.go) | MATCH | - |
| [`H73RuneByteMix`](strings/H73RuneByteMix.go) | COMPILE-FAIL(1) | C2 (R) |
| [`H74StringRangeIndexOnly`](strings/H74StringRangeIndexOnly.go) | MATCH | - |
| [`H77ConstStringCompare`](strings/H77ConstStringCompare.go) | COMPILE-FAIL(2) | C2 (R) |
| [`HB7StringOperatorMix`](strings/HB7StringOperatorMix.go) | MATCH | - |
| [`HC0StringEscapes`](strings/HC0StringEscapes.go) | COMPILE-FAIL(8) | - |
| [`HC1LineSeparatorLiteral`](strings/HC1LineSeparatorLiteral.go) | COMPILE-FAIL(5) | C5 (R) |
| [`HC2StringEscapesBasic`](strings/HC2StringEscapesBasic.go) | MATCH | - |
| [`HC3ParaSeparator`](strings/HC3ParaSeparator.go) | MATCH | - |
| [`HC4NextLine`](strings/HC4NextLine.go) | MATCH | - |
| [`HD1StringBuilding`](strings/HD1StringBuilding.go) | MATCH | - |

## slices

| Program | Base verdict at 4e3850f0b8 | Finding (owner) |
|---|---|---|
| [`H41AppendAliasing`](slices/H41AppendAliasing.go) | MATCH | - |
| [`H42ThreeIndexSlice`](slices/H42ThreeIndexSlice.go) | MATCH | - |
| [`H43OverlappingCopy`](slices/H43OverlappingCopy.go) | MATCH | - |
| [`H44AppendSelfDelete`](slices/H44AppendSelfDelete.go) | MATCH | - |
| [`H45SliceOfArrayAlias`](slices/H45SliceOfArrayAlias.go) | MATCH | - |
| [`H46AppendGrowthEscaping`](slices/H46AppendGrowthEscaping.go) | MATCH | - |
| [`H75MapOfSliceAliasing`](slices/H75MapOfSliceAliasing.go) | MATCH | - |

## fmt

| Program | Base verdict at 4e3850f0b8 | Finding (owner) |
|---|---|---|
| [`H47FmtStructVerbs`](fmt/H47FmtStructVerbs.go) | MATCH | - |
| [`H48FmtMapOrder`](fmt/H48FmtMapOrder.go) | stdout=DIFF exit=same | - |
| [`H49FmtSharpBasic`](fmt/H49FmtSharpBasic.go) | MATCH | - |
| [`H50FmtTypeNames`](fmt/H50FmtTypeNames.go) | MATCH | - |
| [`H51FmtStringerError`](fmt/H51FmtStringerError.go) | MATCH | - |
| [`H52FmtIntVerbs`](fmt/H52FmtIntVerbs.go) | MATCH | - |
| [`H53FmtBadVerbs`](fmt/H53FmtBadVerbs.go) | MATCH | - |
| [`H54PrintSpacing`](fmt/H54PrintSpacing.go) | MATCH | - |
| [`H55FmtPointerStruct`](fmt/H55FmtPointerStruct.go) | MATCH | - |
| [`H56SprintfWidthUnicode`](fmt/H56SprintfWidthUnicode.go) | MATCH | - |
| [`H91FmtComposites`](fmt/H91FmtComposites.go) | stdout=DIFF exit=same | S6 (i9) |

## generics

| Program | Base verdict at 4e3850f0b8 | Finding (owner) |
|---|---|---|
| [`H65GenericComparableNaN`](generics/H65GenericComparableNaN.go) | stdout=DIFF exit=same | S2 (G) |
| [`H83GenericArrayParam`](generics/H83GenericArrayParam.go) | COMPILE-FAIL(3) | C3 (P2) |
| [`H96GenericStructArrayCopy`](generics/H96GenericStructArrayCopy.go) | COMPILE-FAIL(1) | C3 (P2) |
| [`H99GenericParamStructArray`](generics/H99GenericParamStructArray.go) | stdout=DIFF exit=same | S1f (P2) |
| [`HB9GenericOrderedNaN`](generics/HB9GenericOrderedNaN.go) | COMPILE-FAIL(2) | C4 (P6) |

## stdlib

| Program | Base verdict at 4e3850f0b8 | Finding (owner) |
|---|---|---|
| [`HB2StrconvEdges`](stdlib/HB2StrconvEdges.go) | COMPILE-FAIL(5) | C5 (R) |
| [`HB3TimeFormatting`](stdlib/HB3TimeFormatting.go) | MATCH | - |
| [`HB4SortSlicesNaN`](stdlib/HB4SortSlicesNaN.go) | MATCH | - |
| [`H88Utf8Funcs`](stdlib/H88Utf8Funcs.go) | MATCH | - |
| [`HD0SscanConversions`](stdlib/HD0SscanConversions.go) | MATCH | - |

