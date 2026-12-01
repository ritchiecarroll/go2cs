# Generics hunt programs, 2026-11-30 to 2026-12-01 (lane P6)

Small Go programs written to find converter defects in generic code, kept as regression cover. Each file is one
`package main` program with no imports outside the standard library; to run one, copy it alone into an empty
directory with a `go.mod` (`module hunt/<name>`, `go 1.26`). They are not built here. After .5 they are folded into
a few multi-file behavioral projects.

**Base**: master 4e3850f0b8, linux-x64, Go 1.26.11, .NET 10, `GoTargetOS=linux`.

**Command**, per program: `go build` and run it; convert the directory with the converter
(`go2cs -go2cspath <repo>/src <dir> <out>`); `dotnet build -c Debug -p:GoTargetOS=linux` the output and run it; MATCH
means identical stdout and the same exit code.

**Result columns**: `master` is master 4e3850f0b8's converter. `union` is a scratch merge, never pushed, of P6's five
seat branches (claude/p6-type-param-idioms, claude/p6-ptr-param-conversion, claude/p6-spread-func-results,
claude/p6-typeparam-local-rename, claude/p6-ptr-method-constraint-refusal) with claude/c1-approx-string-constraint
(ee5242c4d3) and claude/p2-generic-iface-assert (83dc193a95). DIFF is a different output or exit code (a silent wrong,
or a crash where the C# exit code is 2); COMPILE-FAIL is a C# build error; CONVERT-FAIL is the converter refusing.
`u05_method_only_key` is not valid Go (`go build` refuses it) and counts for nothing.

| Program | master | union |
|:--|:--|:--|
| `a01_generic_array_identity` | DIFF | DIFF |
| `a02_generic_array_mapget` | DIFF | DIFF |
| `a03_generic_array_field_method` | DIFF | DIFF |
| `a04_generic_array_slice_elem` | DIFF | DIFF |
| `a05_generic_array_store` | DIFF | DIFF |
| `a06_generic_array_zero_mapmiss` | DIFF | MATCH |
| `a07_generic_struct_with_array` | DIFF | DIFF |
| `a08_generic_array_ctl_concrete` | MATCH | MATCH |
| `c3_probe_assert` | DIFF | MATCH |
| `egaz` | DIFF | MATCH |
| `f01_spread_functype` | COMPILE-FAIL | MATCH |
| `f02_multivar_functype` | MATCH | MATCH |
| `g00_control` | MATCH | MATCH |
| `g01_constraint_method` | COMPILE-FAIL | COMPILE-FAIL |
| `g02_embed_generic` | COMPILE-FAIL | COMPILE-FAIL |
| `g02b_embed_depth1` | MATCH | MATCH |
| `g02c_embed_depth2_generic_outer` | COMPILE-FAIL | COMPILE-FAIL |
| `g03_method_inst` | MATCH | MATCH |
| `g04_generic_alias` | MATCH | MATCH |
| `g05_typeparam_array` | MATCH | MATCH |
| `g06_typeparam_chan_func` | MATCH | MATCH |
| `g07_infer_nested` | MATCH | MATCH |
| `g08_zero_values` | DIFF | MATCH |
| `g08b_zero_values_noarray` | DIFF | MATCH |
| `g08c_zero_values_noarray2` | MATCH | MATCH |
| `g09_typeswitch_T` | MATCH | MATCH |
| `g10_iface_typeparam` | MATCH | MATCH |
| `g11_ptr_constraint` | COMPILE-FAIL | CONVERT-FAIL |
| `g12_comparable_eq` | MATCH | MATCH |
| `g13_recursive_types` | MATCH | MATCH |
| `g14_partial_inst` | COMPILE-FAIL | MATCH |
| `g14b_partial_inst_noconv` | MATCH | MATCH |
| `g15_conv_overflow` | MATCH | MATCH |
| `g16_fmt_generic` | MATCH | MATCH |
| `g17_iter_seq` | MATCH | MATCH |
| `g18_embed_ptr_generic` | MATCH | MATCH |
| `g19_generic_errors` | MATCH | MATCH |
| `g20_minmax_builtin` | DIFF | DIFF |
| `g21_generic_alias_params` | MATCH | MATCH |
| `g22_core_type_infer` | COMPILE-FAIL | COMPILE-FAIL |
| `g22b_chan_core_recv` | COMPILE-FAIL | COMPILE-FAIL |
| `g22c_chan_param_plain` | MATCH | MATCH |
| `g23_embedded_generic_iface_depth2` | MATCH | MATCH |
| `g24_float32_generic` | MATCH | MATCH |
| `g25_generic_closure_counter` | MATCH | MATCH |
| `g26_generic_method_values_struct` | MATCH | MATCH |
| `g27_generic_map_struct_values` | DIFF | DIFF |
| `g27a_generic_method_zero_mapmiss` | DIFF | DIFF |
| `g27b_companion_struct_zero` | DIFF | DIFF |
| `g27c_concrete_inst_map_and_field` | COMPILE-FAIL | COMPILE-FAIL |
| `g27d_concrete_inst_zero` | DIFF | DIFF |
| `g27e_named_array_type_arg` | COMPILE-FAIL | COMPILE-FAIL |
| `g28_deref_ptr_generic` | DIFF | DIFF |
| `g30_variadic_generic_method` | MATCH | MATCH |
| `g31_generic_goroutines_select` | MATCH | MATCH |
| `g32_typeswitch_slice_T` | MATCH | MATCH |
| `g33_typeparam_shadow` | COMPILE-FAIL | MATCH |
| `g34_reflect_generic` | MATCH | MATCH |
| `g40_generic_assert_concrete` | COMPILE-FAIL | MATCH |
| `g41_ptr_T_param` | COMPILE-FAIL | MATCH |
| `g42_ptr_param_conv_scope` | COMPILE-FAIL | MATCH |
| `g43_iface_lit_ptr` | DIFF | MATCH |
| `g44_iface_lit_nonempty_local` | CONVERT-FAIL | CONVERT-FAIL |
| `g45_iface_lit_untyped` | DIFF | MATCH |
| `g46_ptr_constraint_inline` | CONVERT-FAIL | CONVERT-FAIL |
| `g47_anon_iface_assert` | MATCH | MATCH |
| `g48_fma` | MATCH | MATCH |
| `g50_stack_queue` | MATCH | MATCH |
| `g51_map_filter_reduce` | MATCH | MATCH |
| `g52_slices_maps_pkgs` | MATCH | MATCH |
| `g53_generic_stringer` | MATCH | MATCH |
| `g54_generic_alias124` | MATCH | MATCH |
| `g55_generic_tree_walk` | MATCH | MATCH |
| `g56_generic_embed_in_plain` | MATCH | MATCH |
| `g57_comparable_zero_eq` | DIFF | MATCH |
| `p00_posctl` | DIFF | DIFF |
| `t01_switch_T_iface` | DIFF | MATCH |
| `u01_conv_into_T` | COMPILE-FAIL | MATCH |
| `u02_conv_near` | COMPILE-FAIL | MATCH |
| `u03_tp_method_expr` | COMPILE-FAIL | MATCH |
| `u04_comparable_method_key` | COMPILE-FAIL | MATCH |
| `u05_method_only_key` | DIFF | DIFF |
| `v01_negzero_const` | DIFF | DIFF |

Totals over the 82 valid programs: master 39 MATCH, 23 DIFF, 18 COMPILE-FAIL, 2 CONVERT-FAIL; union 58, 14, 7, 3.
The five `g27a` to `g27e` programs were added on 2026-12-01 to size `g27`, after the final hunt post; same base, command and union.
Findings and owners: the P6 hunt posts to COORD of 2026-11-30 and 2026-12-01 on the fleet mailbox.
