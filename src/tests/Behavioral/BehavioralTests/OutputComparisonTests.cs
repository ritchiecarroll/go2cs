// OutputComparisonTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Diagnostics;
using System.IO;
using System.Text;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace BehavioralTests;

[TestClass]
public class D4_OutputComparisonTests : BehavioralTestBase
{
    [ClassInitialize]
    public static void Initialize(TestContext context) => Init(context);

    // Run "UpdateTestTargets" utility to add new project test methods below this line
    // Only projects marked with "GoTestMatchingConsoleOutput" attribute will be added

    // <TestMethods>

    [TestMethod]
    public void CheckAdapterNameInterfaceCollision() => CheckTarget("AdapterNameInterfaceCollision");

    [TestMethod]
    public void CheckAdapterOfReservedNamePackage() => CheckTarget("AdapterOfReservedNamePackage");

    [TestMethod]
    public void CheckAdapterOfSameNamePackage() => CheckTarget("AdapterOfSameNamePackage");

    [TestMethod]
    public void CheckAdapterStructSideCollision() => CheckTarget("AdapterStructSideCollision");

    [TestMethod]
    public void CheckAdapterStructSideCollisionSingle() => CheckTarget("AdapterStructSideCollisionSingle");

    [TestMethod]
    public void CheckAddCleanupClosesOverPtr() => CheckTarget("AddCleanupClosesOverPtr");

    [TestMethod]
    public void CheckAddressOfFieldOffExplicitDeref() => CheckTarget("AddressOfFieldOffExplicitDeref");

    [TestMethod]
    public void CheckAddressOfFieldThroughConversion() => CheckTarget("AddressOfFieldThroughConversion");

    [TestMethod]
    public void CheckAddressOfFieldThroughConversionNative() => CheckTarget("AddressOfFieldThroughConversionNative");

    [TestMethod]
    public void CheckAddressOfParamWrite() => CheckTarget("AddressOfParamWrite");

    [TestMethod]
    public void CheckAddressOfParenthesizedOperand() => CheckTarget("AddressOfParenthesizedOperand");

    [TestMethod]
    public void CheckAddressThroughPointerHop() => CheckTarget("AddressThroughPointerHop");

    [TestMethod]
    public void CheckAliasConstraintHandedOn() => CheckTarget("AliasConstraintHandedOn");

    [TestMethod]
    public void CheckAliasDirectionalChanTargets() => CheckTarget("AliasDirectionalChanTargets");

    [TestMethod]
    public void CheckAliasEmbedMapPtrAtomicStore() => CheckTarget("AliasEmbedMapPtrAtomicStore");

    [TestMethod]
    public void CheckAliasImport() => CheckTarget("AliasImport");

    [TestMethod]
    public void CheckAliasInConstraint() => CheckTarget("AliasInConstraint");

    [TestMethod]
    public void CheckAliasKeywordPackage() => CheckTarget("AliasKeywordPackage");

    [TestMethod]
    public void CheckAliasNamedTargetForms() => CheckTarget("AliasNamedTargetForms");

    [TestMethod]
    public void CheckAliasNamespaceShadow() => CheckTarget("AliasNamespaceShadow");

    [TestMethod]
    public void CheckAliasOverHiddenWitness() => CheckTarget("AliasOverHiddenWitness");

    [TestMethod]
    public void CheckAliasPromotedCollidingField() => CheckTarget("AliasPromotedCollidingField");

    [TestMethod]
    public void CheckAliasReceiverForms() => CheckTarget("AliasReceiverForms");

    [TestMethod]
    public void CheckAliasStructComposite() => CheckTarget("AliasStructComposite");

    [TestMethod]
    public void CheckAliasStructToInterface() => CheckTarget("AliasStructToInterface");

    [TestMethod]
    public void CheckAliasedForeignErrorField() => CheckTarget("AliasedForeignErrorField");

    [TestMethod]
    public void CheckAliasedImportRenamedMember() => CheckTarget("AliasedImportRenamedMember");

    [TestMethod]
    public void CheckAndNotAssignNarrow() => CheckTarget("AndNotAssignNarrow");

    [TestMethod]
    public void CheckAnonIfaceEmbedCrossPackage() => CheckTarget("AnonIfaceEmbedCrossPackage");

    [TestMethod]
    public void CheckAnonIfaceIdentityUser() => CheckTarget("AnonIfaceIdentityUser");

    [TestMethod]
    public void CheckAnonIfaceMethodSetWidening() => CheckTarget("AnonIfaceMethodSetWidening");

    [TestMethod]
    public void CheckAnonIfaceParamCrossPackage() => CheckTarget("AnonIfaceParamCrossPackage");

    [TestMethod]
    public void CheckAnonIfaceThroughPointerAdapter() => CheckTarget("AnonIfaceThroughPointerAdapter");

    [TestMethod]
    public void CheckAnonInterfaceConversion() => CheckTarget("AnonInterfaceConversion");

    [TestMethod]
    public void CheckAnonInterfaceCrossFile() => CheckTarget("AnonInterfaceCrossFile");

    [TestMethod]
    public void CheckAnonInterfaceParamPublic() => CheckTarget("AnonInterfaceParamPublic");

    [TestMethod]
    public void CheckAnonInterfaceSignatureAssert() => CheckTarget("AnonInterfaceSignatureAssert");

    [TestMethod]
    public void CheckAnonInterfaceTransitiveLift() => CheckTarget("AnonInterfaceTransitiveLift");

    [TestMethod]
    public void CheckAnonInterfaceVarWitness() => CheckTarget("AnonInterfaceVarWitness");

    [TestMethod]
    public void CheckAnonLiftOnePerType() => CheckTarget("AnonLiftOnePerType");

    [TestMethod]
    public void CheckAnonLiftPublicMember() => CheckTarget("AnonLiftPublicMember");

    [TestMethod]
    public void CheckAnonStructAliasForwardFile() => CheckTarget("AnonStructAliasForwardFile");

    [TestMethod]
    public void CheckAnonStructAliasedConversion() => CheckTarget("AnonStructAliasedConversion");

    [TestMethod]
    public void CheckAnonStructArrayElement() => CheckTarget("AnonStructArrayElement");

    [TestMethod]
    public void CheckAnonStructArrayPointerDoor() => CheckTarget("AnonStructArrayPointerDoor");

    [TestMethod]
    public void CheckAnonStructAssertFieldTypes() => CheckTarget("AnonStructAssertFieldTypes");

    [TestMethod]
    public void CheckAnonStructAssertIdentity() => CheckTarget("AnonStructAssertIdentity");

    [TestMethod]
    public void CheckAnonStructAssertLiftDedupe() => CheckTarget("AnonStructAssertLiftDedupe");

    [TestMethod]
    public void CheckAnonStructComposedTypes() => CheckTarget("AnonStructComposedTypes");

    [TestMethod]
    public void CheckAnonStructCrossFile() => CheckTarget("AnonStructCrossFile");

    [TestMethod]
    public void CheckAnonStructEquality() => CheckTarget("AnonStructEquality");

    [TestMethod]
    public void CheckAnonStructNamedConversion() => CheckTarget("AnonStructNamedConversion");

    [TestMethod]
    public void CheckAnonStructReinterpretLift() => CheckTarget("AnonStructReinterpretLift");

    [TestMethod]
    public void CheckAnonStructTypeArgVarDecl() => CheckTarget("AnonStructTypeArgVarDecl");

    [TestMethod]
    public void CheckAnonStructTypeText() => CheckTarget("AnonStructTypeText");

    [TestMethod]
    public void CheckAnonTypeInsideAssertion() => CheckTarget("AnonTypeInsideAssertion");

    [TestMethod]
    public void CheckAnonymousInterfaces() => CheckTarget("AnonymousInterfaces");

    [TestMethod]
    public void CheckAnonymousStructs() => CheckTarget("AnonymousStructs");

    [TestMethod]
    public void CheckAnyBoxedUntypedConst() => CheckTarget("AnyBoxedUntypedConst");

    [TestMethod]
    public void CheckAnyFromInterfacePointerCompare() => CheckTarget("AnyFromInterfacePointerCompare");

    [TestMethod]
    public void CheckAnyKeyMap() => CheckTarget("AnyKeyMap");

    [TestMethod]
    public void CheckAnyStringLitAssign() => CheckTarget("AnyStringLitAssign");

    [TestMethod]
    public void CheckAnyStringLitChanSend() => CheckTarget("AnyStringLitChanSend");

    [TestMethod]
    public void CheckAnyStringLitComposite() => CheckTarget("AnyStringLitComposite");

    [TestMethod]
    public void CheckAotDecodeStructValues() => CheckTarget("AotDecodeStructValues");

    [TestMethod]
    public void CheckAotReflectGaps() => CheckTarget("AotReflectGaps");

    [TestMethod]
    public void CheckAppendNamedSliceElement() => CheckTarget("AppendNamedSliceElement");

    [TestMethod]
    public void CheckAppendNilSliceElement() => CheckTarget("AppendNilSliceElement");

    [TestMethod]
    public void CheckAppendOfMake() => CheckTarget("AppendOfMake");

    [TestMethod]
    public void CheckAppendSlicedStringLiteral() => CheckTarget("AppendSlicedStringLiteral");

    [TestMethod]
    public void CheckAppendSpareArrayElements() => CheckTarget("AppendSpareArrayElements");

    [TestMethod]
    public void CheckAppendSpreadDefinedSlice() => CheckTarget("AppendSpreadDefinedSlice");

    [TestMethod]
    public void CheckAppendUntypedConst() => CheckTarget("AppendUntypedConst");

    [TestMethod]
    public void CheckApproxChanConstraint() => CheckTarget("ApproxChanConstraint");

    [TestMethod]
    public void CheckApproxStringDefinedType() => CheckTarget("ApproxStringDefinedType");

    [TestMethod]
    public void CheckApproxStringMethodConstraint() => CheckTarget("ApproxStringMethodConstraint");

    [TestMethod]
    public void CheckApproxStringMethodConstraintImport() => CheckTarget("ApproxStringMethodConstraintImport");

    [TestMethod]
    public void CheckArrayAliasBox() => CheckTarget("ArrayAliasBox");

    [TestMethod]
    public void CheckArrayAliasScalarField() => CheckTarget("ArrayAliasScalarField");

    [TestMethod]
    public void CheckArrayCastDerefClone() => CheckTarget("ArrayCastDerefClone");

    [TestMethod]
    public void CheckArrayCopyAliasSites() => CheckTarget("ArrayCopyAliasSites");

    [TestMethod]
    public void CheckArrayCopyGenericSites() => CheckTarget("ArrayCopyGenericSites");

    [TestMethod]
    public void CheckArrayElementBoxReceiverWrites() => CheckTarget("ArrayElementBoxReceiverWrites");

    [TestMethod]
    public void CheckArrayLengthUnevaluated() => CheckTarget("ArrayLengthUnevaluated");

    [TestMethod]
    public void CheckArrayLiteralBuiltin() => CheckTarget("ArrayLiteralBuiltin");

    [TestMethod]
    public void CheckArrayLiteralDeclaredLength() => CheckTarget("ArrayLiteralDeclaredLength");

    [TestMethod]
    public void CheckArrayNaNEquality() => CheckTarget("ArrayNaNEquality");

    [TestMethod]
    public void CheckArrayPlaceIdentity() => CheckTarget("ArrayPlaceIdentity");

    [TestMethod]
    public void CheckArrayPointerShorterView() => CheckTarget("ArrayPointerShorterView");

    [TestMethod]
    public void CheckArraySliceKeepsItsObject() => CheckTarget("ArraySliceKeepsItsObject");

    [TestMethod]
    public void CheckArrayViewBesideReferences() => CheckTarget("ArrayViewBesideReferences");

    [TestMethod]
    public void CheckAssertExactType() => CheckTarget("AssertExactType");

    [TestMethod]
    public void CheckArrayOfCrossPackageType() => CheckTarget("ArrayOfCrossPackageType");

    [TestMethod]
    public void CheckArrayPassByValue() => CheckTarget("ArrayPassByValue");

    [TestMethod]
    public void CheckArrayPointerConversion() => CheckTarget("ArrayPointerConversion");

    [TestMethod]
    public void CheckArrayPointerElementAlias() => CheckTarget("ArrayPointerElementAlias");

    [TestMethod]
    public void CheckArrayPointerElementDoors() => CheckTarget("ArrayPointerElementDoors");

    [TestMethod]
    public void CheckArrayPointerInt64Index() => CheckTarget("ArrayPointerInt64Index");

    [TestMethod]
    public void CheckArrayPointerViewDoors() => CheckTarget("ArrayPointerViewDoors");

    [TestMethod]
    public void CheckArrayRangeSnapshot() => CheckTarget("ArrayRangeSnapshot");

    [TestMethod]
    public void CheckArrayReassignAliases() => CheckTarget("ArrayReassignAliases");

    [TestMethod]
    public void CheckArrayReassignForms() => CheckTarget("ArrayReassignForms");

    [TestMethod]
    public void CheckArrayReassignUnsafe() => CheckTarget("ArrayReassignUnsafe");

    [TestMethod]
    public void CheckArraySwitchCases() => CheckTarget("ArraySwitchCases");

    [TestMethod]
    public void CheckArrayTypeArgZeroRefusals() => CheckTarget("ArrayTypeArgZeroRefusals");

    [TestMethod]
    public void CheckArrayValueCopySites() => CheckTarget("ArrayValueCopySites");

    [TestMethod]
    public void CheckArrayViewParameter() => CheckTarget("ArrayViewParameter");

    [TestMethod]
    public void CheckArrayViewWholeAssign() => CheckTarget("ArrayViewWholeAssign");

    [TestMethod]
    public void CheckArrayWideIndexAddress() => CheckTarget("ArrayWideIndexAddress");

    [TestMethod]
    public void CheckArrayPointerIdentity() => CheckTarget("ArrayPointerIdentity");

    [TestMethod]
    public void CheckArrayWindowAddress() => CheckTarget("ArrayWindowAddress");

    [TestMethod]
    public void CheckArrayZeroComparison() => CheckTarget("ArrayZeroComparison");

    [TestMethod]
    public void CheckAssertKeptMembers() => CheckTarget("AssertKeptMembers");

    [TestMethod]
    public void CheckAssignThroughTypeAssert() => CheckTarget("AssignThroughTypeAssert");

    [TestMethod]
    public void CheckAssignmentStoreOrder() => CheckTarget("AssignmentStoreOrder");

    [TestMethod]
    public void CheckAtlasNamedRefusals() => CheckTarget("AtlasNamedRefusals");

    [TestMethod]
    public void CheckAtomicFieldInPlace() => CheckTarget("AtomicFieldInPlace");

    [TestMethod]
    public void CheckAtomicFieldThroughPointer() => CheckTarget("AtomicFieldThroughPointer");

    [TestMethod]
    public void CheckAtomicPointerToNil() => CheckTarget("AtomicPointerToNil");

    [TestMethod]
    public void CheckAtomicValue() => CheckTarget("AtomicValue");

    [TestMethod]
    public void CheckAwaitName() => CheckTarget("AwaitName");

    [TestMethod]
    public void CheckAtomicValueTypedNilFunc() => CheckTarget("AtomicValueTypedNilFunc");

    [TestMethod]
    public void CheckAtomicValues() => CheckTarget("AtomicValues");

    [TestMethod]
    public void CheckBareReturnResultCopy() => CheckTarget("BareReturnResultCopy");

    [TestMethod]
    public void CheckBclTypeNameShadow() => CheckTarget("BclTypeNameShadow");

    [TestMethod]
    public void CheckBigIntWordLoops() => CheckTarget("BigIntWordLoops");

    [TestMethod]
    public void CheckBigUntypedConstComparison() => CheckTarget("BigUntypedConstComparison");

    [TestMethod]
    public void CheckBindingTempNames() => CheckTarget("BindingTempNames");

    [TestMethod]
    public void CheckBitwiseUntypedConst() => CheckTarget("BitwiseUntypedConst");

    [TestMethod]
    public void CheckBlankFieldValue() => CheckTarget("BlankFieldValue");

    [TestMethod]
    public void CheckBlankGenericFuncDiscard() => CheckTarget("BlankGenericFuncDiscard");

    [TestMethod]
    public void CheckBlankIdentifierCollision() => CheckTarget("BlankIdentifierCollision");

    [TestMethod]
    public void CheckBlankImportSideEffects() => CheckTarget("BlankImportSideEffects");

    [TestMethod]
    public void CheckBlankMultiResult() => CheckTarget("BlankMultiResult");

    [TestMethod]
    public void CheckBlankNamedReturn() => CheckTarget("BlankNamedReturn");

    [TestMethod]
    public void CheckBlankReceiverTypeParam() => CheckTarget("BlankReceiverTypeParam");

    [TestMethod]
    public void CheckBlankTypeDecl() => CheckTarget("BlankTypeDecl");

    [TestMethod]
    public void CheckBlankTypeParam() => CheckTarget("BlankTypeParam");

    [TestMethod]
    public void CheckBoolTypeParam() => CheckTarget("BoolTypeParam");

    [TestMethod]
    public void CheckBoundPastHiddenEmbed() => CheckTarget("BoundPastHiddenEmbed");

    [TestMethod]
    public void CheckBoxedForeignDefinedEmbed() => CheckTarget("BoxedForeignDefinedEmbed");

    [TestMethod]
    public void CheckBoxedMapFieldWrite() => CheckTarget("BoxedMapFieldWrite");

    [TestMethod]
    public void CheckBuildInfoSettings() => CheckTarget("BuildInfoSettings");

    [TestMethod]
    public void CheckBuiltinShadowLocal() => CheckTarget("BuiltinShadowLocal");

    [TestMethod]
    public void CheckByteSeqTypeParamConversion() => CheckTarget("ByteSeqTypeParamConversion");

    [TestMethod]
    public void CheckByteSliceStringVerbs() => CheckTarget("ByteSliceStringVerbs");

    [TestMethod]
    public void CheckByteTableStringConst() => CheckTarget("ByteTableStringConst");

    [TestMethod]
    public void CheckByteTableStringVar() => CheckTarget("ByteTableStringVar");

    [TestMethod]
    public void CheckCalleeValueOrder() => CheckTarget("CalleeValueOrder");

    [TestMethod]
    public void CheckCallerAcrossAnInterface() => CheckTarget("CallerAcrossAnInterface");

    [TestMethod]
    public void CheckCallerLineCallSite() => CheckTarget("CallerLineCallSite");

    [TestMethod]
    public void CheckCallerLineLiteralArgs() => CheckTarget("CallerLineLiteralArgs");

    [TestMethod]
    public void CheckCallerLineMultiLine() => CheckTarget("CallerLineMultiLine");

    [TestMethod]
    public void CheckCallerLineSliceLiterals() => CheckTarget("CallerLineSliceLiterals");

    [TestMethod]
    public void CheckCallerLineStackLocal() => CheckTarget("CallerLineStackLocal");

    [TestMethod]
    public void CheckCallerSkipInASum() => CheckTarget("CallerSkipInASum");

    [TestMethod]
    public void CheckCallerThroughEveryForm() => CheckTarget("CallerThroughEveryForm");

    [TestMethod]
    public void CheckCallersBelowMain() => CheckTarget("CallersBelowMain");

    [TestMethod]
    public void CheckCallersFromDeepDown() => CheckTarget("CallersFromDeepDown");

    [TestMethod]
    public void CheckCallerViaCallDepth() => CheckTarget("CallerViaCallDepth");

    [TestMethod]
    public void CheckCallerViaInterface() => CheckTarget("CallerViaInterface");

    [TestMethod]
    public void CheckCanonicalTypeIdentity() => CheckTarget("CanonicalTypeIdentity");

    [TestMethod]
    public void CheckCaptureHoistThroughConversion() => CheckTarget("CaptureHoistThroughConversion");

    [TestMethod]
    public void CheckCaptureModeFieldAddress() => CheckTarget("CaptureModeFieldAddress");

    [TestMethod]
    public void CheckCaptureModeFuncLitParam() => CheckTarget("CaptureModeFuncLitParam");

    [TestMethod]
    public void CheckCaptureModeParamClosure() => CheckTarget("CaptureModeParamClosure");

    [TestMethod]
    public void CheckCaptureModeValueParam() => CheckTarget("CaptureModeValueParam");

    [TestMethod]
    public void CheckCaptureModeValueParamUser() => CheckTarget("CaptureModeValueParamUser");

    [TestMethod]
    public void CheckCarriedPointerToField() => CheckTarget("CarriedPointerToField");

    [TestMethod]
    public void CheckCaseAndPackageOperandOrder() => CheckTarget("CaseAndPackageOperandOrder");

    [TestMethod]
    public void CheckCaseLabelFuncLiteral() => CheckTarget("CaseLabelFuncLiteral");

    [TestMethod]
    public void CheckCastNegativeNamedType() => CheckTarget("CastNegativeNamedType");

    [TestMethod]
    public void CheckCcgoStringTable() => CheckTarget("CcgoStringTable");

    [TestMethod]
    public void CheckCgoPseudoPackageTypes() => CheckTarget("CgoPseudoPackageTypes");

    [TestMethod]
    public void CheckChanDirectionAssert() => CheckTarget("ChanDirectionAssert");

    [TestMethod]
    public void CheckChanDirectionChain() => CheckTarget("ChanDirectionChain");

    [TestMethod]
    public void CheckChanDirectionLiveConversion() => CheckTarget("ChanDirectionLiveConversion");

    [TestMethod]
    public void CheckChanDirectionLiterals() => CheckTarget("ChanDirectionLiterals");

    [TestMethod]
    public void CheckChanDirectionTuples() => CheckTarget("ChanDirectionTuples");

    [TestMethod]
    public void CheckChanElemDims() => CheckTarget("ChanElemDims");

    [TestMethod]
    public void CheckChannelCapLen() => CheckTarget("ChannelCapLen");

    [TestMethod]
    public void CheckChannelDirectionInTypes() => CheckTarget("ChannelDirectionInTypes");

    [TestMethod]
    public void CheckChannelReceiveFromClosed() => CheckTarget("ChannelReceiveFromClosed");

    [TestMethod]
    public void CheckChannelReceiveFromNil() => CheckTarget("ChannelReceiveFromNil");

    [TestMethod]
    public void CheckChannelRendezvous() => CheckTarget("ChannelRendezvous");

    [TestMethod]
    public void CheckChannelSendToNil() => CheckTarget("ChannelSendToNil");

    [TestMethod]
    public void CheckChildProcessAttributes() => CheckTarget("ChildProcessAttributes");

    [TestMethod]
    public void CheckChildProcessNulInText() => CheckTarget("ChildProcessNulInText");

    [TestMethod]
    public void CheckClauseFuncLiterals() => CheckTarget("ClauseFuncLiterals");

    [TestMethod]
    public void CheckClearBuiltinShadow() => CheckTarget("ClearBuiltinShadow");

    [TestMethod]
    public void CheckCloseWakesBlocked() => CheckTarget("CloseWakesBlocked");

    [TestMethod]
    public void CheckClosedAdapterInstantiations() => CheckTarget("ClosedAdapterInstantiations");

    [TestMethod]
    public void CheckClosedChannelArrayElem() => CheckTarget("ClosedChannelArrayElem");

    [TestMethod]
    public void CheckClosureBareReturnNamedResults() => CheckTarget("ClosureBareReturnNamedResults");

    [TestMethod]
    public void CheckClosureCapturedPointerAddress() => CheckTarget("ClosureCapturedPointerAddress");

    [TestMethod]
    public void CheckClosureDeepReceiver() => CheckTarget("ClosureDeepReceiver");

    [TestMethod]
    public void CheckClosureDefer() => CheckTarget("ClosureDefer");

    [TestMethod]
    public void CheckClosureEmbeddedPromotedPtrMethod() => CheckTarget("ClosureEmbeddedPromotedPtrMethod");

    [TestMethod]
    public void CheckClosureLocalNoHeapBox() => CheckTarget("ClosureLocalNoHeapBox");

    [TestMethod]
    public void CheckClosureMixedReturnUnsigned() => CheckTarget("ClosureMixedReturnUnsigned");

    [TestMethod]
    public void CheckClosureParamShadow() => CheckTarget("ClosureParamShadow");

    [TestMethod]
    public void CheckClosurePtrLocalFieldMethod() => CheckTarget("ClosurePtrLocalFieldMethod");

    [TestMethod]
    public void CheckClosureReassignsPtrParam() => CheckTarget("ClosureReassignsPtrParam");

    [TestMethod]
    public void CheckClosureReturnAnonStruct() => CheckTarget("ClosureReturnAnonStruct");

    [TestMethod]
    public void CheckClosureSelfShadowCapture() => CheckTarget("ClosureSelfShadowCapture");

    [TestMethod]
    public void CheckClosureWriteVisibility() => CheckTarget("ClosureWriteVisibility");

    [TestMethod]
    public void CheckCollectionExpressionSlices() => CheckTarget("CollectionExpressionSlices");

    [TestMethod]
    public void CheckCollidingPackageNames() => CheckTarget("CollidingPackageNames");

    [TestMethod]
    public void CheckCollisionFieldBoxAccessor() => CheckTarget("CollisionFieldBoxAccessor");

    [TestMethod]
    public void CheckCollisionRenamedGlobalReceiver() => CheckTarget("CollisionRenamedGlobalReceiver");

    [TestMethod]
    public void CheckCollisionRenamedLocalBox() => CheckTarget("CollisionRenamedLocalBox");

    [TestMethod]
    public void CheckCombinedStructFields() => CheckTarget("CombinedStructFields");

    [TestMethod]
    public void CheckComparableMethodConstraintKey() => CheckTarget("ComparableMethodConstraintKey");

    [TestMethod]
    public void CheckComparableMethodPointerWitness() => CheckTarget("ComparableMethodPointerWitness");

    [TestMethod]
    public void CheckComplex64Product() => CheckTarget("Complex64Product");

    [TestMethod]
    public void CheckComplexConstCompare() => CheckTarget("ComplexConstCompare");

    [TestMethod]
    public void CheckComplexConstContext() => CheckTarget("ComplexConstContext");

    [TestMethod]
    public void CheckComplexConstOperand() => CheckTarget("ComplexConstOperand");

    [TestMethod]
    public void CheckComplexConstantParts() => CheckTarget("ComplexConstantParts");

    [TestMethod]
    public void CheckComplexFormat() => CheckTarget("ComplexFormat");

    [TestMethod]
    public void CheckComplexImaginaryShadow() => CheckTarget("ComplexImaginaryShadow");

    [TestMethod]
    public void CheckComplexSlotConstants() => CheckTarget("ComplexSlotConstants");

    [TestMethod]
    public void CheckComplexSwitchLabels() => CheckTarget("ComplexSwitchLabels");

    [TestMethod]
    public void CheckComplexTypeParamConst() => CheckTarget("ComplexTypeParamConst");

    [TestMethod]
    public void CheckComplexTypeParamConversion() => CheckTarget("ComplexTypeParamConversion");

    [TestMethod]
    public void CheckCompositeElementStringConcat() => CheckTarget("CompositeElementStringConcat");

    [TestMethod]
    public void CheckCompositeLiteralElements() => CheckTarget("CompositeLiteralElements");

    [TestMethod]
    public void CheckComputedNumbers() => CheckTarget("ComputedNumbers");

    [TestMethod]
    public void CheckConstantOperandKinds() => CheckTarget("ConstantOperandKinds");

    [TestMethod]
    public void CheckConstantsPastFloat64() => CheckTarget("ConstantsPastFloat64");

    [TestMethod]
    public void CheckConstComplementFloatContext() => CheckTarget("ConstComplementFloatContext");

    [TestMethod]
    public void CheckConstDefinedNarrowWideStep() => CheckTarget("ConstDefinedNarrowWideStep");

    [TestMethod]
    public void CheckConstDefinedUintBeyondUint32() => CheckTarget("ConstDefinedUintBeyondUint32");

    [TestMethod]
    public void CheckConstExprCSharpRefuses() => CheckTarget("ConstExprCSharpRefuses");

    [TestMethod]
    public void CheckConstExprTypeSlotKinds() => CheckTarget("ConstExprTypeSlotKinds");

    [TestMethod]
    public void CheckConstExprTypeSlots() => CheckTarget("ConstExprTypeSlots");

    [TestMethod]
    public void CheckConstFloatLiteralUnsignedOverflow() => CheckTarget("ConstFloatLiteralUnsignedOverflow");

    [TestMethod]
    public void CheckConstraintFuncType() => CheckTarget("ConstraintFuncType");

    [TestMethod]
    public void CheckConstShadowsParam() => CheckTarget("ConstShadowsParam");

    [TestMethod]
    public void CheckConstShiftAtOperandWidth() => CheckTarget("ConstShiftAtOperandWidth");

