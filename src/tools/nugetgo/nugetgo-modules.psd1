# The tested nugetgo modules, with the pack arguments each is published with and the counts its proof reads. Read by
# Invoke-NugetgoRepack.ps1. A rebuild changes the package version and the digests (the converter and the closure move);
# it never changes these counts. A count that moves is a finding, posted before any owner sees a sheet.
#
# Upstream, LicenseSpdx and UpstreamPublishes are read from the published packages' nuspecs (2026-10-14); cobra's, which
# has none yet, from its source (the holder its files name, and LICENSE.txt). ConversionReadme names the root README a
# pack checks with -ConversionReadme, as <owner/repo>@<tag>:<path> in its conversion repository; empty means the module
# was packed without one. Kit names the kit the published package came from, for provenance. Expect is per package:
# matched, disclosed; re-read at go1.26.10 by P1 and P2 at 9dcf0bafe1 (2026-10-24), equal to the published counts.
# cobra's are its 2026-10-14 non-root reading; cobra/doc is validated and excluded from the package (its imports,
# go-md2man and yaml.v3, are not nugetgo packages). A module with no Go tests (mousetrap) has no Expect: NoGoTests is the
# reason its rehearsal states (-UnvalidatedReason), and its release carries the hosted behavior rows (-BehaviorProofDir).
# Copyright states the holder for a license that carries no Copyright line (cobra's LICENSE.txt): one of the module's own
# source-header lines, which the pack checks (COORD ruling 2026-10-26).
# RaisedRequirement names a dependency whose published package is of a higher version than the module asks for: the module
# is converted, tested and packed with that version, and its page says so (COORD ruling 2026-12-26).
# OwnFolder: the module is taken from a copy in a folder of its own name, where its tests need one; nothing in it changes.
@{
    'github.com/ritchiecarroll/hashset@v1.0.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/hashset-cs'
        Upstream          = 'The go2cs Authors'
        UpstreamPublishes = $true
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        ConversionReadme  = ''
        Kit               = 'claude/c2-nugetgo-hashset-rebuild-1'
        Expect            = @{ 'github.com/ritchiecarroll/hashset' = @(37, 0) }
    }
    'github.com/google/uuid@v1.6.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/uuid-cs'
        Upstream          = 'Google Inc.'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @()
        ConversionReadme  = ''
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
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @('github.com/golang-jwt/jwt/v5/test')
        ConversionReadme  = ''
        Kit               = 'claude/c2-nugetgo-jwt-5.3.1'
        Expect            = @{ 'github.com/golang-jwt/jwt/v5' = @(186, 0); 'github.com/golang-jwt/jwt/v5/request' = @(3, 0) }
    }
    'golang.org/x/sync@v0.19.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/sync-cs'
        Upstream          = 'The Go Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @()
        ConversionReadme  = 'ritchiecarroll/sync-cs@nuget-0.19.0:README.md'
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
        ConversionReadme  = 'ritchiecarroll/pflag-cs@nuget-1.0.9:README.md'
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
        ConversionReadme  = ''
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
        ConversionReadme  = ''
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
        ConversionReadme  = ''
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
        ConversionReadme  = ''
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
        ConversionReadme  = ''
        Kit               = 'claude/c2-nugetgo-new-go-yaml-v3'
        Expect            = @{ 'go.yaml.in/yaml/v3' = @(704, 0) }
    }
    'github.com/stretchr/objx@v0.5.3' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/objx-cs'
        Upstream          = 'Stretchr, Inc.'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        ConversionReadme  = ''
        Kit               = 'claude/c2-nugetgo-new-objx'
        Expect            = @{ 'github.com/stretchr/objx' = @(255, 0) }
    }
    'github.com/pkg/errors@v0.9.1' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/pkg-errors-cs'
        Upstream          = 'Dave Cheney'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-2-Clause'
        ExcludePackage    = @()
        ConversionReadme  = ''
        Kit               = 'claude/c2-nugetgo-new-pkg-errors'
        Expect            = @{ 'github.com/pkg/errors' = @(44, 0) }
    }
    'golang.org/x/time@v0.15.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/time-cs'
        Upstream          = 'The Go Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @()
        ConversionReadme  = ''
        Kit               = 'claude/c2-nugetgo-new-time'
        Expect            = @{ 'golang.org/x/time/rate' = @(32, 0) }
    }
    'github.com/joho/godotenv@v1.5.1' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/godotenv-cs'
        Upstream          = 'John Barton'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        ConversionReadme  = ''
        Kit               = 'claude/c2-nugetgo-new-godotenv'
        Expect            = @{ 'github.com/joho/godotenv' = @(43, 0) }
    }
    'github.com/gorilla/mux@v1.8.1' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/gorilla-mux-cs'
        Upstream          = 'The Gorilla Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @()
        ConversionReadme  = ''
        Kit               = 'claude/c2-nugetgo-new-gorilla-mux'
        Expect            = @{ 'github.com/gorilla/mux' = @(320, 0) }
    }
    'github.com/rs/cors@v1.11.1' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/cors-cs'
        Upstream          = 'Olivier Poitrey'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        ConversionReadme  = ''
        Kit               = 'claude/c2-nugetgo-new-cors'
        Expect            = @{ 'github.com/rs/cors' = @(169, 0); 'github.com/rs/cors/internal' = @(5, 0) }
    }
    'github.com/gorilla/websocket@v1.5.3' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/gorilla-websocket-cs'
        Upstream          = 'The Gorilla WebSocket Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-2-Clause'
        ExcludePackage    = @()
        ConversionReadme  = ''
        Kit               = 'claude/c2-nugetgo-new-gorilla-websocket'
        Expect            = @{ 'github.com/gorilla/websocket' = @(60, 0) }
    }
    'go.uber.org/multierr@v1.11.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/multierr-cs'
        Upstream          = 'Uber Technologies, Inc.'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        ConversionReadme  = ''
        Kit               = 'claude/c2-nugetgo-new-multierr'
        Expect            = @{ 'go.uber.org/multierr' = @(123, 0) }
    }
    'filippo.io/edwards25519@v1.2.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/edwards25519-cs'
        Upstream          = 'The Go Authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'BSD-3-Clause'
        ExcludePackage    = @()
        ConversionReadme  = ''
        Kit               = 'claude/c2-nugetgo-new-edwards25519'
        Expect            = @{ 'filippo.io/edwards25519' = @(63, 2); 'filippo.io/edwards25519/field' = @(16, 0) }
    }
    'github.com/BurntSushi/toml@v1.6.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/toml-cs'
        Upstream          = 'TOML authors'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @('github.com/BurntSushi/toml/ossfuzz', 'github.com/BurntSushi/toml/internal/toml-test')
        ConversionReadme  = ''
        Kit               = 'claude/c2-nugetgo-new-toml'
        Expect            = @{ 'github.com/BurntSushi/toml' = @(1174, 1) }
    }
    'gopkg.in/yaml.v3@v3.0.1' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/gopkg-yaml-v3-cs'
        Upstream          = 'the go-yaml maintainers'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT AND Apache-2.0'
        ExcludePackage    = @()
        ConversionReadme  = ''
        Kit               = 'claude/c2-nugetgo-new-gopkg-yaml-v3'
        Expect            = @{ 'gopkg.in/yaml.v3' = @(1, 0) }
    }
    'go.uber.org/zap@v1.28.0' = @{
        RepositoryUrl     = 'https://github.com/ritchiecarroll/zap-cs'
        Upstream          = 'Uber Technologies, Inc.'
        UpstreamPublishes = $false
        LicenseSpdx       = 'MIT'
        ExcludePackage    = @()
        ConversionReadme  = ''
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
        ConversionReadme  = ''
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
        ConversionReadme  = ''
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
        ConversionReadme  = ''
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
            'github.com/stretchr/testify/suite' = @(59, 4)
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
        ConversionReadme  = ''
        Kit               = 'claude/c2-nugetgo-new-multierr-1-10-0'
        Expect            = @{ 'go.uber.org/multierr' = @(112, 0) }
    }
}
