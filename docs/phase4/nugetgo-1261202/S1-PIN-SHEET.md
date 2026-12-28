# PIN session: sign and push the nugetgo wave on go.* 1.26.12.2: 26 versions of 25 packages, three of them new

> **FILLED (C2, 2026-12-28), for the wave on go.* 1.26.12.2 (COORD, 2026-12-28; way A: packed against what nuget.org has).**
> The signer is the record commit of the release, `57fbb2a13057ce37f17f9a65cf89c1a73301607c`, whose `src/sign-nupkgs.ps1` signs and whose
> `src/_nugetpush.ps1` pushes. Each kit is pinned to its full commit on its `claude/c2-nugetgo-1261202-<name>` ref.
> `Test-SheetPaste.ps1` has read this copy. Block 1 refuses a kit ref that has moved since. **It waits for COORD's word to start.**

One `dotnet nuget sign` process (one PIN) over all 26, pushed in the order below. Nothing is edited at the table.

- **The API key must allow new packages**: websocket, pq and mysql are new IDs. The key of the sheet
  [`nugetgo-new-1`](../nugetgo-new-1/S1-PIN-SHEET.md) serves if it has not expired.
- Block 2 checks that these three IDs are still free on nuget.org, and that each other version is the next one after the newest there.
- Block 4 pushes **websocket alone**. If the key does not allow a new ID, it is refused there, with nothing published. Block 5 pushes the others.
- There is nothing to deprecate: go.lib's break floor is still 1.26.12.1, so the versions built on 1.26.12.1 go on working with 1.26.12.2.

| # | Package | Version | Kit ref |
|--:|:--|:--|:--|
| 1 | nugetgo.github.com.gorilla.websocket | 1.5.3 (new ID) | claude/c2-nugetgo-1261202-websocket |
| 2 | nugetgo.github.com.ritchiecarroll.hashset | 1.0.0.8 | claude/c2-nugetgo-1261202-hashset |
| 3 | nugetgo.github.com.golang-jwt.jwt.v5 | 5.3.1.6 | claude/c2-nugetgo-1261202-jwt |
| 4 | nugetgo.golang.org.x.sync | 0.19.0.6 | claude/c2-nugetgo-1261202-xsync |
| 5 | nugetgo.github.com.spf13.pflag | 1.0.9.6 | claude/c2-nugetgo-1261202-pflag |
| 6 | nugetgo.github.com.google.uuid | 1.6.0.6 | claude/c2-nugetgo-1261202-uuid |
| 7 | nugetgo.github.com.inconshreveable.mousetrap | 1.1.0.5 | claude/c2-nugetgo-1261202-mousetrap |
| 8 | nugetgo.github.com.itchyny.timefmt-go | 0.1.8.3 | claude/c2-nugetgo-1261202-timefmt |
| 9 | nugetgo.github.com.spf13.cobra | 1.10.2.5 | claude/c2-nugetgo-1261202-cobra |
| 10 | nugetgo.github.com.itchyny.gojq | 0.12.19.3 | claude/c2-nugetgo-1261202-gojq |
| 11 | nugetgo.github.com.stretchr.objx | 0.5.3.1 | claude/c2-nugetgo-1261202-objx |
| 12 | nugetgo.go.yaml.in.yaml.v3 | 3.0.5.1 | claude/c2-nugetgo-1261202-yaml |
| 13 | nugetgo.go.uber.org.multierr | 1.10.0.1 | claude/c2-nugetgo-1261202-multierr-1-10 |
| 14 | nugetgo.go.uber.org.multierr | 1.11.0.1 | claude/c2-nugetgo-1261202-multierr |
| 15 | nugetgo.filippo.io.edwards25519 | 1.2.0.1 | claude/c2-nugetgo-1261202-edwards25519 |
| 16 | nugetgo.github.com.stretchr.testify | 1.12.1.1 | claude/c2-nugetgo-1261202-testify |
| 17 | nugetgo.github.com.pkg.errors | 0.9.1.1 | claude/c2-nugetgo-1261202-pkg-errors |
| 18 | nugetgo.gopkg.in.yaml.v3 | 3.0.1.1 | claude/c2-nugetgo-1261202-gopkg-yaml |
| 19 | nugetgo.github.com.joho.godotenv | 1.5.1.1 | claude/c2-nugetgo-1261202-godotenv |
| 20 | nugetgo.github.com.gorilla.mux | 1.8.1.1 | claude/c2-nugetgo-1261202-mux |
| 21 | nugetgo.golang.org.x.time | 0.15.0.1 | claude/c2-nugetgo-1261202-time |
| 22 | nugetgo.github.com.BurntSushi.toml | 1.6.0.1 | claude/c2-nugetgo-1261202-toml |
| 23 | nugetgo.github.com.rs.cors | 1.11.1.1 | claude/c2-nugetgo-1261202-cors |
| 24 | nugetgo.go.uber.org.zap | 1.28.0.1 | claude/c2-nugetgo-1261202-zap |
| 25 | nugetgo.github.com.lib.pq | 1.12.3 (new ID) | claude/c2-nugetgo-1261202-pq |
| 26 | nugetgo.github.com.go-sql-driver.mysql | 1.10.0 (new ID) | claude/c2-nugetgo-1261202-mysql |

