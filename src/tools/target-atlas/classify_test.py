"""python3 -m unittest classify_test, from this directory (-I would hide the classify module beside it)"""
import os, tempfile, unittest
import classify


def logs(convert='', build='', download=''):
    d = tempfile.mkdtemp()
    for name, text in (('convert.log', convert), ('build.log', build), ('download.err', download)):
        with open(os.path.join(d, name), 'w', encoding='utf-8') as f:
            f.write(text)
    return d


class ClassifyTest(unittest.TestCase):
    def test_a_refusal_outranks_its_build_errors(self):
        d = logs(convert='/m/k8s.io/client-go@v0.37.0/tools/cache/controller.go(447,55): error GO2CS2005: x\n'
                         '2026/12/04 19:42:06 Recursive module conversion failed: 212 packages refused: a, b\n')
        cls, detail = classify.classify('k8s.io/client-go', 'timed-out', '-', d)
        self.assertEqual(cls, 'refused')
        self.assertIn('GO2CS2005:1', detail)
        self.assertIn('212 packages refused', detail)

    def test_a_local_replace_is_not_a_converter_result(self):
        d = logs(convert='go: go.opentelemetry.io/otel/metric@v1.46.0 (replaced by ./metric): reading metric/go.mod\n')
        self.assertEqual(classify.classify('go.opentelemetry.io/otel', 'convert-failed', '-', d)[0], 'not-measurable')

    def test_a_newer_go_requirement(self):
        d = logs(download='k8s.io/kube-openapi@v0.0.0-x requires go >= 1.27.0 (running go 1.26.11)\n')
        self.assertEqual(classify.classify('k8s.io/kube-openapi', 'download-failed', '-', d)[0], 'needs-newer-go')

    def test_bodies_missing_splits_own_from_dependency_by_the_module_cache_spelling(self):
        stub = '(13,1): warning GO2CS2012: f has no Go body\n'
        own = logs(convert='/m/github.com/!burnt!sushi/toml@v1.6.0/a.go' + stub)
        dep = logs(convert='/m/github.com/modern-go/reflect2@v1.0.2/a.go' + stub)
        self.assertEqual(classify.classify('github.com/BurntSushi/toml', 'compiled', '-', own)[0], 'compiles; bodies missing (own)')
        self.assertEqual(classify.classify('github.com/BurntSushi/toml', 'compiled', '-', dep)[0], 'compiles; bodies missing (dependency)')

    def test_compile_errors_with_no_refusal_are_a_converter_defect(self):
        d = logs(build='x.csproj : CSC : error CS8785: Generator failed [p.csproj]\n')
        self.assertEqual(classify.classify('m', 'errors', 'CS0103:1', d)[0], 'converter-defect')

    def test_a_cgo_off_stub_that_compiles_needs_cgo(self):
        self.assertEqual(classify.classify('github.com/mattn/go-sqlite3', 'compiled', '-', logs(), True)[0], 'compiles; needs -cgo')
        self.assertEqual(classify.classify('github.com/google/uuid', 'compiled', '-', logs())[0], 'compiles')


if __name__ == '__main__':
    unittest.main()