    [TestMethod]
    public void CheckConstSignLedOperand() => CheckTarget("ConstSignLedOperand");

    [TestMethod]
    public void CheckConstSignOverSignTypeSlot() => CheckTarget("ConstSignOverSignTypeSlot");

    [TestMethod]
    public void CheckConstStepPastInt64() => CheckTarget("ConstStepPastInt64");

    [TestMethod]
    public void CheckConstSubexprOverflow() => CheckTarget("ConstSubexprOverflow");

    [TestMethod]
    public void CheckConstantFidelity() => CheckTarget("ConstantFidelity");

    [TestMethod]
    public void CheckConstrainedSliceParamInPlace() => CheckTarget("ConstrainedSliceParamInPlace");

    [TestMethod]
    public void CheckConstraintAliases() => CheckTarget("ConstraintAliases");

    [TestMethod]
    public void CheckConstraintFuncValue() => CheckTarget("ConstraintFuncValue");

    [TestMethod]
    public void CheckConstraintHandedOn() => CheckTarget("ConstraintHandedOn");

    [TestMethod]
    public void CheckConstraintIntersection() => CheckTarget("ConstraintIntersection");

    [TestMethod]
    public void CheckConstraintOfTwoParameters() => CheckTarget("ConstraintOfTwoParameters");

    [TestMethod]
    public void CheckConstraintProxyEmbeddedInterface() => CheckTarget("ConstraintProxyEmbeddedInterface");

    [TestMethod]
    public void CheckConstraintStructEmbeddedInterface() => CheckTarget("ConstraintStructEmbeddedInterface");

    [TestMethod]
    public void CheckContextualKeywordTypeNames() => CheckTarget("ContextualKeywordTypeNames");

    [TestMethod]
    public void CheckConversionOnlyInterfaceLiteral() => CheckTarget("ConversionOnlyInterfaceLiteral");

    [TestMethod]
    public void CheckCrashDeferringFrames() => CheckTarget("CrashDeferringFrames");

    [TestMethod]
    public void CheckCrashFramesAllGo() => CheckTarget("CrashFramesAllGo");

    [TestMethod]
    public void CheckCrashGoroutineCreatedBy() => CheckTarget("CrashGoroutineCreatedBy");

    [TestMethod]
    public void CheckCrossPackageArrayZeroValue() => CheckTarget("CrossPackageArrayZeroValue");

    [TestMethod]
    public void CheckCrossPackageExportedVarAddress() => CheckTarget("CrossPackageExportedVarAddress");

    [TestMethod]
    public void CheckCrossPackageInterfaceDepth() => CheckTarget("CrossPackageInterfaceDepth");

    [TestMethod]
    public void CheckCrossPackagePointerEmbedHop() => CheckTarget("CrossPackagePointerEmbedHop");

    [TestMethod]
    public void CheckCrossPackagePointerReceiverVar() => CheckTarget("CrossPackagePointerReceiverVar");

    [TestMethod]
    public void CheckCrossPackagePromotedValueMethod() => CheckTarget("CrossPackagePromotedValueMethod");

    [TestMethod]
    public void CheckCrossPkgLiteralNestedField() => CheckTarget("CrossPkgLiteralNestedField");

    [TestMethod]
    public void CheckCrossPkgUser() => CheckTarget("CrossPkgUser");

    [TestMethod]
    public void CheckCtorFieldInitializerOmitted() => CheckTarget("CtorFieldInitializerOmitted");

    [TestMethod]
    public void CheckDeadPointerParamAlias() => CheckTarget("DeadPointerParamAlias");

    [TestMethod]
    public void CheckDeadlockAsleepShapes() => CheckTarget("DeadlockAsleepShapes");

    [TestMethod]
    public void CheckDeadlockGoroutineBlocks() => CheckTarget("DeadlockGoroutineBlocks");

    [TestMethod]
    public void CheckDeadlockNearMisses() => CheckTarget("DeadlockNearMisses");

    [TestMethod]
    public void CheckDeclaredTypeNamedFloat() => CheckTarget("DeclaredTypeNamedFloat");

    [TestMethod]
    public void CheckDeepEqual() => CheckTarget("DeepEqual");

    [TestMethod]
    public void CheckDeepEqualScalarSlices() => CheckTarget("DeepEqualScalarSlices");

    [TestMethod]
    public void CheckDeepSelectRecursion() => CheckTarget("DeepSelectRecursion");

    [TestMethod]
    public void CheckDeferArgEnclosingCapture() => CheckTarget("DeferArgEnclosingCapture");

    [TestMethod]
    public void CheckDeferBindsReceiver() => CheckTarget("DeferBindsReceiver");

    [TestMethod]
    public void CheckDeferCallFuncLitArgCapture() => CheckTarget("DeferCallFuncLitArgCapture");

    [TestMethod]
    public void CheckDeferCallOrder() => CheckTarget("DeferCallOrder");

    [TestMethod]
    public void CheckDeferCloseDefinedChan() => CheckTarget("DeferCloseDefinedChan");

    [TestMethod]
    public void CheckDeferClosure() => CheckTarget("DeferClosure");

    [TestMethod]
    public void CheckDeferDerefParam() => CheckTarget("DeferDerefParam");

    [TestMethod]
    public void CheckDeferDiscardedMultiValue() => CheckTarget("DeferDiscardedMultiValue");

    [TestMethod]
    public void CheckDeferEvalParam() => CheckTarget("DeferEvalParam");

    [TestMethod]
    public void CheckDeferEvalParamFunc() => CheckTarget("DeferEvalParamFunc");

    [TestMethod]
    public void CheckDeferFinallyLowering() => CheckTarget("DeferFinallyLowering");

    [TestMethod]
    public void CheckDeferFrameScopes() => CheckTarget("DeferFrameScopes");

    [TestMethod]
    public void CheckDeferGoAddressedOperand() => CheckTarget("DeferGoAddressedOperand");

    [TestMethod]
    public void CheckDeferGoManyArguments() => CheckTarget("DeferGoManyArguments");

    [TestMethod]
    public void CheckDeferGoMethodValueArgs() => CheckTarget("DeferGoMethodValueArgs");

    [TestMethod]
    public void CheckDeferGoPointerValueReceiver() => CheckTarget("DeferGoPointerValueReceiver");

    [TestMethod]
    public void CheckDeferHeapFieldPtrMethod() => CheckTarget("DeferHeapFieldPtrMethod");

    [TestMethod]
    public void CheckDeferHeapLocalPtrMethod() => CheckTarget("DeferHeapLocalPtrMethod");

    [TestMethod]
    public void CheckDeferInterfaceReturn() => CheckTarget("DeferInterfaceReturn");

    [TestMethod]
    public void CheckDeferLambdaParam() => CheckTarget("DeferLambdaParam");

    [TestMethod]
    public void CheckDeferLambdaReceiverCopy() => CheckTarget("DeferLambdaReceiverCopy");

    [TestMethod]
    public void CheckDeferLoopCapture() => CheckTarget("DeferLoopCapture");

    [TestMethod]
    public void CheckDeferMultiValueSpread() => CheckTarget("DeferMultiValueSpread");

    [TestMethod]
    public void CheckDeferNamedBool() => CheckTarget("DeferNamedBool");

    [TestMethod]
    public void CheckDeferNilInterface() => CheckTarget("DeferNilInterface");

    [TestMethod]
    public void CheckDeferPanicArg() => CheckTarget("DeferPanicArg");

    [TestMethod]
    public void CheckDeferPointerMethodResults() => CheckTarget("DeferPointerMethodResults");

    [TestMethod]
    public void CheckDeferPointerReceiver() => CheckTarget("DeferPointerReceiver");

    [TestMethod]
    public void CheckDeferPrintNoArguments() => CheckTarget("DeferPrintNoArguments");

    [TestMethod]
    public void CheckDeferRecoverInDeferred() => CheckTarget("DeferRecoverInDeferred");

    [TestMethod]
    public void CheckDeferSimple() => CheckTarget("DeferSimple");

    [TestMethod]
    public void CheckDeferThunkFrames() => CheckTarget("DeferThunkFrames");

    [TestMethod]
    public void CheckDeferTypelessReturns() => CheckTarget("DeferTypelessReturns");

    [TestMethod]
    public void CheckDeferValueFieldPtrReceiver() => CheckTarget("DeferValueFieldPtrReceiver");

    [TestMethod]
    public void CheckDeferValueReceiverSnapshot() => CheckTarget("DeferValueReceiverSnapshot");

    [TestMethod]
    public void CheckDeferVariadicCallee() => CheckTarget("DeferVariadicCallee");

    [TestMethod]
    public void CheckDeferredClosurePanicChain() => CheckTarget("DeferredClosurePanicChain");

    [TestMethod]
    public void CheckDeferredPanicStack() => CheckTarget("DeferredPanicStack");

    [TestMethod]
    public void CheckDefinedArrayChainSlice() => CheckTarget("DefinedArrayChainSlice");

    [TestMethod]
    public void CheckDefinedArrayConversion() => CheckTarget("DefinedArrayConversion");

    [TestMethod]
    public void CheckDefinedArrayPointer() => CheckTarget("DefinedArrayPointer");

    [TestMethod]
    public void CheckDefinedChainCompare() => CheckTarget("DefinedChainCompare");

    [TestMethod]
    public void CheckDefinedComplexConst() => CheckTarget("DefinedComplexConst");

    [TestMethod]
    public void CheckDefinedElemStringConversion() => CheckTarget("DefinedElemStringConversion");

    [TestMethod]
    public void CheckDefinedForeignStructConvert() => CheckTarget("DefinedForeignStructConvert");

    [TestMethod]
    public void CheckDefinedForeignStructChain() => CheckTarget("DefinedForeignStructChain");

    [TestMethod]
    public void CheckDefinedFuncTypeCopy() => CheckTarget("DefinedFuncTypeCopy");

    [TestMethod]
    public void CheckDefinedFuncTypeIdentity() => CheckTarget("DefinedFuncTypeIdentity");

    [TestMethod]
    public void CheckDefinedInterfaceOverNamed() => CheckTarget("DefinedInterfaceOverNamed");

    [TestMethod]
    public void CheckDefinedMapAliasParenDeref() => CheckTarget("DefinedMapAliasParenDeref");

    [TestMethod]
    public void CheckDefinedNamedPointer() => CheckTarget("DefinedNamedPointer");

    [TestMethod]
    public void CheckDefinedOverForeignLiteralAlias() => CheckTarget("DefinedOverForeignLiteralAlias");

    [TestMethod]
    public void CheckDefinedOverForeignNamedMap() => CheckTarget("DefinedOverForeignNamedMap");

    [TestMethod]
    public void CheckDefinedOverDefinedChannel() => CheckTarget("DefinedOverDefinedChannel");

    [TestMethod]
    public void CheckDefinedOverForeignNamedSlice() => CheckTarget("DefinedOverForeignNamedSlice");

    [TestMethod]
    public void CheckDefinedOverGenericContainer() => CheckTarget("DefinedOverGenericContainer");

    [TestMethod]
    public void CheckDefinedOverNamedComposite() => CheckTarget("DefinedOverNamedComposite");

    [TestMethod]
    public void CheckDefinedOverPointerTypeArg() => CheckTarget("DefinedOverPointerTypeArg");

    [TestMethod]
    public void CheckDefinedOverTwinField() => CheckTarget("DefinedOverTwinField");

    [TestMethod]
    public void CheckDefinedPlainCompare() => CheckTarget("DefinedPlainCompare");

    [TestMethod]
    public void CheckDefinedPointerStorageReinterpret() => CheckTarget("DefinedPointerStorageReinterpret");

    [TestMethod]
    public void CheckDefinedStructArrayFields() => CheckTarget("DefinedStructArrayFields");

    [TestMethod]
    public void CheckDefinedStructConversionCopy() => CheckTarget("DefinedStructConversionCopy");

    [TestMethod]
    public void CheckDefinedStructSyscall() => CheckTarget("DefinedStructSyscall");

    [TestMethod]
    public void CheckDefinedTypeChain() => CheckTarget("DefinedTypeChain");

    [TestMethod]
    public void CheckDefinedTypeEmbedFields() => CheckTarget("DefinedTypeEmbedFields");

    [TestMethod]
    public void CheckDefinedTypeEntryAliasedImport() => CheckTarget("DefinedTypeEntryAliasedImport");

    [TestMethod]
    public void CheckDefinedTypeMapKeys() => CheckTarget("DefinedTypeMapKeys");

    [TestMethod]
    public void CheckDefinedTypeHiddenMethodValue() => CheckTarget("DefinedTypeHiddenMethodValue");

    [TestMethod]
    public void CheckDefinedTypeOverEmbed() => CheckTarget("DefinedTypeOverEmbed");

    [TestMethod]
    public void CheckDefinedTypeOverForeignStruct() => CheckTarget("DefinedTypeOverForeignStruct");

    [TestMethod]
    public void CheckDefinedTypeOverGenericInterface() => CheckTarget("DefinedTypeOverGenericInterface");

    [TestMethod]
    public void CheckDefinedTypeOverInstantiation() => CheckTarget("DefinedTypeOverInstantiation");

    [TestMethod]
    public void CheckDefinedTypeOverInterface() => CheckTarget("DefinedTypeOverInterface");

    [TestMethod]
    public void CheckDefinedTypeOverLiteralAlias() => CheckTarget("DefinedTypeOverLiteralAlias");

    [TestMethod]
    public void CheckDefinedTypeOverPkgType() => CheckTarget("DefinedTypeOverPkgType");

    [TestMethod]
    public void CheckDefinedTypeOwnNamePromotedField() => CheckTarget("DefinedTypeOwnNamePromotedField");

    [TestMethod]
    public void CheckDefinedTypePointerFields() => CheckTarget("DefinedTypePointerFields");

    [TestMethod]
    public void CheckDefinedTypePromotedMethods() => CheckTarget("DefinedTypePromotedMethods");

    [TestMethod]
    public void CheckDefinedTypePromotedShadow() => CheckTarget("DefinedTypePromotedShadow");

    [TestMethod]
    public void CheckDelegateNames() => CheckTarget("DelegateNames");

    [TestMethod]
    public void CheckDeltaNameEdgeCases() => CheckTarget("DeltaNameEdgeCases");

    [TestMethod]
    public void CheckDeltaNameProjection() => CheckTarget("DeltaNameProjection");

    [TestMethod]
    public void CheckDerefInterfaceAssign() => CheckTarget("DerefInterfaceAssign");

    [TestMethod]
    public void CheckDerefPointerToField() => CheckTarget("DerefPointerToField");

    [TestMethod]
    public void CheckDerivedInterfaceStructuralProbe() => CheckTarget("DerivedInterfaceStructuralProbe");

    [TestMethod]
    public void CheckDescriptorCarrierFieldName() => CheckTarget("DescriptorCarrierFieldName");

    [TestMethod]
    public void CheckDigitPathElement() => CheckTarget("DigitPathElement");

    [TestMethod]
    public void CheckDirectBoxReceiverPassedWhole() => CheckTarget("DirectBoxReceiverPassedWhole");

    [TestMethod]
    public void CheckDivideByZeroPanic() => CheckTarget("DivideByZeroPanic");

    [TestMethod]
    public void CheckDotImportAdapterNameInHolder() => CheckTarget("DotImportAdapterNameInHolder");

    [TestMethod]
    public void CheckDotImportNameCollision() => CheckTarget("DotImportNameCollision");

    [TestMethod]
    public void CheckDotImportRenamedPackage() => CheckTarget("DotImportRenamedPackage");

    [TestMethod]
    public void CheckDotImportRenamedType() => CheckTarget("DotImportRenamedType");

    [TestMethod]
    public void CheckDotImportVariableAssign() => CheckTarget("DotImportVariableAssign");

    [TestMethod]
    public void CheckDottedModulePath() => CheckTarget("DottedModulePath");

    [TestMethod]
    public void CheckDynIfaceParamNameCollision() => CheckTarget("DynIfaceParamNameCollision");

    [TestMethod]
    public void CheckDynamicInterfaceKeywordMethod() => CheckTarget("DynamicInterfaceKeywordMethod");

    [TestMethod]
    public void CheckElementAddressCompare() => CheckTarget("ElementAddressCompare");

    [TestMethod]
    public void CheckElementAddressUnsignedIndex() => CheckTarget("ElementAddressUnsignedIndex");

    [TestMethod]
    public void CheckElidedAnyCompositeElems() => CheckTarget("ElidedAnyCompositeElems");

    [TestMethod]
    public void CheckElidedArrayIfaceCrossPackage() => CheckTarget("ElidedArrayIfaceCrossPackage");

    [TestMethod]
    public void CheckElidedNestedPtrComposite() => CheckTarget("ElidedNestedPtrComposite");

    [TestMethod]
    public void CheckElidedPointerLiteral() => CheckTarget("ElidedPointerLiteral");

    [TestMethod]
    public void CheckElidedPtrElemIfaceAssign() => CheckTarget("ElidedPtrElemIfaceAssign");

    [TestMethod]
    public void CheckElidedStructInterfaceField() => CheckTarget("ElidedStructInterfaceField");

    [TestMethod]
    public void CheckEmbedAtTwoDepths() => CheckTarget("EmbedAtTwoDepths");

    [TestMethod]
    public void CheckEmbedDepthMethodPromotion() => CheckTarget("EmbedDepthMethodPromotion");

    [TestMethod]
    public void CheckEmbedDirectiveForms() => CheckTarget("EmbedDirectiveForms");

    [TestMethod]
    public void CheckEmbedIfacePartialPromotion() => CheckTarget("EmbedIfacePartialPromotion");

    [TestMethod]
    public void CheckEmbedKeywordFieldName() => CheckTarget("EmbedKeywordFieldName");

    [TestMethod]
    public void CheckEmbedLayoutMatchesGo() => CheckTarget("EmbedLayoutMatchesGo");

    [TestMethod]
    public void CheckEmbeddedArrayCopy() => CheckTarget("EmbeddedArrayCopy");

    [TestMethod]
    public void CheckEmbeddedFuncTypePromotion() => CheckTarget("EmbeddedFuncTypePromotion");

    [TestMethod]
    public void CheckEmbeddedGenericPromotion() => CheckTarget("EmbeddedGenericPromotion");

    [TestMethod]
    public void CheckEmbeddedIfaceSecondAssert() => CheckTarget("EmbeddedIfaceSecondAssert");

    [TestMethod]
    public void CheckEmbeddedInterfaceMergedMethod() => CheckTarget("EmbeddedInterfaceMergedMethod");

    [TestMethod]
    public void CheckEmbeddedInterfaceWitness() => CheckTarget("EmbeddedInterfaceWitness");

    [TestMethod]
    public void CheckEmbeddedPointerFieldIdentity() => CheckTarget("EmbeddedPointerFieldIdentity");

    [TestMethod]
    public void CheckEmbeddedPointerNilAssign() => CheckTarget("EmbeddedPointerNilAssign");

    [TestMethod]
    public void CheckEmbeddedStructNamedField() => CheckTarget("EmbeddedStructNamedField");

    [TestMethod]
    public void CheckEmbeddedStructValueCopy() => CheckTarget("EmbeddedStructValueCopy");

    [TestMethod]
    public void CheckEmbeddedTypeNameCollision() => CheckTarget("EmbeddedTypeNameCollision");

    [TestMethod]
    public void CheckEmbeddedValuePointerMethod() => CheckTarget("EmbeddedValuePointerMethod");

    [TestMethod]
    public void CheckEmbedNamedAsType() => CheckTarget("EmbedNamedAsType");

    [TestMethod]
    public void CheckEmptyIfaceImplementRecord() => CheckTarget("EmptyIfaceImplementRecord");

    [TestMethod]
    public void CheckEmptyInterfaceTypeArgument() => CheckTarget("EmptyInterfaceTypeArgument");

    [TestMethod]
    public void CheckEmptyStructLiteralCtor() => CheckTarget("EmptyStructLiteralCtor");

    [TestMethod]
    public void CheckEmptyStructMapSet() => CheckTarget("EmptyStructMapSet");

    [TestMethod]
    public void CheckEnvironBlockWalk() => CheckTarget("EnvironBlockWalk");

    [TestMethod]
    public void CheckEqualInnerUnnamedStructs() => CheckTarget("EqualInnerUnnamedStructs");

    [TestMethod]
    public void CheckEqualInlineConstraints() => CheckTarget("EqualInlineConstraints");

    [TestMethod]
    public void CheckErasedConversionOperand() => CheckTarget("ErasedConversionOperand");

    [TestMethod]
    public void CheckErrorConstraint() => CheckTarget("ErrorConstraint");

    [TestMethod]
    public void CheckErrorConstraintEmbedAndClosure() => CheckTarget("ErrorConstraintEmbedAndClosure");

    [TestMethod]
    public void CheckErrorMethodPanicFormat() => CheckTarget("ErrorMethodPanicFormat");

    [TestMethod]
    public void CheckErrorfFormatting() => CheckTarget("ErrorfFormatting");

    [TestMethod]
    public void CheckEscapedLoopVarSiblingIndex() => CheckTarget("EscapedLoopVarSiblingIndex");

    [TestMethod]
    public void CheckEscapedParamDerefInLambda() => CheckTarget("EscapedParamDerefInLambda");

    [TestMethod]
    public void CheckExecBesideSignals() => CheckTarget("ExecBesideSignals");

    [TestMethod]
    public void CheckExplicitAddressReceiverWrites() => CheckTarget("ExplicitAddressReceiverWrites");

    [TestMethod]
    public void CheckExplicitConstraintInstantiation() => CheckTarget("ExplicitConstraintInstantiation");

    [TestMethod]
    public void CheckExplicitDerefConversionStore() => CheckTarget("ExplicitDerefConversionStore");

    [TestMethod]
    public void CheckExplicitDerefElementAddress() => CheckTarget("ExplicitDerefElementAddress");

    [TestMethod]
    public void CheckExplicitInterfaceConversionCopy() => CheckTarget("ExplicitInterfaceConversionCopy");

    [TestMethod]
    public void CheckExportedAliasUnexportedTarget() => CheckTarget("ExportedAliasUnexportedTarget");

    [TestMethod]
    public void CheckExportedEmptyStructAlias() => CheckTarget("ExportedEmptyStructAlias");

    [TestMethod]
    public void CheckExportedFieldTypeArgUnexported() => CheckTarget("ExportedFieldTypeArgUnexported");

    [TestMethod]
    public void CheckExportedFuncOfUnexportedFuncType() => CheckTarget("ExportedFuncOfUnexportedFuncType");

    [TestMethod]
    public void CheckExportedGenericArrayZero() => CheckTarget("ExportedGenericArrayZero");

    [TestMethod]
    public void CheckExprSwitch() => CheckTarget("ExprSwitch");

    [TestMethod]
    public void CheckFieldAccessReinterpret() => CheckTarget("FieldAccessReinterpret");

    [TestMethod]
    public void CheckFieldAddressProperties() => CheckTarget("FieldAddressProperties");

    [TestMethod]
    public void CheckFieldChainBoxReceiver() => CheckTarget("FieldChainBoxReceiver");

    [TestMethod]
    public void CheckFieldDimsCargo() => CheckTarget("FieldDimsCargo");

    [TestMethod]
    public void CheckFieldNameShadowsLoopVar() => CheckTarget("FieldNameShadowsLoopVar");

    [TestMethod]
    public void CheckFieldNameTypeMethodCollision() => CheckTarget("FieldNameTypeMethodCollision");

    [TestMethod]
    public void CheckFieldNamedAsType() => CheckTarget("FieldNamedAsType");

    [TestMethod]
    public void CheckFieldNumberPlaces() => CheckTarget("FieldNumberPlaces");

    [TestMethod]
    public void CheckFieldNumberSyscalls() => CheckTarget("FieldNumberSyscalls");

    [TestMethod]
    public void CheckFieldViewOverGoStruct() => CheckTarget("FieldViewOverGoStruct");

    [TestMethod]
    public void CheckFieldViewOverReferenceStruct() => CheckTarget("FieldViewOverReferenceStruct");

    [TestMethod]
    public void CheckFileNameBuildConstraints() => CheckTarget("FileNameBuildConstraints");

    [TestMethod]
    public void CheckFinalizerSetsItselfAgain() => CheckTarget("FinalizerSetsItselfAgain");

    [TestMethod]
    public void CheckFindFirstFileData() => CheckTarget("FindFirstFileData");

    [TestMethod]
    public void CheckFixedArrayBufferPointer() => CheckTarget("FixedArrayBufferPointer");

    [TestMethod]
    public void CheckFixedTypeAsGenericInterface() => CheckTarget("FixedTypeAsGenericInterface");

    [TestMethod]
    public void CheckFloat32AndWideConstants() => CheckTarget("Float32AndWideConstants");

    [TestMethod]
    public void CheckFloatCompareUntypedMaxUint64() => CheckTarget("FloatCompareUntypedMaxUint64");

    [TestMethod]
    public void CheckFloatConstIntContext() => CheckTarget("FloatConstIntContext");

    [TestMethod]
    public void CheckFloatFormatExponent() => CheckTarget("FloatFormatExponent");

    [TestMethod]
    public void CheckFloatFormatting() => CheckTarget("FloatFormatting");

    [TestMethod]
    public void CheckFloatKindConstArrayLength() => CheckTarget("FloatKindConstArrayLength");

    [TestMethod]
    public void CheckFloatToIntegerConversion() => CheckTarget("FloatToIntegerConversion");

    [TestMethod]
    public void CheckForClauseSpill() => CheckTarget("ForClauseSpill");

    [TestMethod]
    public void CheckForeignAnonInterfaceAliasAlias() => CheckTarget("ForeignAnonInterfaceAliasAlias");

    [TestMethod]
    public void CheckForeignGenericEmbedMethods() => CheckTarget("ForeignGenericEmbedMethods");

    [TestMethod]
    public void CheckForeignPromotionAtRunTime() => CheckTarget("ForeignPromotionAtRunTime");

    [TestMethod]
    public void CheckForeignTermMethodConstraint() => CheckTarget("ForeignTermMethodConstraint");

    [TestMethod]
    public void CheckForInitMixedTypes() => CheckTarget("ForInitMixedTypes");

    [TestMethod]
    public void CheckForInitShadowedUse() => CheckTarget("ForInitShadowedUse");

    [TestMethod]
    public void CheckForInitTupleCopiesPointerParam() => CheckTarget("ForInitTupleCopiesPointerParam");

    [TestMethod]
    public void CheckForLoopPerIterationVars() => CheckTarget("ForLoopPerIterationVars");

    [TestMethod]
    public void CheckForMethodInitPost() => CheckTarget("ForMethodInitPost");

    [TestMethod]
    public void CheckForVarMasksBlockLevel() => CheckTarget("ForVarMasksBlockLevel");

    [TestMethod]
    public void CheckForVarMasksFuncLevel() => CheckTarget("ForVarMasksFuncLevel");

    [TestMethod]
    public void CheckForeignAdapterNameCollision() => CheckTarget("ForeignAdapterNameCollision");

    [TestMethod]
    public void CheckForeignAdapterSameNamePackage() => CheckTarget("ForeignAdapterSameNamePackage");

    [TestMethod]
    public void CheckForeignAdapterSameNameStruct() => CheckTarget("ForeignAdapterSameNameStruct");

    [TestMethod]
    public void CheckForeignAliasElementAddress() => CheckTarget("ForeignAliasElementAddress");

    [TestMethod]
    public void CheckForeignAliasFieldAccess() => CheckTarget("ForeignAliasFieldAccess");

    [TestMethod]
    public void CheckForeignAliasPointerEmbed() => CheckTarget("ForeignAliasPointerEmbed");

    [TestMethod]
    public void CheckForeignAliasSpelling() => CheckTarget("ForeignAliasSpelling");

    [TestMethod]
    public void CheckForeignAndUnnamedStructConversion() => CheckTarget("ForeignAndUnnamedStructConversion");

    [TestMethod]
    public void CheckForeignAnonStructAliasAlias() => CheckTarget("ForeignAnonStructAliasAlias");

    [TestMethod]
    public void CheckForeignAnonStructAliasElemAddress() => CheckTarget("ForeignAnonStructAliasElemAddress");

    [TestMethod]
    public void CheckForeignAnonStructForwardAlias() => CheckTarget("ForeignAnonStructForwardAlias");

    [TestMethod]
    public void CheckForeignArrayDefinedType() => CheckTarget("ForeignArrayDefinedType");

    [TestMethod]
    public void CheckForeignCarrierRootShadow() => CheckTarget("ForeignCarrierRootShadow");

    [TestMethod]
    public void CheckForeignCarrierVersionedPath() => CheckTarget("ForeignCarrierVersionedPath");

    [TestMethod]
    public void CheckForeignConstraintProxy() => CheckTarget("ForeignConstraintProxy");

    [TestMethod]
    public void CheckForeignDefinedConversion() => CheckTarget("ForeignDefinedConversion");