cobra requires pflag 1.0.9.6 and mousetrap 1.1.0.5, gojq requires timefmt-go 0.1.8.3, testify requires objx 0.5.3.1 and yaml 3.0.5.1, zap requires
multierr 1.10.0.1, and mysql requires edwards25519 1.2.0.1. All of them are in this sheet, ahead of the package that needs them, and block 3 checks that each nuspec names exactly those
versions. Until block 6 has listed all, a restore of those five can fail for a user; that lasts minutes.

The new three are under BSD-2-Clause (websocket), MIT (pq) and MPL-2.0 (mysql, by the owner's yes of 2026-12-26: its package carries the
license file, and its page says what that means).

**pq and mysql stand last on purpose.** If COORD says that one of them is not ready, leave off its one line in block 1, marked `# pq` or
`# mysql`. Every other block counts the list, so nothing else changes and the sheet publishes the others.

**Do not start it until COORD says so.** COORD says so only after COORD has read every kit, and the conversion repositories, the three new
ones too, have their conversion commits and their `nuget-<version>` tags, and after `Invoke-NugetgoLinkCheck.ps1` has opened every link of
every page from outside and found none dead.

**A version pushed to nuget.org is permanent, and so is a new package ID.** A version can be unlisted, but never deleted
or replaced. Every block below stops before the push if a gate fails.

## How the blocks work

Each block is ONE statement (a dot-sourced `{ ... }`). A `throw` stops that whole block, so no line after a red line
runs. Read each block's output before you paste the next. Block 0 refuses the two missteps of 2026-10-14 with the
fix printed: a Windows PowerShell 5.1 window, and a window outside the go2cs clone.

## First: the nugetgo NuGet API key

This sheet creates three package IDs, so the key needs the wider scope. On nuget.org: your account, **API Keys**. If you
still have the key of the sheet of the new packages, use it. Otherwise look at the nugetgo key; if its scope is *Push only new package versions*,
**Create** another:

- **Glob pattern:** ONE pattern per entry. Type `nugetgo.*` (or `*`). A comma-separated list in that field fails.
- **Scope:** **Push**, with ***Push new packages and package versions***.
- **Expires in:** as you like; it is needed today only, and the narrower key serves the next wave.

Copy the key once, into `$env:NUGETGO_API_KEY` in the window you will use, or keep it ready for the prompt in blocks 4
and 5. If the variable still holds the wave's key, set it to the new one.

## Before the first block

You need: the signing card inserted; `NuGetCertFingerprint` set as it is for `release-nuget.ps1`; and a nuget.org API
key whose glob covers `nugetgo.*`, either in `$env:NUGETGO_API_KEY` or typed at the prompt in block 4. A key scoped to
`go.*` does not cover `nugetgo.*`.

## Block 0: the window

This block uses only Windows PowerShell 5.1 syntax, so it runs (and refuses) in either shell.

