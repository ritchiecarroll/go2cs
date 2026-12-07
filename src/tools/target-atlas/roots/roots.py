"""roots.py <rank>=<build.log>... : assign every distinct C# error to a root; print per-module root sets as TSV.

A root is one converter defect: the first RULES row whose file, code and message patterns all match an error names
it. Rows print as: rank, root, distinct errors, the root's first error line. An error no rule matches prints as
UNASSIGNED:<code>:<path tail>, so a run that leaves any is incomplete. Roots marked X: (G:, H:, R:, C1:) are the ones
a lane is already curing.
Only the first error layer is visible: a project depending on a failed one is skipped, not compiled."""
import os, re, sys, subprocess, collections
ERRS = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'errs.py')
def igen_collision(f, msg):
    m = re.match(r'go2cs\.ImplementGenerator/go\.(\S+?)_package\.(\w+)-', f)
    if not m: return False
    pkg, name = m.group(1).split('.')[-1], m.group(2)
    r = re.match(r"'(?:ж<)?(\w+)_package\.(\w+)>?'", msg)
    return bool(r) and r.group(2) == name and r.group(1) != pkg
RULES = [  # (root id, file regex, code regex, message regex)
 ('H:ptr-to-array-element', r'filippo\.io/edwards25519', 'CS1929', r"field_package\.Element"),
 ('G:zap-generic-delegate-adapter', r'go\.uber\.org/zap', r'CS1526|CS1002', ''),
 ('C1:protobuf-iface-accessibility', r'', 'CS0061', r"base interface .* is less accessible than interface"),
 ('C1:protobuf-generic-iface-TypeDescriptor', r'protoreflect', r'CS0305|CS0246|CS0738', r''),
 ('R:forwarder-constraint-alias', r'x/exp/constraints', 'CS0305', r'cmp_package\.Ordered'),
 ('select-case-commaok-same-name', r'fsnotify/cmd/fsnotify/dedup', r'CS0841|CS0136', r"'ok'"),
 ('embedded-empty-iface-or-error-in-iface-list', r'aux_imports_embedded_interface/faux', 'CS0527', r"Type 'object'"),
 ('R:xtext-promoted-anon-field', r'x\.text\.encoding\.internal_package\.Encoding', r'CS0120|CS1061', ''),
 ('gorm-clause-defined-struct-dup-member', r'clause_package\.(Gt|Gte|Lt|Lte|Neq|Like)', 'CS0102', ''),
 ('ptr-conversion-to-named-map-array', r'', 'CS0030', r"Cannot convert type 'go\.ж<go\.(map|array)<.*' to 'go\.ж<"),
 ('named-slice-of-foreign-named-slice', r'pgtype/builtin_wrappers|sqlx/types|collate/build', r'CS0030|CS0029|CS0315|CS0021', r'netIPWrapper|JSONText|slice<byte>|ContractTrieSet|entrySort'),
 ('func-literal-to-named-func-type', r'secure/precis', 'CS0029', r"System\.Action<.*Option"),
 ('blank-param-vs-method-type-param', r'', 'CS0412', ''),
 ('implement-adapter-same-name-type-collision', None, 'CS1929', None),
 ('embedded-func-type-promotion', r'go_redis|gomega.format_package\.customFormatterKeyPair|go-redis/redis/v8|bsoncodec_package\.decodeAdapter', r'CS1929|CS0149', ''),
 ('promoted-iface-method-via-embedded-iface', r'reflect2_package\.safeType|socks_package\.Conn-|afero_package\.IOFS-|codec_package\.(bytes|interface)ExtWrapper-', r'CS1929|CS1061|CS0120', ''),
 ('pkginfo-forwarder-missing-arg', r'package_info\.cs', 'CS7036', '⁔'),
 ('generic-named-func-type-arg', r'btree', 'CS1503', r'LessFunc<T>'),
 ('vendored-x-binding-in-module', r'', 'CS0234', r"'(cryptobyte_package|chacha20poly1305_package|chacha20_package|\w+_package|net|text)' does not exist in the namespace 'go\.golang\.org\.x(\.crypto)?'"),
 ('same-name-package-import-shadow', r'x/crypto/sha3|sha3_package\.shakeWrapper|apimachinery/pkg/conversion|sigs\.k8s\.io/json|x/net/webdav|import_embedded_interface/bugreport', r'CS0426|CS1503|CS0029', r"'SHAKE'|reflect_package|RawMessageж\w*(Unm|M)arshaler|xml_package|ersatz_package"),
 ('namespace-capture-needs-global-qualifier', r'', r'CS0234', r"does not exist in the namespace 'go(\.[\w.]*)?\.go'"),
 ('namespace-capture-needs-global-qualifier', r'', r'CS0426|CS0234', r"'\w+_package' does not exist in the type '\w+_package'|'gzip_package' does not exist in the namespace 'go\.github\.com\.klauspost\.compress'"),
 ('main-dir-subpackage-bare-namespace', r'onsi/ginkgo/ginkgo/|watch_package|swag/example/basic|api_package|FieldAccessGenerator', r'CS0234|CS0246|CS0426', ''),
 ('vendored-x-binding-in-module', r'acme/autocert|autocert_package', 'CS0234', r"'(net|text)' does not exist in the namespace 'go\.golang\.org\.x'"),
 ('unsafe-ptr-uintptr-named', r'x/tools/internal/event/label|zerolog/diode', r'CS1503|CS0030', ''),
 ('generic-param-to-iface-arg', r'ast/inspector', 'CS1503', ''),
 ('escaped-const-name-cross-pkg', r'x/net/html', 'CS0117', r'ΔMain'),
 ('typeparam-default-compare', r'', 'CS8761', ''),
 ('interceptor-signature-mismatch', r'LiteralInterceptorGenerator', 'CS9144', ''),
 ('method-group-with-ref-args', r'klog/v2/k8s_references', r'CS1503|CS1620|CS1615', ''),
 ('concrete-to-typeparam-conversion', r'charmbracelet/x/ansi', 'CS0030', r"to 'T'"),
 ('embedded-field-access-on-value', r'x/net/ipv[46]', 'CS1929', r'PacketConn'),
 ('named-string-from-ip-conversion', r'k8s\.io/utils/net', 'CS0030', 'IPFamily'),
 ('function-local-type-name-collision', r'go-openapi/spec', 'CS0029', r'gob\w*Alias'),
 ('generic-constraint-iface-typearg', r'olekukonko/ll', 'CS0311', ''),
 ('const-int-to-uint-implicit', r'andybalholm/brotli', 'CS0266', ''),
 ('method-value-to-typed-delegate', r'klauspost/compress/s2|jinzhu/gorm', 'CS0123', ''),
 ('iface-value-assert-object', r'jinzhu/gorm', r'CS0266|CS0411|CS8129|CS8130', ''),
 ('append-string-spread-span', r'go-sql-driver/mysql|catmsg', 'CS1061', 'ꓸꓸꓸ'),
 ('array4-assign-missing', r'', 'CS1929', r"'array4<"),
 ('func-literal-result-covariance', r'gorilla/handlers', 'CS0029', ''),
 ('shadowed-local-rename', r'ginkgo/internal/remote', 'CS0103', ''),
 ('unexported-type-in-exported-member', r'cldr_package|websocket_package\.Conn', r'CS0053|CS0050|CS0051', ''),
 ('slice-to-named-array-conversion', r'x/net/quic', 'CS0030', r"slice<byte>' to .*statelessResetToken"),
 ('generic-method-inference-on-ptr-receiver', r'x/net/quic', 'CS0411', 'atomicBits'),
 ('named-rune-to-string-conversion', r'goccy/go-yaml/token', 'CS0030', r"Character' to 'go\.@string'"),
 ('ptr-to-value-implicit-assign', r'ugorji/go/codec', 'CS0029', r"ж<.*structFieldInfoPathNode"),
 ('ref-return-auto-property-embedded', r'TypeGenerator', 'CS8145', ''),
 ('range-over-deref-slice-ptr', r'gnostic-models/jsonschema', r'CS1061|CS8130|CS8183', ''),
 ('type-name-collides-with-System', r'', 'CS0104', r"and 'System\."),
]
LINE = re.compile(r'(\S+?)\((\d+)\) (CS\d+): (.*)')
def assign(f, code, msg):
    for rid, fr, cr, mr in RULES:
        if fr is None:
            if re.fullmatch(cr, code) and igen_collision(f, msg): return rid
            continue
        if re.search(fr, f) and re.fullmatch(cr, code) and re.search(mr, msg): return rid
    return 'UNASSIGNED'
out = collections.OrderedDict()
for arg in sys.argv[1:]:
    rank, log = arg.split('=', 1)
    res = subprocess.run([sys.executable, '-I', ERRS, log], capture_output=True, text=True).stdout.splitlines()[1:]
    cnt = collections.Counter(); first = {}
    for l in res:
        m = LINE.match(l)
        if not m: continue
        rid = assign(m.group(1), m.group(3), m.group(4))
        if rid == 'UNASSIGNED': rid = 'UNASSIGNED:' + m.group(3) + ':' + m.group(1).rsplit('/',1)[0][-50:]
        cnt[rid] += 1; first.setdefault(rid, l[:300])
    out[rank] = (cnt, first)
for rank, (cnt, first) in out.items():
    for rid, n in cnt.items():
        print(f'{rank}\t{rid}\t{n}\t{first[rid]}')