    [TestMethod]
    public void CheckForeignDefinedEmbedNames() => CheckTarget("ForeignDefinedEmbedNames");

    [TestMethod]
    public void CheckForeignDefinedPairConversion() => CheckTarget("ForeignDefinedPairConversion");

    [TestMethod]
    public void CheckForeignEmbedPromotedPointer() => CheckTarget("ForeignEmbedPromotedPointer");

    [TestMethod]
    public void CheckForeignEmbedSealedMarker() => CheckTarget("ForeignEmbedSealedMarker");

    [TestMethod]
    public void CheckForeignGenericClosedAdapterPairs() => CheckTarget("ForeignGenericClosedAdapterPairs");

    [TestMethod]
    public void CheckForeignGenericEmbedField() => CheckTarget("ForeignGenericEmbedField");

    [TestMethod]
    public void CheckForeignGenericInstantiations() => CheckTarget("ForeignGenericInstantiations");

    [TestMethod]
    public void CheckForeignGenericOpenInterfaceCast() => CheckTarget("ForeignGenericOpenInterfaceCast");

    [TestMethod]
    public void CheckForeignGenericPointerEmbed() => CheckTarget("ForeignGenericPointerEmbed");

    [TestMethod]
    public void CheckForeignGenericPtrEmbed() => CheckTarget("ForeignGenericPtrEmbed");

    [TestMethod]
    public void CheckForeignIfaceFieldPointer() => CheckTarget("ForeignIfaceFieldPointer");

    [TestMethod]
    public void CheckForeignInterfaceFieldPromotion() => CheckTarget("ForeignInterfaceFieldPromotion");

    [TestMethod]
    public void CheckForeignNamedPointerFieldIface() => CheckTarget("ForeignNamedPointerFieldIface");

    [TestMethod]
    public void CheckForeignPairNumericConv() => CheckTarget("ForeignPairNumericConv");

    [TestMethod]
    public void CheckForeignPairStructConversion() => CheckTarget("ForeignPairStructConversion");

    [TestMethod]
    public void CheckForeignPointerImplementSuppression() => CheckTarget("ForeignPointerImplementSuppression");

    [TestMethod]
    public void CheckForeignPtrEmbedIfaceStd() => CheckTarget("ForeignPtrEmbedIfaceStd");

    [TestMethod]
    public void CheckForeignPtrEmbedIfaceUser() => CheckTarget("ForeignPtrEmbedIfaceUser");

    [TestMethod]
    public void CheckForeignSameNameValueEmbedIface() => CheckTarget("ForeignSameNameValueEmbedIface");

    [TestMethod]
    public void CheckForeignSelfConstraintValue() => CheckTarget("ForeignSelfConstraintValue");

    [TestMethod]
    public void CheckForeignSlicePointerView() => CheckTarget("ForeignSlicePointerView");

    [TestMethod]
    public void CheckForeignTwinNameConversion() => CheckTarget("ForeignTwinNameConversion");

    [TestMethod]
    public void CheckForeignUnexportedArrayWrapper() => CheckTarget("ForeignUnexportedArrayWrapper");

    [TestMethod]
    public void CheckForeignUnexportedPromotion() => CheckTarget("ForeignUnexportedPromotion");

    [TestMethod]
    public void CheckForeignUnexportedPtrEmbed() => CheckTarget("ForeignUnexportedPtrEmbed");

    [TestMethod]
    public void CheckForeignUnnamedStructInterface() => CheckTarget("ForeignUnnamedStructInterface");

    [TestMethod]
    public void CheckForeignUnnamedStructMove() => CheckTarget("ForeignUnnamedStructMove");

    [TestMethod]
    public void CheckForeignValueConstraintBody() => CheckTarget("ForeignValueConstraintBody");

    [TestMethod]
    public void CheckForeignValueEmbedBoxReceiver() => CheckTarget("ForeignValueEmbedBoxReceiver");

    [TestMethod]
    public void CheckForeignValueImplementSuppression() => CheckTarget("ForeignValueImplementSuppression");

    [TestMethod]
    public void CheckForeignValueSlice() => CheckTarget("ForeignValueSlice");

    [TestMethod]
    public void CheckForeignValueTypeConstraint() => CheckTarget("ForeignValueTypeConstraint");

    [TestMethod]
    public void CheckForeverWaitWorkersMainReturns() => CheckTarget("ForeverWaitWorkersMainReturns");

    [TestMethod]
    public void CheckFormatTypeAdapters() => CheckTarget("FormatTypeAdapters");

    [TestMethod]
    public void CheckForwardAliasChainRecord() => CheckTarget("ForwardAliasChainRecord");

    [TestMethod]
    public void CheckForwarderConstraintAlias() => CheckTarget("ForwarderConstraintAlias");

    [TestMethod]
    public void CheckForwarderDirectionalChannel() => CheckTarget("ForwarderDirectionalChannel");

    [TestMethod]
    public void CheckForwarderWitnessUsing() => CheckTarget("ForwarderWitnessUsing");

    [TestMethod]
    public void CheckFractionalIntConst() => CheckTarget("FractionalIntConst");

    [TestMethod]
    public void CheckFrameFuncIdentity() => CheckTarget("FrameFuncIdentity");

    [TestMethod]
    public void CheckFuncAliasConversion() => CheckTarget("FuncAliasConversion");

    [TestMethod]
    public void CheckFuncConstraintForms() => CheckTarget("FuncConstraintForms");

    [TestMethod]
    public void CheckFuncConversionIdentity() => CheckTarget("FuncConversionIdentity");

    [TestMethod]
    public void CheckFuncFieldNestedTupleParam() => CheckTarget("FuncFieldNestedTupleParam");

    [TestMethod]
    public void CheckFuncFieldUnexportedType() => CheckTarget("FuncFieldUnexportedType");

    [TestMethod]
    public void CheckFuncForPCName() => CheckTarget("FuncForPCName");

    [TestMethod]
    public void CheckFuncLitArgCapture() => CheckTarget("FuncLitArgCapture");

    [TestMethod]
    public void CheckFuncLitCaptureInCondition() => CheckTarget("FuncLitCaptureInCondition");

    [TestMethod]
    public void CheckFuncLitEmptyInterfaceTarget() => CheckTarget("FuncLitEmptyInterfaceTarget");

    [TestMethod]
    public void CheckFuncLitNumericTupleReturn() => CheckTarget("FuncLitNumericTupleReturn");

    [TestMethod]
    public void CheckFuncLitStringConcatReturn() => CheckTarget("FuncLitStringConcatReturn");

    [TestMethod]
    public void CheckFuncLitTupleResultInfer() => CheckTarget("FuncLitTupleResultInfer");

    [TestMethod]
    public void CheckFuncLitUntypedConstReturn() => CheckTarget("FuncLitUntypedConstReturn");

    [TestMethod]
    public void CheckFuncLitValueInterfaceResult() => CheckTarget("FuncLitValueInterfaceResult");

    [TestMethod]
    public void CheckFuncLitValueResultTyping() => CheckTarget("FuncLitValueResultTyping");

    [TestMethod]
    public void CheckFuncLiteralAfterCallInSlice() => CheckTarget("FuncLiteralAfterCallInSlice");

    [TestMethod]
    public void CheckFuncLiteralCallerNames() => CheckTarget("FuncLiteralCallerNames");

    [TestMethod]
    public void CheckFuncLiteralDeclaredResultIface() => CheckTarget("FuncLiteralDeclaredResultIface");

    [TestMethod]
    public void CheckFuncLiteralOperand() => CheckTarget("FuncLiteralOperand");

    [TestMethod]
    public void CheckFuncMethodSameNameCollision() => CheckTarget("FuncMethodSameNameCollision");

    [TestMethod]
    public void CheckFuncPointerIdentity() => CheckTarget("FuncPointerIdentity");

    [TestMethod]
    public void CheckFuncNamedMain() => CheckTarget("FuncNamedMain");

    [TestMethod]
    public void CheckFuncPointerNamedConversion() => CheckTarget("FuncPointerNamedConversion");

    [TestMethod]
    public void CheckFuncReadAsOtherFunc() => CheckTarget("FuncReadAsOtherFunc");

    [TestMethod]
    public void CheckFuncResultShapes() => CheckTarget("FuncResultShapes");

    [TestMethod]
    public void CheckFuncResultSpreadConversion() => CheckTarget("FuncResultSpreadConversion");

    [TestMethod]
    public void CheckFuncTypeInDefinedType() => CheckTarget("FuncTypeInDefinedType");

    [TestMethod]
    public void CheckFuncTypeNilConversion() => CheckTarget("FuncTypeNilConversion");

    [TestMethod]
    public void CheckFuncTypeParam() => CheckTarget("FuncTypeParam");

    [TestMethod]
    public void CheckFuncTypePointerMethod() => CheckTarget("FuncTypePointerMethod");

    [TestMethod]
    public void CheckFuncTypeVerbs() => CheckTarget("FuncTypeVerbs");

    [TestMethod]
    public void CheckFuncValueMethodClash() => CheckTarget("FuncValueMethodClash");

    [TestMethod]
    public void CheckFuncVsMethodOverload() => CheckTarget("FuncVsMethodOverload");

    [TestMethod]
    public void CheckFuncWordShapes() => CheckTarget("FuncWordShapes");

    [TestMethod]
    public void CheckGeneratedCallers() => CheckTarget("GeneratedCallers");

    [TestMethod]
    public void CheckGeneratedSuffixGoFile() => CheckTarget("GeneratedSuffixGoFile");

    [TestMethod]
    public void CheckGenericAliasConversion() => CheckTarget("GenericAliasConversion");

    [TestMethod]
    public void CheckGenericArrayConstraint() => CheckTarget("GenericArrayConstraint");

    [TestMethod]
    public void CheckGenericArrayStores() => CheckTarget("GenericArrayStores");

    [TestMethod]
    public void CheckGenericArrayTypeArgZero() => CheckTarget("GenericArrayTypeArgZero");

    [TestMethod]
    public void CheckGenericAtomicPointerField() => CheckTarget("GenericAtomicPointerField");

    [TestMethod]
    public void CheckGenericBodyArrayCopies() => CheckTarget("GenericBodyArrayCopies");

    [TestMethod]
    public void CheckGenericCallOfLiteralAddress() => CheckTarget("GenericCallOfLiteralAddress");

    [TestMethod]
    public void CheckGenericCompositeLiterals() => CheckTarget("GenericCompositeLiterals");

    [TestMethod]
    public void CheckGenericCompositeType() => CheckTarget("GenericCompositeType");

    [TestMethod]
    public void CheckGenericConstraintProxy() => CheckTarget("GenericConstraintProxy");

    [TestMethod]
    public void CheckGenericConstraintRecord() => CheckTarget("GenericConstraintRecord");

    [TestMethod]
    public void CheckGenericDefinedForeignShapes() => CheckTarget("GenericDefinedForeignShapes");

    [TestMethod]
    public void CheckGenericDefinedMapChan() => CheckTarget("GenericDefinedMapChan");

    [TestMethod]
    public void CheckGenericDelegateAdapter() => CheckTarget("GenericDelegateAdapter");

    [TestMethod]
    public void CheckGenericDelegateGenericIface() => CheckTarget("GenericDelegateGenericIface");

    [TestMethod]
    public void CheckGenericElidedPointerElements() => CheckTarget("GenericElidedPointerElements");

    [TestMethod]
    public void CheckGenericEmbedOneInstantiation() => CheckTarget("GenericEmbedOneInstantiation");

    [TestMethod]
    public void CheckGenericEmbedPromotion() => CheckTarget("GenericEmbedPromotion");

    [TestMethod]
    public void CheckGenericEmptyInterface() => CheckTarget("GenericEmptyInterface");

    [TestMethod]
    public void CheckGenericFieldNamedLikeTypeParam() => CheckTarget("GenericFieldNamedLikeTypeParam");

    [TestMethod]
    public void CheckGenericForeignAdapterInstantiations() => CheckTarget("GenericForeignAdapterInstantiations");

    [TestMethod]
    public void CheckGenericFuncCall() => CheckTarget("GenericFuncCall");

    [TestMethod]
    public void CheckGenericFuncDecl() => CheckTarget("GenericFuncDecl");

    [TestMethod]
    public void CheckGenericFuncInstantiationArg() => CheckTarget("GenericFuncInstantiationArg");

    [TestMethod]
    public void CheckGenericFuncLocalIdentity() => CheckTarget("GenericFuncLocalIdentity");

    [TestMethod]
    public void CheckGenericFuncLocalNodes() => CheckTarget("GenericFuncLocalNodes");

    [TestMethod]
    public void CheckGenericFuncTypeArgImplement() => CheckTarget("GenericFuncTypeArgImplement");

    [TestMethod]
    public void CheckGenericFuncTypeAssign() => CheckTarget("GenericFuncTypeAssign");

    [TestMethod]
    public void CheckGenericHolderForeignConstraint() => CheckTarget("GenericHolderForeignConstraint");

    [TestMethod]
    public void CheckGenericHomePairs() => CheckTarget("GenericHomePairs");

    [TestMethod]
    public void CheckGenericIfaceAssert() => CheckTarget("GenericIfaceAssert");

    [TestMethod]
    public void CheckGenericIfaceEmbedForwarder() => CheckTarget("GenericIfaceEmbedForwarder");

    [TestMethod]
    public void CheckGenericImplCarrierShapes() => CheckTarget("GenericImplCarrierShapes");

    [TestMethod]
    public void CheckGenericInPlaceInterface() => CheckTarget("GenericInPlaceInterface");

    [TestMethod]
    public void CheckGenericInPlaceInterfaceCrossPackage() => CheckTarget("GenericInPlaceInterfaceCrossPackage");

    [TestMethod]
    public void CheckGenericInstClosedIface() => CheckTarget("GenericInstClosedIface");

    [TestMethod]
    public void CheckGenericInstClosedIfaceConsumer() => CheckTarget("GenericInstClosedIfaceConsumer");

    [TestMethod]
    public void CheckGenericIntegerSliceBound() => CheckTarget("GenericIntegerSliceBound");

    [TestMethod]
    public void CheckGenericInterfaceAnyLiteral() => CheckTarget("GenericInterfaceAnyLiteral");

    [TestMethod]
    public void CheckGenericInterfaceBelowEmbeds() => CheckTarget("GenericInterfaceBelowEmbeds");

    [TestMethod]
    public void CheckGenericInterfaceConstraint() => CheckTarget("GenericInterfaceConstraint");

    [TestMethod]
    public void CheckGenericInterfaceCrossPackage() => CheckTarget("GenericInterfaceCrossPackage");

    [TestMethod]
    public void CheckGenericLiftAndDeepEmbed() => CheckTarget("GenericLiftAndDeepEmbed");

    [TestMethod]
    public void CheckGenericLiftedInterfaceField() => CheckTarget("GenericLiftedInterfaceField");

    [TestMethod]
    public void CheckGenericLocalTypeNames() => CheckTarget("GenericLocalTypeNames");

    [TestMethod]
    public void CheckGenericMapArgPointerImpl() => CheckTarget("GenericMapArgPointerImpl");

    [TestMethod]
    public void CheckGenericMethodReflect() => CheckTarget("GenericMethodReflect");

    [TestMethod]
    public void CheckGenericNamedArrayType() => CheckTarget("GenericNamedArrayType");

    [TestMethod]
    public void CheckGenericNamedFuncArg() => CheckTarget("GenericNamedFuncArg");

    [TestMethod]
    public void CheckGenericNamedPointers() => CheckTarget("GenericNamedPointers");

    [TestMethod]
    public void CheckGenericNegation() => CheckTarget("GenericNegation");

    [TestMethod]
    public void CheckGenericNilArguments() => CheckTarget("GenericNilArguments");

    [TestMethod]
    public void CheckGenericPointerInterfaceImpl() => CheckTarget("GenericPointerInterfaceImpl");

    [TestMethod]
    public void CheckGenericPointerToLiteralAssert() => CheckTarget("GenericPointerToLiteralAssert");

    [TestMethod]
    public void CheckGenericPtrIfaceAdapter() => CheckTarget("GenericPtrIfaceAdapter");

    [TestMethod]
    public void CheckGenericReceiverFieldAddress() => CheckTarget("GenericReceiverFieldAddress");

    [TestMethod]
    public void CheckGenericReceiversSameMethod() => CheckTarget("GenericReceiversSameMethod");

    [TestMethod]
    public void CheckGenericResultLambdaInfer() => CheckTarget("GenericResultLambdaInfer");

    [TestMethod]
    public void CheckGenericStringConstConcatArg() => CheckTarget("GenericStringConstConcatArg");

    [TestMethod]
    public void CheckGenericStringTypeArg() => CheckTarget("GenericStringTypeArg");

    [TestMethod]
    public void CheckGenericStructConversions() => CheckTarget("GenericStructConversions");

    [TestMethod]
    public void CheckGenericStructEquality() => CheckTarget("GenericStructEquality");

    [TestMethod]
    public void CheckGenericStructFields() => CheckTarget("GenericStructFields");

    [TestMethod]
    public void CheckGenericStructInterfaceRecord() => CheckTarget("GenericStructInterfaceRecord");

    [TestMethod]
    public void CheckGenericStructOfAForeignEmbed() => CheckTarget("GenericStructOfAForeignEmbed");

    [TestMethod]
    public void CheckGenericTypeAlias() => CheckTarget("GenericTypeAlias");

    [TestMethod]
    public void CheckGenericTypeAliasBystander() => CheckTarget("GenericTypeAliasBystander");

    [TestMethod]
    public void CheckGenericTypeAssertions() => CheckTarget("GenericTypeAssertions");

    [TestMethod]
    public void CheckGenericTypeDecl() => CheckTarget("GenericTypeDecl");

    [TestMethod]
    public void CheckGenericTypeInference() => CheckTarget("GenericTypeInference");

    [TestMethod]
    public void CheckGenericTypeInstantiation() => CheckTarget("GenericTypeInstantiation");

    [TestMethod]
    public void CheckGenericTypeNameCompanion() => CheckTarget("GenericTypeNameCompanion");

    [TestMethod]
    public void CheckGenericUnnamedStructFields() => CheckTarget("GenericUnnamedStructFields");

    [TestMethod]
    public void CheckGenericUnsafeLayout() => CheckTarget("GenericUnsafeLayout");

    [TestMethod]
    public void CheckGenericUntypedConstInfer() => CheckTarget("GenericUntypedConstInfer");

    [TestMethod]
    public void CheckGenericUntypedIntArg() => CheckTarget("GenericUntypedIntArg");

    [TestMethod]
    public void CheckGenericValueHomeWitness() => CheckTarget("GenericValueHomeWitness");

    [TestMethod]
    public void CheckGenericValueInterfaceImpl() => CheckTarget("GenericValueInterfaceImpl");

    [TestMethod]
    public void CheckGenericVariadicFunc() => CheckTarget("GenericVariadicFunc");

    [TestMethod]
    public void CheckGlobalArrayElementFieldAddress() => CheckTarget("GlobalArrayElementFieldAddress");

    [TestMethod]
    public void CheckGlobalArrayElementMethod() => CheckTarget("GlobalArrayElementMethod");

    [TestMethod]
    public void CheckGlobalAtomicDefer() => CheckTarget("GlobalAtomicDefer");

    [TestMethod]
    public void CheckGlobalAtomicFieldMethod() => CheckTarget("GlobalAtomicFieldMethod");

    [TestMethod]
    public void CheckGlobalCapturedInClosure() => CheckTarget("GlobalCapturedInClosure");

    [TestMethod]
    public void CheckGlobalNestedFieldAddress() => CheckTarget("GlobalNestedFieldAddress");

    [TestMethod]
    public void CheckGlobalPointerWalk() => CheckTarget("GlobalPointerWalk");

    [TestMethod]
    public void CheckGlobalShadowedByLocal() => CheckTarget("GlobalShadowedByLocal");

    [TestMethod]
    public void CheckGlobalStructFieldPointers() => CheckTarget("GlobalStructFieldPointers");

    [TestMethod]
    public void CheckGlobalTupleVarDecl() => CheckTarget("GlobalTupleVarDecl");

    [TestMethod]
    public void CheckGlyphLibraryFrameNames() => CheckTarget("GlyphLibraryFrameNames");

    [TestMethod]
    public void CheckGoCallNamedFuncType() => CheckTarget("GoCallNamedFuncType");

    [TestMethod]
    public void CheckGoDeferBoxedInterfaceArg() => CheckTarget("GoDeferBoxedInterfaceArg");

    [TestMethod]
    public void CheckGoDeferConstArgs() => CheckTarget("GoDeferConstArgs");

    [TestMethod]
    public void CheckGoDeferFuncLitDelegateArg() => CheckTarget("GoDeferFuncLitDelegateArg");

    [TestMethod]
    public void CheckGoDeferNilLambdaArg() => CheckTarget("GoDeferNilLambdaArg");

    [TestMethod]
    public void CheckGoDeferSpread() => CheckTarget("GoDeferSpread");

    [TestMethod]
    public void CheckGoForeignMethodThroughField() => CheckTarget("GoForeignMethodThroughField");

    [TestMethod]
    public void CheckGoHostModuleShadow() => CheckTarget("GoHostModuleShadow");

    [TestMethod]
    public void CheckGoImageCopyThroughView() => CheckTarget("GoImageCopyThroughView");

    [TestMethod]
    public void CheckGoNamespaceShadow() => CheckTarget("GoNamespaceShadow");

    [TestMethod]
    public void CheckGoOnlyFloatLiteralForms() => CheckTarget("GoOnlyFloatLiteralForms");

    [TestMethod]
    public void CheckGoPrefixedModule() => CheckTarget("GoPrefixedModule");

    [TestMethod]
    public void CheckGoSegmentRoot() => CheckTarget("GoSegmentRoot");

    [TestMethod]
    public void CheckGoShiftSemantics() => CheckTarget("GoShiftSemantics");

    [TestMethod]
    public void CheckGoStmtReceiverBoxGroup() => CheckTarget("GoStmtReceiverBoxGroup");

    [TestMethod]
    public void CheckGoStmtReceiverLambda() => CheckTarget("GoStmtReceiverLambda");

    [TestMethod]
    public void CheckGoStmtValueReturn() => CheckTarget("GoStmtValueReturn");

    [TestMethod]
    public void CheckGoSyntaxIfaceFieldPointer() => CheckTarget("GoSyntaxIfaceFieldPointer");

    [TestMethod]
    public void CheckGoTestProgramShapes() => CheckTarget("GoTestProgramShapes");

    [TestMethod]
    public void CheckGoUntypedConstArg() => CheckTarget("GoUntypedConstArg");

    [TestMethod]
    public void CheckGoarchDefaultContext() => CheckTarget("GoarchDefaultContext");

    [TestMethod]
    public void CheckGoexitDefers() => CheckTarget("GoexitDefers");

    [TestMethod]
    public void CheckGoexitFromMain() => CheckTarget("GoexitFromMain");

    [TestMethod]
    public void CheckGoexitFromMainTimers() => CheckTarget("GoexitFromMainTimers");

    [TestMethod]
    public void CheckGolibIntrinsicShadow() => CheckTarget("GolibIntrinsicShadow");

    [TestMethod]
    public void CheckGoroutineDumpParses() => CheckTarget("GoroutineDumpParses");

    [TestMethod]
    public void CheckGoroutinePanicAfterDeferredDone() => CheckTarget("GoroutinePanicAfterDeferredDone");

    [TestMethod]
    public void CheckGoroutinePanicExitCode() => CheckTarget("GoroutinePanicExitCode");

    [TestMethod]
    public void CheckGoroutineParkStorm() => CheckTarget("GoroutineParkStorm");

    [TestMethod]
    public void CheckGoroutineRecoveringWhenMainReturns() => CheckTarget("GoroutineRecoveringWhenMainReturns");

    [TestMethod]
    public void CheckGoroutineStackReserve() => CheckTarget("GoroutineStackReserve");

    [TestMethod]
    public void CheckGoroutineWaitState() => CheckTarget("GoroutineWaitState");

    [TestMethod]
    public void CheckGotoLoopVariables() => CheckTarget("GotoLoopVariables");

    [TestMethod]
    public void CheckGuardedNilPointerParamDeref() => CheckTarget("GuardedNilPointerParamDeref");

    [TestMethod]
    public void CheckHeaderReadBack() => CheckTarget("HeaderReadBack");

    [TestMethod]
    public void CheckHeaderStoreCommits() => CheckTarget("HeaderStoreCommits");

    [TestMethod]
    public void CheckHeaderStoresHandedOn() => CheckTarget("HeaderStoresHandedOn");

    [TestMethod]
    public void CheckHeapFoldShapes() => CheckTarget("HeapFoldShapes");

    [TestMethod]
    public void CheckHeapKeywordVar() => CheckTarget("HeapKeywordVar");

    [TestMethod]
    public void CheckHexByteStringLiteral() => CheckTarget("HexByteStringLiteral");

    [TestMethod]
    public void CheckHexFloatComplex() => CheckTarget("HexFloatComplex");

    [TestMethod]
    public void CheckIfStatements() => CheckTarget("IfStatements");

    [TestMethod]
    public void CheckIfaceChainPointerAssert() => CheckTarget("IfaceChainPointerAssert");

    [TestMethod]
    public void CheckIfaceEmbedReflectAnonymous() => CheckTarget("IfaceEmbedReflectAnonymous");

    [TestMethod]
    public void CheckIfaceFieldEmbedAdapter() => CheckTarget("IfaceFieldEmbedAdapter");

    [TestMethod]
    public void CheckIfaceFieldMethodValueBind() => CheckTarget("IfaceFieldMethodValueBind");

    [TestMethod]
    public void CheckIfaceLiteralStringConversion() => CheckTarget("IfaceLiteralStringConversion");

    [TestMethod]
    public void CheckIfaceMapKeyCrossPackage() => CheckTarget("IfaceMapKeyCrossPackage");

    [TestMethod]
    public void CheckIfaceToIfaceNarrow() => CheckTarget("IfaceToIfaceNarrow");

    [TestMethod]
    public void CheckImmediatelyInvokedFunc() => CheckTarget("ImmediatelyInvokedFunc");

    [TestMethod]
    public void CheckImplSuffixGoFile() => CheckTarget("ImplSuffixGoFile");

    [TestMethod]
    public void CheckImplicitConvArgumentParameter() => CheckTarget("ImplicitConvArgumentParameter");

    [TestMethod]
    public void CheckImportSegmentTypeShadow() => CheckTarget("ImportSegmentTypeShadow");

    [TestMethod]
    public void CheckImportedAnonStructLiftReuse() => CheckTarget("ImportedAnonStructLiftReuse");

    [TestMethod]
    public void CheckIncDecIndexOrder() => CheckTarget("IncDecIndexOrder");

    [TestMethod]
    public void CheckIncDecPointerField() => CheckTarget("IncDecPointerField");

    [TestMethod]
    public void CheckIndexChainAddressBox() => CheckTarget("IndexChainAddressBox");

    [TestMethod]
    public void CheckIndexExprCaseLabel() => CheckTarget("IndexExprCaseLabel");

    [TestMethod]
    public void CheckIndexedElementDirectBoxMethod() => CheckTarget("IndexedElementDirectBoxMethod");

    [TestMethod]
    public void CheckInferredForeignTypeNoImport() => CheckTarget("InferredForeignTypeNoImport");

    [TestMethod]
    public void CheckInferredInterfaceArgument() => CheckTarget("InferredInterfaceArgument");

    [TestMethod]
    public void CheckInheritedIgnoredSignals() => CheckTarget("InheritedIgnoredSignals");

    [TestMethod]
    public void CheckInheritedSignalDispositions() => CheckTarget("InheritedSignalDispositions");

    [TestMethod]
    public void CheckInitFrameNames() => CheckTarget("InitFrameNames");

    [TestMethod]
    public void CheckInitImportsInternalPath() => CheckTarget("InitImportsInternalPath");

    [TestMethod]
    public void CheckInitOrderNoInline() => CheckTarget("InitOrderNoInline");

    [TestMethod]
    public void CheckInitOrderTupleSpecs() => CheckTarget("InitOrderTupleSpecs");

    [TestMethod]
    public void CheckInitStatementScope() => CheckTarget("InitStatementScope");

    [TestMethod]
    public void CheckInlineArrayElementFields() => CheckTarget("InlineArrayElementFields");

    [TestMethod]
    public void CheckInlineArrayFields() => CheckTarget("InlineArrayFields");

    [TestMethod]
    public void CheckInlineArrayMatrix() => CheckTarget("InlineArrayMatrix");

    [TestMethod]
    public void CheckInlineArrayNamedTypes() => CheckTarget("InlineArrayNamedTypes");

    [TestMethod]
    public void CheckInlineArrayWholeUses() => CheckTarget("InlineArrayWholeUses");