```powershell
. {
    $GuardOK = $false
    if ($PSVersionTable.PSVersion.Major -lt 7) {
        Write-Host "STOP: this window is PowerShell $($PSVersionTable.PSVersion), not 7.x." -ForegroundColor Red
        Write-Host '  FIX: open a NEW PowerShell window, then in it run:  & "$env:USERPROFILE\.dotnet\tools\pwsh.exe"' -ForegroundColor Yellow
        Write-Host '       then Set-Location to your go2cs clone and paste block 0 again.' -ForegroundColor Yellow
        Write-Host '       (A window that ran the release block or another sheet points DOTNET_ROOT and PATH at .NET 10,' -ForegroundColor Yellow
        Write-Host '       and this pwsh needs .NET 8, so it does not start there.)' -ForegroundColor Yellow
        throw 'block 0: not PowerShell 7'
    }
    $Repo = git rev-parse --show-toplevel 2>$null
    if ($LASTEXITCODE -or -not $Repo -or -not (Test-Path -LiteralPath (Join-Path $Repo 'src/go2cs/main.go'))) {
        Write-Host "STOP: $((Get-Location).Path) is not inside your go2cs clone." -ForegroundColor Red
        Write-Host '  FIX: Set-Location <the root of your go2cs clone>, then paste block 0 again.' -ForegroundColor Yellow
        throw 'block 0: not inside the go2cs clone'
    }
    $GuardOK = $true
    "block 0 OK: pwsh $($PSVersionTable.PSVersion), clone $Repo"
}
```

## Block 1: the environment, the kits and the signer

