<#
.SYNOPSIS
    The order of a wave of nugetgo packages, and what one red module takes with it (Invoke-NugetgoWave.ps1).
#>

# The modules of -Names, each after the ones its package needs. -Table is nugetgo-modules.psd1. A needed module that is in the table and not
# in -Names is taken as published, unless -WithNeeded adds it. Refuses a name without a row, and a ring.
function Get-NugetgoWaveOrder([hashtable]$Table, [string[]]$Names, [switch]$WithNeeded) {
    $byPath = @{}
    foreach ($key in $Table.Keys) { $path, $version = $key -split '@', 2; if (-not $byPath.ContainsKey($path)) { $byPath[$path] = @() }; $byPath[$path] += $key }
    $wanted = [System.Collections.Generic.HashSet[string]]::new([StringComparer]::Ordinal)
    foreach ($name in $Names) { if (-not $Table.ContainsKey($name)) { throw "REFUSED: $name has no row in the module table" }; [void]$wanted.Add($name) }
    $order = [System.Collections.Generic.List[string]]::new()
    $open = [System.Collections.Generic.HashSet[string]]::new([StringComparer]::Ordinal)
    $visit = {
        param($name)
        if ($order.Contains($name)) { return }
        if (-not $open.Add($name)) { throw "REFUSED: $name needs itself, over $($open -join ', ')" }
        foreach ($need in Get-NugetgoWaveNeeds $Table $name) {
            if ($WithNeeded) { [void]$wanted.Add($need) }
            if ($wanted.Contains($need)) { & $visit $need }
        }
        [void]$open.Remove($name); $order.Add($name)
    }
    foreach ($name in $Names | Sort-Object -CaseSensitive) { & $visit $name }
    , $order.ToArray()
}

# The modules of the table that -Name's package needs: of a module path, the row whose version is the one the needing row names.
function Get-NugetgoWaveNeeds([hashtable]$Table, [string]$Name) {
    foreach ($entry in @($Table[$Name].ThirdPartyPackage | Where-Object { $_ })) {
        $path, $package = $entry -split '=', 2; $version = ($package -split '@', 2)[1]
        $Table.Keys | Where-Object { $_ -ceq "$path@v$version" -or ($_ -clike "$path@v*" -and $version -clike "$(($_ -split '@v', 2)[1]).*") }
    }
}

# A kit's name: its conversion repository's, without the ending that all of them have. multierr has two rows in one repository.
function Get-NugetgoWaveName([hashtable]$Table, [string]$Name) {
    $leaf = $Table[$Name].RepositoryUrl.TrimEnd('/').Split('/')[-1] -creplace '-cs$', ''
    $same = @($Table.Keys | Where-Object { $Table[$_].RepositoryUrl.TrimEnd('/') -ceq $Table[$Name].RepositoryUrl.TrimEnd('/') })
    if ($same.Count -gt 1) { "$leaf-$(($Name -split '@v', 2)[1])" } else { $leaf }
}

# The revision after the published ones, a version's fourth number: after none and 2 it is 3, and 0 for a version that is not published.
# -Listed is what the package source lists of the ID; a rehearsal (-int.1) is none.
function Get-NugetgoNextRevision([string]$Base, [string[]]$Listed = @()) {
    $revisions = @($Listed | Where-Object { $_ -match "^$([regex]::Escape($Base))(?:\.(\d+))?$" } | ForEach-Object { [int]($_ -replace "^$([regex]::Escape($Base))\.?", '0') })
    if ($revisions.Count) { ($revisions | Measure-Object -Maximum).Maximum + 1 } else { 0 }
}

Export-ModuleMember -Function Get-NugetgoNextRevision, Get-NugetgoWaveOrder, Get-NugetgoWaveNeeds, Get-NugetgoWaveName