    [TestMethod]
    public void CheckInlineConstraintLift() => CheckTarget("InlineConstraintLift");

    [TestMethod]
    public void CheckInlineMatrixPlaces() => CheckTarget("InlineMatrixPlaces");

    [TestMethod]
    public void CheckInterfaceAsTypeArgument() => CheckTarget("InterfaceAsTypeArgument");

    [TestMethod]
    public void CheckIntFormFloatConst() => CheckTarget("IntFormFloatConst");

    [TestMethod]
    public void CheckIntMinLiterals() => CheckTarget("IntMinLiterals");

    [TestMethod]
    public void CheckIntegerToNamedString() => CheckTarget("IntegerToNamedString");

    [TestMethod]
    public void CheckIntegerTypeParamSizes() => CheckTarget("IntegerTypeParamSizes");

    [TestMethod]
    public void CheckInterfaceAdapterDefinedForeignSource() => CheckTarget("InterfaceAdapterDefinedForeignSource");

    [TestMethod]
    public void CheckInterfaceAdapterNetChain() => CheckTarget("InterfaceAdapterNetChain");

    [TestMethod]
    public void CheckInterfaceAdapterNilRoundTrip() => CheckTarget("InterfaceAdapterNilRoundTrip");

    [TestMethod]
    public void CheckInterfaceAssertionMapKey() => CheckTarget("InterfaceAssertionMapKey");

    [TestMethod]
    public void CheckInterfaceCasting() => CheckTarget("InterfaceCasting");

    [TestMethod]
    public void CheckInterfaceConversionOperands() => CheckTarget("InterfaceConversionOperands");

    [TestMethod]
    public void CheckInterfaceEmbedAlias() => CheckTarget("InterfaceEmbedAlias");

    [TestMethod]
    public void CheckInterfaceEmbedBaseDiamond() => CheckTarget("InterfaceEmbedBaseDiamond");

    [TestMethod]
    public void CheckInterfaceEmbedCoverageOrder() => CheckTarget("InterfaceEmbedCoverageOrder");

    [TestMethod]
    public void CheckInterfaceEmbedUnexported() => CheckTarget("InterfaceEmbedUnexported");

    [TestMethod]
    public void CheckInterfaceEqualityTyped() => CheckTarget("InterfaceEqualityTyped");

    [TestMethod]
    public void CheckInterfaceFieldNamedScalar() => CheckTarget("InterfaceFieldNamedScalar");

    [TestMethod]
    public void CheckInterfaceFromHeader() => CheckTarget("InterfaceFromHeader");

    [TestMethod]
    public void CheckInterfaceHeaderNamedPointer() => CheckTarget("InterfaceHeaderNamedPointer");

    [TestMethod]
    public void CheckInterfaceHeaderPointerFamily() => CheckTarget("InterfaceHeaderPointerFamily");

    [TestMethod]
    public void CheckInterfaceHeaderWords() => CheckTarget("InterfaceHeaderWords");

    [TestMethod]
    public void CheckInterfaceImplementation() => CheckTarget("InterfaceImplementation");

    [TestMethod]
    public void CheckInterfaceInheritance() => CheckTarget("InterfaceInheritance");

    [TestMethod]
    public void CheckInterfaceIntraFunction() => CheckTarget("InterfaceIntraFunction");

    [TestMethod]
    public void CheckInterfaceKeyAdapterHash() => CheckTarget("InterfaceKeyAdapterHash");

    [TestMethod]
    public void CheckInterfaceKeywordParamNames() => CheckTarget("InterfaceKeywordParamNames");

    [TestMethod]
    public void CheckInterfaceLiteralConversionPostfix() => CheckTarget("InterfaceLiteralConversionPostfix");

    [TestMethod]
    public void CheckInterfaceMapKeyPointer() => CheckTarget("InterfaceMapKeyPointer");

    [TestMethod]
    public void CheckInterfaceSwitchConstCase() => CheckTarget("InterfaceSwitchConstCase");

    [TestMethod]
    public void CheckInterfaceToInterfaceAdapter() => CheckTarget("InterfaceToInterfaceAdapter");

    [TestMethod]
    public void CheckInterfaceToInterfaceAssertion() => CheckTarget("InterfaceToInterfaceAssertion");

    [TestMethod]
    public void CheckInterfaceTupleElement() => CheckTarget("InterfaceTupleElement");

    [TestMethod]
    public void CheckInterfaceUntypedIntCompare() => CheckTarget("InterfaceUntypedIntCompare");

    [TestMethod]
    public void CheckInterfaceWordNumbers() => CheckTarget("InterfaceWordNumbers");

    [TestMethod]
    public void CheckInteriorPointerShapes() => CheckTarget("InteriorPointerShapes");

    [TestMethod]
    public void CheckInvalidRuneString() => CheckTarget("InvalidRuneString");

    [TestMethod]
    public void CheckIotaEnum() => CheckTarget("IotaEnum");

    [TestMethod]
    public void CheckIpAdapterAddresses() => CheckTarget("IpAdapterAddresses");

    [TestMethod]
    public void CheckItabLateRegistration() => CheckTarget("ItabLateRegistration");

    [TestMethod]
    public void CheckIterPullRendezvous() => CheckTarget("IterPullRendezvous");

    [TestMethod]
    public void CheckIteratorForeach() => CheckTarget("IteratorForeach");

    [TestMethod]
    public void CheckJsonFixedArrayUnmarshal() => CheckTarget("JsonFixedArrayUnmarshal");

    [TestMethod]
    public void CheckJsonUnmarshalerDispatch() => CheckTarget("JsonUnmarshalerDispatch");

    [TestMethod]
    public void CheckKeyedLiteralIfaceAssign() => CheckTarget("KeyedLiteralIfaceAssign");

    [TestMethod]
    public void CheckKeyedLiteralNamedForeignStruct() => CheckTarget("KeyedLiteralNamedForeignStruct");

    [TestMethod]
    public void CheckKeyedLiteralOmittedEmbed() => CheckTarget("KeyedLiteralOmittedEmbed");

    [TestMethod]
    public void CheckKeyedSliceArrayGaps() => CheckTarget("KeyedSliceArrayGaps");

    [TestMethod]
    public void CheckKeywordDirectorySegment() => CheckTarget("KeywordDirectorySegment");

    [TestMethod]
    public void CheckKeywordNamedTypeAlias() => CheckTarget("KeywordNamedTypeAlias");

    [TestMethod]
    public void CheckKeywordNamedTypes() => CheckTarget("KeywordNamedTypes");

    [TestMethod]
    public void CheckKeywordPackageAliases() => CheckTarget("KeywordPackageAliases");

    [TestMethod]
    public void CheckKeywordPackageFieldPointers() => CheckTarget("KeywordPackageFieldPointers");

    [TestMethod]
    public void CheckKeywordTrueFalseIdent() => CheckTarget("KeywordTrueFalseIdent");

    [TestMethod]
    public void CheckLabeledEmptyStmt() => CheckTarget("LabeledEmptyStmt");

    [TestMethod]
    public void CheckLabeledSelectBreak() => CheckTarget("LabeledSelectBreak");

    [TestMethod]
    public void CheckLambdaFunctions() => CheckTarget("LambdaFunctions");

    [TestMethod]
    public void CheckLambdaNilOnlyReturnInference() => CheckTarget("LambdaNilOnlyReturnInference");

    [TestMethod]
    public void CheckLambdaReturnsPointerParam() => CheckTarget("LambdaReturnsPointerParam");

    [TestMethod]
    public void CheckLargeUintptrConst() => CheckTarget("LargeUintptrConst");

    [TestMethod]
    public void CheckLaterDeclaredUnnamedStruct() => CheckTarget("LaterDeclaredUnnamedStruct");

    [TestMethod]
    public void CheckLaterValuePanics() => CheckTarget("LaterValuePanics");

    [TestMethod]
    public void CheckLazyPackageVars() => CheckTarget("LazyPackageVars");

    [TestMethod]
    public void CheckLibraryImportPartial() => CheckTarget("LibraryImportPartial");

    [TestMethod]
    public void CheckLiftAccessibilityTier() => CheckTarget("LiftAccessibilityTier");

    [TestMethod]
    public void CheckLiftedLocalTypes() => CheckTarget("LiftedLocalTypes");

    [TestMethod]
    public void CheckLineComments() => CheckTarget("LineComments");

    [TestMethod]
    public void CheckLineMarkerDeferEndTC0() => CheckTarget("LineMarkerDeferEndTC0");

    [TestMethod]
    public void CheckLineMarkerPackageVars() => CheckTarget("LineMarkerPackageVars");

    [TestMethod]
    public void CheckLinknameVarPull() => CheckTarget("LinknameVarPull");

    [TestMethod]
    public void CheckLinuxSpawnBasics() => CheckTarget("LinuxSpawnBasics");

    [TestMethod]
    public void CheckLiteralFloatConstFold() => CheckTarget("LiteralFloatConstFold");

    [TestMethod]
    public void CheckLiteralInterfaceField() => CheckTarget("LiteralInterfaceField");

    [TestMethod]
    public void CheckLiteralFrameNames() => CheckTarget("LiteralFrameNames");

    [TestMethod]
    public void CheckLiteralInterceptorSameNamedMethods() => CheckTarget("LiteralInterceptorSameNamedMethods");

    [TestMethod]
    public void CheckLiteralTypeSpellings() => CheckTarget("LiteralTypeSpellings");

    [TestMethod]
    public void CheckLocalDefinedPromotedMethods() => CheckTarget("LocalDefinedPromotedMethods");

    [TestMethod]
    public void CheckLocalExportedNameMethods() => CheckTarget("LocalExportedNameMethods");

    [TestMethod]
    public void CheckLocalFuncTypeDeclarations() => CheckTarget("LocalFuncTypeDeclarations");

    [TestMethod]
    public void CheckLocalFunctionEmission() => CheckTarget("LocalFunctionEmission");

    [TestMethod]
    public void CheckLocalGenericTypeIdentity() => CheckTarget("LocalGenericTypeIdentity");

    [TestMethod]
    public void CheckLocalGenericTypes() => CheckTarget("LocalGenericTypes");

    [TestMethod]
    public void CheckLocalNamedPointerConversion() => CheckTarget("LocalNamedPointerConversion");

    [TestMethod]
    public void CheckLocalNamedTypeDecls() => CheckTarget("LocalNamedTypeDecls");

    [TestMethod]
    public void CheckLocalShadowsEmbedHopType() => CheckTarget("LocalShadowsEmbedHopType");

    [TestMethod]
    public void CheckLocalStringConstHoist() => CheckTarget("LocalStringConstHoist");

    [TestMethod]
    public void CheckLocalStructFieldAddr() => CheckTarget("LocalStructFieldAddr");

    [TestMethod]
    public void CheckLocalTimeZone() => CheckTarget("LocalTimeZone");

    [TestMethod]
    public void CheckLocalTypeAliasScope() => CheckTarget("LocalTypeAliasScope");

    [TestMethod]
    public void CheckLocalTypeConstraintProxy() => CheckTarget("LocalTypeConstraintProxy");

    [TestMethod]
    public void CheckLocalTypeFullTypeArgs() => CheckTarget("LocalTypeFullTypeArgs");

    [TestMethod]
    public void CheckLocalTypeLift() => CheckTarget("LocalTypeLift");

    [TestMethod]
    public void CheckLocalTypeOpenForms() => CheckTarget("LocalTypeOpenForms");

    [TestMethod]
    public void CheckLocalTypeSliceElement() => CheckTarget("LocalTypeSliceElement");

    [TestMethod]
    public void CheckLocalValueIfaceCallConversion() => CheckTarget("LocalValueIfaceCallConversion");

    [TestMethod]
    public void CheckLongPathRoundTrip() => CheckTarget("LongPathRoundTrip");

    [TestMethod]
    public void CheckLookupServicePort() => CheckTarget("LookupServicePort");

    [TestMethod]
    public void CheckLoopTwoKinds() => CheckTarget("LoopTwoKinds");

    [TestMethod]
    public void CheckLoopVarNoGoLine() => CheckTarget("LoopVarNoGoLine");

    [TestMethod]
    public void CheckLoopVarPreGo122() => CheckTarget("LoopVarPreGo122");

    [TestMethod]
    public void CheckLoopVarPreGo122Captures() => CheckTarget("LoopVarPreGo122Captures");

    [TestMethod]
    public void CheckMainDeepRecursion() => CheckTarget("MainDeepRecursion");

    [TestMethod]
    public void CheckMainGoLibraryName() => CheckTarget("MainGoLibraryName");

    [TestMethod]
    public void CheckMainNameReservation() => CheckTarget("MainNameReservation");

    [TestMethod]
    public void CheckMainSelectForeverAfterFunc() => CheckTarget("MainSelectForeverAfterFunc");

    [TestMethod]
    public void CheckMainSelectForeverWorkerExits() => CheckTarget("MainSelectForeverWorkerExits");

    [TestMethod]
    public void CheckMakeFuncGoroutine() => CheckTarget("MakeFuncGoroutine");

    [TestMethod]
    public void CheckMakeLenNamedNumeric() => CheckTarget("MakeLenNamedNumeric");

    [TestMethod]
    public void CheckMakeSlicePanicRange() => CheckTarget("MakeSlicePanicRange");

    [TestMethod]
    public void CheckMakeSliceUintptrLen() => CheckTarget("MakeSliceUintptrLen");

    [TestMethod]
    public void CheckManagedAtomicPointer() => CheckTarget("ManagedAtomicPointer");

    [TestMethod]
    public void CheckManualConversionSiblingState() => CheckTarget("ManualConversionSiblingState");

    [TestMethod]
    public void CheckManyWaysToAnElement() => CheckTarget("ManyWaysToAnElement");

    [TestMethod]
    public void CheckManyWaysToAnInlineArray() => CheckTarget("ManyWaysToAnInlineArray");

    [TestMethod]
    public void CheckMapAliasElementNames() => CheckTarget("MapAliasElementNames");

    [TestMethod]
    public void CheckMapAnonStructValue() => CheckTarget("MapAnonStructValue");

    [TestMethod]
    public void CheckMapArrayValueZero() => CheckTarget("MapArrayValueZero");

    [TestMethod]
    public void CheckMapCloneLinkname() => CheckTarget("MapCloneLinkname");

    [TestMethod]
    public void CheckMapCommaOk() => CheckTarget("MapCommaOk");

    [TestMethod]
    public void CheckMapCommaOkArrayCopy() => CheckTarget("MapCommaOkArrayCopy");

    [TestMethod]
    public void CheckMapDeleteConstantKey() => CheckTarget("MapDeleteConstantKey");

    [TestMethod]
    public void CheckMapIndexShiftCount() => CheckTarget("MapIndexShiftCount");

    [TestMethod]
    public void CheckMapKeyUpdateAndHashPanic() => CheckTarget("MapKeyUpdateAndHashPanic");

    [TestMethod]
    public void CheckMapMutateDuringRange() => CheckTarget("MapMutateDuringRange");

    [TestMethod]
    public void CheckMapTypeHashFunc() => CheckTarget("MapTypeHashFunc");

    [TestMethod]
    public void CheckMappedCopyOverTwoGB() => CheckTarget("MappedCopyOverTwoGB");

    [TestMethod]
    public void CheckMappedOverTwoGB() => CheckTarget("MappedOverTwoGB");

    [TestMethod]
    public void CheckMapPointerElementLiteral() => CheckTarget("MapPointerElementLiteral");

    [TestMethod]
    public void CheckMapSamePackageTypes() => CheckTarget("MapSamePackageTypes");

    [TestMethod]
    public void CheckMapStringBytesLookup() => CheckTarget("MapStringBytesLookup");

    [TestMethod]
    public void CheckMarkedModuleSubPackage() => CheckTarget("MarkedModuleSubPackage");

    [TestMethod]
    public void CheckMathBitsLeaves() => CheckTarget("MathBitsLeaves");

    [TestMethod]
    public void CheckMathExpBits() => CheckTarget("MathExpBits");

    [TestMethod]
    public void CheckMathFusedBits() => CheckTarget("MathFusedBits");

    [TestMethod]
    public void CheckMathFloatBits() => CheckTarget("MathFloatBits");

    [TestMethod]
    public void CheckMathHugeArgReduction() => CheckTarget("MathHugeArgReduction");

    [TestMethod]
    public void CheckMathInstructions() => CheckTarget("MathInstructions");

    [TestMethod]
    public void CheckMathLogBits() => CheckTarget("MathLogBits");

    [TestMethod]
    public void CheckMatrixInOtherMemory() => CheckTarget("MatrixInOtherMemory");

    [TestMethod]
    public void CheckMemProfileAllocFrames() => CheckTarget("MemProfileAllocFrames");

    [TestMethod]
    public void CheckMethodExprArguments() => CheckTarget("MethodExprArguments");

    [TestMethod]
    public void CheckMethodExprDotImport() => CheckTarget("MethodExprDotImport");

    [TestMethod]
    public void CheckMethodExpression() => CheckTarget("MethodExpression");

    [TestMethod]
    public void CheckMethodExprInPlaceType() => CheckTarget("MethodExprInPlaceType");

    [TestMethod]
    public void CheckMethodGroupGenericArg() => CheckTarget("MethodGroupGenericArg");

    [TestMethod]
    public void CheckMethodHolderAlias() => CheckTarget("MethodHolderAlias");

    [TestMethod]
    public void CheckMethodHolderNames() => CheckTarget("MethodHolderNames");

    [TestMethod]
    public void CheckMethodNamedLikeTypeParameter() => CheckTarget("MethodNamedLikeTypeParameter");

    [TestMethod]
    public void CheckMethodOnBoxedGlobalIndex() => CheckTarget("MethodOnBoxedGlobalIndex");

    [TestMethod]
    public void CheckMethodSelector() => CheckTarget("MethodSelector");

    [TestMethod]
    public void CheckMethodTypeArrayLengths() => CheckTarget("MethodTypeArrayLengths");

    [TestMethod]
    public void CheckMethodValueBinding() => CheckTarget("MethodValueBinding");

    [TestMethod]
    public void CheckMethodValueDerefReceiver() => CheckTarget("MethodValueDerefReceiver");

    [TestMethod]
    public void CheckMethodValueFmRecord() => CheckTarget("MethodValueFmRecord");

    [TestMethod]
    public void CheckMethodValueFuncNames() => CheckTarget("MethodValueFuncNames");

    [TestMethod]
    public void CheckMethodValueInClosure() => CheckTarget("MethodValueInClosure");

    [TestMethod]
    public void CheckMethodValuePointeeCopy() => CheckTarget("MethodValuePointeeCopy");

    [TestMethod]
    public void CheckMethodValueReassignCapture() => CheckTarget("MethodValueReassignCapture");

    [TestMethod]
    public void CheckMethodValueReceiverEscape() => CheckTarget("MethodValueReceiverEscape");

    [TestMethod]
    public void CheckMethodValueReceiverSnapshot() => CheckTarget("MethodValueReceiverSnapshot");

    [TestMethod]
    public void CheckMethodlessFuncType() => CheckTarget("MethodlessFuncType");

    [TestMethod]
    public void CheckMethodlessFuncTypeAssert() => CheckTarget("MethodlessFuncTypeAssert");

    [TestMethod]
    public void CheckFuncValueTypes() => CheckTarget("FuncValueTypes");

    [TestMethod]
    public void CheckGenericDefinedStructCopy() => CheckTarget("GenericDefinedStructCopy");

    [TestMethod]
    public void CheckGenericInterfaceConversion() => CheckTarget("GenericInterfaceConversion");

    [TestMethod]
    public void CheckGenericTypeArgumentConstraint() => CheckTarget("GenericTypeArgumentConstraint");

    [TestMethod]
    public void CheckJoinedLiteralNamedString() => CheckTarget("JoinedLiteralNamedString");

    [TestMethod]
    public void CheckKeywordPackageTypeAlias() => CheckTarget("KeywordPackageTypeAlias");

    [TestMethod]
    public void CheckMethodsWithUnnamedTypes() => CheckTarget("MethodsWithUnnamedTypes");

    [TestMethod]
    public void CheckMinIntDivide() => CheckTarget("MinIntDivide");

    [TestMethod]
    public void CheckMinIntDivideShadow() => CheckTarget("MinIntDivideShadow");

    [TestMethod]
    public void CheckMinMaxBuiltin() => CheckTarget("MinMaxBuiltin");

    [TestMethod]
    public void CheckMixedEmbedKindPromotion() => CheckTarget("MixedEmbedKindPromotion");

    [TestMethod]
    public void CheckMixedUntypedConstArithmetic() => CheckTarget("MixedUntypedConstArithmetic");

    [TestMethod]
    public void CheckMnAotGeneric() => CheckTarget("MnAotGeneric");

    [TestMethod]
    public void CheckMnBlockedIO() => CheckTarget("MnBlockedIO");

    [TestMethod]
    public void CheckMnBoxAlias() => CheckTarget("MnBoxAlias");

    [TestMethod]
    public void CheckMnConstGoArgs() => CheckTarget("MnConstGoArgs");

    [TestMethod]
    public void CheckMnContended() => CheckTarget("MnContended");

    [TestMethod]
    public void CheckMnDeepUnwind() => CheckTarget("MnDeepUnwind");

    [TestMethod]
    public void CheckMnForeignThread() => CheckTarget("MnForeignThread");

    [TestMethod]
    public void CheckMnFuncPair() => CheckTarget("MnFuncPair");

    [TestMethod]
    public void CheckMnGenericContended() => CheckTarget("MnGenericContended");

    [TestMethod]
    public void CheckMnGlyphMethodFrames() => CheckTarget("MnGlyphMethodFrames");

    [TestMethod]
    public void CheckMnGoMaxProcs() => CheckTarget("MnGoMaxProcs");

    [TestMethod]
    public void CheckMnIfaceTwin() => CheckTarget("MnIfaceTwin");

    [TestMethod]
    public void CheckMnInvisible() => CheckTarget("MnInvisible");

    [TestMethod]
    public void CheckMnMainExit() => CheckTarget("MnMainExit");

    [TestMethod]
    public void CheckMnMixedStorm() => CheckTarget("MnMixedStorm");

    [TestMethod]
    public void CheckMnNoParkHang() => CheckTarget("MnNoParkHang");

    [TestMethod]
    public void CheckMnParkedCallers() => CheckTarget("MnParkedCallers");

    [TestMethod]
    public void CheckMnParkedMultiLine() => CheckTarget("MnParkedMultiLine");

    [TestMethod]
    public void CheckMnParkedSameName() => CheckTarget("MnParkedSameName");

    [TestMethod]
    public void CheckMnSpinCap() => CheckTarget("MnSpinCap");

    [TestMethod]
    public void CheckMnWaitGroup() => CheckTarget("MnWaitGroup");

    [TestMethod]
    public void CheckModuleLabelImportAlias() => CheckTarget("ModuleLabelImportAlias");

    [TestMethod]
    public void CheckModulePathTail() => CheckTarget("ModulePathTail");

    [TestMethod]
    public void CheckMultiFileInitOrder() => CheckTarget("MultiFileInitOrder");

    [TestMethod]
    public void CheckMultiNameVarSpec() => CheckTarget("MultiNameVarSpec");

    [TestMethod]
    public void CheckMultiPointerEmbedPromotion() => CheckTarget("MultiPointerEmbedPromotion");

    [TestMethod]
    public void CheckMultiValueFuncLiteralDefine() => CheckTarget("MultiValueFuncLiteralDefine");

    [TestMethod]
    public void CheckMultiValueReturnOrder() => CheckTarget("MultiValueReturnOrder");

    [TestMethod]
    public void CheckMultiVarDeclTuple() => CheckTarget("MultiVarDeclTuple");

    [TestMethod]
    public void CheckMulticastGroupJoin() => CheckTarget("MulticastGroupJoin");

    [TestMethod]
    public void CheckMutexInNativeMemory() => CheckTarget("MutexInNativeMemory");

    [TestMethod]
    public void CheckNamedAnySliceType() => CheckTarget("NamedAnySliceType");

    [TestMethod]
    public void CheckNamedApproxStringByteConstraint() => CheckTarget("NamedApproxStringByteConstraint");

    [TestMethod]
    public void CheckNamedArrayAddressWrite() => CheckTarget("NamedArrayAddressWrite");

    [TestMethod]
    public void CheckNamedArrayAnonElement() => CheckTarget("NamedArrayAnonElement");

    [TestMethod]
    public void CheckNamedArrayComposite() => CheckTarget("NamedArrayComposite");

    [TestMethod]
    public void CheckNamedArrayKeyedLiteral() => CheckTarget("NamedArrayKeyedLiteral");

    [TestMethod]
    public void CheckNamedArrayPointerConversion() => CheckTarget("NamedArrayPointerConversion");

    [TestMethod]
    public void CheckNamedArrayVsUnnamedCompare() => CheckTarget("NamedArrayVsUnnamedCompare");

    [TestMethod]
    public void CheckNamedArrayWrapper() => CheckTarget("NamedArrayWrapper");

    [TestMethod]
    public void CheckNamedArrayZeroValue() => CheckTarget("NamedArrayZeroValue");

    [TestMethod]
    public void CheckNamedBasicConversion() => CheckTarget("NamedBasicConversion");

    [TestMethod]
    public void CheckNamedBooleanLogic() => CheckTarget("NamedBooleanLogic");

    [TestMethod]
    public void CheckNamedByteSliceFromStringLit() => CheckTarget("NamedByteSliceFromStringLit");

    [TestMethod]
    public void CheckNamedBytesByteSeq() => CheckTarget("NamedBytesByteSeq");

    [TestMethod]
    public void CheckNamedBytesConstConversion() => CheckTarget("NamedBytesConstConversion");

    [TestMethod]
    public void CheckNamedChanMapNumericShadow() => CheckTarget("NamedChanMapNumericShadow");

    [TestMethod]
    public void CheckNamedChannelType() => CheckTarget("NamedChannelType");

    [TestMethod]
    public void CheckNamedCompositeGenericArg() => CheckTarget("NamedCompositeGenericArg");

    [TestMethod]
    public void CheckNamedConstComparedType() => CheckTarget("NamedConstComparedType");

    [TestMethod]
    public void CheckNamedConstConversionPrecedence() => CheckTarget("NamedConstConversionPrecedence");

    [TestMethod]
    public void CheckNamedConstFloatFold() => CheckTarget("NamedConstFloatFold");

    [TestMethod]
    public void CheckNamedContextUntypedShift() => CheckTarget("NamedContextUntypedShift");

    [TestMethod]
    public void CheckNamedDelegateStructuralParam() => CheckTarget("NamedDelegateStructuralParam");

    [TestMethod]
    public void CheckNamedEmptyInterface() => CheckTarget("NamedEmptyInterface");

    [TestMethod]
    public void CheckNamedForeignBasicBase() => CheckTarget("NamedForeignBasicBase");

    [TestMethod]
    public void CheckNamedFuncResultPointerArg() => CheckTarget("NamedFuncResultPointerArg");

    [TestMethod]
    public void CheckNamedFuncTupleResult() => CheckTarget("NamedFuncTupleResult");

    [TestMethod]
    public void CheckNamedFuncTypeMapParam() => CheckTarget("NamedFuncTypeMapParam");

    [TestMethod]
    public void CheckNamedFuncTypeStateMachine() => CheckTarget("NamedFuncTypeStateMachine");

    [TestMethod]
    public void CheckNamedFuncTypeStructuralField() => CheckTarget("NamedFuncTypeStructuralField");

    [TestMethod]
    public void CheckNamedImportInitOrder() => CheckTarget("NamedImportInitOrder");

    [TestMethod]
    public void CheckNamedIntSignednessConv() => CheckTarget("NamedIntSignednessConv");

    [TestMethod]
    public void CheckNamedInterfaceAdapterIdentity() => CheckTarget("NamedInterfaceAdapterIdentity");

    [TestMethod]
    public void CheckNamedInterfaceLateAssert() => CheckTarget("NamedInterfaceLateAssert");

    [TestMethod]
    public void CheckNamedInterfacePointerMethodSet() => CheckTarget("NamedInterfacePointerMethodSet");

    [TestMethod]
    public void CheckNamedMapAnonElement() => CheckTarget("NamedMapAnonElement");

    [TestMethod]
    public void CheckNamedMapClone() => CheckTarget("NamedMapClone");

    [TestMethod]
    public void CheckNamedMapCrossPkgKey() => CheckTarget("NamedMapCrossPkgKey");

    [TestMethod]
    public void CheckNamedMapMakeNonNil() => CheckTarget("NamedMapMakeNonNil");

    [TestMethod]
    public void CheckNamedMapMethodShadow() => CheckTarget("NamedMapMethodShadow");

    [TestMethod]
    public void CheckNamedMapNestedAssign() => CheckTarget("NamedMapNestedAssign");

