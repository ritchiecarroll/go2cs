"""Each test class from synthetic comparison records. Run: python3 -I testclass_test.py"""
import json, os, shutil, sys, tempfile, unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import testclass  # noqa: E402

MOD = 'example.com/m'


def make(records, log='', finished=True):
    """finished adds testrun's exit-0 line, as a run that reached phase B's end and passed would leave."""
    if finished and 'testrun rc=' not in log and '-tests -recurse failed:' not in log:
        log += '\ntestrun rc=0 1s\n'
    out = tempfile.mkdtemp()
    for rel, rec in records.items():
        d = os.path.join(out, 'src', 'example.com', 'm', *([] if rel == '.' else rel.split('/')))
        os.makedirs(d, exist_ok=True)
        with open(os.path.join(d, 'go2cs_test_comparison.json'), 'w') as f:
            json.dump(rec, f)
    path = os.path.join(out, 'run.log')
    with open(path, 'w') as f:
        f.write(log)
    return out, path


def rec(go, cs, status='failing'):
    return {'status': status, 'go': go, 'csharp': cs, 'errors': []}


class TestClasses(unittest.TestCase):
    def cls(self, records, log='', finished=True):
        out, path = make(records, log, finished)
        self.addCleanup(shutil.rmtree, out, True)
        return testclass.classify(MOD, out, path)

    def test_a_fatal_inside_one_package_is_unfinished_never_a_verdict(self):
        # the records left behind read as a pass; the run stopped in its second package, so they are not a verdict
        log = ('-tests example.com/m -> /o/m\n-tests example.com/m: validated\n-tests example.com/m/sub -> /o/sub\n'
               '2026/12/06 20:00:00 Failed to convert package tests in "/m/sub": boom\ntestrun rc=1 9s\n')
        r = self.cls({'.': rec({'A': 'pass'}, {'A': 'pass'}, 'validated')}, log)
        self.assertEqual(r[0], 'unfinished')
        self.assertIn('no phase-B summary (rc=1); stopped in example.com/m/sub: ', r[5])
        self.assertIn('Failed to convert package tests', r[5])

    def test_a_run_with_no_exit_line_is_unfinished(self):
        r = self.cls({'.': rec({'A': 'pass'}, {'A': 'pass'}, 'validated')}, 'panic: runtime error\n', finished=False)
        self.assertEqual(r[0], 'unfinished')
        self.assertIn('testrun recorded no exit', r[5])

    def test_the_driver_summary_finishes_a_failed_run(self):
        log = ('2026/12/06 20:00:00 -tests -recurse failed: phase B: 1 of 2 package(s) failed:\n'
               '  example.com/m/sub: not built: test project example.com.m.sub.tests.csproj: CS0234:1\n'
               '    /o/x.cs(1,1): error CS0234: The type or namespace name does not exist [/o/sub/example.com.m.sub.tests.csproj]\n'
               'testrun rc=1 9s\n')
        r = self.cls({'.': rec({'A': 'pass'}, {'A': 'pass'}, 'validated')}, log)
        self.assertEqual(r[0], 'tests-fail')
        self.assertIn('sub: not built: test project example.com.m.sub.tests.csproj: CS0234:1', r[5])

    def test_a_package_the_vet_off_run_refused_has_its_verdict_from_the_run_before(self):
        head = '2026/12/06 20:00:00 -tests -recurse failed: phase B: %d of 3 package(s) failed:\n'
        before = make({'.': rec({'A': 'pass'}, {'A': 'pass'}, 'validated'), 'red': rec({'R': 'pass'}, {'R': 'fail'})},
                      head % 2 + '  example.com/m/red: failing: R: Go="pass" C#="fail"\n'
                      '  example.com/m/vet: failed: test action "all": the Go side did not build (vet: x);\n')
        self.addCleanup(shutil.rmtree, before[0], True)
        refused = ('failed: test action "all": -test-oracle-vet-off: go test\'s vet checks pass for %s, so its go test runs '
                   'with them\n')
        out, path = make({'vet': rec({'V': 'pass'}, {'V': 'pass'}, 'validated')}, head % 2 +
                         '  example.com/m: ' + refused % MOD + '  example.com/m/red: ' + refused % (MOD + '/red'))
        self.addCleanup(shutil.rmtree, out, True)
        self.assertEqual(testclass.classify(MOD, out, path)[:5], ('tests-fail', 1, 1, 0, ['.', 'red']))
        r = testclass.classify(MOD, out, path, before)
        self.assertEqual(r[:5], ('tests-fail', 2, 3, 0, []))
        self.assertEqual([f[:4] for f in r[6]], [('red', 'R', 'pass', 'fail')])

    def test_pass_needs_skip_matched_by_skip(self):
        self.assertEqual(self.cls({'.': rec({'A': 'pass', 'B': 'skip'}, {'A': 'pass', 'B': 'skip'}, 'validated')})[0], 'tests-pass')
        self.assertEqual(self.cls({'.': rec({'A': 'pass', 'B': 'skip'}, {'A': 'pass', 'B': 'pass'})})[0], 'tests-fail')

    def test_close_at_ninety_percent(self):
        go = {'T%d' % i: 'pass' for i in range(10)}
        cs = dict(go, T0='fail')
        self.assertEqual(self.cls({'.': rec(go, cs)})[0], 'tests-close')
        cs = dict(cs, T1='fail')
        self.assertEqual(self.cls({'.': rec(go, cs)})[0], 'tests-fail')

    def test_not_built_when_no_host_ran(self):
        self.assertEqual(self.cls({'.': rec({'A': 'pass'}, {}, 'conversion-blocked')})[0], 'tests-not-built')

    def test_one_package_not_built_is_fail_not_pass(self):
        r = self.cls({'.': rec({'A': 'pass'}, {'A': 'pass'}, 'validated'), 'sub': rec({'B': 'pass'}, {}, 'conversion-blocked')})
        self.assertEqual(r[0], 'tests-fail')

    def test_go_failing_here_is_not_measurable(self):
        go = {'T%d' % i: 'pass' for i in range(5)}
        go['Dial'] = 'fail'
        r = self.cls({'.': rec(go, dict(go))})
        self.assertEqual(r[0], 'not-measurable')

    def test_capability_block_is_not_measurable(self):
        r = {'status': 'infrastructure-blocked', 'go': {}, 'csharp': {}, 'errors': ['unsupported testing capabilities: x']}
        self.assertEqual(self.cls({'.': r})[0], 'not-measurable')

    def test_not_built_names_the_driver_reason(self):
        log = ('-tests -recurse failed: phase B: 1 of 1 package(s) failed:\n'
               '  example.com/m: conversion: 2 unresolved dynamic type(s) were emitted as raw Go source\n')
        r = self.cls({}, log)
        self.assertEqual(r[0], 'tests-not-built')
        self.assertIn('example.com/m: conversion: 2 unresolved dynamic type(s)', r[5])

    def test_driver_failed_package_without_record_is_not_built(self):
        log = ('-tests -recurse failed: phase B: 1 of 2 package(s) failed:\n'
               '  example.com/m: test action "all": dotnet publish /x/m.tests.csproj\n'
               '/x/w.cs(1,1): warning GO2CS0020: noise\n'
               '/x/I.g.cs(661,10): error CS9144: Cannot intercept method \'E.Info\' [/x/m.tests.csproj]\n')
        r = self.cls({'sub': rec({'A': 'pass'}, {'A': 'pass'}, 'validated')}, log)
        self.assertEqual(r[0], 'tests-fail')
        self.assertEqual(r[4], ['.'])
        self.assertIn("CS9144 Cannot intercept method 'E.Info'", r[5])

    def test_go_side_unbuilt_is_not_measurable(self):
        log = 'comparison failed: the Go side did not build (./e_test.go:1:2: non-constant format string); A: Go="" C#="pass"\n'
        r = self.cls({'.': rec({}, {'A': 'pass'})}, log)
        self.assertEqual(r[0], 'not-measurable')
        self.assertIn('non-constant format string', r[5])

    def test_not_applicable_packages_are_ignored(self):
        r = self.cls({'.': rec({'A': 'pass'}, {'A': 'pass'}, 'validated'), 'doc': rec({}, {}, 'not-applicable')})
        self.assertEqual(r[0], 'tests-pass')

    def test_roots_group_subtests_under_parent_line(self):
        fails = [('.', 'T', 'pass', 'fail', 'want 3 got 4'), ('.', 'T/a', 'pass', 'fail', ''), ('.', 'U', 'pass', 'fail', 'want 1 got 2')]
        groups = dict(testclass.roots(fails))
        self.assertEqual(len(groups['want N got N']), 3)


if __name__ == '__main__':
    unittest.main()
