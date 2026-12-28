# NugetgoLinks.psm1: the links of a nugetgo kit's pages, and whether each leads somewhere. Invoke-NugetgoLinkCheck.ps1 opens
# them from outside before a PIN session; Test-NugetgoLinks.ps1 is the suite, which needs no network.

# The targets a page links to, in order, each once: Markdown links and images, <https://...>, href= and src=. Code, fenced or
# inline, holds no link: a proof page's test names carry brackets and parentheses of their own.
function Get-NugetgoPageLinks([string]$Text) {
    $prose = [regex]::Replace(($Text -replace "`r`n", "`n"), '(?ms)^(?<f>`{3,}|~{3,})[^\n]*\n.*?^\k<f>[`~]*[ \t]*$', '')
    $prose = [regex]::Replace($prose, '(?s)<!--.*?-->', '')
    $prose = [regex]::Replace($prose, '(?<!`)(?<t>`+)(?!`)[^\n]*?(?<!`)\k<t>(?!`)', '')
    $found = [regex]::Matches($prose, '\]\(\s*(?<u>[^)\s]+)(?:\s+"[^"\n]*")?\s*\)|<(?<u>https?://[^>\s]+)>|(?:href|src)="(?<u>[^"\s]+)"') | ForEach-Object { $_.Groups['u'].Value }
    @($found | Select-Object -Unique)
}

# The anchors a page has: GitHub's slugs of its headings, and its own id= and name= marks.
function Get-NugetgoPageAnchors([string]$Text) {
    $prose = [regex]::Replace(($Text -replace "`r`n", "`n"), '(?ms)^(?<f>`{3,}|~{3,})[^\n]*\n.*?^\k<f>[`~]*[ \t]*$', '')
    $slugs = [regex]::Matches($prose, '(?m)^#{1,6}\s+(?<h>.+?)\s*#*$') | ForEach-Object {
        (($_.Groups['h'].Value -replace '\[(?<t>[^\]]*)\]\([^)]*\)', '${t}').ToLowerInvariant() -replace '[^\p{L}\p{N}_\- ]', '') -replace ' ', '-'
    }
    @($slugs) + @([regex]::Matches($prose, '(?:id|name)="(?<a>[^"]+)"') | ForEach-Object { $_.Groups['a'].Value })
}

# Why a link inside the kit leads nowhere, or nothing. Folder is where the page lies; Alone says that the page is shown without
# the files beside it, as nuget.org shows a package's README.
function Test-NugetgoLocalLink([string]$Link, [string]$Text, [string]$Folder, [switch]$Alone) {
    $path, $anchor = $Link -split '#', 2
    if (-not $path) { if ($anchor -and (Get-NugetgoPageAnchors $Text) -cnotcontains $anchor) { return "no heading for #$anchor on this page" }; return }
    if ($Alone) { return 'a relative link on a page that is shown alone' }
    $file = Join-Path $Folder ([uri]::UnescapeDataString($path))
    if (-not (Test-Path -LiteralPath $file)) { return "no file $path beside the page" }
    if ($anchor -and $file -like '*.md' -and (Get-NugetgoPageAnchors ([System.IO.File]::ReadAllText($file))) -cnotcontains $anchor) { return "no heading for #$anchor in $path" }
}

# What a kit's links read, one object for each target: Link, Pages, Reason (nothing for a live one) and Pending. Status is what opens
# an address and returns its HTTP status, 0 for no answer. A package page that nuget.org does not have is Pending when the package is one
# of the kits' own: the session publishes it.
function Test-NugetgoKitLinks([object[]]$Pages, [string[]]$OwnIds, [scriptblock]$Status) {
    $where = [ordered]@{}; $read = [System.Collections.Generic.List[object]]::new()
    foreach ($page in $Pages) {
        foreach ($link in Get-NugetgoPageLinks $page.Text) {
            if ($link -match '^https?://') { $address = ($link -split '#', 2)[0]; if (-not $where.Contains($address)) { $where[$address] = @() }; $where[$address] += $page.Name; continue }
            if ($link -match '^mailto:') { continue }
            $reason = Test-NugetgoLocalLink $link $page.Text $page.Folder -Alone:$page.Alone
            $read.Add([pscustomobject]@{ Link = $link; Pages = @($page.Name); Reason = $reason; Pending = $false })
        }
    }
    foreach ($address in $where.Keys) {
        $code = & $Status $address
        $own = $address -match '^https://www\.nuget\.org/packages/(?<id>[^/?]+)' -and $OwnIds -contains $Matches['id']
        $live = $code -ge 200 -and $code -lt 400
        $read.Add([pscustomobject]@{ Link = $address; Pages = @($where[$address] | Select-Object -Unique); Reason = if ($live) { $null } elseif ($code) { "HTTP $code" } else { 'no answer' }; Pending = -not $live -and $own -and $code -eq 404 })
    }
    $read
}

Export-ModuleMember -Function Get-NugetgoPageLinks, Get-NugetgoPageAnchors, Test-NugetgoLocalLink, Test-NugetgoKitLinks