    [TestMethod]
    public void CheckNamedMapRvalueIndexWrite() => CheckTarget("NamedMapRvalueIndexWrite");

    [TestMethod]
    public void CheckNamedMapValuesCollision() => CheckTarget("NamedMapValuesCollision");

    [TestMethod]
    public void CheckNamedNumericConstCast() => CheckTarget("NamedNumericConstCast");

    [TestMethod]
    public void CheckNamedNumericConversion() => CheckTarget("NamedNumericConversion");

    [TestMethod]
    public void CheckNamedNumericIncDec() => CheckTarget("NamedNumericIncDec");

    [TestMethod]
    public void CheckNamedNumericIntCast() => CheckTarget("NamedNumericIntCast");

    [TestMethod]
    public void CheckNamedNumericOperatorConstraint() => CheckTarget("NamedNumericOperatorConstraint");

    [TestMethod]
    public void CheckNamedNumericPointerReinterpret() => CheckTarget("NamedNumericPointerReinterpret");

    [TestMethod]
    public void CheckNamedNumericShiftConv() => CheckTarget("NamedNumericShiftConv");

    [TestMethod]
    public void CheckNamedNumericSliceIndex() => CheckTarget("NamedNumericSliceIndex");

    [TestMethod]
    public void CheckNamedNumericSwitchLiteral() => CheckTarget("NamedNumericSwitchLiteral");

    [TestMethod]
    public void CheckNamedPointerEquality() => CheckTarget("NamedPointerEquality");

    [TestMethod]
    public void CheckNamedPointerFieldAddress() => CheckTarget("NamedPointerFieldAddress");

    [TestMethod]
    public void CheckNamedPointerLocalSurface() => CheckTarget("NamedPointerLocalSurface");

    [TestMethod]
    public void CheckNamedPointerNilInterface() => CheckTarget("NamedPointerNilInterface");

    [TestMethod]
    public void CheckNamedPointerParamArgument() => CheckTarget("NamedPointerParamArgument");

    [TestMethod]
    public void CheckNamedPointerReflectElem() => CheckTarget("NamedPointerReflectElem");

    [TestMethod]
    public void CheckNamedPointerReinterpret() => CheckTarget("NamedPointerReinterpret");

    [TestMethod]
    public void CheckNamedPointerValueSlot() => CheckTarget("NamedPointerValueSlot");

    [TestMethod]
    public void CheckNamedPointerValueStruct() => CheckTarget("NamedPointerValueStruct");

    [TestMethod]
    public void CheckNamedResultAddressEscape() => CheckTarget("NamedResultAddressEscape");

    [TestMethod]
    public void CheckNamedResultCaptureModeReceiver() => CheckTarget("NamedResultCaptureModeReceiver");

    [TestMethod]
    public void CheckNamedResultDeferCapture() => CheckTarget("NamedResultDeferCapture");

    [TestMethod]
    public void CheckNamedResultLambdaInfer() => CheckTarget("NamedResultLambdaInfer");

    [TestMethod]
    public void CheckNamedInterfaceField() => CheckTarget("NamedInterfaceField");

    [TestMethod]
    public void CheckNamedResultReadAfterReturn() => CheckTarget("NamedResultReadAfterReturn");

    [TestMethod]
    public void CheckNamedResultReadByDefer() => CheckTarget("NamedResultReadByDefer");

    [TestMethod]
    public void CheckNamedReturnDefer() => CheckTarget("NamedReturnDefer");

    [TestMethod]
    public void CheckNamedSliceCaptureMethod() => CheckTarget("NamedSliceCaptureMethod");

    [TestMethod]
    public void CheckNamedSliceChildPkg() => CheckTarget("NamedSliceChildPkg");

    [TestMethod]
    public void CheckNamedSliceConversion() => CheckTarget("NamedSliceConversion");

    [TestMethod]
    public void CheckNamedSliceGoClone() => CheckTarget("NamedSliceGoClone");

    [TestMethod]
    public void CheckNamedSliceMethodShadow() => CheckTarget("NamedSliceMethodShadow");

    [TestMethod]
    public void CheckNamedSliceNilVsEmpty() => CheckTarget("NamedSliceNilVsEmpty");

    [TestMethod]
    public void CheckNamedSliceOfArrayDims() => CheckTarget("NamedSliceOfArrayDims");

    [TestMethod]
    public void CheckNamedSliceOverNamedSlice() => CheckTarget("NamedSliceOverNamedSlice");

    [TestMethod]
    public void CheckNamedSlicePointerElements() => CheckTarget("NamedSlicePointerElements");

    [TestMethod]
    public void CheckNamedSlicePointerReinterpret() => CheckTarget("NamedSlicePointerReinterpret");

    [TestMethod]
    public void CheckNamedSliceReflectDims() => CheckTarget("NamedSliceReflectDims");

    [TestMethod]
    public void CheckNamedSliceToNamedString() => CheckTarget("NamedSliceToNamedString");

    [TestMethod]
    public void CheckNamedStringConcat() => CheckTarget("NamedStringConcat");

    [TestMethod]
    public void CheckNamedStringConsts() => CheckTarget("NamedStringConsts");

    [TestMethod]
    public void CheckNamedStringConversion() => CheckTarget("NamedStringConversion");

    [TestMethod]
    public void CheckNamedStringDefine() => CheckTarget("NamedStringDefine");

    [TestMethod]
    public void CheckNamedStringIndexCompare() => CheckTarget("NamedStringIndexCompare");

    [TestMethod]
    public void CheckNamedStringOps() => CheckTarget("NamedStringOps");

    [TestMethod]
    public void CheckNamedStringSliceConcatBoxing() => CheckTarget("NamedStringSliceConcatBoxing");

    [TestMethod]
    public void CheckNamedStringSpread() => CheckTarget("NamedStringSpread");

    [TestMethod]
    public void CheckNamedStringUntypedConstCompare() => CheckTarget("NamedStringUntypedConstCompare");

    [TestMethod]
    public void CheckNamedStringZeroValue() => CheckTarget("NamedStringZeroValue");

    [TestMethod]
    public void CheckNamedStructField() => CheckTarget("NamedStructField");

    [TestMethod]
    public void CheckNamedTypeBitwiseConst() => CheckTarget("NamedTypeBitwiseConst");

    [TestMethod]
    public void CheckNamedTypeOverStruct() => CheckTarget("NamedTypeOverStruct");

    [TestMethod]
    public void CheckNamedUnsafePointerArrayView() => CheckTarget("NamedUnsafePointerArrayView");

    [TestMethod]
    public void CheckNamedUnsafePointerAtomicAlias() => CheckTarget("NamedUnsafePointerAtomicAlias");

    [TestMethod]
    public void CheckNamedUnsafePointerConversion() => CheckTarget("NamedUnsafePointerConversion");

    [TestMethod]
    public void CheckNamedUnsafePointerReflect() => CheckTarget("NamedUnsafePointerReflect");

    [TestMethod]
    public void CheckNamedUnsafePointerReverseAndNil() => CheckTarget("NamedUnsafePointerReverseAndNil");

    [TestMethod]
    public void CheckNamedValueTypeClash() => CheckTarget("NamedValueTypeClash");

    [TestMethod]
    public void CheckNamedWrapperLoadCycle() => CheckTarget("NamedWrapperLoadCycle");

    [TestMethod]
    public void CheckNarrowArithmeticArg() => CheckTarget("NarrowArithmeticArg");

    [TestMethod]
    public void CheckNarrowArithmeticCompileSinks() => CheckTarget("NarrowArithmeticCompileSinks");

    [TestMethod]
    public void CheckNarrowArithmeticSinks() => CheckTarget("NarrowArithmeticSinks");

    [TestMethod]
    public void CheckNarrowByteArithFirstOperandCast() => CheckTarget("NarrowByteArithFirstOperandCast");

    [TestMethod]
    public void CheckNarrowByteArithReturn() => CheckTarget("NarrowByteArithReturn");

    [TestMethod]
    public void CheckNarrowShiftVarCount() => CheckTarget("NarrowShiftVarCount");

    [TestMethod]
    public void CheckNativeFieldPortAlias() => CheckTarget("NativeFieldPortAlias");

    [TestMethod]
    public void CheckNativeIntConstMask() => CheckTarget("NativeIntConstMask");

    [TestMethod]
    public void CheckNativeIntWideConstAssign() => CheckTarget("NativeIntWideConstAssign");

    [TestMethod]
    public void CheckNativeIntWideConstElement() => CheckTarget("NativeIntWideConstElement");

    [TestMethod]
    public void CheckNearerNamespaceRoot() => CheckTarget("NearerNamespaceRoot");

    [TestMethod]
    public void CheckNativeViewPointerEquality() => CheckTarget("NativeViewPointerEquality");

    [TestMethod]
    public void CheckNegativeConstCast() => CheckTarget("NegativeConstCast");

    [TestMethod]
    public void CheckNegativeConstOperand() => CheckTarget("NegativeConstOperand");

    [TestMethod]
    public void CheckNegativeShiftCount() => CheckTarget("NegativeShiftCount");

    [TestMethod]
    public void CheckNestedAliasUser() => CheckTarget("NestedAliasUser");

    [TestMethod]
    public void CheckNestedAnonStructLift() => CheckTarget("NestedAnonStructLift");

    [TestMethod]
    public void CheckNestedConstraint() => CheckTarget("NestedConstraint");

    [TestMethod]
    public void CheckNestedEmbeddingPromotion() => CheckTarget("NestedEmbeddingPromotion");

    [TestMethod]
    public void CheckNestedFieldElementAddr() => CheckTarget("NestedFieldElementAddr");

    [TestMethod]
    public void CheckNestedFieldPointerAssign() => CheckTarget("NestedFieldPointerAssign");

    [TestMethod]
    public void CheckNestedFixedArrays() => CheckTarget("NestedFixedArrays");

    [TestMethod]
    public void CheckNestedGenericTypes() => CheckTarget("NestedGenericTypes");

    [TestMethod]
    public void CheckNestedLambdaReceiverField() => CheckTarget("NestedLambdaReceiverField");

    [TestMethod]
    public void CheckNestedMapAssign() => CheckTarget("NestedMapAssign");

    [TestMethod]
    public void CheckNestedMapElementUpdate() => CheckTarget("NestedMapElementUpdate");

    [TestMethod]
    public void CheckNestedMapStore() => CheckTarget("NestedMapStore");

    [TestMethod]
    public void CheckNestedNamespaceForwarder() => CheckTarget("NestedNamespaceForwarder");

    [TestMethod]
    public void CheckNestedNamespaceReach() => CheckTarget("NestedNamespaceReach");

    [TestMethod]
    public void CheckNestedPointerConversionReinterpret() => CheckTarget("NestedPointerConversionReinterpret");

    [TestMethod]
    public void CheckNestedPromotedEmbedInit() => CheckTarget("NestedPromotedEmbedInit");

    [TestMethod]
    public void CheckNestedSelectRecvTarget() => CheckTarget("NestedSelectRecvTarget");

    [TestMethod]
    public void CheckNestedSliceLiterals() => CheckTarget("NestedSliceLiterals");

    [TestMethod]
    public void CheckNestedStructLiftConversion() => CheckTarget("NestedStructLiftConversion");

    [TestMethod]
    public void CheckNestedTypeSwitchTemps() => CheckTarget("NestedTypeSwitchTemps");

    [TestMethod]
    public void CheckNestedUnhashableKey() => CheckTarget("NestedUnhashableKey");

    [TestMethod]
    public void CheckNestedVarShadow() => CheckTarget("NestedVarShadow");

    [TestMethod]
    public void CheckNetDeadlineMatrix() => CheckTarget("NetDeadlineMatrix");

    [TestMethod]
    public void CheckNetListenSmoke() => CheckTarget("NetListenSmoke");

    [TestMethod]
    public void CheckNewAnonStructIfaceEmbed() => CheckTarget("NewAnonStructIfaceEmbed");

    [TestMethod]
    public void CheckNewAtCrossPointee() => CheckTarget("NewAtCrossPointee");

    [TestMethod]
    public void CheckNewAtFirstField() => CheckTarget("NewAtFirstField");

    [TestMethod]
    public void CheckNewExpr() => CheckTarget("NewExpr");

    [TestMethod]
    public void CheckNilAdapterOpsClosure() => CheckTarget("NilAdapterOpsClosure");

    [TestMethod]
    public void CheckNilArrayPointerFromUnsafePointer() => CheckTarget("NilArrayPointerFromUnsafePointer");

    [TestMethod]
    public void CheckNilChannelInSelect() => CheckTarget("NilChannelInSelect");

    [TestMethod]
    public void CheckNilChannelSelectDefault() => CheckTarget("NilChannelSelectDefault");

    [TestMethod]
    public void CheckNilCompareShapes() => CheckTarget("NilCompareShapes");

    [TestMethod]
    public void CheckNilDereferenceOfUnusedValue() => CheckTarget("NilDereferenceOfUnusedValue");

    [TestMethod]
    public void CheckNilEmbeddedPointerAddress() => CheckTarget("NilEmbeddedPointerAddress");

    [TestMethod]
    public void CheckNilFuncIfaceMethodValue() => CheckTarget("NilFuncIfaceMethodValue");

    [TestMethod]
    public void CheckNilFuncInterfaceReads() => CheckTarget("NilFuncInterfaceReads");

    [TestMethod]
    public void CheckNilFuncNamedDelegateArg() => CheckTarget("NilFuncNamedDelegateArg");

    [TestMethod]
    public void CheckNilFuncTypeSwitch() => CheckTarget("NilFuncTypeSwitch");

    [TestMethod]
    public void CheckNilInterfaceMethodValue() => CheckTarget("NilInterfaceMethodValue");

    [TestMethod]
    public void CheckNilIntoAnyTuples() => CheckTarget("NilIntoAnyTuples");

    [TestMethod]
    public void CheckNilMapAndChannelOverBytes() => CheckTarget("NilMapAndChannelOverBytes");

    [TestMethod]
    public void CheckNilMapKey() => CheckTarget("NilMapKey");

    [TestMethod]
    public void CheckNilMapOperations() => CheckTarget("NilMapOperations");

    [TestMethod]
    public void CheckNilPointerPanic() => CheckTarget("NilPointerPanic");

    [TestMethod]
    public void CheckNilPointerParamMethods() => CheckTarget("NilPointerParamMethods");

    [TestMethod]
    public void CheckNilPointerParamUnsafePointer() => CheckTarget("NilPointerParamUnsafePointer");

    [TestMethod]
    public void CheckNilPointerParamValueCallTC0() => CheckTarget("NilPointerParamValueCallTC0");

    [TestMethod]
    public void CheckNilPointerToReference() => CheckTarget("NilPointerToReference");

    [TestMethod]
    public void CheckNilPointerUintptr() => CheckTarget("NilPointerUintptr");

    [TestMethod]
    public void CheckNilPointerValueReceiverCall() => CheckTarget("NilPointerValueReceiverCall");

    [TestMethod]
    public void CheckNilPtrArrayDimsProducers() => CheckTarget("NilPtrArrayDimsProducers");

    [TestMethod]
    public void CheckNilPtrIdentity() => CheckTarget("NilPtrIdentity");

    [TestMethod]
    public void CheckNilReceiverMethods() => CheckTarget("NilReceiverMethods");

    [TestMethod]
    public void CheckNilReceiverNormalization() => CheckTarget("NilReceiverNormalization");

    [TestMethod]
    public void CheckNilSliceArrayLength() => CheckTarget("NilSliceArrayLength");

    [TestMethod]
    public void CheckNilSliceConversion() => CheckTarget("NilSliceConversion");

    [TestMethod]
    public void CheckNilUnsafePointerInClosures() => CheckTarget("NilUnsafePointerInClosures");

    [TestMethod]
    public void CheckNilValueMethodDynamicShell() => CheckTarget("NilValueMethodDynamicShell");

    [TestMethod]
    public void CheckNilVarNamedFuncConv() => CheckTarget("NilVarNamedFuncConv");

    [TestMethod]
    public void CheckNilZeroArrayPointer() => CheckTarget("NilZeroArrayPointer");

    [TestMethod]
    public void CheckNoInlinePartial() => CheckTarget("NoInlinePartial");

    [TestMethod]
    public void CheckNoinlineDirectiveFrame() => CheckTarget("NoinlineDirectiveFrame");

    [TestMethod]
    public void CheckNonSelfConstraintPointerArg() => CheckTarget("NonSelfConstraintPointerArg");

    [TestMethod]
    public void CheckNonSelfConstraintSliceArg() => CheckTarget("NonSelfConstraintSliceArg");

    [TestMethod]
    public void CheckOpenGenericPointerImplement() => CheckTarget("OpenGenericPointerImplement");

    [TestMethod]
    public void CheckOpenSliceUnnamedArray() => CheckTarget("OpenSliceUnnamedArray");

    [TestMethod]
    public void CheckOperandOrderAddrMap() => CheckTarget("OperandOrderAddrMap");

    [TestMethod]
    public void CheckOperandOrderAppendLiteral() => CheckTarget("OperandOrderAppendLiteral");

    [TestMethod]
    public void CheckOperandOrderAssign() => CheckTarget("OperandOrderAssign");

    [TestMethod]
    public void CheckOperandOrderBinary() => CheckTarget("OperandOrderBinary");

    [TestMethod]
    public void CheckOperandOrderCallArgs() => CheckTarget("OperandOrderCallArgs");

    [TestMethod]
    public void CheckOperandOrderCompositeLit() => CheckTarget("OperandOrderCompositeLit");

    [TestMethod]
    public void CheckOperandOrderCopies() => CheckTarget("OperandOrderCopies");

    [TestMethod]
    public void CheckOperandOrderEarly() => CheckTarget("OperandOrderEarly");

    [TestMethod]
    public void CheckOperandOrderEntries() => CheckTarget("OperandOrderEntries");

    [TestMethod]
    public void CheckOperandOrderIf() => CheckTarget("OperandOrderIf");

    [TestMethod]
    public void CheckOperandOrderInPlace() => CheckTarget("OperandOrderInPlace");

    [TestMethod]
    public void CheckOperandOrderLabels() => CheckTarget("OperandOrderLabels");

    [TestMethod]
    public void CheckOperandOrderMultiAssign() => CheckTarget("OperandOrderMultiAssign");

    [TestMethod]
    public void CheckOperandOrderMultiValue() => CheckTarget("OperandOrderMultiValue");

    [TestMethod]
    public void CheckOperandOrderReturn() => CheckTarget("OperandOrderReturn");

    [TestMethod]
    public void CheckOperandOrderSend() => CheckTarget("OperandOrderSend");

    [TestMethod]
    public void CheckOperandOrderSliceBound() => CheckTarget("OperandOrderSliceBound");

    [TestMethod]
    public void CheckOperandOrderStmtForms() => CheckTarget("OperandOrderStmtForms");

    [TestMethod]
    public void CheckOptionalInterfaceStructuralAssertion() => CheckTarget("OptionalInterfaceStructuralAssertion");

    [TestMethod]
    public void CheckOsExecutablePath() => CheckTarget("OsExecutablePath");

    [TestMethod]
    public void CheckOsGetpagesize() => CheckTarget("OsGetpagesize");

    [TestMethod]
    public void CheckOwnTypeNamedAsPath() => CheckTarget("OwnTypeNamedAsPath");

    [TestMethod]
    public void CheckP256CurveBytes() => CheckTarget("P256CurveBytes");

    [TestMethod]
    public void CheckP384CurveBytes() => CheckTarget("P384CurveBytes");

    [TestMethod]
    public void CheckP521CurveBytes() => CheckTarget("P521CurveBytes");

    [TestMethod]
    public void CheckPackageAliasRootedTypeArgs() => CheckTarget("PackageAliasRootedTypeArgs");

    [TestMethod]
    public void CheckPackageBelowCommand() => CheckTarget("PackageBelowCommand");

    [TestMethod]
    public void CheckPackageInfoGoFile() => CheckTarget("PackageInfoGoFile");

    [TestMethod]
    public void CheckPackageInfoUsingsClash() => CheckTarget("PackageInfoUsingsClash");

    [TestMethod]
    public void CheckPackageInitGoFile() => CheckTarget("PackageInitGoFile");

    [TestMethod]
    public void CheckPackageNameDirShadow() => CheckTarget("PackageNameDirShadow");

    [TestMethod]
    public void CheckPackageNameNotDirName() => CheckTarget("PackageNameNotDirName");

    [TestMethod]
    public void CheckPackageNameShadowing() => CheckTarget("PackageNameShadowing");

    [TestMethod]
    public void CheckPackageShadowParam() => CheckTarget("PackageShadowParam");

    [TestMethod]
    public void CheckPackageShadowPointerParam() => CheckTarget("PackageShadowPointerParam");

    [TestMethod]
    public void CheckPackageSuffixCollision() => CheckTarget("PackageSuffixCollision");

    [TestMethod]
    public void CheckPackageVarBlankImportInit() => CheckTarget("PackageVarBlankImportInit");

    [TestMethod]
    public void CheckPackageVarConstImportInit() => CheckTarget("PackageVarConstImportInit");

    [TestMethod]
    public void CheckPackageVarDriverInit() => CheckTarget("PackageVarDriverInit");

    [TestMethod]
    public void CheckPackageVarFlagInit() => CheckTarget("PackageVarFlagInit");

    [TestMethod]
    public void CheckPackageVarFuncLitPointerParam() => CheckTarget("PackageVarFuncLitPointerParam");

    [TestMethod]
    public void CheckPackageVarFuncLitTypeLift() => CheckTarget("PackageVarFuncLitTypeLift");

    [TestMethod]
    public void CheckPackageVarFuncOption() => CheckTarget("PackageVarFuncOption");

    [TestMethod]
    public void CheckPackageVarGoroutineForeignStart() => CheckTarget("PackageVarGoroutineForeignStart");

    [TestMethod]
    public void CheckPackageVarGoroutineInit() => CheckTarget("PackageVarGoroutineInit");

    [TestMethod]
    public void CheckPackageVarGoroutineTypeInit() => CheckTarget("PackageVarGoroutineTypeInit");

    [TestMethod]
    public void CheckPackageVarGoroutineWaitInit() => CheckTarget("PackageVarGoroutineWaitInit");

    [TestMethod]
    public void CheckPackageVarInitFuncGoroutine() => CheckTarget("PackageVarInitFuncGoroutine");

    [TestMethod]
    public void CheckPackageVarInitOrder() => CheckTarget("PackageVarInitOrder");

    [TestMethod]
    public void CheckPackageVarInitOrderPackages() => CheckTarget("PackageVarInitOrderPackages");

    [TestMethod]
    public void CheckPackageVarInitOrderSubtrees() => CheckTarget("PackageVarInitOrderSubtrees");

    [TestMethod]
    public void CheckPackageVarMethodValue() => CheckTarget("PackageVarMethodValue");

    [TestMethod]
    public void CheckPackageVarPanicImportInit() => CheckTarget("PackageVarPanicImportInit");

    [TestMethod]
    public void CheckPackageVarPanicInit() => CheckTarget("PackageVarPanicInit");

    [TestMethod]
    public void CheckPackageVarReadsChangedVar() => CheckTarget("PackageVarReadsChangedVar");

    [TestMethod]
    public void CheckPackageVarReadsLaterInit() => CheckTarget("PackageVarReadsLaterInit");

    [TestMethod]
    public void CheckPackageVarRegexpInit() => CheckTarget("PackageVarRegexpInit");

    [TestMethod]
    public void CheckPackageVarTupleInitOrder() => CheckTarget("PackageVarTupleInitOrder");

    [TestMethod]
    public void CheckPanicDeferCalleeFrame() => CheckTarget("PanicDeferCalleeFrame");

    [TestMethod]
    public void CheckPanicOnlyFuncLiteralVar() => CheckTarget("PanicOnlyFuncLiteralVar");

    [TestMethod]
    public void CheckPanicRecover() => CheckTarget("PanicRecover");

    [TestMethod]
    public void CheckPanicTextGoTypeNames() => CheckTarget("PanicTextGoTypeNames");

    [TestMethod]
    public void CheckPanicValueRendering() => CheckTarget("PanicValueRendering");

    [TestMethod]
    public void CheckPanicWhilePrintingPanic() => CheckTarget("PanicWhilePrintingPanic");

    [TestMethod]
    public void CheckParallelAssignmentHazard() => CheckTarget("ParallelAssignmentHazard");

    [TestMethod]
    public void CheckParallelDerefCastAssign() => CheckTarget("ParallelDerefCastAssign");

    [TestMethod]
    public void CheckParameterizedInterfaceAdapters() => CheckTarget("ParameterizedInterfaceAdapters");

    [TestMethod]
    public void CheckParenCommaOkMethodExprElems() => CheckTarget("ParenCommaOkMethodExprElems");

    [TestMethod]
    public void CheckParenFuncLitGoDefer() => CheckTarget("ParenFuncLitGoDefer");

    [TestMethod]
    public void CheckParenIifeNilFuncConv() => CheckTarget("ParenIifeNilFuncConv");

    [TestMethod]
    public void CheckParenPointerMethodOperand() => CheckTarget("ParenPointerMethodOperand");

    [TestMethod]
    public void CheckParenSelectRecvIfaceCommaOk() => CheckTarget("ParenSelectRecvIfaceCommaOk");

    [TestMethod]
    public void CheckParentNamedAsChild() => CheckTarget("ParentNamedAsChild");

    [TestMethod]
    public void CheckParenTypeConversionCall() => CheckTarget("ParenTypeConversionCall");

    [TestMethod]
    public void CheckParenthesizedConcatContext() => CheckTarget("ParenthesizedConcatContext");

    [TestMethod]
    public void CheckParenthesizedPointer() => CheckTarget("ParenthesizedPointer");

    [TestMethod]
    public void CheckParenthesizedTargets() => CheckTarget("ParenthesizedTargets");

    [TestMethod]
    public void CheckParenthesizedTypeAssertion() => CheckTarget("ParenthesizedTypeAssertion");

    [TestMethod]
    public void CheckParityOperatorPrecedence() => CheckTarget("ParityOperatorPrecedence");

    [TestMethod]
    public void CheckParitySmallFour() => CheckTarget("ParitySmallFour");

    [TestMethod]
    public void CheckPartialInstantiationAnonymousTypeArg() => CheckTarget("PartialInstantiationAnonymousTypeArg");

    [TestMethod]
    public void CheckPartialRedeclaration() => CheckTarget("PartialRedeclaration");

    [TestMethod]
    public void CheckPerLoopAnonStructRangeLift() => CheckTarget("PerLoopAnonStructRangeLift");

    [TestMethod]
    public void CheckPhantomConstraintPointer() => CheckTarget("PhantomConstraintPointer");

    [TestMethod]
    public void CheckPhase5Breakpoint() => CheckTarget("Phase5Breakpoint");

    [TestMethod]
    public void CheckPhase5CoverageAPIs() => CheckTarget("Phase5CoverageAPIs");

    [TestMethod]
    public void CheckPipeCloseUnblocksRead() => CheckTarget("PipeCloseUnblocksRead");

    [TestMethod]
    public void CheckPipeSharedFileObject() => CheckTarget("PipeSharedFileObject");

    [TestMethod]
    public void CheckPkgLevelFuncLitLocals() => CheckTarget("PkgLevelFuncLitLocals");

    [TestMethod]
    public void CheckPlainSendOperandOrder() => CheckTarget("PlainSendOperandOrder");

    [TestMethod]
    public void CheckPlainTypeForeignGenericInterface() => CheckTarget("PlainTypeForeignGenericInterface");

    [TestMethod]
    public void CheckPlainTypeGenericInterface() => CheckTarget("PlainTypeGenericInterface");

    [TestMethod]
    public void CheckPointerAdapterClosedGeneric() => CheckTarget("PointerAdapterClosedGeneric");

    [TestMethod]
    public void CheckPointerAdapterGenericInterface() => CheckTarget("PointerAdapterGenericInterface");

    [TestMethod]
    public void CheckPointerAliasForms() => CheckTarget("PointerAliasForms");

    [TestMethod]
    public void CheckPointerArgumentContainers() => CheckTarget("PointerArgumentContainers");

    [TestMethod]
    public void CheckPointerArrayRange() => CheckTarget("PointerArrayRange");

    [TestMethod]
    public void CheckPointerArraySlice() => CheckTarget("PointerArraySlice");

    [TestMethod]
    public void CheckPointerArrayViewForms() => CheckTarget("PointerArrayViewForms");

    [TestMethod]
    public void CheckPointerCastSliceRange() => CheckTarget("PointerCastSliceRange");

    [TestMethod]
    public void CheckPointerCastSliceReinterpret() => CheckTarget("PointerCastSliceReinterpret");

    [TestMethod]
    public void CheckPointerConversionAliasing() => CheckTarget("PointerConversionAliasing");