```powershell
. {
    if (-not $GuardOK) { throw 'block 0 has not passed in this window' }
    $env:DOTNET_ROOT = "$env:USERPROFILE\dotnet10"
    $env:MSBUILDDISABLENODEREUSE = '1'
    $env:PATH = "$env:DOTNET_ROOT;$env:PATH"
    if ((dotnet --version) -notlike '10.*') { throw 'dotnet is not .NET 10: check DOTNET_ROOT' }

    $Release = '1.26.12.2'
    $Signer  = '57fbb2a13057ce37f17f9a65cf89c1a73301607c'
    if ($Signer -like '*<<*' -or $Signer -notmatch '^[0-9a-f]{40}$') { throw 'this sheet is the TEMPLATE: the signer SHA is not filled in. Ask COORD for the filled copy.' }
    $Org     = 'https://api.nuget.org/v3/index.json'
    $Pub     = Join-Path ([IO.Path]::GetTempPath()) 'nugetgo-1261202'
    # In push order. PV is Base, plus ".Rev" when Rev is not 0 (B3). Requires: the kits this one depends on.
    $Kits = @(
        [ordered]@{ Name = 'websocket';     Base = '1.5.3';   Rev = '0'; Id = 'nugetgo.github.com.gorilla.websocket';         CsRepo = 'ritchiecarroll/gorilla-websocket-cs'; Sha = '5a4b7cf4193ea79e286b21c059ece1a8564cde05'; Requires = @() }
        [ordered]@{ Name = 'hashset';       Base = '1.0.0';   Rev = '8'; Id = 'nugetgo.github.com.ritchiecarroll.hashset';    CsRepo = 'ritchiecarroll/hashset-cs';           Sha = '51852b2604e5d258c55e48b36dfe2f0a1b891f65'; Requires = @() }
        [ordered]@{ Name = 'jwt';           Base = '5.3.1';   Rev = '6'; Id = 'nugetgo.github.com.golang-jwt.jwt.v5';         CsRepo = 'ritchiecarroll/jwt-cs';               Sha = '470cb087b6387da07ac578b5bb04a52a5ecc5563'; Requires = @() }
        [ordered]@{ Name = 'xsync';         Base = '0.19.0';  Rev = '6'; Id = 'nugetgo.golang.org.x.sync';                    CsRepo = 'ritchiecarroll/sync-cs';              Sha = '6c0f53035b5556aafe44c8560c1fd1f567c3281f'; Requires = @() }
        [ordered]@{ Name = 'pflag';         Base = '1.0.9';   Rev = '6'; Id = 'nugetgo.github.com.spf13.pflag';               CsRepo = 'ritchiecarroll/pflag-cs';             Sha = '34e6e2c43ba521cd7564728d668d4f80e2c3e4e0'; Requires = @() }
        [ordered]@{ Name = 'uuid';          Base = '1.6.0';   Rev = '6'; Id = 'nugetgo.github.com.google.uuid';               CsRepo = 'ritchiecarroll/uuid-cs';              Sha = '603b887fd4e3728fb99d67a0f8b2de8b147d0977'; Requires = @() }
        [ordered]@{ Name = 'mousetrap';     Base = '1.1.0';   Rev = '5'; Id = 'nugetgo.github.com.inconshreveable.mousetrap'; CsRepo = 'ritchiecarroll/mousetrap-cs';         Sha = '9276586a918cfa589d4f237eef7e7bd8b64acd85'; Requires = @() }
        [ordered]@{ Name = 'timefmt';       Base = '0.1.8';   Rev = '3'; Id = 'nugetgo.github.com.itchyny.timefmt-go';        CsRepo = 'ritchiecarroll/timefmt-go-cs';        Sha = 'fca7d95ee286ea02c10ae71bf0e3f02c50afd67d'; Requires = @() }
        [ordered]@{ Name = 'cobra';         Base = '1.10.2';  Rev = '5'; Id = 'nugetgo.github.com.spf13.cobra';               CsRepo = 'ritchiecarroll/cobra-cs';             Sha = '60997a0359408375147eda4cd27581a0e2b408be'; Requires = @('pflag', 'mousetrap') }
        [ordered]@{ Name = 'gojq';          Base = '0.12.19'; Rev = '3'; Id = 'nugetgo.github.com.itchyny.gojq';              CsRepo = 'ritchiecarroll/gojq-cs';              Sha = '41cd5c7cc39d455c4ff3ea2a0b6c92606a4110bb'; Requires = @('timefmt') }
        [ordered]@{ Name = 'objx';          Base = '0.5.3';   Rev = '1'; Id = 'nugetgo.github.com.stretchr.objx';             CsRepo = 'ritchiecarroll/objx-cs';              Sha = 'c68961bd90cc2f9dad76ab691d90b75d38ea7628'; Requires = @() }
        [ordered]@{ Name = 'yaml';          Base = '3.0.5';   Rev = '1'; Id = 'nugetgo.go.yaml.in.yaml.v3';                   CsRepo = 'ritchiecarroll/go-yaml-v3-cs';        Sha = '6ab5b231679fb199f286029cbff7db8203f563b1'; Requires = @() }
        [ordered]@{ Name = 'multierr-1-10'; Base = '1.10.0';  Rev = '1'; Id = 'nugetgo.go.uber.org.multierr';                 CsRepo = 'ritchiecarroll/multierr-cs';          Sha = '4c36a6f784d7a483a34c60b7ac1691060570935a'; Requires = @() }
        [ordered]@{ Name = 'multierr';      Base = '1.11.0';  Rev = '1'; Id = 'nugetgo.go.uber.org.multierr';                 CsRepo = 'ritchiecarroll/multierr-cs';          Sha = 'bed81107997d22f361a6798a506ad1a3f2991b50'; Requires = @() }
        [ordered]@{ Name = 'edwards25519';  Base = '1.2.0';   Rev = '1'; Id = 'nugetgo.filippo.io.edwards25519';              CsRepo = 'ritchiecarroll/edwards25519-cs';      Sha = '73b705805a783db459cba93bb966d381e6573bd3'; Requires = @() }
        [ordered]@{ Name = 'testify';       Base = '1.12.1';  Rev = '1'; Id = 'nugetgo.github.com.stretchr.testify';          CsRepo = 'ritchiecarroll/testify-cs';           Sha = '0729f4535284d528e9c44a4f86d768ffc2291ef0'; Requires = @('objx', 'yaml') }
        [ordered]@{ Name = 'pkg-errors';    Base = '0.9.1';   Rev = '1'; Id = 'nugetgo.github.com.pkg.errors';                CsRepo = 'ritchiecarroll/pkg-errors-cs';        Sha = '0d6b6106575db2100618bc7fd3950c0e58db6493'; Requires = @() }
        [ordered]@{ Name = 'gopkg-yaml';    Base = '3.0.1';   Rev = '1'; Id = 'nugetgo.gopkg.in.yaml.v3';                     CsRepo = 'ritchiecarroll/gopkg-yaml-v3-cs';     Sha = '8c8a2fe108507b807ed2d88586073b3becc30538'; Requires = @() }
        [ordered]@{ Name = 'godotenv';      Base = '1.5.1';   Rev = '1'; Id = 'nugetgo.github.com.joho.godotenv';             CsRepo = 'ritchiecarroll/godotenv-cs';          Sha = 'c0bdfb716999482f9fddf2af56ed3d4d0a5a1944'; Requires = @() }
        [ordered]@{ Name = 'mux';           Base = '1.8.1';   Rev = '1'; Id = 'nugetgo.github.com.gorilla.mux';               CsRepo = 'ritchiecarroll/gorilla-mux-cs';       Sha = '1ef5836e5884ca5066616e3832a8d792eb0d4fab'; Requires = @() }
        [ordered]@{ Name = 'time';          Base = '0.15.0';  Rev = '1'; Id = 'nugetgo.golang.org.x.time';                    CsRepo = 'ritchiecarroll/time-cs';              Sha = 'c353781471fe128a2145a7bae74f792eaf073f26'; Requires = @() }
        [ordered]@{ Name = 'toml';          Base = '1.6.0';   Rev = '1'; Id = 'nugetgo.github.com.BurntSushi.toml';           CsRepo = 'ritchiecarroll/toml-cs';              Sha = 'ff62b7c5f4178b391c39e9df3927db2273e34b94'; Requires = @() }
        [ordered]@{ Name = 'cors';          Base = '1.11.1';  Rev = '1'; Id = 'nugetgo.github.com.rs.cors';                   CsRepo = 'ritchiecarroll/cors-cs';              Sha = '5b8cbb0ae7459fc6cfe448169e1b50669d78f042'; Requires = @() }
        [ordered]@{ Name = 'zap';           Base = '1.28.0';  Rev = '1'; Id = 'nugetgo.go.uber.org.zap';                      CsRepo = 'ritchiecarroll/zap-cs';               Sha = '9983841dbe97219b5bd214326f09abde6bb5f5b8'; Requires = @('multierr-1-10') }
        [ordered]@{ Name = 'pq';            Base = '1.12.3';  Rev = '0'; Id = 'nugetgo.github.com.lib.pq';                    CsRepo = 'ritchiecarroll/pq-cs';                Sha = 'df08a955f42db8366b70db65f145271f5e8cf4e4'; Requires = @() } # pq: leave this one line off if COORD says so
        [ordered]@{ Name = 'mysql';         Base = '1.10.0';  Rev = '0'; Id = 'nugetgo.github.com.go-sql-driver.mysql';       CsRepo = 'ritchiecarroll/mysql-cs';             Sha = '8b564c99a96b1a78c965cbc44d976c5c9fee1619'; Requires = @('edwards25519') } # mysql: leave this one line off if COORD says so
    )
    foreach ($k in $Kits) {
        $k.PV  = if ([int]$k.Rev) { "$($k.Base).$($k.Rev)" } else { $k.Base }
        $k.Ref = "claude/c2-nugetgo-1261202-$($k.Name)"
        $k.Dir = Join-Path $Pub "kit-$($k.Name)"
    }
    if (Test-Path $Pub) { throw "$Pub already exists: remove it or choose another folder" }
    New-Item -ItemType Directory $Pub | Out-Null

    git -C $Repo fetch origin master @($Kits | ForEach-Object { $_.Ref })
    if ($LASTEXITCODE) { throw "git fetch exited $LASTEXITCODE" }
    foreach ($k in $Kits) {
        if ($k.Sha -like '*<<*' -or $k.Sha -notmatch '^[0-9a-f]{40}$') { throw "this sheet is the TEMPLATE: the $($k.Name) kit SHA is not filled in. Ask COORD for the filled copy." }
        $tip = git -C $Repo rev-parse "origin/$($k.Ref)"
        if ($LASTEXITCODE -or $tip -ne $k.Sha) { throw "$($k.Ref) is at $tip, not $($k.Sha), the commit COORD ruled green: stop and tell COORD" }
        git -C $Repo worktree add --detach $k.Dir $k.Sha
        if ($LASTEXITCODE) { throw "worktree for $($k.Name) exited $LASTEXITCODE" }
    }
    git -C $Repo worktree add --detach "$Pub\signer" $Signer
    if ($LASTEXITCODE) { throw "worktree signer exited $LASTEXITCODE" }
    $Kits | ForEach-Object { '{0,-14} {1} {2}' -f $_.Name, $_.Id, $_.PV }
}
```

