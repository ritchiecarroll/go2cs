# PIN session: sign and push nine new nugetgo packages, built on go.* 1.26.12.3

> **FILLED (C2, 2027-01-01), for nine of the twenty new modules (the owner's yes of 2027-01-01). The nine that need golang.org/x/sys wait for the next go2cs release.**
> The signer is the record commit of the release, `f23b0523c34301816f6d480017045285bb724975`, whose `src/sign-nupkgs.ps1` signs and whose
> `src/_nugetpush.ps1` pushes. Each kit is pinned to its full commit on its `claude/c2-nugetgo-new-<name>` ref.
> `Test-SheetPaste.ps1` has read this copy. Block 1 refuses a kit ref that has moved since. **It waits for COORD's word to start.**

One `dotnet nuget sign` process (**one PIN**) over all 9, pushed in the order below. Nothing is edited at the table. None of these package IDs exists yet, so:

- **The API key must allow new packages** (below). The key of the wave before may not.
- Block 2 also checks that each ID is still free on nuget.org.
- Block 4 pushes **go-humanize alone**. If the key does not allow a new ID, it is refused there, with nothing published. Block 5 pushes the others.
- There is nothing to deprecate.

| # | Package | Version | License | Kit ref |
|--:|:--|:--|:--|:--|
| 1 | nugetgo.github.com.dustin.go-humanize | 1.1.0 | MIT | claude/c2-nugetgo-new-humanize |
| 2 | nugetgo.github.com.Masterminds.semver.v3 | 3.5.0 | MIT | claude/c2-nugetgo-new-semver |
| 3 | nugetgo.github.com.go-viper.mapstructure.v2 | 2.6.0 | MIT | claude/c2-nugetgo-new-mapstructure |
| 4 | nugetgo.github.com.cespare.xxhash.v2 | 2.3.0 | MIT | claude/c2-nugetgo-new-xxhash |
| 5 | nugetgo.github.com.go-chi.chi.v5 | 5.5.0 | MIT | claude/c2-nugetgo-new-chi |
| 6 | nugetgo.github.com.google.go-cmp | 0.7.0 | BSD-3-Clause | claude/c2-nugetgo-new-go-cmp |
| 7 | nugetgo.github.com.robfig.cron.v3 | 3.0.1 | MIT | claude/c2-nugetgo-new-cron |
| 8 | nugetgo.github.com.hashicorp.golang-lru.v2 | 2.0.7 | MPL-2.0 | claude/c2-nugetgo-new-lru |
| 9 | nugetgo.github.com.hashicorp.go-version | 1.9.0 | MPL-2.0 | claude/c2-nugetgo-new-go-version |

golang-lru and go-version are under the MPL-2.0, by the owner's yes of 2027-01-01: each package carries the license file, and its page says what that means.

**What needs what:** none of these needs another nugetgo package.

**If COORD says that a package is not ready**, leave off its one line in block 1. Every other block counts the list, so nothing else changes. With go-cmp, leave off protobuf too, which needs it.

**Do not start it until COORD says so.** COORD says so only after COORD has read every kit, and the nine conversion repositories exist with their
source and their `nuget-<version>` tags, and after `Invoke-NugetgoLinkCheck.ps1` has opened every link of every page from outside and found none dead.

**A version pushed to nuget.org is permanent, and so is a new package ID.** A version can be unlisted, but never deleted or replaced. Every block below stops
before the push if a gate fails.

## How the blocks work

Each block is ONE statement (a dot-sourced `{ ... }`). A `throw` stops that whole block, so no line after a red line
runs. Read each block's output before you paste the next. Block 0 refuses the two missteps of 2026-10-14 with the
fix printed: a Windows PowerShell 5.1 window, and a window outside the go2cs clone.

## First: the nugetgo NuGet API key

This sheet creates nine package IDs, so the key needs the wider scope. On nuget.org: your account, **API Keys**. Look at the nugetgo key; if its scope is
*Push only new package versions*, **Create** another:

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

    $Release = '1.26.12.3'
    $Signer  = 'f23b0523c34301816f6d480017045285bb724975'
    if ($Signer -like '*<<*' -or $Signer -notmatch '^[0-9a-f]{40}$') { throw 'this sheet is the TEMPLATE: the signer SHA is not filled in. Ask COORD for the filled copy.' }
    $Org     = 'https://api.nuget.org/v3/index.json'
    $Pub     = Join-Path ([IO.Path]::GetTempPath()) 'nugetgo-new'
    # In push order. PV is Base, plus ".Rev" when Rev is not 0 (B3). Requires: the kits this one depends on.
    $Kits = @(
        [ordered]@{ Name = 'humanize';     Base = '1.1.0'; Rev = '0'; Id = 'nugetgo.github.com.dustin.go-humanize';       CsRepo = 'ritchiecarroll/go-humanize-cs';        Sha = '4d8e70107b8c19c8836e1b0184dc50b26f706ed3'; Requires = @(); Published = @() }
        [ordered]@{ Name = 'semver';       Base = '3.5.0'; Rev = '0'; Id = 'nugetgo.github.com.Masterminds.semver.v3';    CsRepo = 'ritchiecarroll/masterminds-semver-cs'; Sha = '7d2e86f16622f68e7f2344336f855a0b9e8afb15'; Requires = @(); Published = @() }
        [ordered]@{ Name = 'mapstructure'; Base = '2.6.0'; Rev = '0'; Id = 'nugetgo.github.com.go-viper.mapstructure.v2'; CsRepo = 'ritchiecarroll/mapstructure-cs';       Sha = '74c045ba2ce549433d8ee25cebb99430e1640dbf'; Requires = @(); Published = @() }
        [ordered]@{ Name = 'xxhash';       Base = '2.3.0'; Rev = '0'; Id = 'nugetgo.github.com.cespare.xxhash.v2';        CsRepo = 'ritchiecarroll/xxhash-cs';             Sha = 'c1c10568c2e2b615b7ebd90daf84f3d426a4fe1e'; Requires = @(); Published = @() }
        [ordered]@{ Name = 'chi';          Base = '5.5.0'; Rev = '0'; Id = 'nugetgo.github.com.go-chi.chi.v5';            CsRepo = 'ritchiecarroll/chi-cs';                Sha = '1e9f4981268b3a23b8bb4f5432545f54f4444854'; Requires = @(); Published = @() }
        [ordered]@{ Name = 'go-cmp';       Base = '0.7.0'; Rev = '0'; Id = 'nugetgo.github.com.google.go-cmp';            CsRepo = 'ritchiecarroll/go-cmp-cs';             Sha = 'b6a665bbce154e4b9b443b335e458bd568a54d2b'; Requires = @(); Published = @() }
        [ordered]@{ Name = 'cron';         Base = '3.0.1'; Rev = '0'; Id = 'nugetgo.github.com.robfig.cron.v3';           CsRepo = 'ritchiecarroll/robfig-cron-cs';        Sha = 'f53c713fead912e5a6fe023fd48d3f6a78054636'; Requires = @(); Published = @() }
        [ordered]@{ Name = 'lru';          Base = '2.0.7'; Rev = '0'; Id = 'nugetgo.github.com.hashicorp.golang-lru.v2';  CsRepo = 'ritchiecarroll/golang-lru-cs';         Sha = '93faa8a5e5dc2488c046db2451525923ad5cd0ee'; Requires = @(); Published = @() }
        [ordered]@{ Name = 'go-version';   Base = '1.9.0'; Rev = '0'; Id = 'nugetgo.github.com.hashicorp.go-version';     CsRepo = 'ritchiecarroll/go-version-cs';         Sha = '2146ab80a67afaf7e4d22cff6c643a247304ff51'; Requires = @(); Published = @() }
    )
    foreach ($k in $Kits) {
        $k.PV  = if ([int]$k.Rev) { "$($k.Base).$($k.Rev)" } else { $k.Base }
        $k.Ref = "claude/c2-nugetgo-new-$($k.Name)"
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

For each package: nuget.org does not have the ID yet, or has only this sheet's versions of it (a sheet pasted a second time); the
tag `nuget-<PV>` exists on its conversion repository, read anonymously; VALIDATION.md, the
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
        foreach ($need in $k.Published) {
            $needId, $needVersion = $need -split ' '
            try { $there = @((Invoke-RestMethod "https://api.nuget.org/v3-flatcontainer/$($needId.ToLowerInvariant())/index.json").versions) -contains $needVersion } catch { $there = $false }
            if (-not $there) { throw "$($k.Name) requires $need, and nuget.org does not list it: stop and tell COORD" }
        }
        $ours = @($Kits | Where-Object { $_.Id -eq $k.Id } | ForEach-Object { $_.PV })
        if (@($listed | Where-Object { $_ -notin $ours }).Count) { throw "nuget.org already has $($k.Id) $($listed -join ', '): the ID is not new. Stop and tell COORD" }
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

For each kit: its release candidate matches its SHA256SUMS line; its nuspec references go.* at `[1.26.12.3, ...)`;
its version is the table's; its README names release 1.26.12.3 in its release line; and a package that requires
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
        foreach ($need in $k.Published) {
            $needId, $needVersion = $need -split ' '
            if ($nuspec -notmatch "id=`"$([regex]::Escape($needId))`" version=`"\[?$([regex]::Escape($needVersion))[,\])`"]") { throw "$($k.Name): its nuspec does not require $need" }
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

## Block 4: push go-humanize alone (the permanent step begins)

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
    $rest | ForEach-Object { Write-Host ('  {0,-42} {1,-8} sha256 {2}' -f $_.Id, $_.PV, $_.SignedHash) }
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

- `new packages done`: every block printed its OK lines, and block 6 listed every package.
- `new packages red at block <n>`, then that block's red line (the `STOP` line, or the error text) and nothing after it.

Do not paste the signer's or the build's own output: it contains local paths.

Keep `$Pub\sign` until COORD confirms the registry rows. To clean up after that: for each kit,
`git -C $Repo worktree remove $k.Dir`; then `git -C $Repo worktree remove "$Pub\signer"`; then delete `$Pub`.