    [TestMethod]
    public void CheckPointerConversionAnonymousTarget() => CheckTarget("PointerConversionAnonymousTarget");

    [TestMethod]
    public void CheckPointerCopyWalk() => CheckTarget("PointerCopyWalk");

    [TestMethod]
    public void CheckPointerCoreConstraints() => CheckTarget("PointerCoreConstraints");

    [TestMethod]
    public void CheckPointerCoreTypeDynamic() => CheckTarget("PointerCoreTypeDynamic");

    [TestMethod]
    public void CheckPointerElementAtUnsignedIndex() => CheckTarget("PointerElementAtUnsignedIndex");

    [TestMethod]
    public void CheckPointerEmbedBoxReceiver() => CheckTarget("PointerEmbedBoxReceiver");

    [TestMethod]
    public void CheckPointerEmbedQualified() => CheckTarget("PointerEmbedQualified");

    [TestMethod]
    public void CheckPointerEmbedValueChainPromotion() => CheckTarget("PointerEmbedValueChainPromotion");

    [TestMethod]
    public void CheckPointerEmbeddingPromotion() => CheckTarget("PointerEmbeddingPromotion");

    [TestMethod]
    public void CheckPointerFieldArrayElementAddress() => CheckTarget("PointerFieldArrayElementAddress");

    [TestMethod]
    public void CheckPointerFieldOfBoxedGlobal() => CheckTarget("PointerFieldOfBoxedGlobal");

    [TestMethod]
    public void CheckPointerFieldSelectors() => CheckTarget("PointerFieldSelectors");

    [TestMethod]
    public void CheckPointerFieldStores() => CheckTarget("PointerFieldStores");

    [TestMethod]
    public void CheckPointerFieldWords() => CheckTarget("PointerFieldWords");

    [TestMethod]
    public void CheckPointerInterfaceStructField() => CheckTarget("PointerInterfaceStructField");

    [TestMethod]
    public void CheckPointerMethodConstraint() => CheckTarget("PointerMethodConstraint");

    [TestMethod]
    public void CheckPointerMethodForeignConstraint() => CheckTarget("PointerMethodForeignConstraint");

    [TestMethod]
    public void CheckPointerOutParameter() => CheckTarget("PointerOutParameter");

    [TestMethod]
    public void CheckPointerParamAddressOf() => CheckTarget("PointerParamAddressOf");

    [TestMethod]
    public void CheckPointerParamCapturedInClosure() => CheckTarget("PointerParamCapturedInClosure");

    [TestMethod]
    public void CheckPointerParamClosureRepoint() => CheckTarget("PointerParamClosureRepoint");

    [TestMethod]
    public void CheckPointerParamDefinedAgain() => CheckTarget("PointerParamDefinedAgain");

    [TestMethod]
    public void CheckPointerParamInClosure() => CheckTarget("PointerParamInClosure");

    [TestMethod]
    public void CheckPointerParamNames() => CheckTarget("PointerParamNames");

    [TestMethod]
    public void CheckPointerParamNilWalk() => CheckTarget("PointerParamNilWalk");

    [TestMethod]
    public void CheckPointerParamWalk() => CheckTarget("PointerParamWalk");

    [TestMethod]
    public void CheckPointerPrintIdentity() => CheckTarget("PointerPrintIdentity");

    [TestMethod]
    public void CheckPointerReceiverIndexedElement() => CheckTarget("PointerReceiverIndexedElement");

    [TestMethod]
    public void CheckPointerReceiverMapKey() => CheckTarget("PointerReceiverMapKey");

    [TestMethod]
    public void CheckPointerReceiverNilCompare() => CheckTarget("PointerReceiverNilCompare");

    [TestMethod]
    public void CheckPointerReceiverPointerLocalField() => CheckTarget("PointerReceiverPointerLocalField");

    [TestMethod]
    public void CheckPointerReceiverRepoint() => CheckTarget("PointerReceiverRepoint");

    [TestMethod]
    public void CheckPointerReceiverSliceSwap() => CheckTarget("PointerReceiverSliceSwap");

    [TestMethod]
    public void CheckPointerReinterpretIdentity() => CheckTarget("PointerReinterpretIdentity");

    [TestMethod]
    public void CheckPointerRvalueFieldReceiver() => CheckTarget("PointerRvalueFieldReceiver");

    [TestMethod]
    public void CheckPointerSelectorDeref() => CheckTarget("PointerSelectorDeref");

    [TestMethod]
    public void CheckPointerToArrayElementAddress() => CheckTarget("PointerToArrayElementAddress");

    [TestMethod]
    public void CheckPointerToInterfaceParamDeref() => CheckTarget("PointerToInterfaceParamDeref");

    [TestMethod]
    public void CheckPointerToLiteralAssert() => CheckTarget("PointerToLiteralAssert");

    [TestMethod]
    public void CheckPointerToNilPointerIdentity() => CheckTarget("PointerToNilPointerIdentity");

    [TestMethod]
    public void CheckPointerToPointer() => CheckTarget("PointerToPointer");

    [TestMethod]
    public void CheckPointerToWitnessedGeneric() => CheckTarget("PointerToWitnessedGeneric");

    [TestMethod]
    public void CheckPointerUnderConstraintsOfOneName() => CheckTarget("PointerUnderConstraintsOfOneName");

    [TestMethod]
    public void CheckPointerUnionNilCompare() => CheckTarget("PointerUnionNilCompare");

    [TestMethod]
    public void CheckPointerUnnamedArrayElemMethod() => CheckTarget("PointerUnnamedArrayElemMethod");

    [TestMethod]
    public void CheckPointerValueToInterfaceArg() => CheckTarget("PointerValueToInterfaceArg");

    [TestMethod]
    public void CheckPointerVariableNumberRefused() => CheckTarget("PointerVariableNumberRefused");

    [TestMethod]
    public void CheckPointerWordDeref() => CheckTarget("PointerWordDeref");

    [TestMethod]
    public void CheckPredeclaredNameFolder() => CheckTarget("PredeclaredNameFolder");

    [TestMethod]
    public void CheckPredeclaredNameShadows() => CheckTarget("PredeclaredNameShadows");

    [TestMethod]
    public void CheckPredeclaredTypeNames() => CheckTarget("PredeclaredTypeNames");

    [TestMethod]
    public void CheckPrintfFormatCommaParen() => CheckTarget("PrintfFormatCommaParen");

    [TestMethod]
    public void CheckPrintfWidthFlags() => CheckTarget("PrintfWidthFlags");

    [TestMethod]
    public void CheckPromotedEmbedAnonIfaceWitness() => CheckTarget("PromotedEmbedAnonIfaceWitness");

    [TestMethod]
    public void CheckPromotedEmbedUser() => CheckTarget("PromotedEmbedUser");

    [TestMethod]
    public void CheckPromotedEmbedZeroValueField() => CheckTarget("PromotedEmbedZeroValueField");

    [TestMethod]
    public void CheckPromotedFieldAnonStructLift() => CheckTarget("PromotedFieldAnonStructLift");

    [TestMethod]
    public void CheckPromotedFieldNameIsType() => CheckTarget("PromotedFieldNameIsType");

    [TestMethod]
    public void CheckPromotedFieldPointerDeref() => CheckTarget("PromotedFieldPointerDeref");

    [TestMethod]
    public void CheckPromotedFieldProperties() => CheckTarget("PromotedFieldProperties");

    [TestMethod]
    public void CheckPromotedFieldTypeParameter() => CheckTarget("PromotedFieldTypeParameter");

    [TestMethod]
    public void CheckPromotedForeignDepth() => CheckTarget("PromotedForeignDepth");

    [TestMethod]
    public void CheckPromotedForwarderDepth() => CheckTarget("PromotedForwarderDepth");

    [TestMethod]
    public void CheckPromotedForwarderTypeNameCollision() => CheckTarget("PromotedForwarderTypeNameCollision");

    [TestMethod]
    public void CheckPromotedImplFieldShadow() => CheckTarget("PromotedImplFieldShadow");

    [TestMethod]
    public void CheckPromotedInterfaceDepth() => CheckTarget("PromotedInterfaceDepth");

    [TestMethod]
    public void CheckPromotedInterfaceMethodExpr() => CheckTarget("PromotedInterfaceMethodExpr");

    [TestMethod]
    public void CheckPromotedInterfacePointerRecord() => CheckTarget("PromotedInterfacePointerRecord");

    [TestMethod]
    public void CheckPromotedInterfaceReceiver() => CheckTarget("PromotedInterfaceReceiver");

    [TestMethod]
    public void CheckPromotedMethodExpr() => CheckTarget("PromotedMethodExpr");

    [TestMethod]
    public void CheckPromotedMethodFrames() => CheckTarget("PromotedMethodFrames");

    [TestMethod]
    public void CheckPromotedMethodGenericElement() => CheckTarget("PromotedMethodGenericElement");

    [TestMethod]
    public void CheckPromotedMethodNamedLikeStruct() => CheckTarget("PromotedMethodNamedLikeStruct");

    [TestMethod]
    public void CheckPromotedMethodSignatureAccess() => CheckTarget("PromotedMethodSignatureAccess");

    [TestMethod]
    public void CheckPromotedNilEmbedded() => CheckTarget("PromotedNilEmbedded");

    [TestMethod]
    public void CheckPromotedPointerEmbedDeferGo() => CheckTarget("PromotedPointerEmbedDeferGo");

    [TestMethod]
    public void CheckPromotedPointerEmbedForeignNamespace() => CheckTarget("PromotedPointerEmbedForeignNamespace");

    [TestMethod]
    public void CheckPromotedPointerEmbedUnexportedTail() => CheckTarget("PromotedPointerEmbedUnexportedTail");

    [TestMethod]
    public void CheckPromotedPtrMethodArrayElement() => CheckTarget("PromotedPtrMethodArrayElement");

    [TestMethod]
    public void CheckPromotedPtrMethodOnTemporary() => CheckTarget("PromotedPtrMethodOnTemporary");

    [TestMethod]
    public void CheckPromotedPtrMethodValueSet() => CheckTarget("PromotedPtrMethodValueSet");

    [TestMethod]
    public void CheckPromotedShallowestSelection() => CheckTarget("PromotedShallowestSelection");

    [TestMethod]
    public void CheckPromotedTargetParam() => CheckTarget("PromotedTargetParam");

    [TestMethod]
    public void CheckPromotedThroughExportedForeignEmbed() => CheckTarget("PromotedThroughExportedForeignEmbed");

    [TestMethod]
    public void CheckPromotedThroughHiddenEmbed() => CheckTarget("PromotedThroughHiddenEmbed");

    [TestMethod]
    public void CheckPromotedUnexportedEmbedChain() => CheckTarget("PromotedUnexportedEmbedChain");

    [TestMethod]
    public void CheckPromotedValueEmbedExprRecv() => CheckTarget("PromotedValueEmbedExprRecv");

    [TestMethod]
    public void CheckPromotedValueEmbedUser() => CheckTarget("PromotedValueEmbedUser");

    [TestMethod]
    public void CheckProxyContainerForwarding() => CheckTarget("ProxyContainerForwarding");

    [TestMethod]
    public void CheckPtrKeyMapReceiverLookup() => CheckTarget("PtrKeyMapReceiverLookup");

    [TestMethod]
    public void CheckPtrToAnonStructPtr() => CheckTarget("PtrToAnonStructPtr");

    [TestMethod]
    public void CheckPublicizedFieldType() => CheckTarget("PublicizedFieldType");

    [TestMethod]
    public void CheckPublicizedFuncTypeParam() => CheckTarget("PublicizedFuncTypeParam");

    [TestMethod]
    public void CheckPublicizedInterfaceAnonAlias() => CheckTarget("PublicizedInterfaceAnonAlias");

    [TestMethod]
    public void CheckPublicizedInterfaceParam() => CheckTarget("PublicizedInterfaceParam");

    [TestMethod]
    public void CheckRangeAssignPairOrder() => CheckTarget("RangeAssignPairOrder");

    [TestMethod]
    public void CheckRangeExprFuncLitCapture() => CheckTarget("RangeExprFuncLitCapture");

    [TestMethod]
    public void CheckRangeFuncAssignVars() => CheckTarget("RangeFuncAssignVars");

    [TestMethod]
    public void CheckRangeFuncDeferByName() => CheckTarget("RangeFuncDeferByName");

    [TestMethod]
    public void CheckRangeFuncFrameNames() => CheckTarget("RangeFuncFrameNames");

    [TestMethod]
    public void CheckRangeFuncLoweredCaptures() => CheckTarget("RangeFuncLoweredCaptures");

    [TestMethod]
    public void CheckRangeFuncLoweredJumps() => CheckTarget("RangeFuncLoweredJumps");

    [TestMethod]
    public void CheckRangeFuncLoweredShapes() => CheckTarget("RangeFuncLoweredShapes");

    [TestMethod]
    public void CheckRangeFuncOracle() => CheckTarget("RangeFuncOracle");

    [TestMethod]
    public void CheckRangeIntIndexAppend() => CheckTarget("RangeIntIndexAppend");

    [TestMethod]
    public void CheckRangeIntoInterface() => CheckTarget("RangeIntoInterface");

    [TestMethod]
    public void CheckRangeIntoMapElement() => CheckTarget("RangeIntoMapElement");

    [TestMethod]
    public void CheckRangeOverIntegerTypes() => CheckTarget("RangeOverIntegerTypes");

    [TestMethod]
    public void CheckRangePointerArrayConversion() => CheckTarget("RangePointerArrayConversion");

    [TestMethod]
    public void CheckRangeShadowSelectorMethod() => CheckTarget("RangeShadowSelectorMethod");

    [TestMethod]
    public void CheckRangeTargetIsRangeVar() => CheckTarget("RangeTargetIsRangeVar");

    [TestMethod]
    public void CheckRangeVarHeapBox() => CheckTarget("RangeVarHeapBox");

    [TestMethod]
    public void CheckRangeVarReassign() => CheckTarget("RangeVarReassign");

    [TestMethod]
    public void CheckRangeVarWriteAfterCapture() => CheckTarget("RangeVarWriteAfterCapture");

    [TestMethod]
    public void CheckRawConnSyncSocketIO() => CheckTarget("RawConnSyncSocketIO");

    [TestMethod]
    public void CheckRawStringLineEndings() => CheckTarget("RawStringLineEndings");

    [TestMethod]
    public void CheckReAddressedPointer() => CheckTarget("ReAddressedPointer");

    [TestMethod]
    public void CheckReceiverCapturedInClosure() => CheckTarget("ReceiverCapturedInClosure");

    [TestMethod]
    public void CheckReceiverFieldAddress() => CheckTarget("ReceiverFieldAddress");

    [TestMethod]
    public void CheckReceiverFieldMethodCall() => CheckTarget("ReceiverFieldMethodCall");

    [TestMethod]
    public void CheckReceiverNestedFieldAddress() => CheckTarget("ReceiverNestedFieldAddress");

    [TestMethod]
    public void CheckReceiverPointerValue() => CheckTarget("ReceiverPointerValue");

    [TestMethod]
    public void CheckReceiverShadowsImport() => CheckTarget("ReceiverShadowsImport");

    [TestMethod]
    public void CheckRecoverAcrossPackages() => CheckTarget("RecoverAcrossPackages");

    [TestMethod]
    public void CheckRecoverDeferredFunction() => CheckTarget("RecoverDeferredFunction");

    [TestMethod]
    public void CheckRecoverHostRefusal() => CheckTarget("RecoverHostRefusal");

    [TestMethod]
    public void CheckRecoverInHelper() => CheckTarget("RecoverInHelper");

    [TestMethod]
    public void CheckRecoverWithoutRuntime() => CheckTarget("RecoverWithoutRuntime");

    [TestMethod]
    public void CheckRecoverThroughFuncValue() => CheckTarget("RecoverThroughFuncValue");

    [TestMethod]
    public void CheckRecvArrayFieldElementAddress() => CheckTarget("RecvArrayFieldElementAddress");

    [TestMethod]
    public void CheckRecvMapElementDeref() => CheckTarget("RecvMapElementDeref");

    [TestMethod]
    public void CheckReexecArgv0Token() => CheckTarget("ReexecArgv0Token");

    [TestMethod]
    public void CheckReflectConvertCopies() => CheckTarget("ReflectConvertCopies");

    [TestMethod]
    public void CheckReflectDefinedInterfaceType() => CheckTarget("ReflectDefinedInterfaceType");

    [TestMethod]
    public void CheckReflectArrayOverSlice() => CheckTarget("ReflectArrayOverSlice");

    [TestMethod]
    public void CheckReflectFieldByNameFunc() => CheckTarget("ReflectFieldByNameFunc");

    [TestMethod]
    public void CheckReflectInlineArrayMatrix() => CheckTarget("ReflectInlineArrayMatrix");

    [TestMethod]
    public void CheckReflectMakeFuncCopies() => CheckTarget("ReflectMakeFuncCopies");

    [TestMethod]
    public void CheckReflectNeighbourTypes() => CheckTarget("ReflectNeighbourTypes");

    [TestMethod]
    public void CheckReflectNewAtSlicePointer() => CheckTarget("ReflectNewAtSlicePointer");

    [TestMethod]
    public void CheckReflectPointerToKeyedMap() => CheckTarget("ReflectPointerToKeyedMap");

    [TestMethod]
    public void CheckReflectStructOfArrays() => CheckTarget("ReflectStructOfArrays");

    [TestMethod]
    public void CheckReflectStructOfUnexported() => CheckTarget("ReflectStructOfUnexported");

    [TestMethod]
    public void CheckRefLoweredDeferChain() => CheckTarget("RefLoweredDeferChain");

    [TestMethod]
    public void CheckRefLoweredNilTiming() => CheckTarget("RefLoweredNilTiming");

    [TestMethod]
    public void CheckRefLoweredParams() => CheckTarget("RefLoweredParams");

    [TestMethod]
    public void CheckRefPrimaryFieldReceiver() => CheckTarget("RefPrimaryFieldReceiver");

    [TestMethod]
    public void CheckReflectAddressKeepsStorage() => CheckTarget("ReflectAddressKeepsStorage");

    [TestMethod]
    public void CheckReflectArrayDimsCarriers() => CheckTarget("ReflectArrayDimsCarriers");

    [TestMethod]
    public void CheckReflectArrayDimsThroughPointer() => CheckTarget("ReflectArrayDimsThroughPointer");

    [TestMethod]
    public void CheckReflectArrayOf() => CheckTarget("ReflectArrayOf");

    [TestMethod]
    public void CheckReflectArrayStoreCopies() => CheckTarget("ReflectArrayStoreCopies");

    [TestMethod]
    public void CheckReflectArrayTypeArgField() => CheckTarget("ReflectArrayTypeArgField");

    [TestMethod]
    public void CheckReflectAssignabilityNamed() => CheckTarget("ReflectAssignabilityNamed");

    [TestMethod]
    public void CheckReflectBridgeClosure() => CheckTarget("ReflectBridgeClosure");

    [TestMethod]
    public void CheckReflectCallChanDir() => CheckTarget("ReflectCallChanDir");

    [TestMethod]
    public void CheckReflectChanDirection() => CheckTarget("ReflectChanDirection");

    [TestMethod]
    public void CheckReflectChanNarrowing() => CheckTarget("ReflectChanNarrowing");

    [TestMethod]
    public void CheckReflectConvertAssignable() => CheckTarget("ReflectConvertAssignable");

    [TestMethod]
    public void CheckReflectCopyArrayElements() => CheckTarget("ReflectCopyArrayElements");

    [TestMethod]
    public void CheckReflectDefinedArraySlices() => CheckTarget("ReflectDefinedArraySlices");

    [TestMethod]
    public void CheckReflectDefinedContainerDims() => CheckTarget("ReflectDefinedContainerDims");

    [TestMethod]
    public void CheckReflectDefinedFuncAndChan() => CheckTarget("ReflectDefinedFuncAndChan");

    [TestMethod]
    public void CheckReflectDefinedFuncResultDims() => CheckTarget("ReflectDefinedFuncResultDims");

    [TestMethod]
    public void CheckReflectDefinedInterfaceSlot() => CheckTarget("ReflectDefinedInterfaceSlot");

    [TestMethod]
    public void CheckReflectEmptyContainerIdentity() => CheckTarget("ReflectEmptyContainerIdentity");

    [TestMethod]
    public void CheckReflectFieldAddrWrite() => CheckTarget("ReflectFieldAddrWrite");

    [TestMethod]
    public void CheckReflectFieldElemMapKeyDims() => CheckTarget("ReflectFieldElemMapKeyDims");

    [TestMethod]
    public void CheckReflectFieldMetadata() => CheckTarget("ReflectFieldMetadata");

    [TestMethod]
    public void CheckReflectFuncArrayParamDims() => CheckTarget("ReflectFuncArrayParamDims");

    [TestMethod]
    public void CheckReflectFuncChanDir() => CheckTarget("ReflectFuncChanDir");

    [TestMethod]
    public void CheckReflectFuncOfUndeclared() => CheckTarget("ReflectFuncOfUndeclared");

    [TestMethod]
    public void CheckReflectFuncTypeStringDims() => CheckTarget("ReflectFuncTypeStringDims");

    [TestMethod]
    public void CheckReflectGenericNamedArrayZero() => CheckTarget("ReflectGenericNamedArrayZero");

    [TestMethod]
    public void CheckReflectMakeFunc() => CheckTarget("ReflectMakeFunc");

    [TestMethod]
    public void CheckReflectMakeFuncResults() => CheckTarget("ReflectMakeFuncResults");

    [TestMethod]
    public void CheckReflectMakeSliceElementZero() => CheckTarget("ReflectMakeSliceElementZero");

    [TestMethod]
    public void CheckReflectMapLinknamePull() => CheckTarget("ReflectMapLinknamePull");

    [TestMethod]
    public void CheckReflectMapRangeNilKey() => CheckTarget("ReflectMapRangeNilKey");

    [TestMethod]
    public void CheckReflectMethodTableWalk() => CheckTarget("ReflectMethodTableWalk");

    [TestMethod]
    public void CheckReflectNamedArrayIdentity() => CheckTarget("ReflectNamedArrayIdentity");

    [TestMethod]
    public void CheckReflectNamedFuncAssign() => CheckTarget("ReflectNamedFuncAssign");

    [TestMethod]
    public void CheckReflectNestedFuncSigDims() => CheckTarget("ReflectNestedFuncSigDims");

    [TestMethod]
    public void CheckReflectNewAtField() => CheckTarget("ReflectNewAtField");

    [TestMethod]
    public void CheckReflectNewAtSharedAddress() => CheckTarget("ReflectNewAtSharedAddress");

    [TestMethod]
    public void CheckReflectNilArrayDimsThroughContainers() => CheckTarget("ReflectNilArrayDimsThroughContainers");

    [TestMethod]
    public void CheckReflectNilMapKey() => CheckTarget("ReflectNilMapKey");

    [TestMethod]
    public void CheckReflectNilSliceDims() => CheckTarget("ReflectNilSliceDims");

    [TestMethod]
    public void CheckReflectPointerWordView() => CheckTarget("ReflectPointerWordView");

    [TestMethod]
    public void CheckReflectShellAccessors() => CheckTarget("ReflectShellAccessors");

    [TestMethod]
    public void CheckReflectSizedArrayNamedElem() => CheckTarget("ReflectSizedArrayNamedElem");

    [TestMethod]
    public void CheckReflectSliceArrayPtrDims() => CheckTarget("ReflectSliceArrayPtrDims");

    [TestMethod]
    public void CheckReflectSliceAtShapes() => CheckTarget("ReflectSliceAtShapes");

    [TestMethod]
    public void CheckReflectSliceKeepsDefinedType() => CheckTarget("ReflectSliceKeepsDefinedType");

    [TestMethod]
    public void CheckReflectSliceLinknamePull() => CheckTarget("ReflectSliceLinknamePull");

    [TestMethod]
    public void CheckReflectStringWindow() => CheckTarget("ReflectStringWindow");

    [TestMethod]
    public void CheckReflectStructOf() => CheckTarget("ReflectStructOf");

    [TestMethod]
    public void CheckReflectStructOfLateAssembly() => CheckTarget("ReflectStructOfLateAssembly");

    [TestMethod]
    public void CheckReflectStructTagCopy() => CheckTarget("ReflectStructTagCopy");

    [TestMethod]
    public void CheckReflectTypeAssertMarshal() => CheckTarget("ReflectTypeAssertMarshal");

    [TestMethod]
    public void CheckReflectTypeForArrayDims() => CheckTarget("ReflectTypeForArrayDims");

    [TestMethod]
    public void CheckReflectTypeIdentity() => CheckTarget("ReflectTypeIdentity");

    [TestMethod]
    public void CheckReflectTypedNilInterface() => CheckTarget("ReflectTypedNilInterface");

    [TestMethod]
    public void CheckReflectTypedNilStore() => CheckTarget("ReflectTypedNilStore");

    [TestMethod]
    public void CheckReflectTypedmemmovePull() => CheckTarget("ReflectTypedmemmovePull");

    [TestMethod]
    public void CheckReflectUnexportedFieldFlags() => CheckTarget("ReflectUnexportedFieldFlags");

    [TestMethod]
    public void CheckReflectUnsafeAddrDeref() => CheckTarget("ReflectUnsafeAddrDeref");

    [TestMethod]
    public void CheckReflectValueMapKeyIdentity() => CheckTarget("ReflectValueMapKeyIdentity");

    [TestMethod]
    public void CheckReflectValueSingles() => CheckTarget("ReflectValueSingles");

    [TestMethod]
    public void CheckReflectVariadicCall() => CheckTarget("ReflectVariadicCall");

    [TestMethod]
    public void CheckReflectZeroAndGrow() => CheckTarget("ReflectZeroAndGrow");

    [TestMethod]
    public void CheckReflectliteTypeName() => CheckTarget("ReflectliteTypeName");

    [TestMethod]
    public void CheckRefusalDowngradeProxy() => CheckTarget("RefusalDowngradeProxy");

    [TestMethod]
    public void CheckReinterpretPinLifetime() => CheckTarget("ReinterpretPinLifetime");

    [TestMethod]
    public void CheckReinterpretPointerLifetime() => CheckTarget("ReinterpretPointerLifetime");

    [TestMethod]
    public void CheckRelationalPatternGuard() => CheckTarget("RelationalPatternGuard");

    [TestMethod]
    public void CheckRenamedGenericQualified() => CheckTarget("RenamedGenericQualified");

    [TestMethod]
    public void CheckRenamedReceiverBox() => CheckTarget("RenamedReceiverBox");

    [TestMethod]
    public void CheckRenamedTypeAliasReexport() => CheckTarget("RenamedTypeAliasReexport");

    [TestMethod]
    public void CheckRenamedTypeAliasReexportRecords() => CheckTarget("RenamedTypeAliasReexportRecords");

    [TestMethod]
    public void CheckRepointedParamNamedAsPackage() => CheckTarget("RepointedParamNamedAsPackage");

    [TestMethod]
    public void CheckRepointTypeParamPointer() => CheckTarget("RepointTypeParamPointer");

    [TestMethod]
    public void CheckReservedImportNames() => CheckTarget("ReservedImportNames");

    [TestMethod]
    public void CheckReservedNameShadows() => CheckTarget("ReservedNameShadows");

    [TestMethod]
    public void CheckReservedTypeMethodCollision() => CheckTarget("ReservedTypeMethodCollision");

    [TestMethod]
    public void CheckResolveErrIdentity() => CheckTarget("ResolveErrIdentity");

    [TestMethod]
    public void CheckRetiredLimitationShapes() => CheckTarget("RetiredLimitationShapes");

    [TestMethod]
    public void CheckReturnPointerFieldOfParam() => CheckTarget("ReturnPointerFieldOfParam");

    [TestMethod]
    public void CheckReturnTupleFuncLitArg() => CheckTarget("ReturnTupleFuncLitArg");

    [TestMethod]
    public void CheckReverseSortNaNOrder() => CheckTarget("ReverseSortNaNOrder");

    [TestMethod]
    public void CheckRingPointerMethods() => CheckTarget("RingPointerMethods");

    [TestMethod]
    public void CheckRootPackageName() => CheckTarget("RootPackageName");

    [TestMethod]
    public void CheckRootedUsingCapture() => CheckTarget("RootedUsingCapture");

    [TestMethod]
    public void CheckRsaDeterministicBytes() => CheckTarget("RsaDeterministicBytes");

    [TestMethod]
    public void CheckRuneLiteralContexts() => CheckTarget("RuneLiteralContexts");

    [TestMethod]
    public void CheckRuneStringConstraint() => CheckTarget("RuneStringConstraint");

    [TestMethod]
    public void CheckRuntimeAuxv() => CheckTarget("RuntimeAuxv");

    [TestMethod]
    public void CheckRuntimeCallerFrames() => CheckTarget("RuntimeCallerFrames");