## Block 2: the conversion repositories' tags

For each package: nuget.org has the revision before this one and none after it, or, for a new ID, no version but this sheet's own (a sheet
pasted a second time is fine); the tag `nuget-<PV>` exists on its conversion repository, read anonymously; VALIDATION.md, the
license file and a NOTICE where there is one resolve at it; and VALIDATION.md is byte for byte the one the kit carries. It changes nothing.

```powershell
. {
    if (-not $GuardOK) { throw 'block 0 has not passed in this window' }
    $env:GIT_TERMINAL_PROMPT = '0'
    foreach ($k in $Kits) {
        $tag = "nuget-$($k.PV)"
        $refs = @(git -c credential.helper= ls-remote "https://github.com/$($k.CsRepo).git" "refs/tags/$tag" "refs/tags/$tag^{}")
        if ($LASTEXITCODE) { throw "git ls-remote exited ${LASTEXITCODE}: $($k.CsRepo) cannot be read anonymously" }
        if (-not $refs) { throw "$($k.CsRepo) has no tag ${tag}: stop and tell COORD" }
        try { $listed = @((Invoke-RestMethod "https://api.nuget.org/v3-flatcontainer/$($k.Id.ToLowerInvariant())/index.json").versions) } catch {
            if ([int]$_.Exception.Response.StatusCode -ne 404) { throw "nuget.org did not answer for $($k.Id): $($_.Exception.Message)" }
            $listed = @()
        }
        $ours = @($Kits | Where-Object { $_.Id -eq $k.Id } | ForEach-Object { $_.PV })
        $rev = [int]$k.Rev
        if ($rev) {
            $before = if ($rev -gt 1) { "$($k.Base).$($rev - 1)" } else { $k.Base }
            if ($listed -notcontains $before) { throw "nuget.org does not have $($k.Id) $before, the revision before $($k.PV): stop and tell COORD" }
            $after = @($listed | Where-Object { $_ -match "^$([regex]::Escape($k.Base))\.(\d+)$" -and [int]$Matches[1] -gt $rev })
            if ($after.Count) { throw "nuget.org already has $($k.Id) $($after -join ', '), after $($k.PV): stop and tell COORD" }
        } elseif (@($listed | Where-Object { $_ -notin $ours }).Count) { throw "nuget.org already has $($k.Id) $($listed -join ', '): the ID is not new. Stop and tell COORD" }
        $license = @(Get-ChildItem "$($k.Dir)\conversion" -File | Where-Object { $_.Name -match '^(LICEN[CS]E|COPYING)' })[0].Name
        $legal = @($license) + @(Get-ChildItem "$($k.Dir)\conversion" -File | Where-Object { $_.Name -like 'NOTICE*' } | ForEach-Object { $_.Name })
        foreach ($f in @('VALIDATION.md') + $legal) {
            try { Invoke-WebRequest "https://raw.githubusercontent.com/$($k.CsRepo)/$tag/$f" -OutFile "$Pub\tag-$($k.Name)-$f" } catch {
                throw "$f does not resolve anonymously at $($k.CsRepo) ${tag}: stop and tell COORD"
            }
        }
        if ((Get-FileHash "$Pub\tag-$($k.Name)-VALIDATION.md").Hash -ne (Get-FileHash "$($k.Dir)\conversion\VALIDATION.md").Hash) {
            throw "VALIDATION.md at $($k.CsRepo) $tag is not the one the $($k.Name) package carries: stop and tell COORD"
        }
        "tag OK  $($k.CsRepo) $tag"
    }
}
```

