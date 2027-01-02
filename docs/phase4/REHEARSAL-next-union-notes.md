# Notes of the rehearsal of the union after 1.26.12.2

Branch claude/c1-next-union-rehearsal, tip 716b54d27c. In merge order: which seats meet, where, what is right. Kept by C1; the real union is COORD's.

# THE REAL UNION MAY NOT GO WITHOUT (as of 28 Dec 15:25)
| in the union | what is wrong | cure |
|---|---|---|
| P1 J253 (13f54c9236 to 4adbe54b8b) | gotsc and hrtime count a constant 0, silent | OPEN: P2, a list of modules that were run, beside J253 (COORD 12:49); c0917f3206 and 623d956ee1 do not come |
| P5 7c89a5f297 (76) | a method value of a nil interface beside a call, silent; a long chain of calls never ends (J529) | P5 e6fd36af61, in the rehearsal |
| C4 810da56eee (141) | two rare forms fail later than the old refusal, loud | C4 0d3a47d999, in; with C2 b5db9ba020 before it, walk(signature) |
| C4 86df35cbd4 (152) | a MUST FIX on an alias (COORD 13:00) | C4 69c9302d2f, in the rehearsal |
| P6 abf3d9eda8 (100, 120) | &o == &o.Rows[0].A is false, silent | P6 ac48feabad, in; b9bd82fcaa, one more line of the family, after COORD's word |
| 155 in P2 2c7e93ebc2/35a7529ae6 | needs J524 (weak pointers) | P2 2d23aeff93, in |
| unique/canonmap_impl.cs (C3, 27 Dec) | the package unique is red: a nil interface as a key, arrays | C3 7e6e99d20e AND d45f13597c of the rehearsal (it meets J524), in |
| issue 98, a0bec01c57 (by reading) | an assembly that 1.26.12.2 compiled, beside the new library: reflect.Set refuses a []any for a defined interface type, json and gob, loud (J545) | cured by C4's branch for 73, OPEN: C4's branch goes in only as a WHOLE with its last commit; 76bc661c83 alone makes a silent error (a type switch with case *Any over v.Field(0).Addr().Interface() goes to default) |
| a generic func that hands T and PT on | refused, 1.26.12.1 ran it (J544) | in, 2b88cfbeae |
| 100/120 | uintptr(&o.Rows) - uintptr(&o) is a huge number | OPEN: P6 |
| a write through a struct's address in a defer or go statement | can be lost (J537) | in, 5e399db9b8 |
| 100/120 in a -tests conversion | x/sys/unix's tests do not build | C2 a91637accc (J532), in |

**The rule of 28 Dec 15:22 (COORD)**: an assembly of 1.26.12.2 beside the new library does what it did. The 25 module packages on NuGet accept [1.26.12.2, 1.27.0). Final proof: their sample programs and tests, as published, beside the union's packages. Tell COORD whenever the union is packed.
Not in, each with a fault to cure first: C4's 73, C3's J530.

# REAL MODULES, one run each, linux x64, a box with other work: read the times as "not slower", not as a speed
| module | packages | union 4f5a66b5e1, all / slowest package | 1.26.12.2, all / slowest package | functions with no body (GO2CS2012), union / 1.26.12.2 | structs kept from the inline layout (GO2CS2009), union / 1.26.12.2 |
|---|---|---|---|---|---|
| bsoncodec | 7/7 | 10 s / 2.37 s go.mongodb.org/mongo-driver/bson/bsoncodec | 18 s / 4.55 s go.mongodb.org/mongo-driver/bson/bsoncodec | 0 / 0 | 0 / 0 |
| golangset | 9/9 | 13 s / 2.86 s go.mongodb.org/mongo-driver/bson | 24 s / 5.95 s go.mongodb.org/mongo-driver/bson | 0 / 0 | 0 / 0 |
| gin | 102/102 | 203 s / 14.1 s github.com/ugorji/go/codec | 295 s / 19.8 s github.com/quic-go/quic-go | 1 / 3 | 1 / 31 |
| zap | 11/11 | 17 s / 4 s go.uber.org/zap | 28 s / 6.66 s go.uber.org/zap | 0 / 0 | 0 / 0 |
| cobra | 3/3 | 5 s / 1.61 s github.com/spf13/cobra | 8 s / 2.56 s github.com/spf13/cobra | 0 / 0 | 0 / 0 |
| gjson | 4/4 | 5 s / 1.23 s github.com/tidwall/gjson | 7 s / 2.12 s github.com/tidwall/gjson | 0 / 0 | 0 / 0 |
| testify | 6/6 | 11 s / 2.5 s github.com/stretchr/testify/assert | 16 s / 3.54 s github.com/stretchr/testify/assert | 0 / 0 | 0 / 0 |
| clientgo | 129/129 | 308 s / 8.92 s k8s.io/api/core/v1 | 527 s / 16 s k8s.io/api/core/v1 | 2 / 2 | 0 / 0 |
| caddy | 120/120 | 283 s / 19.2 s github.com/quic-go/quic-go | 244 s / 13.3 s github.com/quic-go/quic-go | 1 / 5 | 1 / 31 |

Each ends with exit 0 and converts all its packages, with both. Versions: client-go v0.36.0 (v0.38 wants Go 1.27), the others the newest on 28 Dec. The limit was 600 s for a module.