    [TestMethod]
    public void CheckRuntimeCgoHandle() => CheckTarget("RuntimeCgoHandle");

    [TestMethod]
    public void CheckRuntimeLinknamePull() => CheckTarget("RuntimeLinknamePull");

    [TestMethod]
    public void CheckRuntimeMetricsMemory() => CheckTarget("RuntimeMetricsMemory");

    [TestMethod]
    public void CheckSealedInterfaceHiddenField() => CheckTarget("SealedInterfaceHiddenField");

    [TestMethod]
    public void CheckSealedInterfaceBesideOwnMethod() => CheckTarget("SealedInterfaceBesideOwnMethod");

    [TestMethod]
    public void CheckSealedMarkerGenericPointer() => CheckTarget("SealedMarkerGenericPointer");

    [TestMethod]
    public void CheckSealedRivalSignature() => CheckTarget("SealedRivalSignature");

    [TestMethod]
    public void CheckSelfConstraintCrossPackage() => CheckTarget("SelfConstraintCrossPackage");

    [TestMethod]
    public void CheckSelfConstraintStorage() => CheckTarget("SelfConstraintStorage");

    [TestMethod]
    public void CheckSelfConstraintValues() => CheckTarget("SelfConstraintValues");

    [TestMethod]
    public void CheckSignalDeliveryByNumber() => CheckTarget("SignalDeliveryByNumber");

    [TestMethod]
    public void CheckSignedBigConstants() => CheckTarget("SignedBigConstants");

    [TestMethod]
    public void CheckSliceIntoTypeParameter() => CheckTarget("SliceIntoTypeParameter");

    [TestMethod]
    public void CheckSStringElision() => CheckTarget("SStringElision");

    [TestMethod]
    public void CheckSStringTwinPilot() => CheckTarget("SStringTwinPilot");

    [TestMethod]
    public void CheckSameNameDeepGen() => CheckTarget("SameNameDeepGen");

    [TestMethod]
    public void CheckSameNameDeepInterfaceEmbed() => CheckTarget("SameNameDeepInterfaceEmbed");

    [TestMethod]
    public void CheckSameNameImportAlias() => CheckTarget("SameNameImportAlias");

    [TestMethod]
    public void CheckSameNameInterfaceEmbed() => CheckTarget("SameNameInterfaceEmbed");

    [TestMethod]
    public void CheckSameNameOs() => CheckTarget("SameNameOs");

    [TestMethod]
    public void CheckSameNamePackagePromotion() => CheckTarget("SameNamePackagePromotion");

    [TestMethod]
    public void CheckSameNamedPackageAliases() => CheckTarget("SameNamedPackageAliases");

    [TestMethod]
    public void CheckSameNameWrapperHiddenMethod() => CheckTarget("SameNameWrapperHiddenMethod");

    [TestMethod]
    public void CheckSamePackageImplementNoWitness() => CheckTarget("SamePackageImplementNoWitness");

    [TestMethod]
    public void CheckSameUnderlyingNamedConv() => CheckTarget("SameUnderlyingNamedConv");

    [TestMethod]
    public void CheckScmRightsSeam() => CheckTarget("ScmRightsSeam");

    [TestMethod]
    public void CheckSealedInterfaceForeignValue() => CheckTarget("SealedInterfaceForeignValue");

    [TestMethod]
    public void CheckSealedInterfaceThroughEmbed() => CheckTarget("SealedInterfaceThroughEmbed");

    [TestMethod]
    public void CheckSelectEscapeBinding() => CheckTarget("SelectEscapeBinding");

    [TestMethod]
    public void CheckSelectOperandOnceEval() => CheckTarget("SelectOperandOnceEval");

    [TestMethod]
    public void CheckSelectOperandSourceOrder() => CheckTarget("SelectOperandSourceOrder");

    [TestMethod]
    public void CheckSelectRandomFairness() => CheckTarget("SelectRandomFairness");

    [TestMethod]
    public void CheckSelectRecvBodyRedeclare() => CheckTarget("SelectRecvBodyRedeclare");

    [TestMethod]
    public void CheckSelectRecvCommShadowRename() => CheckTarget("SelectRecvCommShadowRename");

    [TestMethod]
    public void CheckSelectRecvConvertedTarget() => CheckTarget("SelectRecvConvertedTarget");

    [TestMethod]
    public void CheckSelectRecvMapElement() => CheckTarget("SelectRecvMapElement");

    [TestMethod]
    public void CheckSelectSendDefault() => CheckTarget("SelectSendDefault");

    [TestMethod]
    public void CheckSelectSendRecvMix() => CheckTarget("SelectSendRecvMix");

    [TestMethod]
    public void CheckSelectSendTupleSpread() => CheckTarget("SelectSendTupleSpread");

    [TestMethod]
    public void CheckSelectSingleFire() => CheckTarget("SelectSingleFire");

    [TestMethod]
    public void CheckSelfContainingMapHolder() => CheckTarget("SelfContainingMapHolder");

    [TestMethod]
    public void CheckSelfRefGenerics() => CheckTarget("SelfRefGenerics");

    [TestMethod]
    public void CheckSendtoSeam() => CheckTarget("SendtoSeam");

    [TestMethod]
    public void CheckSetFinalizerBridge() => CheckTarget("SetFinalizerBridge");

    [TestMethod]
    public void CheckSetegidBroadcastSeam() => CheckTarget("SetegidBroadcastSeam");

    [TestMethod]
    public void CheckShadowInitializerAssign() => CheckTarget("ShadowInitializerAssign");

    [TestMethod]
    public void CheckShadowLocalOverRecvName() => CheckTarget("ShadowLocalOverRecvName");

    [TestMethod]
    public void CheckShadowRangeVarOverRecvName() => CheckTarget("ShadowRangeVarOverRecvName");

    [TestMethod]
    public void CheckShadowedAssignTargetShapes() => CheckTarget("ShadowedAssignTargetShapes");

    [TestMethod]
    public void CheckShadowedCompoundAssign() => CheckTarget("ShadowedCompoundAssign");

    [TestMethod]
    public void CheckShadowedHeapBoxReceiver() => CheckTarget("ShadowedHeapBoxReceiver");

    [TestMethod]
    public void CheckShadowedImportConstUser() => CheckTarget("ShadowedImportConstUser");

    [TestMethod]
    public void CheckShadowedInterfaceEmbed() => CheckTarget("ShadowedInterfaceEmbed");

    [TestMethod]
    public void CheckShadowedPointerParam() => CheckTarget("ShadowedPointerParam");

    [TestMethod]
    public void CheckShadowedSliceTargetAssign() => CheckTarget("ShadowedSliceTargetAssign");

    [TestMethod]
    public void CheckShadowedStdlibImportAlias() => CheckTarget("ShadowedStdlibImportAlias");

    [TestMethod]
    public void CheckShadowedVarMethodCallLHS() => CheckTarget("ShadowedVarMethodCallLHS");

    [TestMethod]
    public void CheckShapeWitnessForeignElement() => CheckTarget("ShapeWitnessForeignElement");

    [TestMethod]
    public void CheckShapeWitnessSamePackage() => CheckTarget("ShapeWitnessSamePackage");

    [TestMethod]
    public void CheckSharedEmbeddedInterfaceMember() => CheckTarget("SharedEmbeddedInterfaceMember");

    [TestMethod]
    public void CheckShellCacheMutation() => CheckTarget("ShellCacheMutation");

    [TestMethod]
    public void CheckShellCacheNilFunc() => CheckTarget("ShellCacheNilFunc");

    [TestMethod]
    public void CheckShellCacheReassertEquality() => CheckTarget("ShellCacheReassertEquality");

    [TestMethod]
    public void CheckShellForwardArity() => CheckTarget("ShellForwardArity");

    [TestMethod]
    public void CheckShiftBoundedCountWidth() => CheckTarget("ShiftBoundedCountWidth");

    [TestMethod]
    public void CheckShiftNegativeWideConst() => CheckTarget("ShiftNegativeWideConst");

    [TestMethod]
    public void CheckShiftPrecedenceUnsigned() => CheckTarget("ShiftPrecedenceUnsigned");

    [TestMethod]
    public void CheckShortCircuitReceiverCopy() => CheckTarget("ShortCircuitReceiverCopy");

    [TestMethod]
    public void CheckSiblingPackageNames() => CheckTarget("SiblingPackageNames");

    [TestMethod]
    public void CheckSiblingTestAddressedGlobal() => CheckTarget("SiblingTestAddressedGlobal");

    [TestMethod]
    public void CheckSignalPrimitives() => CheckTarget("SignalPrimitives");

    [TestMethod]
    public void CheckSlice3IndexWideBound() => CheckTarget("Slice3IndexWideBound");

    [TestMethod]
    public void CheckSliceAliasing() => CheckTarget("SliceAliasing");

    [TestMethod]
    public void CheckSliceArrayAddrDims() => CheckTarget("SliceArrayAddrDims");

    [TestMethod]
    public void CheckSliceArrayElementCopies() => CheckTarget("SliceArrayElementCopies");

    [TestMethod]
    public void CheckSliceBoundsEscapeRoutes() => CheckTarget("SliceBoundsEscapeRoutes");

    [TestMethod]
    public void CheckSliceBoundsRecover() => CheckTarget("SliceBoundsRecover");

    [TestMethod]
    public void CheckSliceElementArrayAddress() => CheckTarget("SliceElementArrayAddress");

    [TestMethod]
    public void CheckSliceElementFieldAddress() => CheckTarget("SliceElementFieldAddress");

    [TestMethod]
    public void CheckSliceFieldElementAddress() => CheckTarget("SliceFieldElementAddress");

    [TestMethod]
    public void CheckSliceNilVsEmpty() => CheckTarget("SliceNilVsEmpty");

    [TestMethod]
    public void CheckSliceOfATypeWithoutAName() => CheckTarget("SliceOfATypeWithoutAName");

    [TestMethod]
    public void CheckSliceOfArrayTypeName() => CheckTarget("SliceOfArrayTypeName");

    [TestMethod]
    public void CheckSliceOfDefinedInterface() => CheckTarget("SliceOfDefinedInterface");

    [TestMethod]
    public void CheckSlicePointerIdentity() => CheckTarget("SlicePointerIdentity");

    [TestMethod]
    public void CheckSliceToArrayPointerAlias() => CheckTarget("SliceToArrayPointerAlias");

    [TestMethod]
    public void CheckSliceToNamedArray() => CheckTarget("SliceToNamedArray");

    [TestMethod]
    public void CheckSliceTypeParamConversion() => CheckTarget("SliceTypeParamConversion");

    [TestMethod]
    public void CheckSliceTypeParamNil() => CheckTarget("SliceTypeParamNil");

    [TestMethod]
    public void CheckSlicedArrayField() => CheckTarget("SlicedArrayField");

    [TestMethod]
    public void CheckSlicedLiteralStringSlots() => CheckTarget("SlicedLiteralStringSlots");

    [TestMethod]
    public void CheckSlicesOfPointersToGenerics() => CheckTarget("SlicesOfPointersToGenerics");

    [TestMethod]
    public void CheckSockaddrRoundTrip() => CheckTarget("SockaddrRoundTrip");

    [TestMethod]
    public void CheckSocketOptionLinknamePull() => CheckTarget("SocketOptionLinknamePull");

    [TestMethod]
    public void CheckSolitaire() => CheckTarget("Solitaire");

    [TestMethod]
    public void CheckSortArrayType() => CheckTarget("SortArrayType");

    [TestMethod]
    public void CheckSortMethodSelfCapture() => CheckTarget("SortMethodSelfCapture");

    [TestMethod]
    public void CheckSparseArrayIfaceElem() => CheckTarget("SparseArrayIfaceElem");

    [TestMethod]
    public void CheckSparseArrayNamedIntKey() => CheckTarget("SparseArrayNamedIntKey");

    [TestMethod]
    public void CheckSpreadCalleeOrder() => CheckTarget("SpreadCalleeOrder");

    [TestMethod]
    public void CheckSpreadOperator() => CheckTarget("SpreadOperator");

    [TestMethod]
    public void CheckStackAppendBackingStore() => CheckTarget("StackAppendBackingStore");

    [TestMethod]
    public void CheckStackPositionOffsets() => CheckTarget("StackPositionOffsets");

    [TestMethod]
    public void CheckStatLayoutTruth() => CheckTarget("StatLayoutTruth");

    [TestMethod]
    public void CheckStatementTableFuncNames() => CheckTarget("StatementTableFuncNames");

    [TestMethod]
    public void CheckStdLibInternalAbi() => CheckTarget("StdLibInternalAbi");

    [TestMethod]
    public void CheckStdoutCloseEofBarrier() => CheckTarget("StdoutCloseEofBarrier");

    [TestMethod]
    public void CheckStoredMethodValueFrames() => CheckTarget("StoredMethodValueFrames");

    [TestMethod]
    public void CheckStringByteSemantics() => CheckTarget("StringByteSemantics");

    [TestMethod]
    public void CheckStringByteUnionConstraint() => CheckTarget("StringByteUnionConstraint");

    [TestMethod]
    public void CheckStringConvNamedInt() => CheckTarget("StringConvNamedInt");

    [TestMethod]
    public void CheckStringConvPostfix() => CheckTarget("StringConvPostfix");

    [TestMethod]
    public void CheckStringDataIdentity() => CheckTarget("StringDataIdentity");

    [TestMethod]
    public void CheckStringLenUtf8Bytes() => CheckTarget("StringLenUtf8Bytes");

    [TestMethod]
    public void CheckStringLiteralHoisting() => CheckTarget("StringLiteralHoisting");

    [TestMethod]
    public void CheckStringLiteralIndexLoop() => CheckTarget("StringLiteralIndexLoop");

    [TestMethod]
    public void CheckStringLiteralSliceConversion() => CheckTarget("StringLiteralSliceConversion");

    [TestMethod]
    public void CheckStringOfInteger() => CheckTarget("StringOfInteger");

    [TestMethod]
    public void CheckStringPassByValue() => CheckTarget("StringPassByValue");

    [TestMethod]
    public void CheckStringSliceAndUnsignedConst() => CheckTarget("StringSliceAndUnsignedConst");

    [TestMethod]
    public void CheckStringZeroValueConcat() => CheckTarget("StringZeroValueConcat");

    [TestMethod]
    public void CheckStructArrayFieldValueCopy() => CheckTarget("StructArrayFieldValueCopy");

    [TestMethod]
    public void CheckStructConversionCopy() => CheckTarget("StructConversionCopy");

    [TestMethod]
    public void CheckStructFieldNamedOther() => CheckTarget("StructFieldNamedOther");

    [TestMethod]
    public void CheckStructFromFirstElement() => CheckTarget("StructFromFirstElement");

    [TestMethod]
    public void CheckStructLoadCycleFieldTwins() => CheckTarget("StructLoadCycleFieldTwins");

    [TestMethod]
    public void CheckStructLoadCycleGeneric() => CheckTarget("StructLoadCycleGeneric");

    [TestMethod]
    public void CheckStructPointerPromotionWithInterface() => CheckTarget("StructPointerPromotionWithInterface");

    [TestMethod]
    public void CheckStructPromotion() => CheckTarget("StructPromotion");

    [TestMethod]
    public void CheckStructPromotionWithInterface() => CheckTarget("StructPromotionWithInterface");

    [TestMethod]
    public void CheckStructTypeParameterForms() => CheckTarget("StructTypeParameterForms");

    [TestMethod]
    public void CheckStructTypeSetConstraint() => CheckTarget("StructTypeSetConstraint");

    [TestMethod]
    public void CheckStructTypeParamConversion() => CheckTarget("StructTypeParamConversion");

    [TestMethod]
    public void CheckStructViewOfDefinedStruct() => CheckTarget("StructViewOfDefinedStruct");

    [TestMethod]
    public void CheckStructWithDelegate() => CheckTarget("StructWithDelegate");

    [TestMethod]
    public void CheckStructWrapperValueField() => CheckTarget("StructWrapperValueField");

    [TestMethod]
    public void CheckStructuralAssertFailSoftMiss() => CheckTarget("StructuralAssertFailSoftMiss");

    [TestMethod]
    public void CheckSubpackageFuncTypeParam() => CheckTarget("SubpackageFuncTypeParam");

    [TestMethod]
    public void CheckSwitchBreakBeforeFallthrough() => CheckTarget("SwitchBreakBeforeFallthrough");

    [TestMethod]
    public void CheckSwitchBreakContinueWrapper() => CheckTarget("SwitchBreakContinueWrapper");

    [TestMethod]
    public void CheckSwitchBreakInCase() => CheckTarget("SwitchBreakInCase");

    [TestMethod]
    public void CheckSwitchDefaultOrder() => CheckTarget("SwitchDefaultOrder");

    [TestMethod]
    public void CheckSwitchFallthroughDefault() => CheckTarget("SwitchFallthroughDefault");

    [TestMethod]
    public void CheckSwitchFallthroughDefaultReturn() => CheckTarget("SwitchFallthroughDefaultReturn");

    [TestMethod]
    public void CheckSwitchLabelBeyondCSharpConstant() => CheckTarget("SwitchLabelBeyondCSharpConstant");

    [TestMethod]
    public void CheckSwitchLabelComparison() => CheckTarget("SwitchLabelComparison");

    [TestMethod]
    public void CheckSwitchLabelOperatorPrecedence() => CheckTarget("SwitchLabelOperatorPrecedence");

    [TestMethod]
    public void CheckSwitchLabelSideEffectOrder() => CheckTarget("SwitchLabelSideEffectOrder");

    [TestMethod]
    public void CheckSwitchNonConstCaseLabel() => CheckTarget("SwitchNonConstCaseLabel");

    [TestMethod]
    public void CheckSwitchPointerSentinelCase() => CheckTarget("SwitchPointerSentinelCase");

    [TestMethod]
    public void CheckSwitchStringLabels() => CheckTarget("SwitchStringLabels");

    [TestMethod]
    public void CheckSwitchStringLiteralTag() => CheckTarget("SwitchStringLiteralTag");

    [TestMethod]
    public void CheckSyncMapNewestKey() => CheckTarget("SyncMapNewestKey");

    [TestMethod]
    public void CheckSyncTimerChannel() => CheckTarget("SyncTimerChannel");

    [TestMethod]
    public void CheckSynthesizedDelegateChildPkg() => CheckTarget("SynthesizedDelegateChildPkg");

    [TestMethod]
    public void CheckSynthesizedDelegateCrossPkg() => CheckTarget("SynthesizedDelegateCrossPkg");

    [TestMethod]
    public void CheckSyscallKeystonePulls() => CheckTarget("SyscallKeystonePulls");

    [TestMethod]
    public void CheckSyncTypeFields() => CheckTarget("SyncTypeFields");

    [TestMethod]
    public void CheckSystemCertVerify() => CheckTarget("SystemCertVerify");

    [TestMethod]
    public void CheckSystemCollidingGenericName() => CheckTarget("SystemCollidingGenericName");

    [TestMethod]
    public void CheckSystemCollidingTypeName() => CheckTarget("SystemCollidingTypeName");

    [TestMethod]
    public void CheckSystemNumericsTypeNames() => CheckTarget("SystemNumericsTypeNames");

    [TestMethod]
    public void CheckSystemTypeNameShadows() => CheckTarget("SystemTypeNameShadows");

    [TestMethod]
    public void CheckTcpLoopbackRoundTrip() => CheckTarget("TcpLoopbackRoundTrip");

    [TestMethod]
    public void CheckTempNameFamilies() => CheckTarget("TempNameFamilies");

    [TestMethod]
    public void CheckTempNamedAfterIdentifier() => CheckTarget("TempNamedAfterIdentifier");

    [TestMethod]
    public void CheckTermMethodForeignType() => CheckTarget("TermMethodForeignType");

    [TestMethod]
    public void CheckTermMethodIndirectBinding() => CheckTarget("TermMethodIndirectBinding");

    [TestMethod]
    public void CheckTerminatingSwitchDefaultFallthrough() => CheckTarget("TerminatingSwitchDefaultFallthrough");

    [TestMethod]
    public void CheckTestingBenchmark() => CheckTarget("TestingBenchmark");

    [TestMethod]
    public void CheckTestingInProgram() => CheckTarget("TestingInProgram");

    [TestMethod]
    public void CheckTestingTBAssert() => CheckTarget("TestingTBAssert");

    [TestMethod]
    public void CheckTestingStructZeroLiteral() => CheckTarget("TestingStructZeroLiteral");

    [TestMethod]
    public void CheckTestingTBEmbed() => CheckTarget("TestingTBEmbed");

    [TestMethod]
    public void CheckThisRefReceiverTC0() => CheckTarget("ThisRefReceiverTC0");

    [TestMethod]
    public void CheckTlsClientSuiteOrder() => CheckTarget("TlsClientSuiteOrder");

    [TestMethod]
    public void CheckTokenOwnerUnderCollection() => CheckTarget("TokenOwnerUnderCollection");

    [TestMethod]
    public void CheckTraceUserAnnotations() => CheckTarget("TraceUserAnnotations");

    [TestMethod]
    public void CheckTransitiveAliasCapture() => CheckTarget("TransitiveAliasCapture");

    [TestMethod]
    public void CheckTransitiveAliasPreload() => CheckTarget("TransitiveAliasPreload");

    [TestMethod]
    public void CheckTransitiveImportNameCollision() => CheckTarget("TransitiveImportNameCollision");

    [TestMethod]
    public void CheckTupleDestructureEscapingLocal() => CheckTarget("TupleDestructureEscapingLocal");

    [TestMethod]
    public void CheckTupleEmptyLiteralNamedString() => CheckTarget("TupleEmptyLiteralNamedString");

    [TestMethod]
    public void CheckTupleMixedDeclareReassign() => CheckTarget("TupleMixedDeclareReassign");

    [TestMethod]
    public void CheckTupleSpreadIntoCall() => CheckTarget("TupleSpreadIntoCall");

    [TestMethod]
    public void CheckTupleTargetOrder() => CheckTarget("TupleTargetOrder");

    [TestMethod]
    public void CheckTwinMapElemStore() => CheckTarget("TwinMapElemStore");

    [TestMethod]
    public void CheckTwoConstraintsOfOneName() => CheckTarget("TwoConstraintsOfOneName");

    [TestMethod]
    public void CheckTwoLevelDefinedStruct() => CheckTarget("TwoLevelDefinedStruct");

    [TestMethod]
    public void CheckTwoLevelPointerEmbedBoxPromotion() => CheckTarget("TwoLevelPointerEmbedBoxPromotion");

    [TestMethod]
    public void CheckTypeArgumentImportPath() => CheckTarget("TypeArgumentImportPath");

    [TestMethod]
    public void CheckTypeAssert() => CheckTarget("TypeAssert");

    [TestMethod]
    public void CheckTypeAssertionPanic() => CheckTarget("TypeAssertionPanic");

    [TestMethod]
    public void CheckTypeAssertionSource() => CheckTarget("TypeAssertionSource");

    [TestMethod]
    public void CheckTypeConversion() => CheckTarget("TypeConversion");

    [TestMethod]
    public void CheckTypeConversionInterfaceParam() => CheckTarget("TypeConversionInterfaceParam");

    [TestMethod]
    public void CheckTypeInference() => CheckTarget("TypeInference");

    [TestMethod]
    public void CheckTypeNamedAsWrapperMember() => CheckTarget("TypeNamedAsWrapperMember");

    [TestMethod]
    public void CheckTypeNamedSystem() => CheckTarget("TypeNamedSystem");

    [TestMethod]
    public void CheckTypeParamArrayLengths() => CheckTarget("TypeParamArrayLengths");

    [TestMethod]
    public void CheckTypeParamArrayConstraint() => CheckTarget("TypeParamArrayConstraint");

    [TestMethod]
    public void CheckTypeParamArrayLit() => CheckTarget("TypeParamArrayLit");

    [TestMethod]
    public void CheckTypeParamArraySlice() => CheckTarget("TypeParamArraySlice");

    [TestMethod]
    public void CheckTypeParamCaseLabel() => CheckTarget("TypeParamCaseLabel");

    [TestMethod]
    public void CheckTypeParamCompositeLit() => CheckTarget("TypeParamCompositeLit");

    [TestMethod]
    public void CheckTypeParamCoreAssign() => CheckTarget("TypeParamCoreAssign");

    [TestMethod]
    public void CheckTypeParamKeywordNames() => CheckTarget("TypeParamKeywordNames");

    [TestMethod]
    public void CheckTypeParamLocalElement() => CheckTarget("TypeParamLocalElement");

    [TestMethod]
    public void CheckTypeParamFloatConversion() => CheckTarget("TypeParamFloatConversion");

    [TestMethod]
    public void CheckTypeParamFuncArgNoBox() => CheckTarget("TypeParamFuncArgNoBox");

    [TestMethod]
    public void CheckTypeParamInterfaceConversion() => CheckTarget("TypeParamInterfaceConversion");

    [TestMethod]
    public void CheckTypeParamLocalShadow() => CheckTarget("TypeParamLocalShadow");

    [TestMethod]
    public void CheckTypeParamMapChanConversion() => CheckTarget("TypeParamMapChanConversion");

    [TestMethod]
    public void CheckTypeParamMethodExpression() => CheckTarget("TypeParamMethodExpression");

    [TestMethod]
    public void CheckTypeParamNilKinds() => CheckTarget("TypeParamNilKinds");

    [TestMethod]
    public void CheckTypeParamNumericConversion() => CheckTarget("TypeParamNumericConversion");

    [TestMethod]
    public void CheckTypeParamPointerCoreConv() => CheckTarget("TypeParamPointerCoreConv");

    [TestMethod]
    public void CheckTypeParamPointerCoreNil() => CheckTarget("TypeParamPointerCoreNil");

    [TestMethod]
    public void CheckTypeParamSliceAppend() => CheckTarget("TypeParamSliceAppend");

    [TestMethod]
    public void CheckTypeParamSliceElementAddress() => CheckTarget("TypeParamSliceElementAddress");

    [TestMethod]
    public void CheckTypeParamTypedNil() => CheckTarget("TypeParamTypedNil");

    [TestMethod]
    public void CheckTypeParamUntypedConst() => CheckTarget("TypeParamUntypedConst");

    [TestMethod]
    public void CheckTypeParamWideIndex() => CheckTarget("TypeParamWideIndex");

    [TestMethod]
    public void CheckTypeParamValueTests() => CheckTarget("TypeParamValueTests");

    [TestMethod]
    public void CheckTypeSwitch() => CheckTarget("TypeSwitch");

    [TestMethod]
    public void CheckTypeSwitchArrayLength() => CheckTarget("TypeSwitchArrayLength");

    [TestMethod]
    public void CheckTypeSwitchBindingAddress() => CheckTarget("TypeSwitchBindingAddress");

    [TestMethod]
    public void CheckTypeSwitchCollapsedFuncCase() => CheckTarget("TypeSwitchCollapsedFuncCase");

    [TestMethod]
    public void CheckTypeSwitchEmptyDefault() => CheckTarget("TypeSwitchEmptyDefault");

    [TestMethod]
    public void CheckTypeSwitchGuardLaterRedeclare() => CheckTarget("TypeSwitchGuardLaterRedeclare");

    [TestMethod]
    public void CheckTypeSwitchGuardShadow() => CheckTarget("TypeSwitchGuardShadow");

    [TestMethod]
    public void CheckTypeSwitchHeldValues() => CheckTarget("TypeSwitchHeldValues");

    [TestMethod]
    public void CheckTypeSwitchImpureTag() => CheckTarget("TypeSwitchImpureTag");

    [TestMethod]
    public void CheckTypeSwitchInterfaceAliasCase() => CheckTarget("TypeSwitchInterfaceAliasCase");

    [TestMethod]
    public void CheckTypeSwitchIntWidthCases() => CheckTarget("TypeSwitchIntWidthCases");

    [TestMethod]
    public void CheckTypeSwitchMultiCase() => CheckTarget("TypeSwitchMultiCase");

    [TestMethod]
    public void CheckTypeSwitchNamedInterfaceCase() => CheckTarget("TypeSwitchNamedInterfaceCase");

    [TestMethod]
    public void CheckTypeSwitchNilArm() => CheckTarget("TypeSwitchNilArm");

    [TestMethod]
    public void CheckTypeSwitchNilPointer() => CheckTarget("TypeSwitchNilPointer");

    [TestMethod]
    public void CheckTypeSwitchPointerAdapter() => CheckTarget("TypeSwitchPointerAdapter");

    [TestMethod]
    public void CheckTypeSwitchTagShadowRename() => CheckTarget("TypeSwitchTagShadowRename");

    [TestMethod]
    public void CheckTypedErrorAssertThroughAdapter() => CheckTarget("TypedErrorAssertThroughAdapter");

    [TestMethod]
    public void CheckTypedNilFuncBoundaries() => CheckTarget("TypedNilFuncBoundaries");