## Block 3: the gates, then ONE signing process, then verify

For each kit: its release candidate matches its SHA256SUMS line; its nuspec references go.* at `[1.26.12.2, ...)`;
its version is the table's; its README names release 1.26.12.2 in its release line; and a package that requires
another nugetgo package names the right version of it. All are then copied into one folder, and the signer runs once without
`-Apply` (the certificate check) and once with it: ONE process, so ONE PIN prompt. Each signed package is then
verified against the fingerprint.

```powershell
. {
    if (-not $GuardOK) { throw 'block 0 has not passed in this window' }
    $SignDir = "$Pub\sign"
    New-Item -ItemType Directory $SignDir | Out-Null
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    foreach ($k in $Kits) {
        $file = "$($k.Id).nupkg"
        $sums = @(Get-Content "$($k.Dir)\nupkg\SHA256SUMS") -match "\srelease/$([regex]::Escape($file))$"
        $want = if ($sums) { ($sums[0] -split '\s+')[0] } else { $null }
        if (-not $want) { throw "$($k.Name): SHA256SUMS has no line for release/$file" }
        $got = (Get-FileHash -Algorithm SHA256 "$($k.Dir)\nupkg\release\$file").Hash.ToLowerInvariant()
        if ($got -ne $want) { throw "$($k.Name): checksum mismatch: $file is not the package C2 packed" }
        $zip = [IO.Compression.ZipFile]::OpenRead("$($k.Dir)\nupkg\release\$file")
        try {
            $read = { param($pattern) $e = $zip.Entries | Where-Object { $_.FullName -like $pattern } | Select-Object -First 1
                      $r = [IO.StreamReader]::new($e.Open()); try { $r.ReadToEnd() } finally { $r.Dispose() } }
            $nuspec = & $read '*.nuspec'
            $readme = & $read 'README.md'
        } finally { $zip.Dispose() }
        $ranges = @([regex]::Matches($nuspec, 'id="go\.[^"]+" version="([^"]+)"') | ForEach-Object { $_.Groups[1].Value } | Select-Object -Unique)
        if (-not $ranges -or @($ranges | Where-Object { $_ -notlike "``[$Release,*" }).Count) {
            throw "$($k.Name): its go.* ranges are $($ranges -join ' '), not [$Release, ...): packed against another release"
        }
        if (([xml]$nuspec).package.metadata.version -ne $k.PV) { throw "$($k.Name): the package version is not $($k.PV)" }
        if (-not $readme.Contains("compiled against the go2cs standard-library packages at release ${Release}:")) {
            throw "$($k.Name): its README does not name release $Release in its release line"
        }
        foreach ($need in $k.Requires) {
            $dep = $Kits | Where-Object { $_.Name -eq $need }
            if ($nuspec -notmatch "id=`"$([regex]::Escape($dep.Id))`" version=`"\[?$([regex]::Escape($dep.PV))[,\])`"]") {
                throw "$($k.Name): its nuspec does not require $($dep.Id) $($dep.PV)"
            }
        }
        Copy-Item "$($k.Dir)\nupkg\release\$file" "$SignDir\$($k.Id).$($k.PV).nupkg"
        "checksum OK  $($k.Name)  $file  (go.* $($ranges -join ' '))"
    }
    if (@(Get-ChildItem "$SignDir\*.nupkg").Count -ne $Kits.Count) { throw "$SignDir must hold exactly the $($Kits.Count) release candidates" }

    if (-not $env:NuGetCertFingerprint) { throw 'NuGetCertFingerprint is not set: it is the variable release-nuget.ps1 and sign-nupkgs.ps1 read' }
    $fingerprint = $env:NuGetCertFingerprint.Trim().Replace(' ', '').ToUpperInvariant()
    $signer = "$Pub\signer\src\sign-nupkgs.ps1"
    & powershell -NoProfile -ExecutionPolicy Bypass -File $signer -PackageDir $SignDir
    if ($LASTEXITCODE) { throw "the signer's certificate check exited ${LASTEXITCODE}: is the card inserted?" }
    & powershell -NoProfile -ExecutionPolicy Bypass -File $signer -PackageDir $SignDir -Apply
    if ($LASTEXITCODE) { throw "signing exited $LASTEXITCODE; nothing was pushed" }
    foreach ($k in $Kits) {
        $k.Signed = "$SignDir\$($k.Id).$($k.PV).nupkg"
        dotnet nuget verify --all $k.Signed --certificate-fingerprint $fingerprint
        if ($LASTEXITCODE) { throw "dotnet nuget verify exited $LASTEXITCODE for $($k.Name); do not push" }
        $k.SignedHash = (Get-FileHash -Algorithm SHA256 $k.Signed).Hash.ToLowerInvariant()
        "signed and verified  $($k.Name)  sha256 $($k.SignedHash)"
    }
}
```

## Block 4: push websocket alone (the permanent step begins)

One package, to see that the key allows a new ID. A refusal here (403) means the key's scope: create the key described at
the top, put it into `$env:NUGETGO_API_KEY`, and paste this block again.

```powershell
. {
    if (-not $GuardOK) { throw 'block 0 has not passed in this window' }
    $FirstOK = $false
    $first = $Kits[0]
    Write-Host ('  {0} {1} sha256 {2}' -f $first.Id, $first.PV, $first.SignedHash)
    Write-Host "About to push this ONE package to nuget.org. Its ID is new, and it is PERMANENT." -ForegroundColor Yellow
    if ((Read-Host "Type 'publish' to push") -cne 'publish') { throw 'Not published. Nothing was sent.' }
    if ($env:NUGETGO_API_KEY) { $key = $env:NUGETGO_API_KEY; 'key: from $env:NUGETGO_API_KEY' } else { $secure = Read-Host -AsSecureString 'nuget.org API key (nugetgo.*, new packages allowed)'; $key = [Net.NetworkCredential]::new('', $secure).Password; $secure.Dispose(); 'key: from the prompt' }
    try {
        . "$Pub\signer\src\_nugetpush.ps1"
        $result = Invoke-GoNuGetPush -Packages @(Get-Item -LiteralPath $first.Signed) -Source $Org -ApiKey $key -StopOnRateLimit
        "push done: $($result.Pushed) pushed, $($result.AlreadyPublished) already published"
    } finally { Remove-Variable key -ErrorAction SilentlyContinue }
    $FirstOK = $true
}
```

## Block 5: push the others

The same helper. In table order it skips a version nuget.org already lists, pushes the rest, counts a 409 as published,
and with `-StopOnRateLimit` stops at once on a refusal that carries a Retry-After, naming the package, the counts so far
and the UTC time to paste this block again. A second paste is the resume.

```powershell
. {
    if (-not $GuardOK -or -not $FirstOK) { throw 'block 4 has not pushed the first package in this window' }
    $rest = @($Kits | Select-Object -Skip 1)
    $rest | ForEach-Object { Write-Host ('  {0,-46} {1,-10} sha256 {2}' -f $_.Id, $_.PV, $_.SignedHash) }
    Write-Host "About to push these $($rest.Count) packages to nuget.org, in this order, skipping any already listed. PERMANENT." -ForegroundColor Yellow
    if ((Read-Host "Type 'publish' to push") -cne 'publish') { throw 'Not published. Nothing was sent.' }
    if ($env:NUGETGO_API_KEY) { $key = $env:NUGETGO_API_KEY; 'key: from $env:NUGETGO_API_KEY' } else { $secure = Read-Host -AsSecureString 'nuget.org API key (nugetgo.*, new packages allowed)'; $key = [Net.NetworkCredential]::new('', $secure).Password; $secure.Dispose(); 'key: from the prompt' }
    try {
        . "$Pub\signer\src\_nugetpush.ps1"
        $result = Invoke-GoNuGetPush -Packages @($rest | ForEach-Object { Get-Item -LiteralPath $_.Signed }) -Source $Org -ApiKey $key -StopOnRateLimit
        "push done: $($result.Pushed) pushed, $($result.AlreadyPublished) already published"
    } finally { Remove-Variable key -ErrorAction SilentlyContinue }
}
```

## Block 6: wait until nuget.org lists every package

Checks the flat container and the registration for every package once a minute, for up to 90 minutes in all.

```powershell
. {
    if (-not $GuardOK) { throw 'block 0 has not passed in this window' }
    $index = Invoke-RestMethod $Org
    $flat = ($index.resources | Where-Object { $_.'@type' -eq 'PackageBaseAddress/3.0.0' } | Select-Object -First 1).'@id'.TrimEnd('/')
    $reg  = ($index.resources | Where-Object { $_.'@type' -eq 'RegistrationsBaseUrl/3.6.0' } | Select-Object -First 1).'@id'.TrimEnd('/')
    $waiting = [Collections.Generic.List[object]]::new($Kits)
    foreach ($i in 1..90) {
        foreach ($k in @($waiting)) {
            $lower = $k.Id.ToLowerInvariant()
            try { $inFlat = @((Invoke-RestMethod "$flat/$lower/index.json").versions) -contains $k.PV.ToLowerInvariant() } catch { $inFlat = $false }
            $inReg = $false
            try {
                foreach ($page in @((Invoke-RestMethod "$reg/$lower/index.json").items)) {
                    $leaves = if ($page.items) { $page.items } else { (Invoke-RestMethod $page.'@id').items }
                    if (@($leaves.catalogEntry.version) -contains $k.PV) { $inReg = $true }
                }
            } catch { $inReg = $false }
            if ($inFlat -and $inReg) { [void]$waiting.Remove($k); "listed on nuget.org: $($k.Id) $($k.PV)" }
        }
        if (-not $waiting.Count) { break }
        Start-Sleep -Seconds 60
    }
    if ($waiting.Count) { throw "not listed after 90 minutes: $(($waiting | ForEach-Object { $_.Name }) -join ', '); tell COORD; do not push again" }
}
```

## Block 7: report to COORD

Reply with one line. When nothing is red, that line is all:

- `wave done`: every block printed its OK lines, and block 6 listed every package.
- `wave red at block <n>`, then that block's red line (the `STOP` line, or the error text) and nothing after it.

Do not paste the signer's or the build's own output: it contains local paths.

Keep `$Pub\sign` until COORD confirms the registry rows. To clean up after that: for each kit,
`git -C $Repo worktree remove $k.Dir`; then `git -C $Repo worktree remove "$Pub\signer"`; then delete `$Pub`.
