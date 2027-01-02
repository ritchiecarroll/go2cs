# The tested nugetgo modules, with the pack arguments each is published with and the counts its proof reads. Read by
# Invoke-NugetgoRepack.ps1. A rebuild changes the package version and the digests (the converter and the closure move);
# it never changes these counts. A count that moves is a finding, posted before any owner sees a sheet.
#
# Upstream, LicenseSpdx and UpstreamPublishes are read from the published packages' nuspecs (2026-10-14); cobra's, which
# has none yet, from its source (the holder its files name, and LICENSE.txt). Maintainer names whom
# the repository's page offers the repository to, where that is not the module path. The hand-written parts of a module's
# pages are in pages/<conversion repository>/. Kit names the kit the published package came from, for provenance. Expect is per package:
# matched, disclosed; re-read at go1.26.10 by P1 and P2 at 9dcf0bafe1 (2026-10-24), equal to the published counts.
# cobra's are its 2026-10-14 non-root reading; cobra/doc is validated and excluded from the package (its imports,
# go-md2man and yaml.v3, are not nugetgo packages). A module with no Go tests (mousetrap) has no Expect: NoGoTests is the
# reason its rehearsal states (-UnvalidatedReason), and its release carries the hosted behavior rows (-BehaviorProofDir).
# Copyright states the holder for a license that carries no Copyright line (cobra's LICENSE.txt): one of the module's own
# source-header lines, which the pack checks (COORD ruling 2026-10-26).
# RaisedRequirement names a dependency whose published package is of a higher version than the module asks for: the module
# is converted, tested and packed with that version, and its page says so (COORD ruling 2026-12-26).
# Options: further options of go2cs, for the tests, the conversion and the pack alike. The module's page.psd1 names the same, so that the
# recipe on its pages has them.
# DependencyOptions: options for the same three, of a module that this one needs: it is converted here from its source too, and must be what
# its package is, or a field would have another type at run time. Nobody else needs them: to a user the dependency comes as a package.
# Unvalidated names the packages whose tests do not validate; each stands in ExcludePackage too, so the package leaves it out.
# GoLine raises the module's go line too, where the raised version asks for a newer Go than the module does. From 1.22 on a loop has a new
# variable in each round, so a row that crosses it says that somebody has read the module's loops.
# OwnFolder: the module is taken from a copy in a folder of its own name, where its tests need one; nothing in it changes.
# Cgo: the module calls C. It is proved, converted and packed with -cgo and the pinned zig, and its package is for each platform.
@{
    'github.com/ritchiecarroll/hashset@v1.0.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/hashset-cs'
        Upstream          = 'The go2cs Authors'
        UpstreamPublishes = $true
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-hashset-rebuild-1'
        Expect            = @{ 'github.com/ritchiecarroll/hashset' = @(37, 0) }
    }
    'github.com/google/uuid@v1.6.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/uuid-cs'
        Upstream          = 'Google Inc.'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-uuid-1.6.0'
        # TestVersion6 is disclosed and timing-sensitive (COORD ruling 2026-10-26): a run reads 53 + 1 when the converted
        # side fails it, or 54 + 0 with the entry orphaned when it passes. Either is banked as read; nothing else is.
        Expect            = @{ 'github.com/google/uuid' = @(53, 1) }
        ExpectOrphaned    = @{ 'github.com/google/uuid' = @{ Counts = @(54, 0); Orphan = 'TestVersion6' } }
    }
    'github.com/golang-jwt/jwt/v5@v5.3.1' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/jwt-cs'
        Upstream          = 'the golang-jwt maintainers'
        UpstreamPublishes = $false
        Maintainer        = 'golang-jwt'
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @('github.com/golang-jwt/jwt/v5/test')
        Kit               = 'claude/c2-nugetgo-jwt-5.3.1'
        Expect            = @{ 'github.com/golang-jwt/jwt/v5' = @(186, 0); 'github.com/golang-jwt/jwt/v5/request' = @(3, 0) }
    }
    'golang.org/x/sync@v0.19.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/sync-cs'
        Upstream          = 'The Go Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-xsync-0.19.0'
        Expect            = @{
            'golang.org/x/sync/errgroup' = @(5, 0); 'golang.org/x/sync/semaphore' = @(7, 1)
            'golang.org/x/sync/singleflight' = @(12, 0); 'golang.org/x/sync/syncmap' = @(3, 0)
        }
    }
    'github.com/spf13/pflag@v1.0.9' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/pflag-cs'
        Upstream          = 'the pflag maintainers'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-pflag-1.0.9'
        Expect            = @{ 'github.com/spf13/pflag' = @(177, 0) }
    }
    # No Go tests, so its proof is behavioral: one hosted row per shipped RID, run against the rehearsal package. Apache-2.0,
    # so step 1.4 converts it with -provenance. Upstream is the holder its LICENSE names. Its row is the one the 1.26.10.3
    # wave packed by hand (P2, 2026-11-10).
    'github.com/inconshreveable/mousetrap@v1.1.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/mousetrap-cs'
        Upstream          = 'Alan Shreve'
        UpstreamPublishes = $false
        LicenseSpdx       = 'Apache-2.0'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-1261003-mousetrap'
        NoGoTests         = 'mousetrap has no Go tests; its proof is the hosted behavior rows, run against this rehearsal package'
    }
    'github.com/spf13/cobra@v1.10.2' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/cobra-cs'
        Upstream          = 'The Cobra Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'Apache-2.0'
        Copyright         = 'Copyright 2013-2023 The Cobra Authors'
        ExcludePackage    = @('github.com/spf13/cobra/doc')
        Kit               = ''
        Expect            = @{ 'github.com/spf13/cobra' = @(405, 0); 'github.com/spf13/cobra/doc' = @(19, 0) }
    }
    # The two closure packages of the go.* 1.26.10.3 wave (PLAN-rebank-1-26-10-3.md section 8; COORD ruling 2026-11-08):
    # new IDs, so neither has a published package or a kit yet. Upstream is the holder both LICENSE files name.
    # timefmt-go's count is C2's scout reading (SCOUT-timefmt-go.md, linux/amd64 at c6cddb6903).
    'github.com/itchyny/timefmt-go@v0.1.8' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/timefmt-go-cs'
        Upstream          = 'itchyny'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = ''
        Expect            = @{ 'github.com/itchyny/timefmt-go' = @(417, 0) }
    }
    # The library root only: cli and its closure are deferred (owner ruling 2026-11-07), so cli is validated and
    # excluded, as cobra/doc is; cmd/gojq is a main package, which the pack leaves out by itself. The edge to timefmt-go
    # is not a row field: it moves with each wave, so the run passes it, -ThirdPartyPackage
    # github.com/itchyny/timefmt-go=nugetgo.github.com.itchyny.timefmt-go@0.1.8, as cobra's run passes pflag's.
    # The root's 164 + 0 is a PREDICTION, not a reading: P1 read 162 of 164 at a0fba9b08a, before class E (batch 246),
    # and the two were E's TestCodeCompile_OptimizeTailRec_While and _CallRec. If either fails again, the run's 1.3 check
    # refuses and nothing is packed (COORD ruling 2026-11-08). cli's 914 + 0 is P1's reading at a0fba9b08a, with class
    # G's fix and without it.
    'github.com/itchyny/gojq@v0.12.19' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/gojq-cs'
        Upstream          = 'itchyny'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @('github.com/itchyny/gojq/cli')
        Kit               = ''
        Expect            = @{ 'github.com/itchyny/gojq' = @(164, 0); 'github.com/itchyny/gojq/cli' = @(914, 0) }
    }
    # The first round of new packages (docs/PLAN-nugetgo-new-modules.md, 2026-12-26). Its NOTICE is carried with the license.
    'go.yaml.in/yaml/v3@v3.0.5' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/go-yaml-v3-cs'
        Upstream          = 'the go-yaml maintainers'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT AND Apache-2.0'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-go-yaml-v3'
        Expect            = @{ 'go.yaml.in/yaml/v3' = @(704, 0) }
    }
    'github.com/stretchr/objx@v0.5.3' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/objx-cs'
        Upstream          = 'Stretchr, Inc.'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-objx'
        Expect            = @{ 'github.com/stretchr/objx' = @(255, 0) }
    }
    'github.com/pkg/errors@v0.9.1' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/pkg-errors-cs'
        Upstream          = 'Dave Cheney'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-2-Clause'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-pkg-errors'
        Expect            = @{ 'github.com/pkg/errors' = @(44, 0) }
    }
    'golang.org/x/time@v0.15.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/time-cs'
        Upstream          = 'The Go Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-time'
        Expect            = @{ 'golang.org/x/time/rate' = @(32, 0) }
    }
    'github.com/joho/godotenv@v1.5.1' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/godotenv-cs'
        Upstream          = 'John Barton'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-godotenv'
        Expect            = @{ 'github.com/joho/godotenv' = @(43, 0) }
    }
    'github.com/gorilla/mux@v1.8.1' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/gorilla-mux-cs'
        Upstream          = 'The Gorilla Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-gorilla-mux'
        Expect            = @{ 'github.com/gorilla/mux' = @(320, 0) }
    }
    'github.com/rs/cors@v1.11.1' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/cors-cs'
        Upstream          = 'Olivier Poitrey'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-cors'
        Expect            = @{ 'github.com/rs/cors' = @(169, 0); 'github.com/rs/cors/internal' = @(5, 0) }
    }
    'github.com/gorilla/websocket@v1.5.3' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/gorilla-websocket-cs'
        Upstream          = 'The Gorilla WebSocket Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-2-Clause'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-gorilla-websocket'
        Expect            = @{ 'github.com/gorilla/websocket' = @(60, 0) }
    }
    'go.uber.org/multierr@v1.11.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/multierr-cs'
        Upstream          = 'Uber Technologies, Inc.'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-multierr'
        Expect            = @{ 'go.uber.org/multierr' = @(123, 0) }
    }
    'filippo.io/edwards25519@v1.2.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/edwards25519-cs'
        Upstream          = 'The Go Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-edwards25519'
        Expect            = @{ 'filippo.io/edwards25519' = @(63, 2); 'filippo.io/edwards25519/field' = @(16, 0) }
    }
    'github.com/BurntSushi/toml@v1.6.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/toml-cs'
        Upstream          = 'TOML authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @('github.com/BurntSushi/toml/ossfuzz', 'github.com/BurntSushi/toml/internal/toml-test')
        Kit               = 'claude/c2-nugetgo-new-toml'
        Expect            = @{ 'github.com/BurntSushi/toml' = @(1174, 1) }
    }
    'gopkg.in/yaml.v3@v3.0.1' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/gopkg-yaml-v3-cs'
        Upstream          = 'the go-yaml maintainers'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT AND Apache-2.0'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-gopkg-yaml-v3'
        Expect            = @{ 'gopkg.in/yaml.v3' = @(1, 0) }
    }
    'go.uber.org/zap@v1.28.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/zap-cs'
        Upstream          = 'Uber Technologies, Inc.'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-zap'
        # zap's tests look for zap/config_test.go in a caller's path: four fail in Go itself in a folder named zap@v1.28.0.
        OwnFolder         = $true
        ThirdPartyPackage = @('go.uber.org/multierr=nugetgo.go.uber.org.multierr@1.10.0')
        Expect            = @{
            'go.uber.org/zap' = @(369, 0)
            'go.uber.org/zap/buffer' = @(14, 0)
            'go.uber.org/zap/internal/color' = @(1, 0)
            'go.uber.org/zap/internal/exit' = @(1, 0)
            'go.uber.org/zap/internal/pool' = @(2, 0)
            'go.uber.org/zap/internal/stacktrace' = @(4, 0)
            'go.uber.org/zap/internal/ztest' = @(3, 0)
            'go.uber.org/zap/zapgrpc' = @(35, 0)
            'go.uber.org/zap/zapio' = @(12, 0)
            'go.uber.org/zap/zapcore' = @(324, 0)
            'go.uber.org/zap/zaptest/observer' = @(9, 0)
            'go.uber.org/zap/zaptest' = @(12, 0)
        }
    }
    'github.com/lib/pq@v1.12.3' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/pq-cs'
        Upstream          = 'the pq contributors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-pq'
        # Read beside PostgreSQL 18.7 (os-matrix stage nugetgo-repack, run 52022010558).
        Expect            = @{
            'github.com/lib/pq' = @(821, 1); 'github.com/lib/pq/hstore' = @(6, 0); 'github.com/lib/pq/internal/pqsql' = @(24, 0)
            'github.com/lib/pq/internal/pqtest' = @(2, 0); 'github.com/lib/pq/internal/pqtime' = @(64, 0); 'github.com/lib/pq/internal/pqutil' = @(18, 0)
        }
    }
    'github.com/go-sql-driver/mysql@v1.10.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/mysql-cs'
        Upstream          = 'The Go-MySQL-Driver Authors'
        Copyright         = 'Copyright 2012 The Go-MySQL-Driver Authors. All rights reserved.'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MPL-2.0'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-mysql'
        ThirdPartyPackage = @('filippo.io/edwards25519=nugetgo.filippo.io.edwards25519@1.2.0')
        # Read beside MySQL 8.4.13 (os-matrix stage nugetgo-repack, run 52022013820).
        Expect            = @{ 'github.com/go-sql-driver/mysql' = @(397, 0) }
    }
    'github.com/stretchr/testify@v1.12.1' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/testify-cs'
        Upstream          = 'Mat Ryer, Tyler Bunnell and contributors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-testify'
        ThirdPartyPackage = @('github.com/stretchr/objx=nugetgo.github.com.stretchr.objx@0.5.3', 'go.yaml.in/yaml/v3=nugetgo.go.yaml.in.yaml.v3@3.0.5')
        Expect            = @{
            'github.com/stretchr/testify' = @(1, 0)
            'github.com/stretchr/testify/assert' = @(588, 1)
            'github.com/stretchr/testify/assert/internal/unsafetests' = @(1, 0)
            'github.com/stretchr/testify/internal/difflib' = @(11, 0)
            'github.com/stretchr/testify/internal/spew' = @(9, 0)
            'github.com/stretchr/testify/mock' = @(119, 0)
            'github.com/stretchr/testify/require' = @(116, 0)
            'github.com/stretchr/testify/suite' = @(63, 0)
        }
    }
    # v1.10.0 beside v1.11.0: zap v1.28.0 asks for it, so a program that requires zap selects it, and the converter uses a
    # published package only where all of its requirements are packages at the selected versions.
    'go.uber.org/multierr@v1.10.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/multierr-cs'
        Upstream          = 'Uber Technologies, Inc.'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-multierr-1-10-0'
        Expect            = @{ 'go.uber.org/multierr' = @(112, 0) }
    }
    # THE TWENTY new modules of 2027-01-01 (the owner's choice of that day), in the order their needs ask for.
    'golang.org/x/sys@v0.51.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/sys-cs'
        Upstream          = 'The Go Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-sys'
        Options           = @('-inline-arrays=+golang.org/x/sys/...')
        Expect            = @{
            'golang.org/x/sys/cpu' = @(16, 0)
            'golang.org/x/sys/execabs' = @(4, 0)
            'golang.org/x/sys/unix' = @(164, 3)
            'golang.org/x/sys/unix/internal/mkmerge' = @(10, 0)
            'golang.org/x/sys/windows/mkwinsyscall' = @(9, 0)
        }
    }
    'golang.org/x/term@v0.49.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/term-cs'
        Upstream          = 'The Go Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-term'
        DependencyOptions = @('-inline-arrays=+golang.org/x/sys/...')
        ThirdPartyPackage = @('golang.org/x/sys=nugetgo.golang.org.x.sys@0.51.0')
        Expect            = @{ 'golang.org/x/term' = @(13, 0) }
    }
    # Without its commands and message/pipeline, the library of the gotext command: they need golang.org/x/tools.
    'golang.org/x/text@v0.45.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/text-cs'
        Upstream          = 'The Go Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @('golang.org/x/text/cmd/gotext/examples/extract_http/pkg', 'golang.org/x/text/message/pipeline')
        Unvalidated       = @('golang.org/x/text/message/pipeline')
        Kit               = 'claude/c2-nugetgo-new-text'
        Expect            = @{
            'golang.org/x/text/cases' = @(756, 6)
            'golang.org/x/text/collate' = @(11, 0)
            'golang.org/x/text/collate/build' = @(20, 0)
            'golang.org/x/text/currency' = @(9, 0)
            'golang.org/x/text/date' = @(1, 0)
            'golang.org/x/text/encoding' = @(4, 0)
            'golang.org/x/text/encoding/charmap' = @(73, 0)
            'golang.org/x/text/encoding/htmlindex' = @(4, 0)
            'golang.org/x/text/encoding/ianaindex' = @(7, 0)
            'golang.org/x/text/encoding/japanese' = @(94, 0)
            'golang.org/x/text/encoding/korean' = @(9, 0)
            'golang.org/x/text/encoding/simplifiedchinese' = @(25, 0)
            'golang.org/x/text/encoding/traditionalchinese' = @(19, 0)
            'golang.org/x/text/encoding/unicode' = @(19, 0)
            'golang.org/x/text/encoding/unicode/utf32' = @(13, 0)
            'golang.org/x/text/feature/plural' = @(13356, 0)
            'golang.org/x/text/internal' = @(2, 0)
            'golang.org/x/text/internal/catmsg' = @(85, 0)
            'golang.org/x/text/internal/cldrtree' = @(37, 0)
            'golang.org/x/text/internal/colltab' = @(39, 0)
            'golang.org/x/text/internal/export/idna' = @(68, 0)
            'golang.org/x/text/internal/export/unicode' = @(1, 0)
            'golang.org/x/text/internal/format' = @(1, 0)
            'golang.org/x/text/internal/gen/bitfield' = @(25, 0)
            'golang.org/x/text/internal/language' = @(436, 1)
            'golang.org/x/text/internal/language/compact' = @(7, 0)
            'golang.org/x/text/internal/number' = @(463, 0)
            'golang.org/x/text/internal/stringset' = @(1, 0)
            'golang.org/x/text/internal/tag' = @(2, 0)
            'golang.org/x/text/internal/ucd' = @(1, 0)
            'golang.org/x/text/language' = @(322, 1)
            'golang.org/x/text/language/display' = @(3498, 0)
            'golang.org/x/text/message' = @(837, 0)
            'golang.org/x/text/message/catalog' = @(92, 0)
            'golang.org/x/text/number' = @(51, 0)
            'golang.org/x/text/runes' = @(6, 3)
            'golang.org/x/text/search' = @(3, 0)
            'golang.org/x/text/secure/bidirule' = @(730, 0)
            'golang.org/x/text/secure/precis' = @(511, 2)
            'golang.org/x/text/transform' = @(839, 7)
            'golang.org/x/text/unicode/bidi' = @(16, 0)
            'golang.org/x/text/unicode/cldr' = @(15, 0)
            'golang.org/x/text/unicode/norm' = @(23651, 0)
            'golang.org/x/text/unicode/rangetable' = @(3, 0)
            'golang.org/x/text/unicode/runenames' = @(1, 0)
            'golang.org/x/text/width' = @(53, 0)
        }
    }
    'github.com/google/go-cmp@v0.7.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/go-cmp-cs'
        Upstream          = 'The Go Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-go-cmp'
        Expect            = @{
            'github.com/google/go-cmp/cmp' = @(289, 2)
            'github.com/google/go-cmp/cmp/cmpopts' = @(152, 0)
            'github.com/google/go-cmp/cmp/internal/diff' = @(238, 0)
            'github.com/google/go-cmp/cmp/internal/function' = @(17, 0)
            'github.com/google/go-cmp/cmp/internal/value' = @(2, 0)
        }
    }
    # Without its commands: protoc-gen-go is a program of its own.
    'google.golang.org/protobuf@v1.36.12' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/protobuf-go-cs'
        Upstream          = 'The Go Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @('google.golang.org/protobuf/cmd/protoc-gen-go/internal_gengo')
        Kit               = 'claude/c2-nugetgo-new-protobuf'
        ThirdPartyPackage = @('github.com/google/go-cmp=nugetgo.github.com.google.go-cmp@0.7.0')
        Expect            = @{
            'google.golang.org/protobuf' = @(1, 0)
            'google.golang.org/protobuf/cmd/protoc-gen-go' = @(30, 0)
            'google.golang.org/protobuf/cmd/protoc-gen-go/builder_test' = @(6, 0)
            'google.golang.org/protobuf/cmd/protoc-gen-go/descriptor_test' = @(3, 0)
            'google.golang.org/protobuf/cmd/protoc-gen-go/feature_resolution_test' = @(468, 0)
            'google.golang.org/protobuf/cmd/protoc-gen-go/name_clash_test' = @(6, 0)
            'google.golang.org/protobuf/cmd/protoc-gen-go/opaque_default_test' = @(1, 0)
            'google.golang.org/protobuf/cmd/protoc-gen-go/opaque_map_test' = @(1, 0)
            'google.golang.org/protobuf/compiler/protogen' = @(10, 0)
            'google.golang.org/protobuf/encoding/protodelim' = @(10, 0)
            'google.golang.org/protobuf/encoding/protojson' = @(473, 0)
            'google.golang.org/protobuf/encoding/prototext' = @(290, 0)
            'google.golang.org/protobuf/encoding/protowire' = @(92, 0)
            'google.golang.org/protobuf/internal/cmd/pbdump' = @(9, 0)
            'google.golang.org/protobuf/internal/conformance' = @(1, 0)
            'google.golang.org/protobuf/internal/descfmt' = @(1, 0)
            'google.golang.org/protobuf/internal/encoding/defval' = @(31, 0)
            'google.golang.org/protobuf/internal/encoding/json' = @(163, 0)
            'google.golang.org/protobuf/internal/encoding/tag' = @(1, 0)
            'google.golang.org/protobuf/internal/encoding/text' = @(251, 0)
            'google.golang.org/protobuf/internal/errors' = @(1, 0)
            'google.golang.org/protobuf/internal/filedesc' = @(15, 0)
            'google.golang.org/protobuf/internal/fuzz/jsonfuzz' = @(2, 0)
            'google.golang.org/protobuf/internal/fuzz/textfuzz' = @(2, 0)
            'google.golang.org/protobuf/internal/fuzz/wirefuzz' = @(2, 0)
            'google.golang.org/protobuf/internal/impl' = @(188, 0)
            'google.golang.org/protobuf/internal/msgfmt' = @(43, 0)
            'google.golang.org/protobuf/internal/order' = @(11, 0)
            'google.golang.org/protobuf/internal/race_test/file_desc_init' = @(1, 0)
            'google.golang.org/protobuf/internal/race_test/lazy' = @(14, 0)
            'google.golang.org/protobuf/internal/race_test/messageset_extension_init' = @(1, 0)
            'google.golang.org/protobuf/internal/reflection_test' = @(34, 0)
            'google.golang.org/protobuf/internal/set' = @(1, 0)
            'google.golang.org/protobuf/internal/strs' = @(3, 0)
            'google.golang.org/protobuf/internal/testprotos/nullable' = @(5, 0)
            'google.golang.org/protobuf/proto' = @(2799, 4)
            'google.golang.org/protobuf/reflect/protodesc' = @(87, 0)
            'google.golang.org/protobuf/reflect/protorange' = @(12, 0)
            'google.golang.org/protobuf/reflect/protoreflect' = @(6, 0)
            'google.golang.org/protobuf/reflect/protoregistry' = @(16, 0)
            'google.golang.org/protobuf/testing/protocmp' = @(191, 0)
            'google.golang.org/protobuf/testing/protopack' = @(24, 0)
            'google.golang.org/protobuf/testing/prototest' = @(11, 0)
            'google.golang.org/protobuf/types/dynamicpb' = @(17, 0)
            'google.golang.org/protobuf/types/known/anypb' = @(2, 0)
            'google.golang.org/protobuf/types/known/durationpb' = @(2, 0)
            'google.golang.org/protobuf/types/known/fieldmaskpb' = @(36, 0)
            'google.golang.org/protobuf/types/known/structpb' = @(6, 0)
            'google.golang.org/protobuf/types/known/timestamppb' = @(2, 0)
        }
    }
    # Without quic and the HTTP/3 built on it: they need golang.org/x/crypto, which needs this module.
    'golang.org/x/net@v0.65.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/net-cs'
        Upstream          = 'The Go Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @('golang.org/x/net/quic', 'golang.org/x/net/quic/qlog', 'golang.org/x/net/internal/http3', 'golang.org/x/net/internal/quic/quicwire', 'golang.org/x/net/internal/gate')
        Kit               = 'claude/c2-nugetgo-new-net'
        Options           = @('-inline-arrays=+golang.org/x/sys/...,+golang.org/x/net/...')
        ThirdPartyPackage = @('golang.org/x/sys=nugetgo.golang.org.x.sys@0.51.0', 'golang.org/x/text=nugetgo.golang.org.x.text@0.45.0')
        Expect            = @{
            'golang.org/x/net/bpf' = @(20, 45)
            'golang.org/x/net/context/ctxhttp' = @(4, 0)
            'golang.org/x/net/dns/dnsmessage' = @(51, 4)
            'golang.org/x/net/html' = @(8744, 2)
            'golang.org/x/net/html/atom' = @(4, 0)
            'golang.org/x/net/html/charset' = @(6, 0)
            'golang.org/x/net/http/httpguts' = @(4, 0)
            'golang.org/x/net/http/httpproxy' = @(8, 0)
            'golang.org/x/net/http2' = @(634, 0)
            'golang.org/x/net/http2/h2c' = @(3, 0)
            'golang.org/x/net/http2/hpack' = @(37, 0)
            'golang.org/x/net/icmp' = @(19, 0)
            'golang.org/x/net/idna' = @(9, 0)
            'golang.org/x/net/internal/gate' = @(3, 0)
            'golang.org/x/net/internal/httpcommon' = @(39, 0)
            'golang.org/x/net/internal/httpsfv' = @(24, 0)
            'golang.org/x/net/internal/quic/cmd/interop' = @(1, 0)
            'golang.org/x/net/internal/quic/quicwire' = @(10, 0)
            'golang.org/x/net/internal/socket' = @(15, 0)
            'golang.org/x/net/internal/socks' = @(6, 0)
            'golang.org/x/net/internal/sockstest' = @(2, 0)
            'golang.org/x/net/internal/timeseries' = @(3, 0)
            'golang.org/x/net/ipv4' = @(31, 1)
            'golang.org/x/net/ipv6' = @(25, 0)
            'golang.org/x/net/nettest' = @(37, 0)
            'golang.org/x/net/netutil' = @(4, 0)
            'golang.org/x/net/proxy' = @(12, 0)
            'golang.org/x/net/publicsuffix' = @(7, 0)
            'golang.org/x/net/quic' = @(636, 0)
            'golang.org/x/net/quic/qlog' = @(15, 0)
            'golang.org/x/net/trace' = @(14, 0)
            'golang.org/x/net/webdav' = @(31, 1)
            'golang.org/x/net/webdav/internal/xml' = @(50, 0)
            'golang.org/x/net/websocket' = @(36, 0)
            'golang.org/x/net/xsrftoken' = @(4, 0)
        }
    }
    'golang.org/x/crypto@v0.62.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/crypto-cs'
        Upstream          = 'The Go Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-crypto'
        DependencyOptions = @('-inline-arrays=+golang.org/x/sys/...,+golang.org/x/net/...')
        ThirdPartyPackage = @('golang.org/x/sys=nugetgo.golang.org.x.sys@0.51.0', 'golang.org/x/term=nugetgo.golang.org.x.term@0.49.0', 'golang.org/x/net=nugetgo.golang.org.x.net@0.65.0')
        Expect            = @{
            'golang.org/x/crypto/acme' = @(95, 0)
            'golang.org/x/crypto/acme/autocert' = @(53, 0)
            'golang.org/x/crypto/argon2' = @(2, 0)
            'golang.org/x/crypto/bcrypt' = @(12, 0)
            'golang.org/x/crypto/blake2b' = @(4, 0)
            'golang.org/x/crypto/blowfish' = @(4, 0)
            'golang.org/x/crypto/bn256' = @(13, 0)
            'golang.org/x/crypto/cast5' = @(3, 0)
            'golang.org/x/crypto/chacha20' = @(7, 0)
            'golang.org/x/crypto/chacha20poly1305' = @(4, 0)
            'golang.org/x/crypto/cryptobyte' = @(63, 0)
            'golang.org/x/crypto/curve25519' = @(6, 0)
            'golang.org/x/crypto/ed25519' = @(1, 0)
            'golang.org/x/crypto/hkdf' = @(3, 0)
            'golang.org/x/crypto/internal/alias' = @(1, 0)
            'golang.org/x/crypto/internal/poly1305' = @(9, 0)
            'golang.org/x/crypto/md4' = @(1, 0)
            'golang.org/x/crypto/nacl/auth' = @(3, 0)
            'golang.org/x/crypto/nacl/box' = @(10, 0)
            'golang.org/x/crypto/nacl/secretbox' = @(3, 0)
            'golang.org/x/crypto/nacl/sign' = @(3, 0)
            'golang.org/x/crypto/ocsp' = @(18, 0)
            'golang.org/x/crypto/otr' = @(9, 0)
            'golang.org/x/crypto/pbkdf2' = @(2, 0)
            'golang.org/x/crypto/pkcs12' = @(18, 0)
            'golang.org/x/crypto/pkcs12/internal/rc2' = @(1, 0)
            'golang.org/x/crypto/ripemd160' = @(2, 0)
            'golang.org/x/crypto/salsa20' = @(2, 0)
            'golang.org/x/crypto/salsa20/salsa' = @(2, 0)
            'golang.org/x/crypto/scrypt' = @(1, 0)
            'golang.org/x/crypto/sha3' = @(28, 0)
            'golang.org/x/crypto/ssh' = @(457, 1)
            'golang.org/x/crypto/ssh/agent' = @(42, 0)
            'golang.org/x/crypto/ssh/internal/bcrypt_pbkdf' = @(2, 0)
            'golang.org/x/crypto/ssh/knownhosts' = @(27, 0)
            'golang.org/x/crypto/ssh/test' = @(96, 0)
            'golang.org/x/crypto/tea' = @(3, 0)
            'golang.org/x/crypto/twofish' = @(2, 0)
            'golang.org/x/crypto/x509roots/nss' = @(11, 0)
            'golang.org/x/crypto/xtea' = @(6, 0)
            'golang.org/x/crypto/xts' = @(2, 0)
        }
    }
    'github.com/mattn/go-isatty@v0.0.24' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/go-isatty-cs'
        Upstream          = 'Yasuhiro Matsumoto'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-isatty'
        DependencyOptions = @('-inline-arrays=+golang.org/x/sys/...')
        RaisedRequirement = @{ 'golang.org/x/sys' = 'v0.51.0' }
        # Its loops have been read: none of their variables is kept by a closure or by its address, so the new rule of Go 1.22 changes nothing.
        GoLine            = '1.26.0'
        ThirdPartyPackage = @('golang.org/x/sys=nugetgo.golang.org.x.sys@0.51.0')
        Expect            = @{ 'github.com/mattn/go-isatty' = @(2, 0) }
    }
    'github.com/mattn/go-colorable@v0.1.16' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/go-colorable-cs'
        Upstream          = 'Yasuhiro Matsumoto'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-colorable'
        DependencyOptions = @('-inline-arrays=+golang.org/x/sys/...')
        RaisedRequirement = @{ 'golang.org/x/sys' = 'v0.51.0'; 'github.com/mattn/go-isatty' = 'v0.0.24' }
        # Its loops have been read: none of their variables is kept by a closure or by its address, so the new rule of Go 1.22 changes nothing.
        GoLine            = '1.26.0'
        ThirdPartyPackage = @('golang.org/x/sys=nugetgo.golang.org.x.sys@0.51.0', 'github.com/mattn/go-isatty=nugetgo.github.com.mattn.go-isatty@0.0.24')
        Expect            = @{ 'github.com/mattn/go-colorable' = @(6, 0) }
    }
    'github.com/fatih/color@v1.19.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/fatih-color-cs'
        Upstream          = 'Fatih Arslan'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-color'
        DependencyOptions = @('-inline-arrays=+golang.org/x/sys/...')
        RaisedRequirement = @{ 'golang.org/x/sys' = 'v0.51.0'; 'github.com/mattn/go-isatty' = 'v0.0.24'; 'github.com/mattn/go-colorable' = 'v0.1.16' }
        GoLine            = '1.26.0'
        ThirdPartyPackage = @('golang.org/x/sys=nugetgo.golang.org.x.sys@0.51.0', 'github.com/mattn/go-isatty=nugetgo.github.com.mattn.go-isatty@0.0.24', 'github.com/mattn/go-colorable=nugetgo.github.com.mattn.go-colorable@0.1.16')
        Expect            = @{ 'github.com/fatih/color' = @(27, 0) }
    }
    'github.com/sirupsen/logrus@v1.10.2' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/logrus-cs'
        Upstream          = 'Simon Eskildsen'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-logrus'
        DependencyOptions = @('-inline-arrays=+golang.org/x/sys/...')
        RaisedRequirement = @{ 'golang.org/x/sys' = 'v0.51.0' }
        GoLine            = '1.26.0'
        ThirdPartyPackage = @('golang.org/x/sys=nugetgo.golang.org.x.sys@0.51.0')
        Expect            = @{
            'github.com/sirupsen/logrus' = @(199, 0)
            'github.com/sirupsen/logrus/hooks/slog' = @(72, 0)
            'github.com/sirupsen/logrus/hooks/syslog' = @(1, 0)
            'github.com/sirupsen/logrus/hooks/test' = @(4, 0)
            'github.com/sirupsen/logrus/hooks/writer' = @(1, 0)
        }
    }
    'github.com/fsnotify/fsnotify@v1.10.1' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/fsnotify-cs'
        Upstream          = 'The Go Authors and the fsnotify Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @('github.com/fsnotify/fsnotify/internal/ztest')
        Kit               = 'claude/c2-nugetgo-new-fsnotify'
        DependencyOptions = @('-inline-arrays=+golang.org/x/sys/...')
        RaisedRequirement = @{ 'golang.org/x/sys' = 'v0.51.0' }
        GoLine            = '1.26.0'
        ThirdPartyPackage = @('golang.org/x/sys=nugetgo.golang.org.x.sys@0.51.0')
        Expect            = @{
            'github.com/fsnotify/fsnotify' = @(119, 0)
            'github.com/fsnotify/fsnotify/internal/ztest' = @(28, 0)
        }
    }
    'github.com/dustin/go-humanize@v1.1.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/go-humanize-cs'
        Upstream          = 'Dustin Sallings'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-humanize'
        Expect            = @{
            'github.com/dustin/go-humanize' = @(40, 0)
            'github.com/dustin/go-humanize/english' = @(4, 0)
        }
    }
    'github.com/hashicorp/golang-lru/v2@v2.0.7' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/golang-lru-cs'
        Upstream          = 'HashiCorp, Inc.'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MPL-2.0'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-lru'
        Expect            = @{
            'github.com/hashicorp/golang-lru/v2' = @(19, 0)
            'github.com/hashicorp/golang-lru/v2/expirable' = @(11, 0)
            'github.com/hashicorp/golang-lru/v2/simplelru' = @(7, 0)
        }
    }
    'github.com/robfig/cron/v3@v3.0.1' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/robfig-cron-cs'
        Upstream          = 'Rob Figueiredo'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-cron'
        Expect            = @{ 'github.com/robfig/cron/v3' = @(73, 2) }
        # A test gives a job 2 ms: it is disclosed, and a run in which it passes reads the other counts.
        ExpectOrphaned    = @{ 'github.com/robfig/cron/v3' = @{ Counts = @(75, 0); Orphan = 'TestChainSkipIfStillRunning/runs_immediately' } }
    }
    'github.com/Masterminds/semver/v3@v3.5.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/masterminds-semver-cs'
        Upstream          = 'Matt Butcher and Matt Farina'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-semver'
        Expect            = @{ 'github.com/Masterminds/semver/v3' = @(49, 0) }
    }
    # dynamic is a command whose test loads a Go plugin: .NET has none.
    'github.com/cespare/xxhash/v2@v2.3.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/xxhash-cs'
        Upstream          = 'Caleb Spare'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @('github.com/cespare/xxhash/v2/dynamic')
        Unvalidated       = @('github.com/cespare/xxhash/v2/dynamic')
        Kit               = 'claude/c2-nugetgo-new-xxhash'
        Expect            = @{ 'github.com/cespare/xxhash/v2' = @(153, 6) }
    }
    'github.com/go-viper/mapstructure/v2@v2.6.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/mapstructure-cs'
        Upstream          = 'Mitchell Hashimoto'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-mapstructure'
        Expect            = @{ 'github.com/go-viper/mapstructure/v2' = @(1263, 0) }
    }
    'github.com/hashicorp/go-version@v1.9.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/go-version-cs'
        Upstream          = 'IBM Corp.'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MPL-2.0'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-go-version'
        Expect            = @{ 'github.com/hashicorp/go-version' = @(34, 0) }
    }
    'github.com/go-chi/chi/v5@v5.5.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/chi-cs'
        Upstream          = 'Peter Kieltyka and Google Inc.'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = 'claude/c2-nugetgo-new-chi'
        Expect            = @{
            'github.com/go-chi/chi/v5' = @(80, 0)
            'github.com/go-chi/chi/v5/middleware' = @(302, 0)
        }
    }
    # The one module that calls C.
    'github.com/mattn/go-sqlite3@v1.14.55' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/go-sqlite3-cs'
        Upstream          = 'Yasuhiro Matsumoto'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        Kit               = ''
        Cgo               = $true
        # Two of its tests make a database file in the module's own folder, which the module cache does not allow.
        OwnFolder         = $true
        Expect            = @{ 'github.com/mattn/go-sqlite3' = @(181, 0) }
    }
}