    [TestMethod]
    public void CheckTypedNilFuncMethodSet() => CheckTarget("TypedNilFuncMethodSet");

    [TestMethod]
    public void CheckTypedNilInterface() => CheckTarget("TypedNilInterface");

    [TestMethod]
    public void CheckTypedNilPtrArrayDims() => CheckTarget("TypedNilPtrArrayDims");

    [TestMethod]
    public void CheckTypedNilPtrArrayPositions() => CheckTarget("TypedNilPtrArrayPositions");

    [TestMethod]
    public void CheckTypedPointerCastDeref() => CheckTarget("TypedPointerCastDeref");

    [TestMethod]
    public void CheckTypedSliceHeaders() => CheckTarget("TypedSliceHeaders");

    [TestMethod]
    public void CheckTypesOfGenericCode() => CheckTarget("TypesOfGenericCode");

    [TestMethod]
    public void CheckUdpLoopbackRoundTrip() => CheckTarget("UdpLoopbackRoundTrip");

    [TestMethod]
    public void CheckUdpWriteMsgAddrPort() => CheckTarget("UdpWriteMsgAddrPort");

    [TestMethod]
    public void CheckUint8SliceLiteralConversion() => CheckTarget("Uint8SliceLiteralConversion");

    [TestMethod]
    public void CheckUintptrAliasAndNot() => CheckTarget("UintptrAliasAndNot");

    [TestMethod]
    public void CheckUintptrEscapesArguments() => CheckTarget("UintptrEscapesArguments");

    [TestMethod]
    public void CheckUintptrUnsafePointerIdiom() => CheckTarget("UintptrUnsafePointerIdiom");

    [TestMethod]
    public void CheckUnaryPlusKeepsType() => CheckTarget("UnaryPlusKeepsType");

    [TestMethod]
    public void CheckUnarySignStack() => CheckTarget("UnarySignStack");

    [TestMethod]
    public void CheckUncomparableEquality() => CheckTarget("UncomparableEquality");

    [TestMethod]
    public void CheckUnexportedAnonAliasField() => CheckTarget("UnexportedAnonAliasField");

    [TestMethod]
    public void CheckUnexportedEmbeddedMarker() => CheckTarget("UnexportedEmbeddedMarker");

    [TestMethod]
    public void CheckUnexportedIfaceDynamicAssert() => CheckTarget("UnexportedIfaceDynamicAssert");

    [TestMethod]
    public void CheckUnexportedNameIdentity() => CheckTarget("UnexportedNameIdentity");

    [TestMethod]
    public void CheckUnicodeConsoleOutput() => CheckTarget("UnicodeConsoleOutput");

    [TestMethod]
    public void CheckUnionBoolConstraint() => CheckTarget("UnionBoolConstraint");

    [TestMethod]
    public void CheckUnionElementArrayDoor() => CheckTarget("UnionElementArrayDoor");

    [TestMethod]
    public void CheckUnionMethodConstraint() => CheckTarget("UnionMethodConstraint");

    [TestMethod]
    public void CheckUniqueMakeHashes() => CheckTarget("UniqueMakeHashes");

    [TestMethod]
    public void CheckUnixAbstractAddrName() => CheckTarget("UnixAbstractAddrName");

    [TestMethod]
    public void CheckUnixChildAttributes() => CheckTarget("UnixChildAttributes");

    [TestMethod]
    public void CheckUnixSignalState() => CheckTarget("UnixSignalState");

    [TestMethod]
    public void CheckUnnamedArrayTypeArgDescriptor() => CheckTarget("UnnamedArrayTypeArgDescriptor");

    [TestMethod]
    public void CheckUnnamedConstraintParameter() => CheckTarget("UnnamedConstraintParameter");

    [TestMethod]
    public void CheckUnnamedMapNilConversion() => CheckTarget("UnnamedMapNilConversion");

    [TestMethod]
    public void CheckUnnamedParams() => CheckTarget("UnnamedParams");

    [TestMethod]
    public void CheckUnnamedTypesInTypes() => CheckTarget("UnnamedTypesInTypes");

    [TestMethod]
    public void CheckUnnamedStructTargets() => CheckTarget("UnnamedStructTargets");

    [TestMethod]
    public void CheckUnneededConstraintFuncResult() => CheckTarget("UnneededConstraintFuncResult");

    [TestMethod]
    public void CheckUnrelatedInstantiationsLoad() => CheckTarget("UnrelatedInstantiationsLoad");

    [TestMethod]
    public void CheckUnsafeBuiltinIntegerLen() => CheckTarget("UnsafeBuiltinIntegerLen");

    [TestMethod]
    public void CheckUnsafeHeaderViewFamily() => CheckTarget("UnsafeHeaderViewFamily");

    [TestMethod]
    public void CheckUnsafeHeaderViewRefusals() => CheckTarget("UnsafeHeaderViewRefusals");

    [TestMethod]
    public void CheckUnsafeInteriorReach() => CheckTarget("UnsafeInteriorReach");

    [TestMethod]
    public void CheckUnsafeOperations() => CheckTarget("UnsafeOperations");

    [TestMethod]
    public void CheckUnsafePointerArgPassing() => CheckTarget("UnsafePointerArgPassing");

    [TestMethod]
    public void CheckUnsafePointerCallResultLifetime() => CheckTarget("UnsafePointerCallResultLifetime");

    [TestMethod]
    public void CheckUnsafePointerCastStore() => CheckTarget("UnsafePointerCastStore");

    [TestMethod]
    public void CheckUnsafePointerFieldSyscall() => CheckTarget("UnsafePointerFieldSyscall");

    [TestMethod]
    public void CheckUnsafePointerInferredNoImport() => CheckTarget("UnsafePointerInferredNoImport");

    [TestMethod]
    public void CheckUnsafePointerKeptSlot() => CheckTarget("UnsafePointerKeptSlot");

    [TestMethod]
    public void CheckUnsafePointerKeywordParam() => CheckTarget("UnsafePointerKeywordParam");

    [TestMethod]
    public void CheckUnsafePointerParamAssign() => CheckTarget("UnsafePointerParamAssign");

    [TestMethod]
    public void CheckUnsafePointerParamPin() => CheckTarget("UnsafePointerParamPin");

    [TestMethod]
    public void CheckUnsafePointerPrint() => CheckTarget("UnsafePointerPrint");

    [TestMethod]
    public void CheckUnsafePointerReceiverCopy() => CheckTarget("UnsafePointerReceiverCopy");

    [TestMethod]
    public void CheckUnsafePointerReceiverOutlives() => CheckTarget("UnsafePointerReceiverOutlives");

    [TestMethod]
    public void CheckUnsafePointerReinterpret() => CheckTarget("UnsafePointerReinterpret");

    [TestMethod]
    public void CheckUnsafePointerSlotWrite() => CheckTarget("UnsafePointerSlotWrite");

    [TestMethod]
    public void CheckUnsafePointerToFirstFieldDefinition() => CheckTarget("UnsafePointerToFirstFieldDefinition");

    [TestMethod]
    public void CheckUnsafePointerTypeAlias() => CheckTarget("UnsafePointerTypeAlias");

    [TestMethod]
    public void CheckUnsafePointerWordNilSlot() => CheckTarget("UnsafePointerWordNilSlot");

    [TestMethod]
    public void CheckUnsafePointerWordRead() => CheckTarget("UnsafePointerWordRead");

    [TestMethod]
    public void CheckRoundedPointer() => CheckTarget("RoundedPointer");

    [TestMethod]
    public void CheckSameNamedImportAlias() => CheckTarget("SameNamedImportAlias");

    [TestMethod]
    public void CheckSelfArgumentConstraint() => CheckTarget("SelfArgumentConstraint");

    [TestMethod]
    public void CheckSelfConstrainedInterfaceValue() => CheckTarget("SelfConstrainedInterfaceValue");

    [TestMethod]
    public void CheckTypeLiteralConstraint() => CheckTarget("TypeLiteralConstraint");

    [TestMethod]
    public void CheckTypeNamedAsPackage() => CheckTarget("TypeNamedAsPackage");

    [TestMethod]
    public void CheckTypeParamSliceOrArray() => CheckTarget("TypeParamSliceOrArray");

    [TestMethod]
    public void CheckUnnamedInterfaceOperand() => CheckTarget("UnnamedInterfaceOperand");

    [TestMethod]
    public void CheckUnsafeSliceArrayPointer() => CheckTarget("UnsafeSliceArrayPointer");

    [TestMethod]
    public void CheckUnsafeSliceDataAliasing() => CheckTarget("UnsafeSliceDataAliasing");

    [TestMethod]
    public void CheckUnsafeSliceElementView() => CheckTarget("UnsafeSliceElementView");

    [TestMethod]
    public void CheckUnsafeSliceOfArrays() => CheckTarget("UnsafeSliceOfArrays");

    [TestMethod]
    public void CheckUnsafeSliceOfOtherSize() => CheckTarget("UnsafeSliceOfOtherSize");

    [TestMethod]
    public void CheckUnsafeStringEmpty() => CheckTarget("UnsafeStringEmpty");

    [TestMethod]
    public void CheckUnsafeWordHeaders() => CheckTarget("UnsafeWordHeaders");

    [TestMethod]
    public void CheckUnsignedIndexPastIntRange() => CheckTarget("UnsignedIndexPastIntRange");

    [TestMethod]
    public void CheckUnsignedNamedNumeric() => CheckTarget("UnsignedNamedNumeric");

    [TestMethod]
    public void CheckUnsignedSliceBounds() => CheckTarget("UnsignedSliceBounds");

    [TestMethod]
    public void CheckUntypedConstAppendAny() => CheckTarget("UntypedConstAppendAny");

    [TestMethod]
    public void CheckUntypedConstArithmetic() => CheckTarget("UntypedConstArithmetic");

    [TestMethod]
    public void CheckUntypedConstBesideNil() => CheckTarget("UntypedConstBesideNil");

    [TestMethod]
    public void CheckUntypedConstDefine() => CheckTarget("UntypedConstDefine");

    [TestMethod]
    public void CheckUntypedConstFloatContext() => CheckTarget("UntypedConstFloatContext");

    [TestMethod]
    public void CheckUntypedConstNamedFloat() => CheckTarget("UntypedConstNamedFloat");

    [TestMethod]
    public void CheckUntypedConstTypeArg() => CheckTarget("UntypedConstTypeArg");

    [TestMethod]
    public void CheckUntypedConstUnsignedContext() => CheckTarget("UntypedConstUnsignedContext");

    [TestMethod]
    public void CheckUntypedConstWideMask() => CheckTarget("UntypedConstWideMask");

    [TestMethod]
    public void CheckUntypedFloatConstExpr() => CheckTarget("UntypedFloatConstExpr");

    [TestMethod]
    public void CheckUntypedFloatDefault() => CheckTarget("UntypedFloatDefault");

    [TestMethod]
    public void CheckUntypedFloatTypedCompare() => CheckTarget("UntypedFloatTypedCompare");

    [TestMethod]
    public void CheckUntypedIntExactConstArithmetic() => CheckTarget("UntypedIntExactConstArithmetic");

    [TestMethod]
    public void CheckUntypedIntFloatContexts() => CheckTarget("UntypedIntFloatContexts");

    [TestMethod]
    public void CheckUntypedIntFloatLiteralFold() => CheckTarget("UntypedIntFloatLiteralFold");

    [TestMethod]
    public void CheckUntypedIntInterfaceBox() => CheckTarget("UntypedIntInterfaceBox");

    [TestMethod]
    public void CheckUntypedIntUnsignedArithmetic() => CheckTarget("UntypedIntUnsignedArithmetic");

    [TestMethod]
    public void CheckUntypedIntWideShift() => CheckTarget("UntypedIntWideShift");

    [TestMethod]
    public void CheckUntypedNestedSliceComposite() => CheckTarget("UntypedNestedSliceComposite");

    [TestMethod]
    public void CheckUnwitnessedPointerMethodNearMiss() => CheckTarget("UnwitnessedPointerMethodNearMiss");

    [TestMethod]
    public void CheckUsingAliasMapTarget() => CheckTarget("UsingAliasMapTarget");

    [TestMethod]
    public void CheckUsingStaticNamespaceAlias() => CheckTarget("UsingStaticNamespaceAlias");

    [TestMethod]
    public void CheckValueAdapterClosedGeneric() => CheckTarget("ValueAdapterClosedGeneric");

    [TestMethod]
    public void CheckValueAdapterDynamicType() => CheckTarget("ValueAdapterDynamicType");

    [TestMethod]
    public void CheckValueAdapterIfaceNameCollision() => CheckTarget("ValueAdapterIfaceNameCollision");

    [TestMethod]
    public void CheckValueAdapterIfaceSourceGeneric() => CheckTarget("ValueAdapterIfaceSourceGeneric");

    [TestMethod]
    public void CheckValueAdapterNameCollision() => CheckTarget("ValueAdapterNameCollision");

    [TestMethod]
    public void CheckValueAndInterfaceEmbedUnion() => CheckTarget("ValueAndInterfaceEmbedUnion");

    [TestMethod]
    public void CheckValuePunBits() => CheckTarget("ValuePunBits");

    [TestMethod]
    public void CheckValueReceiverArgumentOrder() => CheckTarget("ValueReceiverArgumentOrder");

    [TestMethod]
    public void CheckValueReceiverPointerMethodCall() => CheckTarget("ValueReceiverPointerMethodCall");

    [TestMethod]
    public void CheckValueTypeMethodConstraint() => CheckTarget("ValueTypeMethodConstraint");

    [TestMethod]
    public void CheckVariadicPackageName() => CheckTarget("VariadicPackageName");

    [TestMethod]
    public void CheckVariadicPromotedInterface() => CheckTarget("VariadicPromotedInterface");

    [TestMethod]
    public void CheckVarInitAfterFuncScope() => CheckTarget("VarInitAfterFuncScope");

    [TestMethod]
    public void CheckVarInitAfterFuncSwitchTag() => CheckTarget("VarInitAfterFuncSwitchTag");

    [TestMethod]
    public void CheckVarInitLambdaAddressLift() => CheckTarget("VarInitLambdaAddressLift");

    [TestMethod]
    public void CheckVarNamedAsType() => CheckTarget("VarNamedAsType");

    [TestMethod]
    public void CheckVariableCapture() => CheckTarget("VariableCapture");

    [TestMethod]
    public void CheckVariadicBoxReceiver() => CheckTarget("VariadicBoxReceiver");

    [TestMethod]
    public void CheckVariadicClosureArgument() => CheckTarget("VariadicClosureArgument");

    [TestMethod]
    public void CheckVariadicClosureShadowParam() => CheckTarget("VariadicClosureShadowParam");

    [TestMethod]
    public void CheckVariadicClosureSpread() => CheckTarget("VariadicClosureSpread");

    [TestMethod]
    public void CheckVariadicConstraintProxy() => CheckTarget("VariadicConstraintProxy");

    [TestMethod]
    public void CheckVariadicFuncFields() => CheckTarget("VariadicFuncFields");

    [TestMethod]
    public void CheckVariadicFuncTypeAssert() => CheckTarget("VariadicFuncTypeAssert");

    [TestMethod]
    public void CheckVariadicFuncValues() => CheckTarget("VariadicFuncValues");

    [TestMethod]
    public void CheckVariadicInterfaceAssert() => CheckTarget("VariadicInterfaceAssert");

    [TestMethod]
    public void CheckVariadicLiftedElement() => CheckTarget("VariadicLiftedElement");

    [TestMethod]
    public void CheckVariadicNamedEmptyIface() => CheckTarget("VariadicNamedEmptyIface");

    [TestMethod]
    public void CheckVariadicNilSpread() => CheckTarget("VariadicNilSpread");

    [TestMethod]
    public void CheckVariadicPackPassThrough() => CheckTarget("VariadicPackPassThrough");

    [TestMethod]
    public void CheckVariadicParamAddress() => CheckTarget("VariadicParamAddress");

    [TestMethod]
    public void CheckVariadicPointerParam() => CheckTarget("VariadicPointerParam");

    [TestMethod]
    public void CheckVariadicPromotedForwarder() => CheckTarget("VariadicPromotedForwarder");

    [TestMethod]
    public void CheckVariadicSlotInterfaces() => CheckTarget("VariadicSlotInterfaces");

    [TestMethod]
    public void CheckVariadicSpreadHeapAlias() => CheckTarget("VariadicSpreadHeapAlias");

    [TestMethod]
    public void CheckVariadicSpreadShares() => CheckTarget("VariadicSpreadShares");

    [TestMethod]
    public void CheckVendoredPathModuleImport() => CheckTarget("VendoredPathModuleImport");

    [TestMethod]
    public void CheckVersionedImport() => CheckTarget("VersionedImport");

    [TestMethod]
    public void CheckVersionedImportSiblings() => CheckTarget("VersionedImportSiblings");

    [TestMethod]
    public void CheckWaitGroupReuse() => CheckTarget("WaitGroupReuse");

    [TestMethod]
    public void CheckWaitGroupValue() => CheckTarget("WaitGroupValue");

    [TestMethod]
    public void CheckWeakPointersOfConvertedPointers() => CheckTarget("WeakPointersOfConvertedPointers");

    [TestMethod]
    public void CheckWholeValueAndItsParts() => CheckTarget("WholeValueAndItsParts");

    [TestMethod]
    public void CheckWideConstMaskInt() => CheckTarget("WideConstMaskInt");

    [TestMethod]
    public void CheckWindowsCallbackInInit() => CheckTarget("WindowsCallbackInInit");

    [TestMethod]
    public void CheckWindowsIocpAsyncBufferLifetime() => CheckTarget("WindowsIocpAsyncBufferLifetime");

    [TestMethod]
    public void CheckWindowsIocpContainerOf() => CheckTarget("WindowsIocpContainerOf");

    [TestMethod]
    public void CheckWindowsIocpRearmUnderCancel() => CheckTarget("WindowsIocpRearmUnderCancel");

    [TestMethod]
    public void CheckWindowsIocpTwoOverlappeds() => CheckTarget("WindowsIocpTwoOverlappeds");

    [TestMethod]
    public void CheckWindowsNewCallback() => CheckTarget("WindowsNewCallback");

    [TestMethod]
    public void CheckWindowsProcCallBuffers() => CheckTarget("WindowsProcCallBuffers");

    [TestMethod]
    public void CheckWindowsForeignStructFields() => CheckTarget("WindowsForeignStructFields");

    [TestMethod]
    public void CheckWindowsPointerOutArgument() => CheckTarget("WindowsPointerOutArgument");

    [TestMethod]
    public void CheckWindowsSyscallFloatReturn() => CheckTarget("WindowsSyscallFloatReturn");

    [TestMethod]
    public void CheckWindowsSyscallKeepAliveOrder() => CheckTarget("WindowsSyscallKeepAliveOrder");

    [TestMethod]
    public void CheckWitnessAnyLiteral() => CheckTarget("WitnessAnyLiteral");

    [TestMethod]
    public void CheckWitnessConstraintForms() => CheckTarget("WitnessConstraintForms");

    [TestMethod]
    public void CheckWitnessCrossFamily() => CheckTarget("WitnessCrossFamily");

    [TestMethod]
    public void CheckWitnessDeclIntrinsic() => CheckTarget("WitnessDeclIntrinsic");

    [TestMethod]
    public void CheckWitnessDynCrossAssembly() => CheckTarget("WitnessDynCrossAssembly");

    [TestMethod]
    public void CheckWitnessEveryParameter() => CheckTarget("WitnessEveryParameter");

    [TestMethod]
    public void CheckWitnessForeignCarrierAlias() => CheckTarget("WitnessForeignCarrierAlias");

    [TestMethod]
    public void CheckWitnessForeignConstraintAppend() => CheckTarget("WitnessForeignConstraintAppend");

    [TestMethod]
    public void CheckWitnessFuncMapTypes() => CheckTarget("WitnessFuncMapTypes");

    [TestMethod]
    public void CheckWitnessForeignMethodHost() => CheckTarget("WitnessForeignMethodHost");

    [TestMethod]
    public void CheckWitnessForeignPointerHome() => CheckTarget("WitnessForeignPointerHome");

    [TestMethod]
    public void CheckWitnessFuncArgPosition() => CheckTarget("WitnessFuncArgPosition");

    [TestMethod]
    public void CheckWitnessGenericInterface() => CheckTarget("WitnessGenericInterface");

    [TestMethod]
    public void CheckWitnessKeptBody() => CheckTarget("WitnessKeptBody");

    [TestMethod]
    public void CheckWitnessMethodValue() => CheckTarget("WitnessMethodValue");

    [TestMethod]
    public void CheckWitnessNamedPointerMethod() => CheckTarget("WitnessNamedPointerMethod");

    [TestMethod]
    public void CheckWitnessOfAForeignEmbed() => CheckTarget("WitnessOfAForeignEmbed");

    [TestMethod]
    public void CheckWitnessOperatorClause() => CheckTarget("WitnessOperatorClause");

    [TestMethod]
    public void CheckWitnessRetainedSlice() => CheckTarget("WitnessRetainedSlice");

    [TestMethod]
    public void CheckWitnessTupleInterfaceSlot() => CheckTarget("WitnessTupleInterfaceSlot");

    [TestMethod]
    public void CheckWitnessTypeOwnConstraint() => CheckTarget("WitnessTypeOwnConstraint");

    [TestMethod]
    public void CheckWitnessedFuncTypeAdapter() => CheckTarget("WitnessedFuncTypeAdapter");

    [TestMethod]
    public void CheckWritevIovecSeam() => CheckTarget("WritevIovecSeam");

    [TestMethod]
    public void CheckWrittenCaptureParam() => CheckTarget("WrittenCaptureParam");

    [TestMethod]
    public void CheckWsaProtocolInfo() => CheckTarget("WsaProtocolInfo");

    [TestMethod]
    public void CheckWsaSendtoRoundTrip() => CheckTarget("WsaSendtoRoundTrip");

    [TestMethod]
    public void CheckX509SystemVerify() => CheckTarget("X509SystemVerify");

    [TestMethod]
    public void CheckXpkgPromotedMethodSet() => CheckTarget("XpkgPromotedMethodSet");

    [TestMethod]
    public void CheckZeroSizeEmbedOfOtherPackage() => CheckTarget("ZeroSizeEmbedOfOtherPackage");

    [TestMethod]
    public void CheckZeroSizeEmbedPtrMethods() => CheckTarget("ZeroSizeEmbedPtrMethods");

    [TestMethod]
    public void CheckZeroSizeFieldLayout() => CheckTarget("ZeroSizeFieldLayout");

    [TestMethod]
    public void CheckZeroValueArrayField() => CheckTarget("ZeroValueArrayField");

    [TestMethod]
    public void CheckZeroValueArrayNamedResult() => CheckTarget("ZeroValueArrayNamedResult");

    [TestMethod]
    public void CheckZeroValueNeedyStructPaths() => CheckTarget("ZeroValueNeedyStructPaths");

    [TestMethod]
    public void CheckZeroValueStructVar() => CheckTarget("ZeroValueStructVar");

    // </TestMethods>

    private void CheckTarget(string targetProject)
    {
        SkipIfPlatformExclusive(targetProject);

        string projPath = Path.GetFullPath($"{TestRootPath}{targetProject}");

        // Transpile project, if needed
        TranspileProject(targetProject);

        // Compile C# project, if needed
        CompileCSProject(targetProject);

        // An EXPECTED-OUTPUT project (converted under go2cs.options' -warn) has no Go oracle: Go runs to the end, while
        // the converted program must panic at its refused site. Compared with the recorded expectation instead.
        if (HasExpectedOutput(targetProject))
        {
            CheckExpectedOutput(projPath, targetProject);
            return;
        }

        // Compile Go project
        CompileGoProject(targetProject);

        // Set stop watch for performance measurement
        Stopwatch stopwatch = new();

        string csExe = GetCSExeFile(projPath, targetProject);
        Assert.IsTrue(File.Exists(csExe), $"Expected C# executable does not exist: {csExe}");

        StringBuilder csOutput = new();
        StringBuilder csError = new();

        stopwatch.Start();
        int csExitCode = Exec(csExe, null, Path.GetDirectoryName(projPath), csOutputHandler, RunExecTimeoutMs, csErrorHandler);
        stopwatch.Stop();

        TestContext?.WriteLine($"C# execution Time: {stopwatch.ElapsedMilliseconds:N0} ms");

        string goExe = GetGoExeFile(projPath, targetProject);
        Assert.IsTrue(File.Exists(goExe), $"Expected Go executable does not exist: {goExe}");

        // On the windows host fatal (GoHostFatal.cs) this is the run of a rebuild with a larger stack reserve.
        stopwatch.Restart();
        GoHostFatal.Run goRun = GoHostFatal.Reference(goExe, Path.Combine(projPath, "bin", TargetConfig, "GoRebuilt"), OperatingSystem.IsWindows(),
            exe => Capture(exe, null, Path.GetDirectoryName(projPath), RunExecTimeoutMs),
            arguments => Capture("go", arguments, projPath, DefaultExecTimeoutMs),
            out string? goNote);
        stopwatch.Stop();

        TestContext?.WriteLine($"Go execution Time: {stopwatch.ElapsedMilliseconds:N0} ms");

        if (goNote is not null)
            TestContext?.WriteLine($"The Go program hit the windows host fatal ({GoHostFatal.Issue}): {goNote}");

        // The Go binary is the oracle: exit codes must MATCH rather than both be zero, so a program
        // that legitimately crashes (e.g. an unrecovered panic exits 2, like Go) is validated
        // differentially instead of being rejected outright.
        Assert.AreEqual(goRun.ExitCode, csExitCode, $"Exit code mismatch: C# executable exited {csExitCode:N0}, Go executable exited {goRun.ExitCode:N0}");

        Assert.AreEqual(csOutput.ToString(), goRun.StdOut, "Output mismatch between C# and Go executables");

        // stderr is compared by FIRST LINE only: Go's panic report appends a machine-specific
        // goroutine stack trace, so a full comparison can never match. The first line carries the
        // deterministic report (e.g. "panic: goroutine boom") and is empty for clean runs.
        Assert.AreEqual(FirstLine(new StringBuilder(goRun.StdErr)), FirstLine(csError), "stderr first-line mismatch between C# and Go executables");

        return;

        void csOutputHandler(object sender, DataReceivedEventArgs e)
        {
            if (e.Data is not null)
                csOutput.AppendLine(e.Data);
        }

        void csErrorHandler(object sender, DataReceivedEventArgs e)
        {
            if (e.Data is not null)
                csError.AppendLine(e.Data);
        }
    }

    // One run with its two streams captured apart. A timeout throws, as every Exec does.
    private GoHostFatal.Run Capture(string application, string? arguments, string? workingDir, int timeoutMs)
    {
        StringBuilder output = new();
        StringBuilder error = new();

        int exitCode = Exec(application, arguments, workingDir,
            (_, e) => { if (e.Data is not null) output.AppendLine(e.Data); }, timeoutMs,
            (_, e) => { if (e.Data is not null) error.AppendLine(e.Data); });

        return new GoHostFatal.Run(exitCode, output.ToString(), error.ToString());
    }

    private static string FirstLine(StringBuilder buffer)
    {
        string text = buffer.ToString();
        int index = text.IndexOf('\n');

        return (index < 0 ? text : text[..index]).TrimEnd('\r');
    }

    // An expected-output project's C# run: stdout exactly expected-output.txt (line endings normalized), exit code 2, and
    // stderr's first line a "panic: go2cs:" refusal, which is go2cs-gen's refused forwarder (the -warn contract).
    private void CheckExpectedOutput(string projPath, string targetProject)
    {
        string csExe = GetCSExeFile(projPath, targetProject);
        Assert.IsTrue(File.Exists(csExe), $"Expected C# executable does not exist: {csExe}");

        StringBuilder csOutput = new();
        StringBuilder csError = new();

        int csExitCode = Exec(csExe, null, Path.GetDirectoryName(projPath),
            (_, e) => { if (e.Data is not null) csOutput.AppendLine(e.Data); }, RunExecTimeoutMs,
            (_, e) => { if (e.Data is not null) csError.AppendLine(e.Data); });

        string expected = File.ReadAllText(Path.Combine(projPath, ExpectedOutputFile)).Replace("\r\n", "\n");

        Assert.AreEqual(2, csExitCode, $"Expected a refusal panic (exit 2), the C# executable exited {csExitCode:N0}: {FirstLine(csError)}");
        Assert.AreEqual(expected, csOutput.ToString().Replace("\r\n", "\n"), $"Output mismatch with {ExpectedOutputFile}");
        Assert.IsTrue(FirstLine(csError).StartsWith("panic: go2cs:", StringComparison.Ordinal), $"stderr's first line is not a go2cs refusal panic: \"{FirstLine(csError)}\"");
    }
}
