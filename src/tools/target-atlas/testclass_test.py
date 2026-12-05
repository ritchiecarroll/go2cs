"""Each test class from synthetic comparison records. Run: python3 -I testclass_test.py"""
import json, os, shutil, sys, tempfile, unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import testclass  # noqa: E402

MOD = 'example.com/m'


def make(records, log=''):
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
    def cls(self, records, log=''):
        out, path = make(records, log)
        self.addCleanup(shutil.rmtree, out, True)
        return testclass.classify(MOD, out, path)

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