- P2 805e38a3b1, KnownIssues an-anonymous-struct-or-interface-over-a-type-parameter-is-refused: both sides wrote the workaround (master: J451's call). Kept both sentences. TO TEST: does P2's cure also cure J451's call?
- C3 8ffdd23b99, fba34847ee, 63c33c30fa: the cured entries got a NEW anchor (with-go2cs-126122-or-earlier-...). Master had added "Tracked in #183/#181/#182" to the old ones, so git leaves the open entry AND adds the cured one. Delete the old, carry the line over. The old anchors are gone: links to them break.
- C2 401cabac14, KnownIssues go-with-another-packages-pointer-method...: master (R) had added which value-returning methods fail (atomic.Int64 Add, Load); kept as a sentence in the cured entry. TO TEST: go s.n.Add(1), Load on the merged tree.
- C2 b60f668b19, row EmbedKeywordFieldName/package_info.cs: re-convert (golden stays).
- P5 6393a0d9d1: its KnownIssues.md has the entry a-func-result-stored-beside-the-index... TWICE (open and cured, from its merge 0846ad8392). The union keeps the cured one only. Two merge bases (f8776d0072, 41428c7ddc).
- P5 56d1d64ad8, CODE, two conflicts as P5 wrote (20261227T124510Z): InterfaceImplTemplate.cs both sides (a closing brace and a blank line between), convSelectorExpr.go P5's promotedInterfacePath (hasMethodAsForwarder goes away, nothing else uses it).
- P5 56d1d64ad8 with P2 805e38a3b1, CODE, NOT MARKED BY GIT: P5 removes the import "slices" from convSelectorExpr.go, P2's genericStructLift lines use it: "undefined: slices". Put the import back.
- P5 56d1d64ad8: rows PromotedForeignDepth and TypeParamKeywordNames converted again (goldens ifacetie, main).
- P2 ef1235a2a7, CODE: coreTypeParamAssign.go. The release (702a6af471) and P2 both record a value that leaves a type parameter in a literal or a send. Keep P2's markCore/coreFromTypeParamSlots (slices, maps and channels), take out the release's markSlot (maps and channels) with its two lines in sliceIntoTypeParamSlot, and the comment "A chan-cored type parameter is not here". Rows TupleTargetOrder, TypeParamCompositeLit, TypeParamCoreAssign, TypeParamMapChanConversion: no change in their output.
- P2 ef1235a2a7: its own row TypeParamWideIndex needs a new golden on the union (16 lines).
- P2 7fac7a108f (not merged yet): code conflicts in ImplementGenerator.cs (2 hunks), constraintOperations.go (1: both add functions; ours moved isGenericConstraintInstance?), packageInfoWriter.go (1: two cures of one thing, a type named like a C# keyword), shapeWitness.go (6 hunks), shapeWitnessValuePair_test.go (1, theirs is the superset), KnownIssues interface header entry (both comments).
- P2 7fac7a108f, CODE, 9 hunks in 5 files; the converter tests with ShapeWitness, ForeignValue, Constraint, KeywordNam, CoreTypeParam or Promoted pass after it:
  - ImplementGenerator.cs: P2's hopTypeName with the release's `{AddressPrefix}{GetUnsanitizedIdentifier(fieldName)}`; the hopSymbol that P2 computes earlier needs the release's GetUnsanitizedIdentifier(embedHops[0].Name) (not marked by git: it is in P2's own new line).
  - constraintOperations.go: the release's isPredeclaredError and P2's two functions; isGenericConstraintInstance goes away, nothing uses it.
  - packageInfoWriter.go: two cures of one thing (a type named like a C# keyword in a proxy record): the release's escapedLocalTypeRef stays.
  - shapeWitness.go: P2's shapeWitnessPhantomConstraint before the release's condition with shapeWitnessTestsType; P2's foreign-value block before the release's shapeWitnessSiblingHolds block; P2's substitution before the release's condition with shapeWitnessBaseIsTestsOwn; in shapeWitnessBases the release's walk, with P2's "type terms alone" as a skip at its head.
  - shapeWitnessValuePair_test.go: P2's expectations, they hold the release's.
  - Rows converted again: ConstraintFuncValue (with lib), ForeignValueConstraintBody, ForeignValueTypeConstraint (with lib/hand).
- KnownIssues reflect-newat-over-a-pointer...: P6's part (release) and P2's part (issue 155) fit together as text; both comments kept.
- P6 7b8f765237, CODE: a comment only (normalizeLoadSyntax): both lists, P5 bf6d55024c added `box[(int)]`.
- H bb0bbe4062: DRAFT-news-next.md, additions at one place, both. (That file still holds the bullets of 1.26.12.2.)
- R 91e8637726, CODE, visitAssignStmt.go: one hunk (the release's block with R's `lhsType := v.assignedType(lhs)`), and one break that git does not mark: R takes the first parameter away from funcConversion, and the release's tupleElementConverts and convertTupleElement (new since R's base) pass it. They lose their `target` too, and assignmentConvertsTuple's `declared` is v.assignedType(target).
- P6 7b8f765237, row RuntimeCgoHandle: `go build` needs cgo on (CGO_ENABLED=1 and a C compiler). With CGO_ENABLED=0 Go does not link it, and the runner reports a failure of the Go side.
- P5 56d1d64ad8 with the release (f64545f546, issue 159), CODE, NOT MARKED BY GIT: PromotedTwinsClass in InterfaceImplTemplate.cs. P5 gives public generic structs pointer forms, so they take the public branch, which has no PromotedMethodSource: under Native AOT "cannot close method" would be back for them. Write the source and set PromotedMethodSourceHost ahead of the branch. GenTests AMethodPromotedFromAnEmbeddedInterfaceIsInItsClasssSource fails without it, 1,279 of 1,279 with it.
- GROUP 3. C4 94da6e01b5 with P5 86f3527ca0 and 56d1d64ad8, CODE: THREE DOUBLE CURES, two of them not marked by git as such.
  - The nil check of a method value nobody reads (206): C4's droppedMethodValues.go and P5's discardedMethodValues both merged into convExpr.go cleanly and would check twice, nonnil(nonnil(s)). One condition now: C4's for variables, P5's for `_ =`.
  - The method value of an embedded interface (207): both wrote promotedInterfacePath alike; C4's promotedInterfaceReceiver stays (it panics at the take for a hidden nil interface, builtin.nonnilEmbed), P5's definedTypeEntryValue (a lambda) is left for what C4's gives up on, a generic or function-local defined type.
  - ImplementGenerator.cs: P5's PromotesMethodEntry and C4's SelectsMethodBelow are one function; C4's stays (it also looks into another assembly).
  - C4 takes the import "slices" out of convSelectorExpr.go too: P2 805e38a3b1 needs it.
  - Rows DefinedTypePromotedMethods, ForeignInterfaceFieldPromotion, PromotedThroughExportedForeignEmbed, PromotedThroughHiddenEmbed: as in C4's tree.
- P5 86f3527ca0 with C4 94da6e01b5: P5's TestAnUnusedMethodValueChecksItsInterface wants no check for `f := s.speak; return f != nil`, C4's rule writes one (harmless). Expectation set to 1.
- Omissions of single seats, found by the full converter tests: C3 66a39746a4 (group 1): the PROVENANCE heading of src/core/unique/canonmap_impl.cs has a shape TestLicensingGoProvenanceHeaders refuses. C4 430d88a63c: unwrittenPromotions.go and its test are not in go2cs-src.projitems. C4 5920dd85d1: the row PredeclaredTypeNames has no [GoTestMatchingConsoleOutput], so its output was never compared.
- R d77427531b: its two lines are right for SDK 11.0.101, which R measured. With SDK 10.0.404 the program's dll is in a composite publish already, and the lines stop it with NETSDK1152 ("multiple publish output files"). The composite arm of TestReadyToRunPublishLeavesTheProgramsOwnCodeILOnly fails there on R's own tip too. Without the lines the same arm says that r2rguard.dll and modlib.dll are ReadyToRun there.
- The same again in C4 94da6e01b5: five rows without [GoTestMatchingConsoleOutput] (DefinedOverForeignLiteralAlias, NilInterfaceMethodValue, PointerUnderConstraintsOfOneName, PromotedInterfaceDepth, TwoConstraintsOfOneName) and four sources not in the project items. C3: canonmap_impl.cs also needs the Go notice and its row out of testdata/licensing/handown-unheaded.txt.
- GROUP 4. P1 c859451ef8, CODE: src/core/syscall/linux/exec_unix.cs with P1's own dba14a6c1d of the release: the NUL checks of both, Chroot before Dir as in Go.
- C4 f5e1434764: the attribute of six rows stood in two places after the merge (C4's and the rehearsal's own line); one kept.
- C3 4d153d74b6 (issue 80): taking it out (git revert -m 1 of its merge) conflicts in no source file; the converter builds without it. P2 7fac7a108f (f97220afcc) stands on it in shapeWitnessValuePair_test.go and in the output of ConstraintFuncValue, ForeignValueConstraintBody, ForeignValueTypeConstraint; and docs.
- Library with the converter of group 3: no C# file differs; src/core/runtime/{darwin-amd64,linux-arm64}/package_info.cs had an old GoPositionMap line for traceback.go: P5 b157b98131 alone, it renewed three of the five targets. Renewed.
- G 4d480c451c: value_impl.cs, two lines where G adds valueFieldType to a line the release changed; G's hold both. G 38f8d9099f: ForeignValueTypeConstraint/lib/hand converted again.
- G 38f8d9099f with the release: package_info.cs of the row NilIntoAnyTuples gains `Stored = typeof(object)`.
- KnownIssues: 21 of the 64 entries that this union cures said "1.26.12.1 or earlier" and "fixed after 1.26.12.1"; 1.26.12.2 does not have those cures. Corrected on the branch, with ver.py.
- CORRECTION, G 4d480c451c: the release changed f.Type to f.GoType on the two lines of value_impl.cs (00be36b86b), and I took G's lines as if they held that. valueFieldType has to return f.GoType. Found by three GolibTests, InlineArrayReflectionTests.
## Group 5
- P6 41ebf07060 (base f880ad9c7d), conflicts in 12 code files. **Double cure of issue 202**: P2 f97220afcc (witness wherever a type term stands beside methods; equal inline constraints share a lift) and P6 5e8cab9f0d (witness only where a term is foreign; an inline constraint that takes its methods from embeds is not lifted, constraintEmbedClause.go). The two exclude each other on the lift. P2's stays: P6's row ForeignTermMethodConstraint (4 packages) equals Go with it and P6's TestShapeWitnessSelectsForeignTerms passes; P6 leaves 143 open, P2 cures it. From P6: unaliasTypeArgs, shapeWitnessNamedConstraint, overOwnTypeParams in the base name. Files constraintOperations, constraintProxyPointerUnion_test, implementerConstraintInstances, inlineConstraintNamed, visitFuncDecl, samePackageImplements: the union's. Section "A term of another package calls its methods..." left out of generic-constraints.md; go-json/azblob texts: the union's.
- not marked by git: `T : Printed<T><T>` (CS1003), both cures append the implementer to constraintRef. P6's place stays (it covers another package's constraint, P2's does not: CS0305).
- issue 203 (ImplementGenerator hop name): the union's stays, same rule, with GetUnsanitizedIdentifier. J378 (nil field address): cured in both, ж.Views.cs had the test twice; one stays, after the native case.
- InterfaceHeaderBox implements IInterfaceHeader, IHeaderView, IHeaderCommit; NewAt: BoxOfWordSlot, then arrayOnElementAt (as P2 says).
- P2 says: take 177 at 58ef19d0d2, not 87ae4b7269; not SEAT READY yet.
- P1 9c64f27eca (bases 9cd44078ba and an older one): coreTypeParamAssign.go: P1's, which joins the two routes of #128 (P2 ef1235a2a7 and its own) into one, `m.AsMap().AsMap()` otherwise. convCallExpr.go, complex(re, im): foldedConstPart (P1 a34574f246) then foldedComplexArgument (ab7231aef2). ConversionStrategies.md: a comment on slice bounds, P1's.
- P5 a75c062d18 (J491): rangeAssignOrder.go: P5's. exprRunsCallOrReceive (release, bc2ca799b7) loses its last caller: removed. multi-assignment.md: the release's paragraph without its sentence on blank targets, P5 has a rule of its own.
- P5 3c90c10df9 (J483): src/core/go/types/typeset.cs, one line of generated code, both sides.
- R 0cb7220f1d (J457) stands on d77427531b, which was out of the branch: merging the correction alone would have lost the first half without a mark (git: "deleted by us"). d77427531b put back first, then merged. Every row's project file gets the two targets.
- R 847a8a1099, G d5c2af2770: clean. P2 6851ab7e54: KnownIssues only (the MCP text moved into entries).
- **Silent loss**, mine: coreTypeParamAssign.go after P1 9c64f27eca. Taking P1's side at the three marked places is not enough: P1 also reads the slot in both directions (sliceIntoTypeParamSlot, `if value := v.coreTypeParamValue(...)`), and the union had removed those lines (P2 ef1235a2a7), so git dropped them. The converter wrote `c.ᐸꟷ()` and `new box<E>()`, no error. Take the whole file from 9c64f27eca. Wrong at b74f722823.
- Issue 143 on the union (3ea7cb8ac0), three programs beside go run, linux x64, all equal: ~int64 with time.Duration; the same terms in two orders; P6's open form (a constraint that embeds two interfaces with methods, handed on to a third package's generics); each form of the entry (func type, slices.Contains, method expression, type switch, comparable beside a method with an interface argument, a struct that embeds the interface); an unexported generic type returned by an exported function without an alias, %T too. Nothing left found.
## Group 6
- master 57fbb2a130, H a40b4b4677, P5 875b0b4262 (J500): pages only.
- C4 50a2b81ff1 (on f5e1434764): shapeWitness.go. **Three lanes at one place.** P2 dfabb318ad (155, PhantomConstraintPointer) and C4 a20662ce4d (144, UnnamedConstraintParameter) cure one thing; both have a function shapeWitnessUnsettledPointer, P2's (elem, iface), C4's (pointer, constraint): Go takes P2's calls with C4's function, and the importer then names a pair the library does not have (CS0426). C4's kept, shapeWitnessEmittedPairs passes the pointer, P2's shapeWitnessOpenInstantiation kept for its text and for importers. C3's shapeWitnessUnheldPromotion (4d153d74b6) refuses two shapes that run as in Go since 83, 87, 175 and 148: out, its two test cases ALLOWED, the shapes in the row GenericStructOfAForeignEmbed (value and pointer).
- declaredFieldName: C4's in structTwinEmission.go and mine in visitStructType.go (805e38a3b1) are two functions of one name (does not compile). C4's renamed twinFieldName.
- P2 4cee80df6d (133): pages and lists. P2 9c41b21780 (99): GoReflect.FieldAccess.cs and unsafe.cs, both sides; memmove_impl.cs, P2's loop over pieces with the release's two KeepAlive after it, on each way out.
- P1 7cb79c0ce4: pages. G 5276690b1e: PublicSurface.golib.txt, two rows converted again.
- **P4 e302273511: do not merge this commit.** It is a merge with the tree of J464 alone and has 5e6355478c (the frames of a panic) among its ancestors, not in its files: git takes that cure out (managed_impl.cs, CrashReportTests, the row CrashDeferringFrames, a Known issues entry), with conflicts in pages only. 1cc2ddfda0, its first parent, is J464. I looked for other merges of that kind in all merged branches: none.
- **P1 1e1bfe7289**, five branches. Issue 98 cured twice: G 85e3d58c5a and later (`Stored`, GoReflect.StoredTypeOf), P1 a0bec01c57 (`Underlying`, GoReflect.StorageType). G's kept in golib, reflect, converter and every record; P1's StorageType, describedPointee, globalQualifyRootedNames out; DescriptorCarrierStorageTests and the test of the root names now test G's functions. For the real union: revert a0bec01c57 on P1's branch first, then merge (and 1851d299c6's helper).
  P1 is better in: Value.Field of a declared `A Any` has type main.Any (taken, only where the field's type is the interface itself). And in four forms G refuses by name: reflect.New(fieldType of Any) set into a field `P *Any`; `*p.Interface().(*T)` in generic code for T = Any, Rd2, lib.Any. Taken out of the row ReflectDefinedInterfaceType.
- liftedTypeParams.go: C4's list (145) and P1's delete from a map: does not compile, P1's loop deletes from the list.
- KnownIssues after group 6: seven more entries with the wrong release (C4, H), corrected.
## Group 7
- master bdf12cd01a: DRAFT-news-next.md was emptied; four bullets of the branches stay (C2 97, H 50, J445, 119). KnownIssues: 214 with 192.
- C2 223b4a8a38 (193): pages. C2 af01c2a67a (153): the row TypeParamArrayLit, both sides (the release: omitted(), C2: arrayConversions()).
- C2 af01c2a67a: conversions.go has a function `none` that the release has in main.go: the row does not compile after a merge with no mark there. C2's is zeroLength. H 758816627a (107): closureRepointedParams.go, H's condition goes into the loop of addressTakenPointerParams, which the union split off. runtime/cgo/README.md: the badge of 1.26.12.2.
- C3 9da5200860 (its trial of 753db9003a and e69d14ea37 on 50950273f1): shapeWitness.go, two helpers named `dynamic` in one function, C4's kept (`dynamic("")` for C3's two packages of one name). shapeWitnessNoClauseAdmits: C3's switch, then C4's conditions. **Crash with no mark**: recordShapeWitnessConversions, C4's line reads conversion.elem.Obj() and C3 queues conversions without an elem (a struct without a name): GO2CS2008. `home == v.pkg` in its place. Found by TestShapeWitnessesOfTypesWithoutAName.
- P6 733e1b2980 (J503): pages. **P4 581946efbe (78) with P1 4d55623a21 (line comments): both add a ninth part to GoPositionMap.** P1's stays ninth, P4's is tenth (attribute, GoPositionMapRecord, finalizePositionMap). No mark from git: 11 rows of P4 have the loop bodies ninth, which the union reads as line comments: convert them again. And P4 writes lines with fset.Position, P1's rule is positionMapLine (a file with //line that goes back): changed in encodeKeptRangeBodies. Row LineComments, loops.go.
- P4 1d9d1a4777 (57): cured twice, P1 1151ced482 (group 2/4: sigKeepsInheritedIgnore, armSignal) and P4 (s_bornIgnoredMask, armStartupSignal). P1's signal_posix_impl.cs and signal_posix_darwin_impl.cs whole; from P4 the row and the assertions of InheritedIgnoredSignalTests (GoInheritedIgnoredProbe in place of GoBornIgnoredProbe). Ten tests and the four signal rows pass.
- P2 43021e64f1 marks UnsafePointerFieldSyscall for Linux: its line in go2cs.slnx goes (check-solution-integrity.ps1, found by G). That script belongs into each group check.
- Row ZeroValueNeedyStructPaths: constrained.cs came with C2 223b4a8a38 (193) from an older converter, which wrote c = z.ΔClone(); the union writes c.AssignFrom(z), the form of the release. Renewed in 4378632785, equal Go.
## Group 8
- master 353910a180, G 57d1393ae9, 0603974ee4, 1ab323e621, P2 62fe774ce3: no open conflict in code.
- **C4 86df35cbd4 (152) meets P1 (united interfaces) and P2 (equal constraints written in place are one interface, equalInlineConstraints).** visitInterfaceType.go takes both additions. constraintBases.go:133 does not compile (importedInlineConstraintLift has two results since f97220afcc). No mark from git: C4 counts two equal constraints in place as two interfaces; in the union they are one, and `first` handing T to `second` with the same constraint wrote `first_T : <marker nobody replaces>` (CS1003). Cure: liftedConstraint. Row ConstraintHandedOn/equal.go; the row and its lib and sealed are to be converted again, nested first.
- **C3 753db9003a adds the cache shapeWitnessAliasViews and nothing empties it**: TestEveryLoadObjectCacheIsEmptied is red on the lane itself. Emptied in resetLoadScopedCaches, listed in TestLoadScopedCachesEmptyAtEachRoot.
## Group 9
- P6 abf3d9eda8 (100, 120, J461): one citation; UnsafeSliceElementView, also changed by G (maps, J508), converted again; it and UnsafeSliceOfOtherSize equal Go.
- R cc04812d93 (66), C5 1c5f564e8c (J506), G 8fc255d5fd: pages, registration.
- P4 5c552c8eb7 (165) by cherry-pick: a comment in GoroutineThreadPool.cs beside e8f74f79d2 (a kept thread). The union has three ends of a worker thread, each gives s_live back; a kept thread stays counted.
- After group 9: the project files of rows from older branches (GoroutineDumpParses, InlineArrayWholeUses with kept, sockaddr and views, WaitGroupValue) lack 16 lines of the template (ReadyToRun): convert them again. The entry a-copy-of-a-used-waitgroup-shares-its-count named 1.26.12.1.
- **C3 bf5e5e78d1 (J512) meets P6 abf3d9eda8 in builtin.cs, the box function.** The marked place alone is not enough: with J512 heap calls BoxAndClear directly where a struct is passed by its address (Windows, arm64), and so skips P6's PointerToMemory. Asked in BoxAndClear now, which also clears the copy; the box function goes there first. Without that, (*[4]byte)(b) == (*[4]byte)(b) is false there, silently (measured with the route forced on Linux; no write is lost). Test: UnsafeSliceArrayPointerTests.BoxingAnArrayOverAViewIsThePointerToTheMemory.
- **C5 1c5f564e8c reds TestGo2csDiagnosticCodeRegistry by itself**: asmStubSummary.go uses diagnosticAsmStubUnforwarded in a plain print, and the registry then reads GO2CS2012 as an error. The code stands in the text now.
## Group 10
- i9 03cf983525 (J510): WAIT for COORD's word. Prepared on claude/c1-union-j510-held (74913b56eb, on 5e80070c73). It moves 62 bodies; no moved body was changed since 287be44dd1 (line balance ours+seat-base exact). Its guard names two helpers of G's J508, SliceElementViewBox.NameOf (goes to its callee) and get_IsTarget (listed: a field per type).
- C3 69de7219a5 in place of bf5e5e78d1: a test alone.
- P2 2c7e93ebc2 (177, J494): convCallExpr.go, one comment (joined). KnownIssues unsafe-pointer-slot-write: ours. A probe of 25 loads and stores beside Go: all loads equal, also mixed with 68's kept pointers; a store into a number beside a reference panics by name, as before (line added to the entry).
- **P1 bcd82a6518 (J401) merges clean and does not compile**: unsafe.cs, ArrayElements(ptr, n, ...) with n nint in the union; `count` is right. Rows UnsafeSliceOfArrays, UnsafeWordHeaders (converted again), UnsafeSliceElementView equal Go.
- i9 03cf983525 (J510) is in, by 74913b56eb: 44c1c47ace, line balance exact, its guard green.
- PointerFieldWordTests.AWordPastTheVariableIsRefused: half of a number is refused at the read in the union (68 keeps the pointer), not at the conversion: text "nothing holds still".
- Row UnsafePointerFieldSyscall (P2, group 6) changes with P6 abf3d9eda8: arrays inline. Converted again, equal Go. Group 9 at e6e40055c6: library 0, GolibTests 4,521/0/102.
## Group 11
- master d87adcbca2, C3 27a7f9f20a (the PAGE of J515 only; the cure 5eb5578772 is a sibling and NOT in: take 5eb5578772 with d5746e834a on C3s word), P2 fdf17a6cf8 (J511): no conflict in code. UnnamedTypesInTypes: 40 conversions the same, no change at the tip nor at 27a7f9f20a; the hosted hunk is asked for.
- **P2 c0917f3206 (J507) is NOT in: the same feature as P1's J253 (13f54c9236 .. 4adbe54b8b), both in portableFiles.go; 13 files conflict.** 22 modules through both: see the mail to COORD of 28 Dec. J253 is silently wrong for gotsc and hrtime (constant 0).
- P4 5c552c8eb7 (165): ACapReachedEndsTheProgramWithGosReport and ACapNotReachedSaysNothing belong into ExpectedSkips of win-x64, osx-x64, osx-arm64.
- **COORD, 28 Dec 06:23: J507 stays, J253 goes; P2 makes one commit on the tip (with wazero 1.8.0's whole-module choice and J253's tests). THE REAL UNION MUST NOT HAVE J253 ALONE: gotsc and hrtime would count constant 0, silently.** Until P2's commit the rehearsal has that fault.
- Group 10 at 338f299793: GolibTests see r14.log.
## Group 12
- P5 ef82904fe5 with 7c89a5f297 (76, part): only generated position maps of runtime conflict (darwin-arm64, linux-amd64, windows): convert the library again. Row LaterValuePanics converted again.
- WAITING: H 5fc843a275 (J493, on c0e9d4a44d), after COORD's word: code clean; RuntimeLinknamePull/package_info.cs to be converted again. Then H's 196 as a commit on the rehearsal: with J493 first, src/gen/go2cs-gen/MethodSource.cs merges silently and does not compile (CS0103 generatedPart); H solves it there.
- P1 359108b9cb (hidden transitive references), G ca701d4b28 (assertions in generic code): no conflict. G's shortcut "a container or pointer has one C# type" is tested on the rows of assertions, type switches and unnamed types.
- C4 cdb33777ed (148, part): GoReflect.TwinFields.cs, C4's BindEmbed beside i9's EmbedPath (J510): both. convSelectorExpr.go: nilCheckedFinalBox of the union and v.pkg of C4, in one call.
- C4 810da56eee (141): pages. 
- **P5 7f97314101 (J509)**: ImplementGenerator.cs, two places: BoxMethodCall(ProxyReceiver(...), ...), both sides needed. shapeWitness.go: shapeWitnessPromotionTarget, then P5's `(~self)`; `target := "self"` stands twice after the merge without a mark (does not compile).
- Rows BoundPastHiddenEmbed (nested ones too) and SealedInterfaceHiddenField of C4: converted again (GoWrapper, nilcheck, assign); project files too.
- Library after P5 7c89a5f297: adopt runtime/{darwin-amd64,darwin-arm64,linux-amd64,linux-arm64,windows}/package_info.cs and runtime/linux-arm64/netpoll_epoll.cs (P5 has linux-amd64 only). LaterValuePanics: 300 lines equal Go.
## Group 13
- H 5fc843a275 (J493): RuntimeLinknamePull converted again, no change. P5 295af8ebbe with c88d536ba3 (J505): pages. P5 8cf0ac0267 (J520): one comment in addressDerefFieldOperand.go. master 2e194e2483.
- P5 8cf0ac0267 (J520) with P5 7c89a5f297 (76): TestATestDeclaredPromotedMethodIsCalledThroughItsEmbeds expects the call among the arguments in place; it is hoisted now. The test is adapted.
- **P5 7c89a5f297 (76, part) is NOT COMPLETE for the real union without a commit of P5 on top** (A reviewer, 28 Dec 07:36): a method value of a nil interface that becomes an interface value beside a call, fmt.Sprint(i.m, f()), four lines right before and wrong with it.
- Group 11 at 471fbddf17: [07:37:54] GolibTests exit=0 Passed!  - Failed:     0, Passed:  4527, Skipped:   102, Total:  4629, Duration: 14 m 10 s 
- **C4 810da56eee (141): the real union waits for C4s commit on top** (two rare forms fail later than the old refusal).
- WAITING for COORD's word (28 Dec 08:04): C3 6faca2640a (J521, with J502 cures 158 whole), P2 35a7529ae6 (J516, carries 155; 155 waits for J524), H 0ad45ec01b (163, 196, 162), P1 7bb7451a15 (150, J496, J504, 50 in part), P6 73a99b3765 (67 in part), P5 0e4150d27b (J499). 1e8bc1a264 only under 93d288d416. "Fixes #159" stands.
- C3 d5746e834a with 5eb5578772 (J515, now really), 93d288d416 over 1e8bc1a264 (104, the warning), H 273b5df8c6, G 1931bfa892: pages only; both rows of C3 convert to their goldens.
- **P2 35a7529ae6 (J516) with P6 73a99b3765 (67), P6's reading, mail 20261228T080622Z-P6.md**: class lines of ж.SliceHeaderBox/StringHeaderBox/InterfaceHeaderBox: HeaderViewBox<TDst> as base, IHeaderCommit at the end; StringHeaderBox: keep CommitField, drop m_value; **no mark: SliceHeaderBox.Build() reads m_heldOver, which P2 renamed to m_over, twice (CS0103)**. Then GolibTests Header, rows UnsafeWordHeaders, HeaderStoresHandedOn. The other conflicts of the two (value_impl.cs, convCallExpr.go, packageInfoWriter.go, shapeWitness.go) are not read.
- After group 12 six rows change (P5 76: AssignmentStoreOrder, HeaderStoreCommits, InlineArrayWholeUses/views, UnsafePointerKeptSlot; C4 148: NilInterfaceMethodValue, PromotedUnexportedEmbedChain): converted again; 94 of 94 equal Go.
## Group 14
- **H 0ad45ec01b (163 part, 196, 162)**: TypeExtensions.GoMethodSets.cs: `typeof(Delegate)... ? GoFuncMethodSources.Find : ` before the union's lookup of two kinds of source. GoMethodSourceTests.cs: both sets of tests. **MethodSource.cs, no mark: Body(type) needs generatedPart (CS0103); FuncMethodSourceGenerator hands on "".** GenTests 231 of 231 (MethodSource, Escape, Promot...). Project file of ReflectNeighbourTypes converted again.
## Group 15
- **155 (in P2 35a7529ae6) not without J524 in the real union** (COORD, 28 Dec 08:56).
- P1 7bb7451a15 (150, J496, J504, 50 part): conversionDriver.go and testConversion.go: refuseGenericNamedPointers goes, writeAliasTargetLiterals of the union stays.
- **P5 0e4150d27b (J499) cures again what J378 (61d1014543, nilCheckedFinalBox) cures, and meets C4 148 (hidden embeds)**: visitDeferStmt.go: promotedBindCanPanic -> valueEmbedAddress; nilCheckedFinalBox only where a hop has no name (firstForeignUnexportedHop >= 0); pointerMethodFinalBoxType is P5's method with C4's walk in it; lastPointerEmbedBox keeps its fourth argument. convSelectorExpr.go one line. promotedPointerBoxGroup_test.go: P5's expectations. warningEntriesFixedPoint_test.go: the same helper written twice, the union's stays. C4's open entry a-method-value-below-a-nil-embedded-pointer-panics-at-the-call goes. Probe pbind: equal Go but for `t.Bump` with a nil *lib.T whose unexported embed declares the method (P5 names it as left).
- P2 35a7529ae6 (J516): by P6s three points, exactly; golib compiles.
- **P6 73a99b3765 (67, part)**: closureRepointedParams.go: the map's value now means "boxed at entry"; H's foreignStructReadThroughParam (b7b23363fc) falls under the same rule (git merges the code, the comment conflicts): WindowsForeignStructFields changes, converted with -platforms windows/amd64, **not run**. refLoweringAnalysisOperations.go: H's condition beside P6's. Rows GenericConstraintProxy, HeaderStoreCommits, TypeParamArrayLit, UnsafePointerKeptSlot, HeaderStoresHandedOn converted again.
- P1 row GenericNamedPointers changes with P6 67 (assign over the pointer). H e048ffc742 (two commits on 941a5e62fe): InterfaceWordNumbers names its map types; issue 196 stood twice on the page.
- P2 35a7529ae6 with i9 03cf983525: HeaderSliceBox`2.SliceWords goes to the class HeaderSliceBox in HeaderBoxes.Shared.cs (GenericSharedCodeTests). Rows GenericNamedPointers, HeaderStoresHandedOn, UnsafeWordHeaders, PromotedNilEmbedded, InterfaceWordNumbers equal Go; 320 golib tests.
- 941a5e62fe native on Windows (COORD): ReflectNeighbourTypes 10 lines, EmbeddedGenericPromotion 41, equal Go: MethodSource.cs joined is right there too.
## Group 16
- R 6d9c271e45 (J465) with P5 7c89a5f297 (76): expvar/expvar.cs and its map conflict, both generated: convert the library again. Row AtomicFieldInPlace takes both (evalᴛ11 = set(); kept.stats.hits.Add(evalᴛ11)). master 93a1ce77cd.
- P1 e7ced78cfa, G 606731867f: no conflict.
- WAITING for COORD's word: G fff9591d26 (J519, on 1931bfa892; early in the group, it compiles into every defined type; mail 20261228T095631Z names three moved lines in documents), C4 f2b7bc9a2e (73, on 941a5e62fe; convert the library once after it), P5 88814b34bd (76, J527).
- InterfaceWordNumbers native on Windows: 149 lines equal Go (COORD).
- Library after groups 15 and 16: adopt expvar/{expvar,package_info}.cs, runtime/{iface.cs, mfinal.cs.auto, */package_info.cs}. AtomicFieldInPlace 34 lines, AtomicValues 13, equal Go.
- Group 13 at 2275161c9f: library 0, GolibTests 4,533/0/102.
## Group 17
- P5 5677e0d054 (J517): Windows rows with -platforms windows/amd64. WindowsSyscallFloatReturn with 76: the other values first, each address in the argument list, KeepAlive after the call. UintptrEscapesArguments: inline layout.
- P5 891ec4b011 (J518) cures again what J473 (P5 8ee6cb3a3f) cured. ж.StandardBox.cs ValueSlot: pinnable slot first, then the nil pointer through nilPointerSlot(). ж.cs and the two tests: ours. KnownIssues: only J518's entry (#219), the link "the next entry" to J473's goes to it, guard NilPointerPanic slots.go named there.
- C2 53587363d0 (44, 51): citations only (six documents); its two entries go to the older section. Rows ConstantFidelity, MakeSlicePanicRange, MapIndexShiftCount, MinIntDivide unchanged by the union.
- C2 53587363d0 is in. WAITING for COORD's word (28 Dec 10:54): P2 2d23aeff93 (J524, with 155), C2 52603eb079 (J522), C2 b5db9ba020 (J528), C4 ead731a11a (73, a MUST FIX first: reflect.TypeFor[[]<-chan int]() does not build) and 0d3a47d999 (two notes on 141), G fff9591d26 (J519), P5 5aeb8a376d (76).
- Calls in the pointer arguments of a //go:uintptrescapes function: no cure (COORD); P5 writes a sentence with 76.
- WindowsForeignStructFields equal on Windows at de834631e5 (COORD).
- G 081daeeba2 (J519): only the four lists of rows met. Row DefinedTypeMapKeys: no adapter in the union (`error err = ((user.UnknownUserError)(@string)"x")`); take 081daeeba2, G's later commit for it, and convert the row again. Its three moved lines in documents: generic-constraints.md, struct-embedding.md, ConversionStrategies.md, for the citations.
- Library after J517 and J518, at 27debb9eba: no converted file differs.
- Rows NilPointerToReference 59 lines, NilPointerPanic 56, UintptrEscapesArguments 23 equal Go at 2835869578's golib. WindowsProcCallBuffers, WindowsSyscallFloatReturn green on Windows at 27debb9eba (COORD); J516 green in golib on macOS.
- Group 14 at 941a5e62fe: library no difference. Golib's tests on pointers, nil, pins and slots at the tip with J517, J518: 1,188 passed, none failed, 24 skipped.
- With "a chain of calls is ordered once for each link" goes its test's commit "the test of a long chain leaves no converter state behind".
- P6 ac48feabad (must fix on 100 and 120): clean, golib and the row InlineArrayWholeUses. P6's next seat takes the needless box of a pointer parameter in a func literal away (67).
- C2's rows equal Go: ConstantFidelity 54 lines, MakeSlicePanicRange 77, MapIndexShiftCount 16, MinIntDivide 44.
- P6 ac48feabad was merged at a36cc01d53 before COORD's word (crossed mails); d37ced20ac is the tip without it. WAITING too: C2 a91637accc (J532, tests of x/sys/unix do not build since 100/120), C2 452a48dd16 (154).
- Golib's tests on division, make's capacity, the public surface and shared code with C2's 44 and 51: 18 passed, none failed.
- Group 14 at 941a5e62fe, complete: 2,509 rows none changed, 2 of 2 equal Go, library none, GolibTests 4,534 passed 0 failed 102 skipped, GenTests 1,349, go test the four citation tests.
- J519: DefinedTypeMapKeys 34 lines equal Go; GenTests at a36cc01d53 1,353 of 1,353.
- P6 ac48feabad at a36cc01d53: InlineArrayWholeUses 363 lines, HeaderStoresHandedOn 64, equal Go; golib's tests on places, views, inline and native memory 748 passed, none failed, 17 skipped. J519's: 445 passed, 4 skipped.
- P2 2d23aeff93 (J524) meets P6 ac48feabad in DerivedPlaces.cs: take J524's functions, and in PlaceOf `GoReflect.OrderPlace(pointer)` for `pointer.PointerOrderToken`. git shows only one of the two places; the other, in KeptPointers.cs, goes through PlaceOf and is right with it.
- C2 52603eb079 (J522): clean. master ad46656be5. COORD: ac48feabad stays in.
- x/sys v0.51.0 with its own tests at a36cc01d53: cpu, execabs, mkmerge, mkwinsyscall validate; unix's tests do not build (CS1929 twice, J532).
- C2 b5db9ba020 (J528) before C4 0d3a47d999 (141): a clean merge that does not compile. dynamicTypeOperations.go, packageDeclaredStructs: C2's walk has no depth, so C4's `walk(signature, 0)` becomes `walk(signature)`.
- Five old goldens (COORD 11:57): R 6d9c271e45's records in sync/atomic/package_info.cs change EmbeddedGenericPromotion, MethodValueDerefReceiver, NilEmbeddedPointerAddress; P5 0e4150d27b (J499) changes ForeignGenericEmbedMethods and LocalDefinedPromotedMethods; NilPointerPanic was P6 73a99b3765, renewed with J518. After a merge that touches a library package_info.cs, convert ALL rows.
- Group 15 at de834631e5: 2,515 rows, seven files changed, in ForeignGenericEmbedMethods, LocalDefinedPromotedMethods (J499) and NilPointerPanic (67); all renewed since (27debb9eba, db8d299536).
- J524 with P6's places: a probe of 14 lines, weak pointers and cleanups on elements of an inline array and their fields, equals Go. Converter tests near J528 and 141 pass.
- C2 452a48dd16 (154): PublicSurface.golib.txt, builtin.ArrayLiterals.cs and TypeParamArrayLiteralTests.cs take both sides; StructTypeTemplate.cs takes 154's side with `{NilArgument}` for nil in IsGivenArgument. Rows: assign and swap for CopyInto. C2 38612bf3b7 for J522: a citation only.
- WeakPointersOfConvertedPointers 133 lines, HeaderReadBack 49, InlineArrayWholeUses 363 equal Go with J524 and J522.
- Golib's tests on kept pointers, headers, places, weak pointers, finalizers and cleanups with J524 and J522: 1,109 passed, none failed, 16 skipped. Group 15's rows beside Go: 46 of 46 equal.
- First runs, equal Go: ForeignUnnamedStructInterface 19 lines, FuncConstraintForms 61, EmbeddedGenericPromotion 40, ForeignGenericEmbedMethods 19, LocalDefinedPromotedMethods 21, NilEmbeddedPointerAddress 47, MethodValueDerefReceiver 24, TypeParamArrayConstraint 181.
- OPEN, loud, C2's: J528 does not know another package's unnamed struct that this package spells itself (a func literal's parameter): CS0426, CS0029. Proposed to C2: `v.importedStructLift(st) == "" && v.isLocalImplType(elem)` in foreignUnnamedStructOwner.
- Group 17's checks are queued at 55dda2fd45, tag 29. GenTests there 1,354 of 1,354.
## Group 18
- C2 a91637accc (J532): clean. P1 6bd1065f97 (77 in part, "Fixes #216"): position maps in crypto/tls and net (three systems), written anew by the library's conversion; the rest merges clean. It reads the thunks that J517 writes: KeepAlive is .NET's and does not count. `[GoWrapper]` is not `[GoFunc]`: a method value stays the converter's closure. Three rows get the union's GoWrapper names; comment census renewed.
- NOT in: C2 0a7f066fc1 (J528's form, asked COORD 12:37), C2 b09df29fec, C3 7e6e99d20e/9198f4c3d0/5f076a914d, P5 e6fd36af61 (76), P1 8a5845d98f (150), i9's branch (J514, trim, J510), C4's 73, P5 605eb08878 (J533), R 7a3ff7e601 (J429), P2 623d956ee1 (J507).
- C2 0a7f066fc1 (J528), b09df29fec (J535): clean. COORD: P2's J507 (c0917f3206, 623d956ee1) does NOT come as it is; a new form follows, a list of modules that were run, and J253 still goes with it.
- Group 15's library at de834631e5: seven files, all of runtime (P6 73a99b3765), adopted since in 9a400f3681.
- Before the master that takes {#id} from the headings (COORD 28 Dec 12:54): run his line on the union, and on base, ours and theirs of KnownIssues.md at each later merge.
- **C3 7e6e99d20e (unique) meets P2 2d23aeff93 (J524), nothing for git to see**: J524 keys a weak pointer to an array by the array's storage; C3 lets unique's values off the tie to that storage because a stack slot may keep it. Together unique's TestHandle fails for testIntArray and testStringArray. Take commit d45f13597c: ArrayOwners.Exempt remembers the variable, KeptPointers.KeyOf names it. unique's own tests: 27 validated.
- R 7a3ff7e601 (J429), H 9f8d2ec90e, P5 605eb08878 (J533): citations and one page. Row GenericNilArguments takes 67's form. master 63a3f2b70b (headings, commands in quotes).
- Rows of 77 equal Go: DeadlockAsleepShapes 36, DeadlockNearMisses 21, DefinedPointerStorageReinterpret 59 (run as programs: they start themselves), DeferCallOrder 19, DeferGoManyArguments 79, GoDeferSpread 79, PromotedPointerEmbedDeferGo 43; a probe of 77 with J517's thunks, 11 lines.
- Group 15 at de834631e5 complete: GolibTests 4,551 passed, 0 failed, 102 skipped.
- After a library package's cure run that package's OWN tests on the union (go2cs -tests -test-action all): the rows did not see unique's fault.
- P5 e6fd36af61 (76): clean in code, J529's text is the rehearsal's own; LaterValuePanics takes GoWrapper names and the receiver form. Three files of C2 (foreignUnnamedStruct.go, its test, testInlineArrayReceiver_test.go) lacked the licence header: 9258d6db19.
- The library after 77: crypto/tls/package_info.cs, net/{darwin,linux,windows}/package_info.cs adopted.
- Group 17 at 55dda2fd45: GenTests 1,354; go test the four citation tests and TestLicensingConverterHeaders, cured in 9258d6db19.
- 77's rows complete: RecoverAcrossPackages 73 lines, RecoverDeferredFunction 89, RecoverThroughFuncValue 53, UintptrEscapesArguments 23 equal Go; golib's recover, defer, frame and deadlock tests 316 passed, 7 skipped.
- Group 16's comparison with Go did not run (disk under the runner's floor of 25 GB): its rows are in group 17's list.
- The joint of unique and J524 (d45f13597c): golib 101 passed, none failed, the new test AnExemptArrayIsKeyedByItsVariable among them; unique 27 and weak 9 validated against go test; UniqueMakeHashes 16 lines, WeakPointersOfConvertedPointers 133 equal Go.
- J429: CallerViaCallDepth 11, MnParkedCallers 33, LiteralFrameNames 8 equal Go. J528 with 0a7f066fc1: ForeignUnnamedStructInterface 21, and the probe.
- x/sys v0.51.0 with its own tests at the converter of 23a0209769, with J532: cpu, execabs, mkmerge, mkwinsyscall validate; unix builds and fails three: TestReadvAllocate and TestWritevReadvAllocations count allocations, TestTimerfd reads a slice header as a number, a slip in the Go test (P2, 26 Dec). x/net waits for disk space.
- LaterValuePanics 420 lines, GenericNilArguments: GenericNilArguments EQUAL (25 lines, exit 0)
- P1 8a5845d98f (150 with Pair): clean; GenericNamedPointers 73 lines equal Go. master 2dcb6be70e does not register internal/repoguard/docsTableCells_test.go in go2cs-src.projitems: 4c005ac039.
- Group 16's library at 9a400f3681: no difference.
- P4 b2fd6a166f (go-sdk's tests build): cherry-pick, a8524e4941; shapeWitnessValuePair.go takes the union's code and P4's guard. R 9f90edd1fa: one sentence for J429.
- OPEN, COORD 14:02: go.sync's WaitGroup lost IGoDeepEquatable with 66 (R cc04812d93); R brings it back. P4 cures a silent fault under go-sdk: unsafe.Pointer(v.Pointer()) and v.UnsafeAddr() hold nothing.
- WAITING for COORD's word (14:02): P6 b9bd82fcaa, P2 1896f0794e (with J507's next commit), C2 40d268fb1a (J540), 4d1b5f2fea (J523), R 62575e4d89 (168 in part), G 171b2bb805 (J531; build it beside C4's SwitchValue), C4 69c9302d2f. Not yet: C3's J530 (a nil map over zeroed memory) and J525.
- P4 b2fd6a166f on the union: the converter's tests on shape witnesses, module tests, constraints and caches pass (a8524e4941).
- C4 69c9302d2f (152): clean. master 00fee2e2c2 registers docsTableCells_test.go itself.
- Group 16 at 9a400f3681: GolibTests Failed:     0, Passed:  4551, Skipped:   102, Total:  4653; library none; its rows beside Go are in group 17's list. AliasInConstraint equal Go (2 lines).
- caddy on a quiet box, 28 Dec 14:19: union a8524e4941 130 and 125 s, 1.26.12.2 107 and 110 s: about 17 percent more, spread over the packages. The table above was made under load.
- P6 b9bd82fcaa: clean beside J524. OPEN (COORD 14:27, must fix): uintptr(&o.Rows) - uintptr(&o) is a huge number on the union, 0 in Go and 1.26.12.2; P6 has it.
- i9 b21328f9d9 (trim and J514 on 55dda2fd45): dry merge on 37b96d090b clean; waits for COORD, proposed first of group 19. Re-cite after it.
- COORD 14:32: i9 b21328f9d9 is taken, after its runs; if a seat moves the generic pointer classes (P6 next, G J531) much, i9 goes in before it.
- master 176f855f8e. C3 c33c04d69c (J525): slices-and-arrays.md keeps P6's paragraph and C3's.
- caddy, processor seconds of one conversion under load: 1.26.12.2 204 and 199, group 6 214, group 12 206, group 15 203, group 18's start 210, a8524e4941+ 212. That is noise of 5 percent and names no group. The 17 percent are clock time on a quiet box, so they lie in work that waits (a lock, a serial part): to be measured by the clock, by turns, on a quiet box, and with the profile.
- WAITING: P6 1010f70f85 (70 in part, J526, on 73a99b3765). P6's words for the join (14:42): ж.StringHeaderBox.cs takes P6's NumberFor, DataBox and the comment above s_dataIsNumber, and the comment on P2's IsCurrent() loses the copies; ж.FromNumber keeps both this and b9bd82fcaa (resolveBeside first, then the panic). ComputedNumberTests.AtTheEndItIsAPointerToNoElement and InlineElementPlaceTests must both pass.
- KnownIssues.md: the entry on the lost recover stands twice at 335d557c4d; it goes with P1's join (d965aec6da's lane), else take it out by hand (COORD 14:40).
- P6 b9bd82fcaa beside J524: InlineArrayWholeUses 501 lines, WeakPointersOfConvertedPointers 133 equal Go; golib's tests on places, views, tokens: Failed: 0, Passed: 917, Skipped: 19.
- J525: InlineArrayNamedTypes 53 lines equal Go.
- G 171b2bb805 (J531): clean. R 62575e4d89 (168 in part): bigmod's position map is R's. ArrayZeroComparison's golden: 9a3d77841f (issue 154). x/sys with J525: as before, three tests of unix.
- **Group 18 is closed at b76344f080**, tag 40. Group 19: i9 b21328f9d9 first, after COORD's word; then P2 1896f0794e after J507, C2 40d268fb1a (two goldens to come), R bb04f0062f, 1e9e9abe45, P4 f0ba503380 (by commit), C3 5ff8919524 with e561ac22b1, P6 1010f70f85, C4's 73.
- caddy's 17 percent, by profile: the serial part 43 s to 56 s; 9.4 of the 13 are two walks over the whole load, normalizePointerWordDerefsInLoad (001c483e2f) and normalizeNoEscapeIdentitiesInLoad (652ee5977e), P2's of 27 Dec. Trial on claude/c1-load-walks-unsafe, ae6fada247.
- Group 17 at 55dda2fd45: 2,526 rows, one changed (ArrayZeroComparison, renewed), 57 of 57 beside Go equal, group 16's rows among them; integrity 0 for group 18.
- J540: take C2 34fe8609e8 (on 40d268fb1a; the golden as before), group 19, after COORD. J542 of C2 follows. GenTests at b76344f080: 1,355 of 1,355.
- TypeSwitchHeldValues 40 lines, ArrayZeroComparison 18, equal Go at b76344f080.
- claude/c1-load-walks-unsafe b4b099d6bb, ae6fada247: P2 has read them (15:17), complete by his reading, to go in with my name once caddy's and bsoncodec's output is proved the same. isCommittedPointee and isInterfaceHeaderView: P2, with J536.
- The rows for Windows (22 that a check on Linux skips) are to be converted for windows/amd64 with each group: winrows of 28 Dec, one commit after b76344f080: J517's lines in WindowsForeignStructFields and WindowsPointerOutArgument, 18 project files.
- 168 on the union: crypto/internal/fips140/bigmod validates with its own tests, 79, 4 skipped alike.
- **Group 19**: the load walks (claude/c1-load-walks-unsafe with its test), before i9's branch: converter only.
- Group 17 at 55dda2fd45: library no difference.
- WAITING: P6 4b38a474ed (67, three forms, on 73a99b3765; the needless box of a pointer parameter goes with it). P2's J536 and it both change ж.InterfaceHeaderBox.cs: P2 takes P6's InterfaceCommit as it is, its own part is the static constructor and the two helpers beside Commit's callers.
- Group 18 at b76344f080: GenTests 1,355; go test the four citation tests and TestCommentParityCensus (two functions hand-written now, renewed at 93f4cabcdf).
- Group 19 so far: master 3a689eb862, C5 b09fa2a4a8, i9 b21328f9d9 (only DRAFT-news-next.md met: both). Rows to run there: all headers, all that i9 names.
- Group 17 at 55dda2fd45 complete: GolibTests Failed: 0, Passed: 4585, Skipped: 102. GenTests with i9's branch, 2db762ca35: 1,355 of 1,355.
- i9 b21328f9d9 at 2db762ca35: golib's tests on headers, registration, trimming, shared code, interfaces, inline arrays 946 passed, 13 skipped; HeaderStoreCommits 105 lines, HeaderReadBack 49, UnsafeWordHeaders 55, InterfaceWordNumbers 148 equal Go; C5's converter tests pass.
- i9's merge was taken back (b69369b4bb) and put in again the same hour; in the real union it is one merge. OPEN, C2: linux-arm64, 0b35c8cc34 (issue 140): GoTargetOS named alone gives the library amd64; GoHostTarget.props, cgoRoute.go:1861, moduleConverter.go:1301.
- R bb04f0062f (66: WaitGroup states IGoDeepEquatable again): clean. The pack of 364 packages finds no other break with 1.26.12.2 (COORD 16:03).
- H f02dbd330f (162, the rest): EscapeRegistryGenerator.Reach: both registrations of a func (variadic, FuncMethodSourceGenerator) under !open. The page entry of the generic decode: H's Fix text with "1.26.12.2 or earlier".
- C3 5ff8919524 (J530, first half; fixes 234): the entry on the store of nil stands on master too, C3's is the longer one, keep one. e561ac22b1 follows after COORD's word.
- R bb04f0062f: sync's own tests validate, 48; AtomicValues equal.
- WAITING: i9 c80a5afc39 (ilc in a container with little memory), on top of the trim, after COORD's word.
- Group 18 at b76344f080: rows 2,535 ok, none changed; H f02dbd330f on the tip: GenTests 1,368 of 1,368.
- Group 18: all 23 new rows equal Go, run singly at tips between 55dda2fd45 and 46b2189489 (the runner refuses below 25 GB). Library: one file, bigmod's package_info.cs, the position record of nat.go; to renew after R 62575e4d89.
- H f02dbd330f and C3 5ff8919524 on 46b2189489: golib's tests on bytes, native memory, reinterpretation, shared code, censuses 593 passed, 24 skipped; NilMapAndChannelOverBytes 11 lines, InlineArrayWholeUses 501, HeaderStoreCommits 105 equal Go.
- R 1e9e9abe45 (signal row): clean. MUST FIX, R: on macOS the row dies in about every second run, 0edf850134's Exec (SIGPIPE).
- C3 e561ac22b1 (J525, J530 whole; fixes 222 and 234): only KnownIssues; the matrix entry stands on master too, C3's stays.
- P4 f0ba503380 (J539; fixes 237): cherry-pick, clean, goldens hold.
- R 782291bea5 (65; fixes 65): three pages. J465, 66 and 65 are in one tree at 80b14d6d09.
- FOUND by reading P4 f0ba503380, older than it: reflect.Value.Pointer and UnsafePointer refuse no wrong kind (Go panics by name), silent; asked COORD at 16:55 whether C1 cures it.
- R 782291bea5: sync 49, internal/sync 106, sync/atomic 108, unique 27 validate; the disclosure of TestMapClearOneAllocation is orphaned.
- C5 f069558656, master 04686fde46, C2 8dd97b2f28 (J546; fixes 236), i9 c80a5afc39: clean or pages only.
- P6 4b38a474ed (67, three forms): i9's trim moved the commit of an interface's two words to InterfaceHeaderShape.Commit (static, with variable and type), which P6's InterfaceCommit was made for: keep i9's, take InterfaceHeaderBox.cs as it is, let InterfaceWordsBox.OnHeaderStore call it, and since the box is a HeaderViewBox set m_read and call Stale() after the commit (and Stale() before a refusal). "InterfaceCommit" leaves golibNamespaceNames.go and pointers.md. closureRepointedParams.go: headerStoredThroughParam OR foreignStructReadThroughParam, boxed only where assigned AND named by a literal.
- J547 (C1, 6cf16e5296): reflect's Pointer and UnsafePointer refuse as Go; P4's emission is v.PointerPointer(). reflect 451, internal/fmtsort 3, fmt 62, encoding/json 550, hash/maphash 66 validate.
- Group 19 = 23c4abedfd: rows 2,540 ok, three files renewed at b75d86d759 (NilPointerToReference under P6's rule, SyncTypeFields' project file).
- Coming: C2's J542 changes 287 forwarder lines in 113 package_info.cs: take ours and run the script C2 names. C2's sentence for the news of 140 (mail 16:58).
- P2 d5b685500e (J536 branch): isCommittedPointee 2.2 s -> 0.8 s; measure caddy with it.
- MERGE MESSAGES of the real union (COORD 17:31): "Fixes #234" with C3's J530, "Fixes #222" with J525, "Fixes #237" with P4 f0ba503380, "Fixes #236" with C2 8dd97b2f28, where the lane's own commit does not say it. In the rehearsal the next merge message carries what is missing.
- C3's 70,423 random checks of places and pointers at bd501a8382: 1,909 and 879 better than 1.26.12.2, 22 from right to wrong; P6 has them (COORD 17:31). MUST FIX, with P6's rule of places.
- Group 19: every one of its new and changed rows equals Go, run singly (the last six at b75d86d759). GenTests 1,368.
- Group 20: i9 228d66a614 (GO2CS3007) and C2 21b04ae865 (140 on Arm64) clean; P5 89bf936c4a (J537, fixes 229) KnownIssues and NEWS only; master e53826e905, whose merge carries Fixes 222, 229, 234, 236, 237.
- C2 21b04ae865 evaluated as on linux-arm64: nothing named arm64; GoTargetOS=linux by -p or in the environment arm64; darwin alone amd64; both named as named; amd64 alone amd64. So the red cgo leg is cured by evaluation, the smoke tells.
- P5 89bf936c4a: DeferGoAddressedOperand 129 lines and the five older rows on defer and go equal Go.
- Coming after COORD's word: C5 6d6ce01bf6 (J553) on f069558656, R e51c87a535 on 170039a751 (macOS), C2 40a29addf2 (J551), C3 ff74cd151f (J552), C4 73 and 142, P2 J507, P1's one load.
- G's clock on the walks, windows/amd64, quiet box, client-go/rest v0.37.3, 663 files, six rounds: 1.26.12.2 145 to 151 s, b76344f080 157 to 161 s, with the walks asked only of files that import unsafe 151 to 152 s. Left: addressTakenPointers 2.0 s, selectModulesPortableFiles 1.4, liftUnplacedAnonTypes 0.9 (processor time).
- Group 19 at 23c4abedfd: library no difference.
- Group 19: go test only the four citation tests.
- C4 0068cf9467 (142): KnownIssues only; afterwards convert FuncConstraintForms (inplace takes the dynamic witness). P1 d965aec6da: DRAFT-news-next only. C3 ff74cd151f (J552): KnownIssues; hashtriemap.cs merges by itself beside R's 65 and is right.
- The entry on a recover lost across packages: cured one stays, the open copy out (22db325bd2).
- A new entry at the very top of KnownIssues (master 47fb23bb54) goes first.
- Group 19 (23c4abedfd) complete: GolibTests 4,626 passed, 100 skipped.
- With C4 0068cf9467: TestForeignValueConstraintWitness and TestTestsRecurseVariantsUseProductionsWitnesses to the dynamic witness of a func type (e3e99a89c1).
- P1's one load at dbbfd9d2e5 (same converter, GO2CS_RELOAD_PACKAGES=1 against none): the same bytes, bsoncodec 101 files, gin 1,185, caddy 1,373; gin 102 -> 62 s, caddy 106 -> 62 s. Caddy by turns on a quiet box, two rounds: 1.26.12.2 101 and 100 s (processor 183, 182), the union 63 and 63 s (79, 78).
- P1 one load, peak memory on caddy, largest process: 1.26.12.2 2,221 MB, the union 991.
- Group 20 checks run at e3e99a89c1 (tag 42).
- WAITING: P2 9ea8f9b898 (J543, constant shifts past int32; replaces ffd2b7aa9d), P2 ef13496ed1 (J507), C2 40a29addf2 (J551).

# FOR THE NEWS: the speed of -recurse (COORD 28 Dec 18:37)
- **Converting a module is faster and takes less memory.** `go2cs -recurse` loads a module's packages once and not once for each package. caddy converts in 63 seconds where 1.26.12.2 takes 101, with a peak of 991 MB of memory against 2,221.
- client-go, 663 C# files, on Windows (G, a machine with nothing else running, six rounds by turns): 1.26.12.2 143.5 to 146.0 seconds, median 144.1; the union at 5dd4316fc5 69.3 to 69.7, median 69.4. So two large modules on two systems: caddy 101 to 63, client-go 144 to 69.
- The C# is the same as with a load for each package (`GO2CS_RELOAD_PACKAGES=1`): 2,659 files of caddy, gin and mongo-driver's bsoncodec, byte for byte.
- Measured on linux x64, 4 cores, 15 GB, by turns, two rounds; processor time 183 seconds against 79.
- A single package, and the standard library's own conversion, gain nothing from it.

- Group 21 begins: P2 ef13496ed1 (J507) at 4fe0644eae. asmStubSummary.go loses finishRun (C5's in unlistedImports.go stays, with takePortableOffers); conversionDriver.go: packageToConvert first, then loadPackages/loadPackagesOf, no portableSelectionAt; moduleConverter.go: P2's loadClosure, sharedClosureLoad(closure) then reportPortablePackages; closureLoad.go without its second load; closureLoad_test.go on followFixture and listPortable.
- Group 20 rows at e3e99a89c1: 2,557 ok, four goldens behind by J547, renewed: PointerVariableNumberRefused, ReflectArrayOverSlice, ReflectNewAtSlicePointer, UnsafeWordHeaders. They go with J547 in the real union.
- J507 on real modules (4fe0644eae): fzf 0.77.0 (233 files) and a program over wazero 1.8.0 (349) the same bytes with one load and with a load for each package; both converted from the modules' portable files; the wazero program equals Go, fzf -f equals Go in seven searches, exit codes too.
- R e51c87a535 (macOS: a signal goes to ignored once) at 3842983a24, clean, syscall and runtime compile for darwin/arm64; MUST FIX of the signal row cured by COORD's loop, 80 of 80.
- C2 40a29addf2 (J551) at 0e776ee9c4, clean. Its commit lacks "Fixes #239": into the merge message, with 222, 229, 234, 236, 237.
- Rows on Linux at 4f650fb249 (COORD, hosted): every program right, red only J547's four goldens.
- Group 20 at e3e99a89c1: library no difference, GenTests 1,368.
- MUST FIX still open: J556 (R: an array sliced doubles its function's frame), J544 (P5 c3656d2d3d, waits for rows), J545 with C4's 73, P6's rule of places (22 of 70,423).
- C4 8e4bca40cf (73 whole, J545) at ac206a60b3: hashtriemap.cs, store holds only `types` of C4's fields, Clear AND installKeyHash carry it; visitIdent and visitTypeSpec: goTypeArgsAttr + definedShapeAttr; KnownIssues: C4's text for the entry on a slice over a defined interface type, G's lines on the cost of a type switch stay out of the text (they are in the merge's log) and must be looked at. Own tests: sync 49, internal/sync 106, encoding/gob 106, unique 27, reflect 451, reflectlite 30.
- Group 20: go test only the four citation tests.
- WAITING: C2 65e4a9aa65 (J542, log lines): take ours in package_info.cs, then docs/phase4/data/j542-forwarders/mark-forwarders.py over src/core prod, src/core test, src/tests prod, also where nothing conflicts.
- The next release is 1.26.12.3 (COORD 19:20). Entries that say "1.26.12.2 or earlier" and "the release after 1.26.12.2" stay right.
- After C4's 73: G's paragraph on the cost of a generic type switch goes into the open entry on generic code (5dd4316fc5); G asked to measure again.
- Group 20 (e3e99a89c1) complete: GolibTests 4,626 passed, 100 skipped. COORD's hosted rows there: Linux, 1,838, every program right.
- The release smoke at C2's 21b04ae865 (on 46b2189489): green on five systems, the pack with the comparison against 1.26.12.2 and cgo too.
- P5 c3656d2d3d (J544, fixes 235) clean; P2 9ea8f9b898 (J543, fixes 231): the entry stands on master too, P2's stays; master 70b836d391. Tip b6329a8cd2 = group 21.
- C4's 73 at ac206a60b3: golib's tests on types, maps, channels, interfaces 1,144 passed, 21 skipped.
- MUST FIX left: R's J556, P6's one rule. Coming: G f605e41295 and 905331e5a0 (J531; its page paragraph conflicts, take ours).
- C4's 73: its 22 rows and SyncMapNewestKey, SyncTypeFields equal Go at ac206a60b3.
- Group 21 at b6329a8cd2: PointerMethodConstraint 64 and ConstSubexprOverflow 43 lines equal Go; COORD runs rows and golib on Linux and Windows. Coming after COORD's word: G's two of J531, C2 65e4a9aa65 (J542), C5 2afaac3c06, C3 0d48ba902d, C2 14746d9982, C4's rest of 148 with J560.
- G 905331e5a0 (J531, generic switch) at 817e6f607a: page: G's numbers into the open entry on generic code. golib at b6329a8cd2 green on Linux and Windows (COORD, hosted).
- MUST FIX: R's J556, P6's one rule, C3's J568 (828774cb3f: a step back of J530's second half, a pointer to a struct with an array of arrays through reflect refused by name where its package views it through unsafe). C3 also: 52ce73f5c9 (J550, fixes 238), 0d48ba902d; both add a line at one place of go2cs.slnx.
- Group 22: G f605e41295 clean; C2 65e4a9aa65 (J542, fixes 232) clean, then mark-forwarders.py: nine lines of WitnessEveryParameter, nothing else; all 81 touched rows convert as committed. H 4a7ccc3077 (J541): os-matrix.yml, both Arm runners 1.5 times but not for behavioral-trim. P2 467b2bdd1e: finishRun in unlistedImports.go says unknownPortableNames too. Tip cfc162b8a1.
- C5 f53daa1717 (whole; fixes 240) at af59d9ef61: DRAFT-news-next both; finishRun: P2's three texts in the first Print, then C5's two summaries. P2's removeReplacedOutputs deleted what C5 sets aside: out, setAsideStaleOutputs covers both directions of a choice of portable files; for test files, which C5 leaves alone, setAsideReplacedTests (portableFiles.go) sets aside, moduleTestsDriver.go says it after phase B; the reason "gives way to the module's portable Go files" (setAsideOutput). TestPortableFilesReplaceAssembly's stand-in needs the closing line of a converted file.
- Group 21 at b6329a8cd2: rows 2,571 ok, GenTests 1,368, go test: the four citation tests and six guards, cured at c182781ef0; they belong to C4's 73 (channelArrow_test.go header, handown-unheaded.txt two rows, value_impl.cs IsNilPointer, section11AttributesGuard_test.go isDelegateLine) and to J507 (ConvertingAModule.md quotes "-module-portable=example.com/sum").
- MUST FIX: J556 (R), P6's one rule, J568 (C3 828774cb3f), J569 (C5: a user's own .cs beside the converted ones). C4's d5915662ee only with claude/c4-fix-method-of-another-package.
- J571 (C1), a step back of C4's 73: a record in package_info.cs named a foreign type by the source file's alias (Δos.Signal), CS0246; cured at 7ade46a3d6 (recordCarrierTypeName over shapeWitnessDeclType; delegateShapeAttr keeps the file's spelling), row ChannelDirectionInTypes with Foreign.go and internal/inner, 279 lines equal. The library's four files of C4's 73 are committed with it: database/sql, internal/singleflight, net/http/h2_bundle.cs, os/signal. In the real union they go with 73.
- Group 21 complete (b6329a8cd2): GolibTests 4,643 passed, 100 skipped; library those four files.
- C3 0d48ba902d: go2cs.slnx only. KnownIssues: G's numbers for a generic switch (40 and 53 ns, third case; 41 and 61 were a program with an interface type of its own; the cause is 4d480c451c, issue 98, not 73). Tip 242f33c94a = group 22, checks run, with a build of the library for all five targets (libbuild.sh), which COORD wants once before the freeze.
- Group 22: GenTests 1,373; log 24, log/slog 228, runtime/debug 8, errors 80 validate.
- WAITING: J568 is b475b1c6a4 now; C2 14746d9982 goes in when C2 writes READY; P2 e18c9541ba only where it has more than af59d9ef61; P1 03e5ba3053.
- READY and in their runs (COORD 21:27): R 8d03ee4afd (J556), C5 8290a7f8c8 (J569), C3 b475b1c6a4 (J568); P6's one rule in its last gates. P5's entry for J566 and J567 comes over master.
- Group 21 hosted (COORD 21:28): all rows on Linux and Windows green, none red; the native smoke at 66a2d2a146 green on five systems.
- Group 23 begins: C3 52ce73f5c9 (J550, fixes 238): the entry of the byte view stands on master too, C3's stays, among the older versions; i9 95d02f5d63 (behavioral-trim, mode all) clean; P1 03e5ba3053: bigmod's package_info.cs is P1's whole, the converter writes the same.
- J568 is not ready: a guard of golib (two static tables per type in GoArrayShape`2); C3 moves them.
- P1 6e27e20590 (fixes 50, 147, 150) at dab335f637: source-generators.md, two line numbers; then ParameterizedInterfaceAdapters/lib gets J542's mark on one forwarder (the converter writes it; mark-forwarders.py does too). 240 rows on generics, witnesses and adapters convert as committed.
- COORD 21:34: larger groups, one round of checks, rows on the hosted machines at the commit I name.
- Group 22's own run stopped (load 32 on 4 cores); its commit is in group 23, and its rows run hosted. Done of it: GenTests 1,373, integrity.
- Group 23 goes on, one round for all (COORD 21:59, 22:01, the cut for 1.26.12.3): R dd9f657cae (J534; KnownIssues, prometheus: R's text, which has the cure), C5 8290a7f8c8 (J569, fixes 243) clean, C2 8c19050663 (J454, fixes 194 and 215, 208's half): TypeGenerator.cs, P1's 6e27e20590 and C2 both write the shells' where clauses from the symbols; C2's ShellConstraints stays, it keeps the text of a constraint that does not resolve; P1's inline form goes. H 5dc25cbe08 clean, R 8d03ee4afd (J556) clean, P4 f955cc06d5 (J554) cherry-picked (0bd622994d).
- Master 32d72cd88a: KnownIssues, weak pointers: our Fix AND master's paragraph (Value later than in Go), both comment blocks. Limitations.md: master renamed the headings; on assembly in a module ours stays.
- All 1,873 rows convert as committed at 0bd622994d, the 22 Windows rows with GOOS=windows. Own tests: bigmod 79, crypto/rsa 590, math/big 249, fips140/rsa 123; golib subset 1,070.
- Tip 5fc18eb4a1 = group 23. STILL TO COME for the cut: J568 (C3 cea2c9d4d6), P6's one rule, C5 61dafd1256, R bd05469e70 (106), R eda0136ebe (J549), C4's J560 with 148, J557 with J559, G's map cure.
- R 5a612e71ce (roster, sync 49 and 8) at c051d13760, clean; the badge in src/core/sync/README.md follows by hand (the converter writes it from docs/validation/current/sync.md): in the real union too.
- COORD lets into the cut by tomorrow noon: P2's J575 (a constant past 32 bits shifted into a uint32) and P4's J555 with J576 (-tests, package variables of test files).
- Rows and golib of 5fc18eb4a1 run hosted on both systems (COORD 22:31).
- Group 24 (COORD 22:38): C3 cea2c9d4d6 (J568) clean. R bd05469e70 (fixes 106) meets P1's 1374f71a73, both cure unix.Auxv: ONE form, R's bridge GoLinknameGetAuxv with the vector from libc where the file may not be read. By hand, git does not say it: getAuxv is `internal` again in runtime/{darwin,linux,windows}/runtime.cs; P1's TestRecurseLinknameAuxiliaryVector and RuntimeBootstrapConstantsTests ask through the bridge; manual-conversions.md loses P1's paragraph "needs no bridge"; KnownIssues keeps P1's entry on unix.Auxv, R's is about the arm64 registers only; handown-unheaded.txt without unique/canonmap_impl.cs; RuntimeAuxv.csproj from the union's converter. 616a21ae77.
- C5 8290a7f8c8 moves the file-name rule of go2cs-gen into IsUnmarkedSourceFile: TestConvertedOutputNeverMatchesHandOwnPredicate was red, re-pointed at 4ffe8b508c (it goes with C5's seat in the real union).
- C5 61dafd1256: DRAFT-news-next.md, both sides stay. Tip 26bf182c4c.
- Own row checks: RuntimeAuxv 6, RuntimeLinknamePull 39 lines equal.
- Round at 5fc18eb4a1: the library equal on five targets; go test: citations, plus the file-name guard (4ffe8b508c), TestInternalTestPackageInfoSeedAnchorsBridgeClass (C5's TestSecondConversionWritesTheSameBytes leaked state: isolateConverterPathGlobals) and the comment baseline (renewed): both in the commit after 26bf182c4c.
- COORD 23:00: C5 b0b344de78 goes into group 24. Coming before noon Central: C4 384ea645a3 (J560 with 148, fixes 242), P2 b3ed4254b1 (J575), G d802dbd5c9 (map keys), J549, J548, P4's J555 with J576, C4's J557 and J559, P6's rule. Rows once, at the commit of the whole group. P1 writes the release's documents from these notes; R tries each cured issue on the tip.
- C5 b0b344de78 (22ac39822e) and i9 085cf7d7a7 (J577, fixes 246; 88318c942e) clean; master 4502231336. All 1,875 rows convert as committed at 26bf182c4c. AssertKeptMembers 21, NilValueMethodDynamicShell 62 lines equal; GenTests on proxies, shells, literals and own C# files 122. TrimMode=full itself is i9's native run, not read here. Tip 12d90f2e29.
- Group 23 (5fc18eb4a1) is GREEN hosted, rows and golib, Linux and Windows (COORD 23:49). Here: library equal on five targets, GolibTests 4,658 passed, 0 failed, 102 skipped; GenTests 1,392; own tests sync 49 + 8, runtime 11,095 + 66, runtime/pprof 148, runtime/debug 8, runtime/metrics 2, testing 83.
- Group 24 goes on: R b23df377ed (J549, fixes 241), H 297b5b3b79 (J548): citations only, KnownIssues by entries; G d802dbd5c9 (map keys) clean. Tip b91b3bc7d3. Still to come: P6's rule, P2's J575, P4's J555 with J576, C4's J557 with J559, J560 with 148 from P1 (no "Fixes #148").
- Together at 2c90f4352f: MathFusedBits 33, ReflectInlineArrayMatrix 24 lines and six rows on arrays, structs and maps equal; golib on keys, signals, inline arrays, processor features 292 passed; own tests math 76, os/signal 30, internal/cpu 9.
- Master 5d34cf300d. P4 by commit: d8c2a42f89 (J555; main.go, one insertion of each side at one place, both stay), ae2a38018f, ef13c8ec0c (J576, fixes 247; Limitations.md, a line number). Converter tests on modules, tests and seeds pass. Tip 492140791b.
- The library BUILT at 5fc18eb4a1: linux/amd64 and windows/amd64 363 assemblies, 0 errors, 16 minutes each.
- Times of one round on this box: library converted beside go test 27 min, GolibTests 22, GenTests 3, own tests of six packages 29, library built 16 min a target.
- Group 23's round is whole: the library builds for all five targets, 363 assemblies, 0 errors.
- Group 24 goes on (COORD 01:12, 01:25): C2 34fe8609e8 (J540, fixes 230) and 4d1b5f2fea (J523, fixes 223), which COORD's list had lost, clean; P2 8044099d1b (J575 whole, fixes 245): its text of the entry whole; H 446fb2a84d: the comment baseline renewed at the tip (abe0e79b55); P3 5fb728cc56 (J564) clean; C4 887609e1f3 (J557, J559) clean, 35035d3afa. gofmt's test is green at the tip.
- All 1,878 rows convert as committed at abe0e79b55. Equal Go: AssertKeptMembers, ConstShiftAtOperandWidth 30, CrashFramesAllGo 66, ForeignUnnamedStructInterface 27, MathFusedBits, ReflectInlineArrayMatrix, RuntimeAuxv.
- STILL MISSING for the cut: P6's one rule, J560 with 148 (P1); J523's runs are to be read.
- P6 66b6578b75 (one rule for places) is READY, waits for the reviewer and COORD. TRIED on 35035d3afa, branch claude/c1-trial-p6-one-place 1bf54e169b (a trial, not to be merged): no conflict, golib's tests on pointers, places, keys, arrays, unsafe, weak pointers 1,940 passed, thirteen rows equal Go. G's map keys (d802dbd5c9), newer than P6's base, ask the pointer for its hash, so P6's rule reaches them.
- Round at 35035d3afa so far: library equal on five targets; go test red only in the four citation tests; all 1,878 rows convert as committed, DefinedTypePromotedMethods 34 and PromotedForeignDepth 150 lines equal.
- R 84bb957918 (KnownIssues and NEWS only) clean: tip bfec20ff5a. Its code is 35035d3afa.
- Round at 35035d3afa is WHOLE and green: library equal to its conversion on five targets and built for five (363 assemblies, 0 errors each); GolibTests 4,671 passed, 0 failed, 102 skipped; GenTests 1,404; own tests runtime 11,095, runtime/debug 8, os/signal 30, testing 83, math 76; go test red only in the four citation tests.
- MUST FIX, all of the arrays that lie inline in structs (P1 is the gate, P6 cures, COORD 03:44): J579 (whole array read through a number from reflect); Addr().Convert to a pointer to an array type writes a copy; v.Slice().Convert == false; reflect.NewAt of a DEFINED array type loses the store; Value.Grow (old fault); on the one rule 66b6578b75: a pointer to an element is another one after the element's first field was asked as unsafe.Pointer. So 66b6578b75 does NOT go in as it is.
- OPEN, has no owner that I saw: P3's find of 03:43 (4c12b2c7a0, J530's second half): a zero-size array field of a defined type in a struct laid over bytes no longer BUILDS where it is read as a value, compared, passed or stored; loud, 1.26.12.2 built it and panicked.
- J560 with 148: P1 13a6b17670 (on C4 384ea645a3), one conflict in KnownIssues, both sides stay; P1's trial on 35035d3afa: 80 rows, 198 + 248 tests green. "Refs #148", no "Fixes". Waits for COORD's word.
- Group 25: P1 13a6b17670 (J560 with 148; fixes 242) 37846478da: KnownIssues by entries, "an assertion can call the unexported method of another package" goes to the cured ones; rows ForeignPromotionAtRunTime 309, SealedInterfaceThroughEmbed 166, PromotedForeignDepth 150, AssertKeptMembers 21 lines equal.
- CITATIONS renewed at the tip, 4b574def3b: 215 notes and 38 samples were stale, all repoguard tests green. Script notes47.py follows each note from the version it was written for; after later seats it is 15 minutes again. Text that had to follow the code: interfaces.md (method value past a hidden field: nonnilEmbed; the lambda only where the other package declares the type), generic-constraints.md (a sample whose tuple is still converted: fixedAndVariadic), pointers.md (setName, bigmod's rows), packages-that-do-not-type-check.md and ConversionStrategies.md (the warning ends with Go's own verdict), the glyph table (Tokenᴅ), box kinds (HeaderViewBox).
- DECIDED (COORD 05:05): the wide admission of inline arrays stays OUT of 1.26.12.3. R's claude/r-narrow-admission is a MUST and goes in LAST; no cure of J580; P6's rule and the trial merge wait for the release after. Before it: H's three twins of go.math, P2's in-place build, P3's small ones. No fixed hour for the freeze.
- WARNING for the merge to master: GitHub reads the closing lines of every commit that lands. These issues would close though they stay open: 100 and 120 (abf3d9eda8), 222 and 234 (4f650fb249), 238 (52ce73f5c9), 148 (e5a49c8b6a). The commits are pushed and stay as they are, so the issues are opened again after the merge. 226 has no closing line.
- Group 26: H 0df13c9298 (J548, go.math's three members again) 3935de56e5; P3 23849ca5e4 (J564's second part, CrashFramesAllGo, one sentence in Known issues) f43c991f31. Both clean. Waits: P2 8c44247ba3 for COORD's word on its runs; then P6's claude/p6-grow-and-convert; R's narrow admission (31d2d09e15 and what follows) last.
- TRIED together on 4b574def3b before the merge: H and P2: GenTests 1,405, GolibTests 4,677 passed, 0 failed, 102 skipped; MappedOverTwoGB 20, TypeParamWideIndex 63, UnsignedSliceBounds 80, MathFusedBits 33 lines equal.
- For converting rows with R's branch: go2cs.options of a row's top folder holds for its inner packages too (-inline-arrays=+...).
- Group 26 goes on: P2 8c44247ba3 (COORD 06:26; the C# consumer and GenTests on Linux green). To come, each after P3's reading: P6 claude/p6-grow-and-convert, P1 claude/p1-places-for-the-release (reflect's Convert; two silent step backs of 221's cure), R claude/r-narrow-admission last (f21abc64d3 now); then the citations once, and COORD starts the candidate's runs on that commit. Open again after the merge: 100, 148, 222, 238.
- Pages (COORD 06:26: every entry for Known issues comes here and none to master; what is there when R goes in, no later): P5 68bebca845 (nine entries: J558, J562, J565, J581, J585 to J587 and their like; "1.26.12.3 or earlier", their cures come later) e7cb1f72c4; P4 ef4f6b537d (J584, 59's entry put right), cherry-picked a35605cc9d. NEWS.md: one citation, ours. To come: P2's 13 entries, as COORD numbers them.
- P2 123e7d31b8, fourteen entries for the page of 1.26.12.3 (J582, J583, J588 to J596, J536; one more waits for a number): a115afb691. NEWS.md:1336 cites KnownIssues.md 10995-10999 now: set after R's merge, with the other citations.
- P2 c5b9234c00, one entry more (a shift with a typed count as a float) and J597: on top of a115afb691.
- P1 (07:10) asks for the way back on 221: claude/p1-way-back-221 575c28ff26 in place of claude/p1-places-for-the-release. If COORD takes it, 221 joins the issues to open again (closing line in 2d23aeff93).
- DECIDED (COORD 07:47): P1's claude/p1-way-back-221 575c28ff26 and not 83909c1867, when P1 says SEAT READY and P3 has read it; P6's small branch when read; R last, after it converted UnsafePointerFieldSyscall again on Linux. Open again after the merge: 100, 148, 221, 222, 238.
- TRIED: a35605cc9d + P1 83909c1867 + R f21abc64d3 (e80d8f7f63): all rows convert as committed, Windows ones too, but UnsafePointerFieldSyscall (its Linux emission); go test red only in one citation of NEWS.md. Trial with the way back a1a45e7efa runs.
- P6's small branch claude/p6-grow-and-convert 01178f0162 (four commits). TRIED with P1's way back and R in a tree apart: InlineArrayFields gets additions of P1 and P6 at the end of main(), both stay (converted, then throughUnnamed, intoGrid), converted again. With R's narrow rule `u.B[0].set(7)` keeps Frame out, so P6 is asked to write `u.B[0].X = 7` there.
- P2 6ebe00634b: two entries more (complex constants), numbers wanted. P6 d5e350cf3d is SEAT READY (its row stays inline under R's rule), waits for P3; no fifth commit (COORD 02:26). R ad0f63bb36: CLEAR by P3. TRIED: 423899dc3c + P1 575c28ff26 + P6 d5e350cf3d + R ad0f63bb36 = 233fc6f77c, runs on; P1's way back and R alone (a1a45e7efa): GolibTests 4,665 passed, 0 failed, 102 skipped, seven rows on arrays and pointers equal.

# WITHDRAWN from 1.26.12.3 (29 Dec): what above calls these cured does not hold for the release
- The wide admission of inline arrays (P6 abf3d9eda8, C3's J525 and J530) is a preview behind -inline-arrays=+...; by default a struct holds its arrays inline exactly where 1.26.12.2 did (R claude/r-narrow-admission). Open again: 100 (both entries), 226, of 222 the form with a whole use of the field; 238 as before, refused by name. Cured all the same: 120, 130, 234, 222's method on the field, J568.
- 221, weak pointers, cleanups and finalizers over a converted pointer (P2 2d23aeff93, J524, with d45f13597c): taken out, open again.
- To open again after the merge (COORD does it): 100, 148, 221, 222, 238.
- So no document of the release says that one of these is cured. DRAFT-news-next.md does not mention them (read 29 Dec).
- TRIAL of all four (P1's way back, P6's four, R's narrow rule on 423899dc3c), pushed as claude/c1-trial-four-branches 233fc6f77c, not to be merged: all 1,879 rows convert as committed, the Windows ones with GOOS=windows. With P1's way back and R alone: own tests weak 9, unique 27, runtime 11,095.
- P5 d0eea41c25 (J599, J600): 716b54d27c. P1's new branch claude/p1-one-place-two-views 2d84e9fc6c (on the way back; the cure for two pointers to one place in an inline array, J601) comes in place of 575c28ff26. Join of all: claude/c1-trial-join-2 18215e6744; InlineArrayWholeUses/package_info.cs needs P1's and R's records, converted again.
- PREPARED: claude/c1-trial-join-3 4359dfa9a8 = 716b54d27c + P1 f5247e22ee + P6 d5e350cf3d + R ad0f63bb36 + citations; code equal to 18215e6744, on which COORD's hosted runs go. The rehearsal branch goes forward to it when P3 has cleared P1 and P6.
- FOUND by reflect's own tests on join 3: they do not build since C2 4d1b5f2fea (J523). CURE: claude/c1-literal-type-field-access 316970526d (C1), on 4359dfa9a8; old in the plain form (1.26.12.2 too). It goes in with the last merges. No hosted run builds a package's own converted tests: COORD is asked to run the roster on the candidate.
- Read on join 3: GenTests 1,405; own tests weak 9, unique 27, runtime/debug 8, os/signal 30, testing 83, math 76, internal/unsafeheader 6, encoding/json 550; reflect 451 with the cure; library equal on five targets.
- P3 CLEARED P1 7c2418f863 and P6 d5e350cf3d (10:30, 10:32). THE CANDIDATE BRANCH: claude/c1-candidate-1-26-12-3 = join 3 + 2890d8e883 (row ChildProcessAttributes) + P5 d15f0cb724 (J607) + one sentence and one citation. To come: J605 (C1 316970526d) after C2's reading; perhaps P1's claude/p1-number-keeps-its-view (ntn190), COORD decides.
- J605 (C1 316970526d): all 1,879 rows and the library on five targets as committed, go test green whole. Waits for C2's reading. Library of join 3 BUILT for five targets, 363 assemblies, 0 errors each.
- P1's claude/p1-number-keeps-its-view 1fe6db00a1 is NOT to be merged: a22323d9a4 makes InlineArrayFields panic (Keys[1], an element of an array of arrays). P1 advises (11:44) the way back of golib's half of 100 and 120 to 1.26.12.2's rule (b9bd82fcaa, 828774cb3f, ac48feabad and what stands on them): the join turns right answers of 1.26.12.2 false in silence where a struct holds its arrays in an inner struct. COORD decides with P3's measurement.
- DECIDED (COORD 11:49): back, not forward. claude/p1-way-back-100 on 0406ce0b62 comes: golib's half of the cures of 100 and 120 out again, as far as P1's generator says; P1 names the rows, goldens and entries. Then J605 when C2 is clear. The roster on 316970526d: first parts green on Linux and Windows. GolibTests did not see the panic of P1's withdrawn branch (4,667 passed): only the row InlineArrayFields did.
- WAY BACK (29 Dec 16:40): the candidate is eb81fe9e9b (R's roster numbers and J605 are in). P1's tip ef15a6edbe joined with it: trial 92106e5baf (claude/c1-trial-way-back, hosted runs since 16:33) and 99c6f7eb55 (…-2: two citations on top). The candidate becomes 99c6f7eb55 when P1 is SEAT READY and P3 has checked it. Rows gone with it: ArrayViewBesideReferences, InlineArrayElementFields, ReflectInlineArrayMatrix.
- With the way back: 238 is open, 237 CLOSES (COORD 16:33) unless P1's gate finds an answer wrong in more than one round; its rest (a moved pointer from reflection kept alone) becomes an issue of its own from the entry a-pointer-moved-from-reflections-pointer-does-not-keep-the-variable.
- 29 Dec 19:00: the commit for the candidate is d3054267fdda197c02da5fdf49fb57c39da34698 (…-5): ad5c17a4c7 (merge of P1 93c14f32bf) + help text 5089ea138a + J615 entry. 237 is open again after all. Issues to open again: 100, 148, 221, 222, 237, 238; new issues from P1's two entries and J615.
- 29 Dec 21:40: d3054267fd is OPEN AGAIN, not the final commit. P1 found 93c14f32bf unequal in silence (an array field of an element of an inline array, struct over a slice). C1's step 020c483318 (claude/c1-element-field-source) cured that and lost three answers of P1's npl166: OUT. The join a19966cbf5 is dropped. P1's next commit: without ArrayOnMovedElement (395f8f5504) and without the libraries' half of 237. Then: join it to d3054267fd on a NEW trial branch, carry J616 over (9a3b49b2ac, claude/c1-page-j616; ask its program again), whole go test with -timeout 40m, repoguard with -count=1 (docs lie outside the module, "cached" says nothing), P3's two programs p3a and p3b, sets gq1, gq11 to gq14 (scripts gq.sh, gen/cmp.py). Issue 209 opens again with 237 and 238. The candidate branch stays at eb81fe9e9b.
- 29 Dec 22:20: the join is 59424758cd4ae36f38eff01df912c05ece3e5489 (claude/c1-trial-way-back-7): d3054267fd + P1 6ad5a2a066 and f8c0323880 + J616. Open again after the release merge: 100, 148, 210, 221, 222, 237, 238. ORDER OF WORK AT A MERGE: commit, THEN docsamples -recite (it reads HEAD), then repoguard with -count=1, then name it.
- 29 Dec 23:25: with P1's SEAT READY (P3's word is there, 23:09Z) the candidate branch goes from eb81fe9e9b to 0e65ff5b6e87a1af188083474ef3059f3eb9c31c (P5's J617 and J618, documents only, on 59424758cd), a fast-forward; then tell COORD.

30 Dec 02:31Z: COORD 022148Z. THE COMMIT for the candidate is now 8b59e721cb61b5804a215b4e4c3a7b7aabe27843 (claude/c1-page-192-234; docs only on 0e65ff5b6e), after P1's SEAT READY. 192 joins the issues the merge closes; 234 can close.

30 Dec 03:30Z: P1 SEAT READY 032218Z (f8c0323880). CANDIDATE MOVED to 8b59e721cb61b5804a215b4e4c3a7b7aabe27843. Not in it: P1's claude/p1-1-26-12-3-docs (09cad7658c, conflict in KnownIssues.md only, older than the way back) and the build number; recommended to COORD that P1 rebases them, waiting for the word. 210 is open for one half.

30 Dec 04:00Z: P1's documents: claude/p1-1-26-12-3-docs-candidate 04dd9f9cde (on 8b59e721cb, guards green here); two points open: KnownIssues.md:20 GO2CS2031 (P1 has it), PopularModules rows "(1.26.12.3)" were read on ef7fafba03 with the wide inline arrays. x/net own tests: candidate = 1.26.12.2 test for test; wide option cures all but BPF. Readings of 14 modules run ($S/pm3.sh, results pmres/*.json).

30 Dec 04:10Z: COORD 040026Z: code frozen; P1's docs branch YES as a fast-forward once: GO2CS2031 (line 20), module numbers right, Windows-on-Arm64 bullet out. Issue list sent 040800Z: 100 close by themselves, reopen 100 148 221 222 237 238, by hand 158 179 181 182 183 200 209 211 213 214 223 228 230 240 80 185 212 216 224 227 155; 246 after a native run (program $S/kc246, converted in $S/o-kc246). To P1: KnownIssues 5822 (#230) and 2058 (#246).

30 Dec 04:48Z: COORD 044710Z: issues after the merge are mine (close, reopen, comment) after COORD's word that the release commit is on master; 155, 188, 234 with their rest; 246 after the native run. COORD cures the publish warnings (IL2026) in src/core/Directory.Build.props itself; comes as a branch on 8b59e721cb. Merge nothing else but P1's documents meanwhile. Module numbers sent to P1: pgx, viper, zerolog, tablewriter, dns, pty, x/net part; gin runs again (pm4.sh).

30 Dec 07:25Z: module readings on 8b59e721cb all sent to P1 but gin (ginw.3) and go-redis internal/pool optimized (redis2.sh). 246 right natively: close by hand (22 in all). gin: a request about 4 % slower than 1.26.12.2, nested 8 %, cause not looked for; runtime.Callers grows with depth, old.

30 Dec 07:28Z: COORD 072623Z: gin slower = J619 (first after the release, not now), Callers by depth = J620 (after). dbeaf0d05e: library tests green on three systems, waits for release-smoke and aot-smoke, then COORD says the word; take it in with P1 documents in one push if both are ready.

30 Dec 07:40Z: ALL module numbers sent to P1 (gin 765/765 with two test numbers changed; go-redis pool 300/300 optimized). Next: P1 announces its finished documents tip on 8b59e721cb -> guards (repoguard, commentcensus, clihelp, docsamples) -> merge with dbeaf0d05e when COORD says the word, one push.

30 Dec 07:46Z: JOINED 18bf3e29cd337f27f5bfba2ce814d3d2bf139e38 (claude/c1-join-docs-and-warnings) = 8b59e721cb + P1 docs 2f5b3baf78 (ff) + merge of COORD dbeaf0d05e; guards green. On COORD's word: push it to claude/c1-candidate-1-26-12-3 (ff).

30 Dec 08:16Z: tip of the join is now c52c2fb929a6c22ff91ef06733b64b956380d603 (one line of PopularModules, COORD 081045Z). Waits for COORD's word after release-smoke; then candidate -> this.

30 Dec 08:17Z: CANDIDATE MOVED to c52c2fb929a6c22ff91ef06733b64b956380d603 (COORD GO 081530Z). Nothing more in but what COORD names. Next for me: issues after the release merge, on COORD's word that the release commit is on master.

## 30 Dec, 17:xxZ
- C2 0e36a86dc2 (Known issues, 1.26.12.2 module packages beside 1.26.12.3) + my citation = 34c27ccd34 on claude/c1-known-issues-between-releases, guards green. Candidate still c52c2fb929; asked COORD to name it. Day and sizes go on top of it if they come first.
- 30 Dec: COORD GO; candidate moved to 34c27ccd34 (read back). Next: day + two sizes as one commit on top when named (P5 due 12-31 03:00Z); then issues after the word on master.
- 30 Dec: release day (Jan 2, 2027) = 1d3db9eef4 on claude/c1-release-day, on 34c27ccd34, guards green, candidate NOT moved. Left: two sizes (SEAL release page :74, NEWS :14; check 21%, 11%, a fifth) and, if COORD says yes, the NU1107 sentence. After the release: Copyright year 2018-2026 -> 2027.
- COORD YES to the NU1107 sentence, with the sizes; $S/sizes.py does both (dry run good). J625 = Copyright year, mine, right after the release.
- 30 Dec: 6fe93a6590 = sizes (271/223 MB, 18%, 12%) + NU1107 second way, on 1d3db9eef4, branch claude/c1-release-day, guards green. No SEAL left. Candidate 34c27ccd34 until COORD names 6fe93a6590 after P5 (~03:00Z).

## 2026-12-31 02:41Z
On COORD's word: claude/c1-candidate-1-26-12-3 moved 34c27ccd34 -> 6fe93a6590 (fast-forward, read back). P5: 100 modules beside 1.26.12.2, nothing worse. Nothing more goes on the branch unless COORD names it. Next: the issue list, on COORD's word on Saturday January 2 that the release commit is on master; then J625, J619, J620.

## 2026-12-31 21:20Z
1.26.12.3 is on master (f23b0523c3), tag nuget-1.26.12.3. Issue list done: 6 opened again, 22 closed by hand, comments on 155 188 234. Waiting for COORD: 46 47 48 49 56 58 89 92 133 (merge did not close them), a text for 208, start of J625. Script relissues.py.
208 commented. gqk.sh pins 1.26.12.2 now (the packages float to 1.26.*).

## 2026-12-31 23:05Z
J625 ready: claude/c1-copyright-2027 02764ed900, reported. Issues: all done, 58 open by COORD. Next J619 (gin), then J620.

## 2027-01-01 00:20Z
J619: cause = the marks of 179ea8a690 on forwarders; prototype claude/c1-j619-prototype (adapter and pointer overload call the body) gives the time back. Reported, waits for COORD. Scripts gm.sh gmx.sh gmy.sh gmsum.py; go.gen overlay in nupk. Next J620.

## 2027-01-01 00:30Z
J620: cause = new StackTrace of the whole stack in captureCallers; StackFrameHelper.iFrameCount bounds it (probe sfh/p.cs). Reported; J619 cure and J620 wait for COORD.

## 2027-01-01 04:10Z
J619 cure done: claude/c1-marked-method-bodies c97699c808, reported (COORD mail 20270101T032301Z), hosted runs asked. Still to do: together with C2's J632 (claude/c2-variadic-method-value-frame, not on the server yet). Five caller rows differ with TieredCompilation=0, the same without the cure.
J620: claude/c1-callers-read-the-top e8eff43046 (src/core/runtime/livestack_impl.cs, switch GO2CS_WHOLE_STACK=1, GolibTests LiveStackTests, row CallersFromDeepDown). Running: cb.sh (speed JIT and AOT, log cb.log), then j620.sh (log j620.log). Later: skip+1 in a helper names a wrong caller (converter), offered to COORD.

## 2027-01-01 05:00Z
J635 (COORD 04:0xZ): claude/c1-skip-in-a-sum e9ed7cb509: callerInliningAnalysis.go (caller path closure, literals, handOnParamSkips), row CallerSkipInASum, KnownIssues entry widened. Running: j620.sh (log j620.log), then j635.sh (log j635.log: go test, all rows, std conversion). Owed after: gin speed y27 vs sk, client-go mark count, hosted runs for J620 and J635.
Hosted J619 runs read: log/internal was no roster row; new sweeps 53088201317 53088204054 53088206943.
Not in J635: hasInlineBarrier (dynamic-call forwarders with a loop or switch stay unmarked, and .NET with PGO inlines those too): tell COORD.

## 2027-01-01 06:20Z
UNION: claude/c1-next-union b5408557c9 (worktree c1-reh) = master c60bca05fb + J625. COORD's order of pieces, each after its reader's word: J619 (P3), C2 J632 (P3), C2 module tools (1621b1e4e0 holds 8a2ebe5c96 84ea8ae1ef; 9c424c12b6), P2 pointer tip (P1), P2 J595 ad7f72bf91, P6 da3dc1cf10 (P3, P1), P5's one tip, H J541, later R J626 J631, H J628, G J387. Keep commits 8286790499 9c424c12b6 1621b1e4e0 in history. J620's remaining library builds: task b4y0k56wh, then j635.sh.

## 2027-01-01 09:30Z
J620 small branch: claude/c1-callers-read-the-top-2 f0ad1ef0f2 (needs a reader). J635 06c0576d6b: hosted runs going, P3 reads it. Trial of all: claude/c1-trial-who-called e953789fef, 52 of 52 rows equal Go.
J637 (COORD 08:0xZ: take hasInlineBarrier out, A/B first, over 2 % anywhere: show COORD): claude/c1-calls-through-a-value, work in progress. Running ab.sh then abrun.sh (log task output, results tmp/ab.*.res). Owed: GenTests with the new testdata/markercomments/main.cs, row, docs (source-generators.md:509), KnownIssues, all rows, go test.

## 2027-01-01 09:35Z
COORD's order for the union: J620 783b7ea02e when 53106011067, 53106007609 and the rerun of Windows shard 4 are green; then J632 (13296e713b plus C2's sentence, wait for the push); then J635 06c0576d6b and f0ad1ef0f2 after P3; later J387 f7e0089a45 (G, when its nine hosted runs are green), J638/J639 791605afba, J624 d9da19d80c (C2). NOT da3dc1cf10.

## 2027-01-01 11:50Z
J637 written: claude/c1-calls-through-a-value 06d94d81b6, reported; battery j637.sh (log j637.log). In the union LAST: take its code, row and docs, convert the rows anew (allrows.sh, winrows.sh), goldens from that, recite4.py BASE LOG for the docs. COORD's union list: J620 783b7ea02e, J632 13296e713b + sentence, J635 06c0576d6b, f0ad1ef0f2, C2 J638/J639 e8a63a356c, C2 J624 2dfc7344b4, G J387 f7e0089a45 + 30d0569e4c, C2 tools claude/c2-nugetgo-tools-next 893357ce60 after H's reading (keep 8286790499 9c424c12b6 1621b1e4e0 in history), P2, P5, H as before. NOT da3dc1cf10.

## 2027-01-01 12:30Z
UNION d11d859e73 = J625 J619 J620 (both parts) J632 J635, equal to the trial tree but for 3 cites. Waiting for hosted: J387 (53115620260 53115622850), J638/639 (53118865621 53127822937), J624 (53123327433). After J387: build with GoWarningsAsErrors=true.

## 2027-01-01 13:10Z
UNION 5faaf34acc: + master 7ab52ba792, J638/639, J624, J387 (both), J541, J595. J637 tip 6dad6e6fdc (samples). Running j637.sh; then un1.sh on the union (GoWarningsAsErrors libraries, caller rows). docsamples reads HEAD: run it AFTER the commit, with -base = the commit before the goldens.

## 2027-01-01 14:20Z
UNION 5faaf34acc: un1.sh green (GoWarningsAsErrors linux+windows 0/0, 53 caller rows equal Go). J637 tip 2ceed79600 (P3's two forms); asked COORD whether it may go in now, asked P3 for XC29 once more. Running j637b.sh. Later idea: 12 ns in a small loop over interface values (P3 note 3). User asked to approve clearing /root/.cache/go-build (12 GB): no answer yet.

## 2027-01-01 13:52Z
UNION 382fd16f37 = everything named in COORD's list up to 13:20Z, J637 2ceed79600 and master 16ac030dfd included; reported as the tip for the first whole battery. Here: un3.sh (53+ caller rows, log un3.log), un4.sh (converter package, GenTests, GolibTests Release, std conversion; log un4.log). Open: C2's sentence (J632), C2 tools 893357ce60 (H), P2 tip, P5 tip, R J626 J631, H J628. J645 known-issues entry is in.

## 2027-01-01 14:37Z
UNION 71fc23d905 = 382fd16f37 + C2 tools 5ee590218d + 9c424c12b6. Merged in c1-union (branch claude/c1-union-with-j637), because un4.sh reads c1-reh: afterwards `git merge --ff-only` in c1-reh. COORD's battery runs on 382fd16f37 (21 runs). Next pieces after P3's word: P4 five commits (J584 J646), P1 56047fc288 (J644), P5 one tip, H J628, R J626 J631, P2 tip.

## 2027-01-01 15:12Z
un4.sh green on 382fd16f37 (converter package, GenTests 1409, GolibTests Release 4695, std conversion 0 differences). c1-reh is at 71fc23d905 again. Waiting for the next pieces and the hosted battery.

## 2027-01-01 16:14Z
UNION bd9762f346 = 71fc23d905 + G 45cbc49eb0. NOT yet (COORD): P2 0cf0371216, P5 d41a468801, P1 635f542e94 56047fc288 f7f8685153, P4's five, i9 8754738f54.

## 2027-01-01 16:41Z
SECOND ROUND (COORD): branch claude/c1-union-second fb8f084987 = union bd9762f346 + P4's five (merge of ec0611c9f1, cherry-picks of 92736060ff 5ee693a50e 8e33653afb) + P1 f7f8685153 (J573) + P5 d41a468801. Running: un8.sh (all rows, converter h/go2cs-un8, tree c1-reh). Then: goldens, recite, docsamples (-base fb8f084987 -target HEAD after the commit), internal tests, libraries linux+windows, GolibTests, GenTests, caller rows, std conversion; P1's and P5's docs sentence on top of their branches (mail expected); then push claude/c1-next-union and mail COORD the tip with what ran.
NOT: 635f542e94, 0cf0371216, 56047fc288.

## 2027-01-01 16:53Z
claude/c1-union-second f4bb1fcc2d: goldens of eight programs and docs lines done, repoguard green. Running un9.sh (libraries linux+windows, 75 rows; log un9.log); then start un10.sh by hand (converter package, internal, GenTests, GolibTests, std conversion; log un10.log).

## 2027-01-01 17:56Z
COORD's small ones on claude/c1-union-second-small (tree c1-union): .editorconfig of NilInterfaceMethodValue/bind, P4 fd2b604a98 (pick), P1 6a230e19a1, P1 56047fc288 (J644), docs lines. C4 043836af9a (J667) only when hosted runs 53176193840 and 53176196646 are green (waiting, task bsltl1oxd). un9 green (75 rows, libs), un10 runs on f4bb1fcc2d in c1-reh. Then: GolibTests RuntimeMetricsHeapTests + row ZeroSizeEmbedOfOtherPackage + GenTests ZeroSize on the new tip, push to claude/c1-next-union, mail COORD the tip.
Coming after the battery: P5 fb86db5983, R 23e5731b15 (J626), G J658 J662, H J628.

## 2027-01-01 17:58Z
claude/c1-union-second-small 17519e51e7 = + C4 043836af9a (J667; its branch has a newer docs commit 6ee17358fe, not named by COORD). Converter source unchanged since f4bb1fcc2d, so un10's converter package and std conversion hold; src/core/runtime/managed_impl.cs and StructTypeTemplate.cs changed. When un10 ends: start un12.sh (internal, rows, GenTests, GolibTests, libraries; tree c1-union). Then push HEAD:claude/c1-next-union, mail COORD.

## 2027-01-01 18:45Z
TIP CANDIDATE bdc08d4c96 (claude/c1-union-second-small; c1-reh is there) = 17519e51e7 + C4 docs ad33ac8382 + P5 docs b1053f256d. un10 green. un12.sh runs on 17519e51e7 in c1-union (log un12.log). When green: push HEAD:claude/c1-next-union, mail COORD. macOS x64 golib-tests: W9_HeapChurn... red 2 of 5 today (also P1's 56047fc288), cause unknown, offered to look after the battery. Next: R J626 23e5731b15 (waits for hosted), P5 fb86db5983 (C4 reads; NEWS line conflicts), G J658 J662, H J628.

## 2027-01-01 19:12Z (clock)
TIP CANDIDATE is now 1b80e17967 (claude/c1-union-second = -small): + P1 cc46a3f7c2. un12 (on 17519e51e7, c1-union) then un13 (RuntimeMetricsMemory x5, internal, on 1b80e17967, c1-reh). When green: push 1b80e17967 to claude/c1-next-union, mail COORD.
NEXT BRANCH claude/c1-union-third 053c9d66bb (tree c1-gt) = 1b80e17967 + P5 fb86db5983 (J618 J649-J655) + C5 100dc39abd. Converter h/go2cs-un14. Owed: R 23e5731b15 (J626, when run 53176199402 is green), then all rows, goldens, docs lines, tests. W9 = J666 (H), TestPortableFilesOfATestClosure osx-x64 = J683 (H).

## 2027-01-01 19:30Z (clock)
un12 green on 17519e51e7 (GenTests 1418, GolibTests Release 4698, libraries linux+windows 0/0, five rows). un13 runs on 1b80e17967.
claude/c1-union-third e38c0b8005: + R 23e5731b15 (J626). un15.sh converts all rows there (tree c1-gt, h/go2cs-un15). After it: goldens, recite4 against 1b80e17967, docsamples -base e38c0b8005 -target HEAD after the commit, internal tests, libraries, GenTests, GolibTests, converter package, std conversion.

## 2027-01-01 19:34Z (clock)
UNION claude/c1-next-union = 1b80e17967, reported to COORD as the tip for the second whole battery. Next: claude/c1-union-third e38c0b8005 (un15.sh running).

## 2027-01-01 20:05Z (clock about)
claude/c1-union-third 92019f953e: goldens (2 programs), docs lines; repoguard docs tests green. Running un16.sh (tree c1-gt: libraries, 129 rows; log un16.log); then un17.sh (converter package, internal, GenTests, GolibTests, std conversion; log un17.log). Lesson: docsamples with a base older than the merge of a branch that rewrote samples moves right references; use -recite alone.

## 2027-01-01 20:22Z (clock about)
claude/c1-union-third 4f84620644 = 92019f953e + claude/tour-j630 9caf68cafb (src/tour alone; its tests green). Merged in c1-union; c1-gt stays at 92019f953e while un16/un17 run there (ff afterwards). Battery 2 runs on 1b80e17967 since 19:57Z.
NOT yet (COORD names each): G J658 J662 (joined with P5's J581 by G), C3 f1ff2ea701 (J668 J669), P1 c07edd4098, H 147d2252c8 (J666).

## 2027-01-01 20:40Z (clock about) THE LINE (COORD, owner's wish: 1.26.12.4 as soon as it is good)
SEAT READY with reader's word by Sat Jan 2 24:00Z; then I close the branch; candidate about Sun 04:00Z as claude/c1-candidate-1-26-12-4, two fixed points: library converted anew on all targets = committed; all goldens converted anew, P2's seven stale Performance programs (src/tests/Performance) among them. P1's join with P2 and P6 by Sat 12:00Z with P3's word or not at all: a round of its own. 
claude/c1-union-third e05d43f4b6 = 4f84620644 + i9 8754738f54 (option A; comes out if native parts are red because of it). When un16 ends: ff c1-gt to it, then un17.sh, plus libraries again.
Asked COORD: converter pieces by Sat 20:00Z; C2's J632 sentence; who writes version/NEWS.

## 2027-01-01 20:45Z (clock about)
un16: libraries 0/0, 127 of 129 rows EQUAL (two compare no output), on 92019f953e. un17.sh runs on e05d43f4b6 (c1-gt). Old converters in h/ deleted (kept un15 un17 rr cand4): rebuild from commits if needed. Disk 8.0 GB.

## 2027-01-01 20:41Z
BATTERY 2 RED, true: go-test-programs linux shard 2/3, fixedbugs/issue4252 (`type int interface{}`): carrier declared Δintᴅ (visitTypeSpec.go:317), used intᴅ (descriptorCarrierFor :1167). int, uint new by J607; error string byte bool float64 uintptr rune any record union extension broken in 1.26.12.3 already. Asked P5 for the cure (mail 20:40Z), copy COORD; if P5 is busy I write it. Probe: scratch i4252b.

## 2027-01-01 20:55Z (clock about)
COORD's answers: converter pieces to me by Sat 20:00Z. J632 sentence dropped (entry is complete). VERSION: release script, nobody touches it. NEWS + release page: P6, a docs piece for me by Sun 04:00Z. MINE in the candidate: Known issues "after 1.26.12.3" -> "fixed in 1.26.12.4", and the entries that move below the line (as at the last candidate).
claude/c1-union-third: f3210a85b8 (texts about PublicMethods), then the seven Performance programs (script perfrows.sh CONVERTER, MW=tree). P5 cures issue4252.

## 2027-01-01 21:13Z
P5: issue4252 cured at claude/p5-own-type-over-interface 17dba46d21 (on 1b80e17967), NOT yet SEAT READY (gates about 2 h). Then P5's claude/p5-ginkgo-v2-internal (J664, J618 second half, J665, J663, J681). un17 so far: converter package, internal, GenTests green on e05d43f4b6.
claude/c1-union-third tip 9ef2444640.

## 2027-01-01 21:22Z
claude/c1-union-third bc29c97709: + the slnx line of ZeroSizeEmbedOfOtherPackage/head (G found it). RULE: run check-solution-integrity.ps1 after every round of merges. un17: go2cs, internal, GenTests 1418, GolibTests 4706 green on e05d43f4b6; std conversion and libraries run.

## 2027-01-01 21:23Z
P5 SEAT READY claude/p5-ginkgo-v2-internal d191af81a6 (on fb86db5983; J664 J618 second half J665 J663 J681): waits for a reader and COORD's word. Conflicts: cites in four docs, golden of ReflectValueSingles.

## 2027-01-01 21:50Z
J691 cured 501d8c2b8b (range over a method value takes no number; row FuncLiteralCallerNames rangeoverfunc.go). claude/c1-union-third 96b9c48d7e = + P1 c07edd4098, C3 e233894d85 (J668 J669 J686). un18.sh converts all rows + Performance there (tree c1-union, h/go2cs-un18). OPEN, old, loud: kept range loop (defer in body) over a func whose yield has a NAMED type: GO2CS2008. Waiting for COORD's word: P5 d191af81a6, 17dba46d21, G's join, H J666.

## 2027-01-01 22:05Z (clock about)
claude/c1-union-third 43d585d4d4 (goldens of C3's three programs, docs lines; integrity 2593 ok). un19.sh: libraries, 140 rows, GolibTests (log un19.log); then start un20.sh by hand (converter package, internal, GenTests, std conversion; log un20.log). Tree c1-union: frozen meanwhile; new merges in c1-reh.

## 2027-01-01 22:50Z (clock about)
THIRD round 43d585d4d4 closed, under test (un19 in c1-union, then un20.sh by hand). FOURTH claude/c1-union-fourth 15c98ea49c (tree c1-gt) = + H J683 1d60c07d7d, P6 J676 053bfce499 (C5's Termios entry out). Next: C4 J672 2ab8b8b0d7 when runs 53210741995 53210747747 are green. c1-reh is DETACHED at e0197bd877 for probes (bq20k6fpi): put it back to claude/c1-union-second later.
COMING: P5 d191af81a6 (all but J663, by Sat 16:00Z), J690 e0197bd877 (C4 reads), R's stack 0e4cf1d0b0 (J685 J677 J678), P3 J674, G's join (J658 J662), C3 goroutine-init, P1's join before Sat 06:00Z, P4's loops before 10:00Z. P6 wants: list of what is in when closed; runtime.Caller deep number on the candidate (mine).

## 2027-01-01 22:52Z (clock about)
FOURTH d9a5f7ef7d: + C4 J672 2ab8b8b0d7; slnx without DefinedStructSyscall (Linux only). Converter h/go2cs-un21. All rows not yet converted with it: do that before testing the round. c1-reh is back on claude/c1-union-second and free.

## 2027-01-01 23:20Z
CONTAINER RESTART 23:10Z; tests resumed: un19b (rest of the rows, GolibTests) + un20 in one job. 135 of 135 rows EQUAL before it.
FOURTH b5b37a856e: + G 03a6087734 (J658 J662). un22.sh converts all rows with h/go2cs-un22 in c1-gt as soon as un19 is done.

## 2027-01-01 23:45Z (clock about)
THIRD 43d585d4d4: libraries 0/0, 136 rows EQUAL, GolibTests 4707 green; un20 (converter package, internal, GenTests, std conversion) runs in task b93k9bry3. When green: mail COORD that tip, battery 3 starts on it (push 43d585d4d4 to claude/c1-next-union).
FOURTH 12ae6d576a (c1-gt): + H J666 147d2252c8 (ONE MORE commit to come on that branch: take it on top), P5 J690 e0197bd877 (issue4252 tried: as in Go). un23.sh converts all rows (h/go2cs-un23).
WAIT for COORD: goroutine seat claude/c3-goroutine-init-array e64fe854cf (P6 reads), P3 J674 3ea1693afe + ef5cb11f24 (G's word), R's stack 0e4cf1d0b0, P5 d191af81a6.


## 2027-01-01 23:45Z
RULING (COORD): the seat of moved initializers, P1 2cc5fa0001 + C3 e64fe854cf, is OUT of 1.26.12.4. Checked: in none of the three branches.

## 2027-01-01 23:55Z
FOURTH 644bc37405: all rows converted (one program changed), docs and integrity green. Its tests are written: un24.sh (libraries, 88 rows, GolibTests), un25.sh (converter package, internal, GenTests, std conversion), tree c1-gt: start un24 when un20 (task b93k9bry3) has ended.

## 2027-01-01 23:57Z
R: J631 99657d6d0a (on J626) wants a reader; union for me: claude/r-j631-j685-union bd8c381719 = J626 + J631 + stack 0e4cf1d0b0 (J685 J677 J678) with SStringElision/captures.cs and UnsafeSliceDataAliasing/named.cs converted again. Wait for COORD's word. 76 places in 44 library _test.cs files lose a cast at the next regeneration of test files (not in the seat).

## 2027-01-02 00:05Z
FOURTH d92859f79a: + master 4319645bdf, P6 J694 entry 0a362e47ca. Its tests (un24.sh) start after un20.
FIFTH ROUND, take ONE branch claude/r-j631-j685-union bd8c381719 when BOTH words are there: C4 on J631, R on the stack's long gates; hosted on it: 53220535448, 53220538678. P5 d191af81a6: waits for J663's cure. Battery 2 stands with issue4252 and J683 alone.

## 2027-01-02 00:17Z
UNION claude/c1-next-union = 43d585d4d4 (third round), all green, reported for battery 3. un24.sh (fourth, d92859f79a, tree c1-gt) runs, then un25.sh. Fifth round: new branch from d92859f79a in c1-union.


## 2027-01-02 00:20Z
COORD waits with battery 3 for the FOURTH round (about 02:15Z): mail that tip. P1's shared unnamed types 23f9c645b1: OUT of 1.26.12.4 (checked: in neither branch).

## 2027-01-02 00:28Z
FOURTH tip 9ab9161dbc (repair: GoImage.cs plan(... ref pointers ...), J654 + J676 met without a git conflict; golib did not build on d92859f79a). RULE: after every merge that touches golib/gen/core, build golib + unsafe + reflect at once. un24.sh runs (libraries, GolibTests, 88 rows), then un25.sh. Mail COORD at about 01:15Z when libraries and GolibTests are green.

## 2027-01-02 01:00Z
FOURTH tip e516402708 = 9ab9161dbc (under test in c1-gt) + H J666 873611d4f4 (one GolibTests file; merged in c1-union, branch claude/c1-union-fourth-j666 tracking claude/c1-union-fourth). Libraries 0/0. OWED: run StringHeaderNumberTests alone at e516402708 when un24 is through; then mail the tip.
FIFTH: R bd8c381719 lacks only R's word on the stack's long gates (C4 cleared J631). C4's J696 by Sat 20:00Z. P5 d191af81a6 (J663), P3 J674, P1 join, P4 loops.

## 2027-01-02 01:36Z
FOURTH tip 91259216de (claude/c1-union-fourth), mailed: battery 3 can start on it. un24 green (85 rows; RangeStatements is random in Go). un25 runs on 9ab9161dbc (c1-gt).
FIFTH claude/c1-union-fifth de7a724476 (c1-union): + G J657 2cd76fc262, P3 J674 picks 878b75e30b a1d633f40a; states.tsv mdempsky/16 = known differs. Converter h/go2cs-un26. OWED: R bd8c381719 on R's word, then all rows, tests. Go's test folder: scratch gotest (go1.26.12), run: gt.sh CONVERTER TAG with gt.names.


## 2027-01-02 01:45Z
BATTERY 3 runs since 01:40Z on claude/c1-union-fourth 91259216de: LEAVE THAT BRANCH. FIFTH: + C4 J696 1d0028bf65 (h/go2cs-un27). P5 93ebe41c90 (whole branch clear) when P5's SEAT READY is there; R bd8c381719 on R's word.


## 2027-01-02 02:10Z
FIFTH: + P5 93ebe41c90 (J618b J663 J664 J665 J681 J695), six caller/reflect rows EQUAL, docs green. Converter h/go2cs-un28. Waits for R bd8c381719 (R's word); then all rows + tests. un25 (fourth): converter package, internal, GenTests 1419 green; std conversion runs.

## 2027-01-02 02:45Z
FIFTH f7956824aa (goldens done) under test: un30.sh (c1-union: libraries, GolibTests, 163 rows), then un31.sh by hand. SIXTH claude/c1-union-sixth b8f1ff7d24 (c1-gt) = fifth + P2's entry 02462c2cf8; R bd8c381719 on R's word.
TRIAL claude/c1-trial-p1-join ea5ab00e6c (c1-reh): P1's join 92edf4d352 on the sixth. convCallExpr.go: keep P2's isSlotReinterpretedUnderlying, drop wrapsOneReference; W9 test: P1's claim, H's measuring; Known issues has P5's J574 entry AND P2's for one fault: keep P2's. un32.sh converts all rows there after un30's GolibTests (h/go2cs-trial). Owed on the trial: GoImageCopyTests, NativeStructMarshalTests, rows GoImageCopyThroughView DefinedStructSyscall, GolibTests. The join is real only if clear by Sat 20:00Z.


## 2027-01-02 02:57Z
J627 (P4, claude/p4-j627-foreach 1a643e0958 on 43d585d4d4): readers C3 and G by Sat 14:00Z; goes in BEFORE the join, own round; dry run: only NEWS.md. Battery 3 green on Windows + Linux. SIXTH dd9cb18bd4 (P2 c65159f39e).

## 2027-01-02 03:25Z
SIXTH WITH R: claude/c1-union-sixth-with-r b0fa45e3fe (c1-gt) = sixth dd9cb18bd4 + R ecb2bed0ab (in place of bd8c381719). C5's entries J677 J678 moved to the cured ones, first list "Six". Converter h/go2cs-six; un33.sh converts all rows after un32 (trial, c1-reh). Becomes claude/c1-union-sixth when R's SEAT READY is there (about 08:00Z).
FIFTH: libraries 0/0, GolibTests 4716 green, rows run (un30), then start un31.sh.

## 2027-01-02 03:50Z
COORD's order for Saturday: SIXTH = R ecb2bed0ab (word about 08:00Z) + C2 J684 e8c89f199f (G reads its last change) + small ones; then J627 (one more commit of P4 comes on 1a643e0958); then the JOIN 92edf4d352 (frozen) as a round of its own, one revert takes it out; its merge names "Fixes" of issues 210 and 221, and ten library files written anew by P2's converter change. un34.sh = tests of the trial (c1-reh 64d36c4dd9), start after un31.

## 2027-01-02 04:00Z
SIXTH WITH R e6be2724aa (claude/c1-union-sixth-with-r, c1-gt): all rows converted, goldens of 3 programs. J631 x J696 (constant zero to a go statement's any) tried: EQUAL. Next on it: J684 e8c89f199f when G has read it (NEWS.md conflicts only; stdlib-metadata.txt: run TestStdLibMetadataInSync), R's word at about 08:00Z, then tests.


## 2027-01-02 04:20Z
SIXTH WITH R 1a5eb7df1e: + C2 J684 e8c89f199f (G clear, hosted green; C2's SEAT READY still to come). un35.sh converts all rows (h/go2cs-six2). P1's JOIN gets one more commit before 12:00Z: do NOT merge 92edf4d352 as it is. J627 waits for P4's commit.


## 2027-01-02 04:57Z
FIFTH f7956824aa all green, mailed. un34.sh (trial c1-reh) runs; then mail P1 + COORD what it finds. un35 converts the sixth's rows (c1-gt).


## 2027-01-02 05:02Z
un35: J684 changes no program. Sixth's tests written: un36.sh (libraries, GolibTests, rows), un37.sh; start un36 after un34 and when R and C2 have said SEAT READY.


## 2027-01-02 05:30Z
BATTERY 3: one red in all (macOS arm64, TypeParamWideIndex): Go's fault, row cured ebe3871c1e (//go:noinline). C2 J684 is SEAT READY. Take G J687 3a9184c8c4 when 53247271004 53247273590 are green. Battery 4 = the sixth round. Order: six (R, J684, J687), J627, join.


## 2027-01-02 05:25Z
JOIN: its new commit is P1's cure e216cff092 (J698, a field's pointer from an unsafe.Pointer variable). P6's entries for it: claude/p6-j698-entry 26b1abb90a (docs, two commits on 0a362e47ca): entry 1 goes in WITH the cure (older versions), entry 2 stays open. J702: P6 looks at two rows.


## 2027-01-02 05:40Z
SIXTH WITH R e7b95bd1fa: + G J687 3a9184c8c4 (hosted green). un38.sh converts all rows (h/go2cs-six3) after un34's GolibTests. OWED on the sixth before battery 4: gt.sh go2cs-six3 six /home/user/c1-gt (known ones of Go's test programs: states.tsv), R's word, then un36.sh, un37.sh.


## 2027-01-02 05:40Z
J627 + P4's b04eaa499e tried on the sixth: claude/c1-trial-j627 fab358ecd5 (c1-union), h/go2cs-j627; un39.sh runs its loop programs (log un39.log). Becomes the SEVENTH round on COORD's word (C3 and G).
JOIN trial (c1-reh): libraries 0/0 both; GolibTests and rows run (un34.log).


## 2027-01-02 05:55Z
SIXTH WITH R 895779a315 (merged in c1-own, branch claude/c1-six-tools): + C2's wave tools a1dac61090 (16 self-tests, 868 checks green). c1-gt converts rows at e7b95bd1fa (un38): ff it afterwards, goldens there.
JOIN trial: GolibTests 4796 passed 0 failed; rows run. P1's new commit e216cff092 goes onto claude/c1-trial-p1-join after un34 (+ P6's entries 26b1abb90a at the real merge).


## 2027-01-02 06:00Z
DOCS at the join's decision: P6's claude/p6-j702-entry 3423de896b (J694 in already, J698 two entries, J702). If the join stays out: P6 moves J698's first entry up to the open ones; J702 goes in either way.


## 2027-01-02 06:20Z
J627 trial: 49/49 EQUAL, no golden moves: ready as SEVENTH on COORD's word. Start un36.sh (sixth) when un34 is through and un38's goldens are committed, without waiting for R.


## 2027-01-02 06:25Z
SIXTH 895779a315: J687 changes no program (un38 clean); c1-gt ff'd. Tests split for the 2 h limit: un36a.sh (running: libraries, GolibTests), then un36b.sh, un36c.sh (118 rows each, start each when the one before ends), un37.sh waits for UN36DONE. gt.sh go2cs-six3 six runs in c1-own (gt-six.log): changed states go into states.tsv.


## 2027-01-02 06:45Z
JOIN trial 64d36c4dd9: 73/73 EQUAL, GolibTests 4796/0. New trial d3b48192d5 (claude/c1-trial-p1-join): sixth 895779a315 + J627 trial + P1 e216cff092; converter h/go2cs-trial2, golib unsafe reflect runtime iter build 0/0; integrity ok; docs cites (~33) and years in project files are left for the real merge. gt.sh on the sixth: 19 programs, states as listed (rc 0).


## 2027-01-02 07:00Z
SIXTH tip 52c56128d3 (c1-own, pushed to sixth-with-r): + C2 6e58ec83fa. Mailed. When R says SEAT READY on ecb2bed0ab: push it to claude/c1-union-sixth, tell COORD. J627 CLEAR (seven commits to b04eaa499e; P4 adds one by 18:00Z). JOIN is 7a5c5569cd now; trial 0ced594326; un40.sh converts its rows (h/go2cs-trial2), then write its tests (GolibTests, rows changed + CarriedPointerToField).


## 2027-01-02 07:05Z
ROUND SEVEN 5c887b5b33 on claude/c1-trial-j627 (c1-union): sixth 52c56128d3 + J627 eight commits (last P4 619c0cb63b), h/go2cs-seven. Owed: un41.sh (all rows), its loop programs again (un39 type), C3's word on 619c0cb63b, then tests as un36a/b/c, un37.


## 2027-01-02 07:10Z
JOIN trial 16c73af5ec = sixth 52c56128d3 + J627 complete + P1 7a5c5569cd, rows converted (one golden moved: CarriedPointerToField, main marked). un42.sh = its GolibTests + 144 programs (start after UN36ADONE). un41.sh converts round seven's rows (c1-union).


## 2027-01-02 07:20Z
BATTERY 4 runs on claude/c1-union-sixth-with-r 52c56128d3 since 07:15Z: DO NOT PUSH to that branch.
ROUND SEVEN = claude/c1-union-seventh bb095853d5 (c1-own): J627 eight commits + C2 1c687ae2af (871 self-test checks green). un41 converts its rows in c1-union; goldens go onto seventh. Sixth: libraries 0/0 both. JOIN: P3 no HOLD so far; verdicts by 20:00Z.
un41: round seven changes no golden. un43.sh = loop programs on bb095853d5 (c1-union, log un43.log).


## 2027-01-02 07:27Z
R SEAT READY (ecb2bed0ab). claude/c1-union-sixth = 52c56128d3, final. Mailed.


## 2027-01-02 07:30Z
SIXTH: libraries 0/0 both, GolibTests 4716/0. un36b.sh runs (118 rows), then un36c.sh (start by hand), un37.sh. un42.sh runs (join trial). un43.sh runs (seven, loops).


## 2027-01-02 07:46Z
SEVEN bb095853d5: loops 49/49 EQUAL. un44.sh = converter package, internal, GenTests, std conversion on SEVEN (c1-union); replaces un37 (not run on six).


## 2027-01-02 07:50Z
JOIN for round eight = P1 7a5c5569cd + ONE COMMIT OF P2 (two hidden public members of go.math back: twin forwarders of FMA and RoundToEven), own branch, by 16:00Z, P2 mails. Plus P6's 3423de896b (docs).


## 2027-01-02 08:06Z
JOIN final: P1 434fb4755c (e216cff092 + two docs commits), FROZEN; P2's math commit goes on top. Mail 20270102T080407Z-P1.md. MERGE TEXT: 'Fixes' of issue 210 and 221, no other; 148 leaves the list WITHOUT the word; 238 stays open. With P6 3423de896b (J698 first entry among the older versions). Trial 16c73af5ec: GolibTests 4806/0; rows run (un42.log).


## 2027-01-02 08:27Z
ROUND EIGHT prepared: claude/c1-trial-round-eight 619d1e9c57 (c1-own), tree d899e1bb1b02, docs guards green. ON BOTH READERS' WORD: branch claude/c1-union-eighth at bb095853d5; git merge -s ours --no-commit 419a19468b 3423de896b; git read-tree --reset -u 619d1e9c57; mc.sh with Fixes 210 and 221 (no other). Then tests: un36a-type (libraries, GolibTests) on it. SEVEN: converter rc 0, internal ok; GenTests + std run (un44).


## 2027-01-02 08:30Z
SIXTH first half 118/118 EQUAL. Second half (un36c.rows) runs on ROUND EIGHT's tree instead (c1-own 619d1e9c57, un46.sh, log un46.log); then un45.sh = libraries + GolibTests on round eight (c1-own; start by hand after UN46DONE). SEVEN: GenTests 1420/0, std conversion runs.


## 2027-01-02 08:33Z
BATTERY 4: 15 green, ONE RED: Windows go-test, Test-NugetgoLayout.ps1, one line (C2's tools); C2 cures by 16:00Z and mails: goes onto claude/c1-union-seventh (and into round eight's tree). JOIN: COORD gives the word by 20:00Z.


## 2027-01-02 08:50Z
SEVEN = 3dd47f1f8e (+ C2 d187e21331 cure of the Windows red), mailed. c1-gt is on claude/c1-union-seventh. At round eight: merge seven's tip into claude/c1-trial-round-eight first, then the one merge onto 3dd47f1f8e.


## 2027-01-02 09:00Z
ROUND EIGHT also takes P1's docs commit 1ea535749b (three Known issues entries; claude/p1-entries-for-three-stops, on 434fb4755c); NEWS.md:1373 number anew. Disk 3 GB: run no more than two builds at once. /tmp/go-build* (41 old folders, ~1 GB) are outside my folders: not deleted without the user's word.


## 2027-01-02 09:10Z
SEVEN fully green (std diff 0). ROUND EIGHT's tree = c6ba22d70e (claude/c1-trial-round-eight): + seven's tip 3dd47f1f8e + P1 1ea535749b. Merge parents for the one commit: 3dd47f1f8e, 419a19468b, 3423de896b, 1ea535749b. Seven alone owes GolibTests + libraries if the join stays out.


## 2027-01-02 09:12Z
TRIAL un42: 143/143 EQUAL. un45.sh runs on round eight's tree c6ba22d70e in c1-reh: libraries, GolibTests. un46 (118 programs, c1-own) runs. Then: converter package + GenTests + std for round eight (un44 type, T=c1-reh).


## 2027-01-02 09:20Z
BATTERY 5 runs on claude/c1-trial-round-eight c6ba22d70e: DO NOT PUSH there. P3 CLEAR WITH NOTES; on COORD's go: claude/c1-union-eighth. After c6ba22d70e DOCUMENTS ONLY. J702 is in already. My docs work: branch claude/c1-candidate-docs (c1-gt) from c6ba22d70e: Known issues wording and order, list for P6.


## 2027-01-02 09:45Z
DOCS: claude/c1-candidate-docs 439f6903d2 (on c6ba22d70e): Known issues for 1.26.12.4 done by ki_release.py OLD NEW (dircheck.py checks above/below). Mailed COORD, P6 (P6 bases the docs piece on it). If the join stays out: run ki_release.py on round seven's page.


## 2027-01-02 09:50Z
un46: round eight 118/118 EQUAL. un48.sh: every row converted with h/go2cs-eight (c1-own, fixed point 2). Then un47.sh (converter, GenTests, std: fixed point 1) in c1-reh after un45.


## 2027-01-02 09:55Z
FIXED POINT 2 holds on c6ba22d70e: all rows, Windows rows, 19 Performance programs converted with h/go2cs-eight: no file differs (controls: damaged files are repaired; the converter leaves equal files alone). un45: libraries 0/0 both, GolibTests run.


## 2027-01-02 10:15Z
un45: GolibTests 4807/0 on round eight. BATTERY 5: 13 green none red. MAY COME: P1 J704 claude/p1-slice-of-a-defined-array-field (converter), only on COORD's word and zero footprint but its own row. P6's release text 03a2ac1a23 on 439f6903d2: take with the candidate. P1's two other finds: docs entries. J628 (H) only on the owner's word. Measuring runtime.Caller: S/deep (src, tag converter go2cs-3).


## 2027-01-02 10:30Z
CANDIDATE DOCS now 03a2ac1a23 (P6's release text ff). runtime.Caller measured and mailed (200 deep: 32 -> 3.2 us; 4000: 566 -> 3.2). un47 runs in c1-reh: converter, GenTests, std = FIXED POINT 1.


## 2027-01-02 10:35Z
CANDIDATE DOCS 8dcc93a29f: + P1 bcf4dea8a8 (J705 entry, open).


## 2027-01-02 10:45Z
TWO CONVERTER PIECES before the line: P1 J704 (claude/p1-slice-of-a-defined-array-field) if its footprint is zero, and P2's cure (on 419a19468b, by 18:00Z) of CS9342: a defined type over uintptr in an operator with a constant past int32 (regression of the join; MUST come). Then I make claude/c1-union-eighth FROM c6ba22d70e + these two + docs 8dcc93a29f... PROOF is my footprint run: all rows (un48 type) AND std on five targets (un47's last part) with the new converter: no C# of any other program or of the library may change. COORD runs go-test and the two new rows hosted.


## 2027-01-02 11:00Z
GO from COORD. claude/c1-union-eighth 00dc03e133 = ONE merge (parents 3dd47f1f8e 419a19468b 3423de896b 1ea535749b), tree = c6ba22d70e, pushed. To come ON TOP with zero footprint: P2's CS9342 cure (must), P1 J704 4b74fd1c0f (if C4 clears). Then documents: claude/c1-candidate-docs d165d22c0a (P6 text, J705 entry, DESIGN-one-place-one-name) as ONE docs commit on the eighth (the docs branch carries the trial's history: take its docs/ tree, not a merge).
J704 tried: claude/c1-trial-j704 (c1-own), converter h/go2cs-last, un49.sh = all rows. After P2's: un49 + un50 (std) again = the two lists for COORD.


## 2027-01-02 11:10Z
BATTERY 5: Windows and Linux runs green, ONE REAL RED: release-smoke cgo half, TestCgoPhase3ProgramRunsAsGoDoes/argvc (a char* from C.CString kept in a C array and read back is refused by C.free as a Go pointer): NEW WITH THE JOIN. P1 cures it, one golib commit on 434fb4755c. ROUND EIGHT STAYS OPEN for THREE: P1's golib cure, P2's CS9342, P1's J704; plus the documents. ONE tip, mail it to COORD when all are in; battery restarts on it once.
cgo3.sh TREE TAG = the cgo program of release-smoke, local (probe by gcc). First on round eight's code (must be red at argvc), then on P1's cure.
cgo3 on round eight: 151 pass, argvc red (as hosted). Mailed P1, COORD.
FIXED POINT 1 DOES NOT HOLD on c6ba22d70e: 10 library files differ (un47.std.diff)


## 2027-01-02 11:15Z
EIGHTH = 3ef5d54003: + the TEN library files owed by P2's constants (un47.std.diff). Mailed. J704 4b74fd1c0f: rows footprint ZERO (year in its own csproj: 2018-2027). P1 writes the argvc cure (golib, a new test class), P2 CS9342. AT THE END: un49 (rows), un50 (std must be 0), cgo3.sh, GolibTests, libraries.


## 2027-01-02 11:25Z
TWO WAYS OPEN until COORD's decision at 18:00Z: (A) claude/c1-union-eighth 3ef5d54003 + P1's cgo cure (by 16:00Z), P2's CS9342, J704, docs; (B) WITHOUT THE JOIN: seventh 3dd47f1f8e + J704 + documents that do not speak of the join = claude/c1-union-without-join (c1-own). B passes both fixed points, libraries, GolibTests, cgo3.


## 2027-01-02 11:45Z
B = claude/c1-union-without-join (c1-own): J704 + Known issues for the no-join case (ki_nojoin.py, ki_release.py). Runs: un51 (rows, h/go2cs-nojoin), then un53 (std), un52 (libraries + GolibTests), cgo3.sh. P6's release text has join sentences: P6 to write the variant if B is chosen.


## 2027-01-02 12:00Z
B: un51 rows ZERO diff. un53 (std) runs, then un52 (libraries, GolibTests), cgo3.sh /home/user/c1-own nojoin. P1 found a SECOND fault in the join (one-pointer struct over memory; 41 silent of 375), cured in the same commit by 16:00Z. I told COORD: my view = go WITHOUT the join. Decision 18:00Z.
B: cgo3 152/152. un52 (libraries, GolibTests, in c1-reh, detached at e45000121a) waits for un53 (std).


## 2027-01-02 12:15Z
J704 HAS A FOOTPRINT in the library: runtime/linux/proc.cs, 2 lines (sigset). B = claude/c1-union-without-join ede3393f77 with it; asked COORD: take (my view) or leave out (revert db276ac7b7, ede3393f77; move its KI entry up). un52 runs in c1-reh on ede3393f77 (libraries, GolibTests). Fixed point 1 on B holds with that file.


## 2027-01-02 12:35Z
DECIDED by COORD: NO JOIN in 1.26.12.4. Base = ede3393f77 (DON'T PUSH claude/c1-union-without-join; native parts run on it). CANDIDATE = claude/c1-candidate-1-26-12-4 e8693e504d (+ 8 open KI entries, ki_eight.py). To come: P4's cure of CP0002 (reflect Value.Fields, trace Summarizer.Event twins; by 16:00Z), P6's release text (by 20:00Z, on the candidate).
ASKED COORD: P1's J704 second commit 3bfdd6e935 = claude/c1-candidate-with-j704-second 9ab72561ae (library = round seven). un54 (rows, h/go2cs-j2), un55 (std) on it in c1-own.
CANDIDATE 4e1b555edd (c1-gt): + P2's KI entry ab88dda302. P2's e62aea5260 waits for the join.


## 2027-01-02 12:55Z
P6 found: 15 of the 69 "cured" entries are NOT cured without the join (P2's branches); P6 puts them back on P6's text branch (from 4e1b555edd): DON'T do it twice. My check by J numbers agrees. Open: J670, J671 run on the candidate (S/three). P1 J704 second commit: SEAT READY, footprint 0 by P1 over five targets; mine runs (un54, un55).


## 2027-01-02 13:05Z
CANDIDATE = e688b65e0b (P6's text, 53 cured). J670 and J671 are NOT cured (examples fail on the candidate): move both to the open ones, count 51 (KnownIssues, NEWS:38, news page:166) when S/nine.res (nine more examples: J604 J585 J586 J587 J599 J600 J605 ...) is read, in ONE edit. P6 knows that the count may change.


## 2027-01-02 13:20Z
CANDIDATE = e997a1c54a (c1-gt): J704 complete, P6's text, 50 cured. COORD said YES to J704's second commit; long tests run on claude/c1-candidate-with-j704-second 9ab72561ae: DON'T PUSH there. Missing: P4's two twins (by 16:00Z). THEN on the last tip: un54 type (rows), un55 type (std), un52 type (libraries, GolibTests), cgo3, converter package + GenTests (un44 type).
CANDIDATE b289734d9b: + P6's texts of 7721940578 (J704's stores, C pointer slice entry). c1-union worktree removed (branch pushed).
P6's 9b3fc566dc compared with the candidate b289734d9b (see mail 130813Z)
un52 (ede3393f77): Failed:     0, Passed:  4716, Skipped:    69, Total:  4785
FINAL RUNS on the last tip: 1) build h/go2cs-fin in c1-own at the tip; un60.sh rows (c1-own) 2) un61.sh std five targets (c1-own, after un60) 3) un62.sh libraries + GolibTests (c1-reh) 4) un63.sh converter package, internal, GenTests (c1-gt) 5) cgo3.sh c1-reh fin (after un62). No more than two heavy ones at once; std and the library build not together (disk).


## 2027-01-02 13:20Z
un55: std 0 diffs on 9ab72561ae; un63 (converter, internal, GenTests) runs on the candidate b289734d9b in c1-gt: DON'T edit src/go2cs there until it ends.


## 2027-01-02 13:45Z
CANDIDATE COMPLETE: 4f1a95d2c4 (P4 7ce645f2dd in). Mailed. Final runs: un62 (c1-reh), un60 + un61 (c1-own, branch claude/c1-candidate-final tracks the candidate), cgo3 after un62; un63 runs on b289734d9b (c1-gt).
un63 on b289734d9b: 13:15:58 head b289734d9b free 6.2G go2cs rc=0 13:52:48 internal Passed!  - Failed:     0, Passed:  1420, Skipped:     0, Total:  1420, Duration: 3 m 36 s - GenTests.dll (net10.0) 13:57:16 gentests 13:57:17 UN63DONE 
un60: rows 0 diffs on 4f1a95d2c4 (status 0)
un61 (std, c1-own) waits for un62's libraries; un64 = converter, internal, GenTests on 4f1a95d2c4 (c1-gt). Then cgo3.sh /home/user/c1-reh fin after un62.
un62 on 4f1a95d2c4: libraries 0/0 both, GolibTests 4716/0. un64: converter rc 0, internal ok. cgo3 fin waits for un64; un61 (std) runs.
FIXED POINT 1 and 2 HOLD on 4f1a95d2c4 (un61: 0 diffs, un60: 0). un65 = programs on the candidate (c1-own).


## 2027-01-02 14:47Z
ALL MY RUNS GREEN on 4f1a95d2c4 (cgo3 152/152), mailed. un65 (165 programs) runs. Open: MEASURE cell (win-x64 size); COORD's battery.
un65: 163 EQUAL, none differs, on 4f1a95d2c4. Nothing of mine runs but the watcher.


## 2027-01-02 15:25Z
COORD: battery 6 on 4f1a95d2c4: no real red so far; cgo half of release-smoke green on five systems. ONE LAST COMMIT ROUND on claude/c1-candidate-1-26-12-4, ONLY ON COORD'S MAIL that all three are ready (until then do NOTHING): (1) win-x64 size = the MEASURE cell (docs/news/release-1-26-12-4.md:175, and NEWS if there); (2) P6's sentence for the upgrade section (own branch, about 22:00Z); (3) H's correction of two GolibTests in Debug (PanicFramesReviewTests.ShapeA_, PanicFramesVerificationTests.ATailCallingForwarder), tests only. AFTER IT: docs, licensing and project guards once; `git diff 4f1a95d2c4 -- src/core src/gen src/go2cs` must show nothing: say so to COORD.
(2) READY: P6 55efe0c2bb on claude/p6-release-upgrade-loops (docs/news page, +5 lines, on 4f1a95d2c4). Waiting for (1) the size, (3) H's tests and COORD's mail.


## 2027-01-02 16:35Z
LAST ROUND may hold CODE: P4's J709 (go2cs-gen TwinGenerator.cs alone; by 19:00Z; C3 reads by 22:00Z). claude/c1-candidate-last-round 665e358b64 (c1-own) = 4f1a95d2c4 + H 7054972662 + P6 55efe0c2bb. WHEN P4's COMES, put it there and measure: GenTests, GolibTests, library linux+windows with warnings as errors, generator output WITHOUT twins equal to 4f1a95d2c4: genhash.sh TREE TAG (baseline gen-base.* runs in c1-reh), compare gen-base.{linux,windows,rows}.sum with the new ones. COORD GIVES THE WORD for the merge into the candidate. Then the size cell, guards, and the git diff.
genhash baseline: base.linux 18211, base.windows 18182, rows 280


## 2027-01-02 18:00Z
LAST ROUND tip 69ea98527f (+ P4 594661d6fd), mailed. Measure: genhash.sh c1-own new (linux, windows), darwin build, GenTests, GolibTests, library GoTwins=false compare, some fifty programs.
RUN: genlib new (c1-own), genrows base (c1-reh) then GenTests+GolibTests un66 (c1-gt, detached at 69ea98527f). THEN: genrows new (c1-own), gennotwins base (c1-reh) and new (c1-own), compare .sum files; P4's GenTests row on top.


## 2027-01-02 17:40Z
C3 clears P4's commit and cures a SECOND loss of twins (ForwarderSkip, TwinGenerator.Iface.cs; issue 232) on top of 69ea98527f by 21:00Z, P4 reads. THEN: C3's commit, P4's GenTests row, mail the tip = the last with code. EXTRA MEASURE: every hidden twin of the published 1.26.12.3 assemblies (9,423 in 204) against my builds for linux, windows, darwin: C3's program, asked through COORD (C3 has no inbox); else write my own.


## 2027-01-02 18:30Z
LAST ROUND 08d729a011 (+ 178 MB, docs). 69ea98527f: library 3 systems 0/0, GenTests 1420, GolibTests 4716/0. Generated files hold the FOLDER'S PATH: compare only builds of c1-own. genall.sh base runs in c1-own (detached at 4f1a95d2c4); then on the tip with C3's commit: checkout in c1-own, genall.sh new, diff gen-base.* gen-new.*; P4-only library sums are in gensums/69ea.*. WHEN QUIET: runtime.Caller at 200 deep measured again on the candidate (page says 3.2 us, read on the join's tree).


## 2027-01-02 18:47Z
NEXT RELEASE (not 1.26.12.4): P1's join tip 3e9e9c5809 (claude/p1-one-place-step-1-on-p2, both cures; on 434fb4755c), P2 ab88dda302 on 419a19468b (CS9342). Base for it: claude/c1-union-eighth 3ef5d54003 (one merge + ten library files).


## 2027-01-02 18:55Z
LAST ROUND TIP 165fbb0117 (+ C3 cc4075ff88), mailed. TO COME, not packed: P4's GenTests row, P6's KI entry J718. MEASURES on 165fbb0117: genall.sh base finishes (c1-own at 4f1a95d2c4), then checkout 165fbb0117 in c1-own and genall.sh new; GolibTests; C3's comparer claude/c3-probe-programs 18b109ce2a src/tests/Probes/c3/tools/twcmp (README has the commands, seven lines expected).


## 2027-01-02 19:00Z
J720 (A reviewer; loud; golib by J676 d44493ca66, GoArrayDimsOf without the condition on the path's length): P6 cures on top of the last round, first reading 20:00Z; C4 reads. THEN put it on, mail the tip: everything hosted starts on THAT one. GolibTests/library builds only then. P4's GenTests row and P6's J718 entry may go on before. genall.sh base still runs in c1-own.


## 2027-01-02 19:20Z
LAST ROUND 3562e21609 (+ P4 8b668b52de tests). GenTests 1427/0. MISSING: J720 (P6, golib; reader C4), J718 entry (P6).
genall base done; genall.sh new runs in c1-own at 3562e21609; then compare gen-base.X.sum with gen-new.X.sum
