package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

const (
	runtimeCore     = "core"
	runtimeDeployed = "deployed"
	runtimeNuGet    = "nuget"
)

type pipelineOptions struct {
	defaultRuntime string
	deployedRoot   string
	nugetSource    string
	nugetVersion   string
	toolTimeout    time.Duration
	noWarmup       bool

	// releasedConverter is the installed go2cs whose release is nugetVersion: the converter the NuGet runtime
	// converts with when nugetVersion is a published release. releasedProblem says why there is none.
	releasedConverter string
	releasedProblem   string
}

type runtimeConfiguration struct {
	mode          string
	label         string
	converterRoot string
	projectRoot   string
	nugetSource   string
	nugetVersion  string

	// converter, when set, is the go2cs that converts for this runtime in place of the one built from the clone:
	// the released go2cs whose packages the NuGet runtime restores.
	converter string
	// declaredVersion, when set, is handed to the conversion as GoStdLibVersion: the version of go.* packages
	// packed from this clone (a prerelease), which the clone's development go2cs converts against only when it
	// is named.
	declaredVersion string
}

type runtimeOption struct {
	Value     string `json:"value"`
	Label     string `json:"label"`
	Available bool   `json:"available"`
	Detail    string `json:"detail,omitempty"`
}

var (
	stdlibVersionPattern    = regexp.MustCompile(`<GoStdLibVersion>([^<]+)</GoStdLibVersion>`)
	buildNumberPattern      = regexp.MustCompile(`<GoBuildNumber>([^<]+)</GoBuildNumber>`)
	projectReferencePattern = regexp.MustCompile(`(?m)^([ \t]*)<ProjectReference Include="([^"]+)"[^>]*/>[^\r\n]*`)
)

func resolvePipelineOptions(repoRoot string, supplied pipelineOptions) pipelineOptions {
	supplied.defaultRuntime = strings.ToLower(strings.TrimSpace(supplied.defaultRuntime))
	supplied.toolTimeout = resolveToolTimeout(supplied.toolTimeout)

	if supplied.deployedRoot == "" {
		supplied.deployedRoot = strings.TrimSpace(os.Getenv("GO2CS_DEPLOYED_ROOT"))
	}
	if supplied.deployedRoot == "" {
		if output, err := exec.Command("go", "env", "GOPATH").Output(); err == nil {
			supplied.deployedRoot = filepath.Join(strings.TrimSpace(string(output)), "src", "go2cs")
		}
	}

	if supplied.nugetSource == "" {
		supplied.nugetSource = strings.TrimSpace(os.Getenv("GO2CS_NUGET_SOURCE"))
	}
	if supplied.nugetSource == "" {
		localFeed := filepath.Join(repoRoot, "src", "artifacts", "nupkg")
		if entries, err := os.ReadDir(localFeed); err == nil && len(entries) > 0 {
			supplied.nugetSource = localFeed
		} else {
			supplied.nugetSource = "https://api.nuget.org/v3/index.json"
		}
	}

	if supplied.nugetVersion == "" {
		supplied.nugetVersion = strings.TrimSpace(os.Getenv("GO2CS_NUGET_VERSION"))
	}
	if supplied.nugetVersion == "" {
		if content, err := os.ReadFile(filepath.Join(repoRoot, "src", "version.props")); err == nil {
			base := stdlibVersionPattern.FindSubmatch(content)
			build := buildNumberPattern.FindSubmatch(content)
			if len(base) == 2 && len(build) == 2 {
				supplied.nugetVersion = string(base[1]) + "." + string(build[1])
			}
		}
	}

	// A published release converts with that release's own go2cs: the clone's converter is a development build
	// of the NEXT release, whose emission can need golib and go2cs-gen API the published packages lack.
	if supplied.nugetVersion != "" && !isPrereleaseVersion(supplied.nugetVersion) && supplied.releasedConverter == "" {
		supplied.releasedConverter, supplied.releasedProblem = lookupReleasedConverter(supplied.nugetVersion)
	}

	// Published packages come first so a fresh clone converts and builds lessons without staging
	// a standard library, when the go2cs of that release is installed. The local trees remain the
	// fallback otherwise.
	if supplied.defaultRuntime == "" {
		switch {
		case nugetReady(supplied.nugetSource, supplied.nugetVersion, supplied.releasedConverter):
			supplied.defaultRuntime = runtimeNuGet
		case validRuntimeRoot(supplied.deployedRoot):
			supplied.defaultRuntime = runtimeDeployed
		default:
			supplied.defaultRuntime = runtimeCore
		}
	}
	return supplied
}

func (p *pipelineRunner) resolveRuntime(value string) (runtimeConfiguration, error) {
	mode := strings.ToLower(strings.TrimSpace(value))
	if mode == "" {
		mode = p.defaultRuntime
	}
	if mode == "" {
		mode = runtimeCore
	}
	switch mode {
	case runtimeCore:
		return runtimeConfiguration{
			mode:          runtimeCore,
			label:         "Core source",
			converterRoot: filepath.Join(p.repoRoot, "src"),
			projectRoot:   filepath.Join(p.repoRoot, "src"),
		}, nil
	case runtimeDeployed:
		if !validRuntimeRoot(p.deployedRoot) {
			return runtimeConfiguration{}, validationError(
				"deployed runtime is unavailable; run src/deploy-core.ps1 or pass -deployed-root",
			)
		}
		return runtimeConfiguration{
			mode:          runtimeDeployed,
			label:         "Deployed stdlib",
			converterRoot: p.deployedRoot,
			projectRoot:   p.deployedRoot,
		}, nil
	case runtimeNuGet:
		if p.nugetSource == "" || p.nugetVersion == "" {
			return runtimeConfiguration{}, validationError(
				"NuGet runtime is unavailable; configure -nuget-source and -nuget-version",
			)
		}
		configuration := runtimeConfiguration{
			mode:          runtimeNuGet,
			label:         "NuGet packages",
			converterRoot: filepath.Join(p.repoRoot, "src"),
			nugetSource:   p.nugetSource,
			nugetVersion:  p.nugetVersion,
		}
		switch {
		case isPrereleaseVersion(p.nugetVersion):
			configuration.declaredVersion = p.nugetVersion
		case p.releasedConverter == "":
			return runtimeConfiguration{}, validationError(p.releasedProblem)
		default:
			configuration.converter = p.releasedConverter
		}
		return configuration, nil
	default:
		return runtimeConfiguration{}, validationError("runtime must be core, deployed, or nuget")
	}
}

func (p *pipelineRunner) runtimeOptions() []runtimeOption {
	deployed := validRuntimeRoot(p.deployedRoot)
	nuget := nugetReady(p.nugetSource, p.nugetVersion, p.releasedConverter)
	nugetDetail := fmt.Sprintf("%s (%s)", p.nugetVersion, p.nugetSource)
	if !nuget && p.releasedProblem != "" {
		nugetDetail = p.releasedProblem
	}
	return []runtimeOption{
		{Value: runtimeCore, Label: "Core source", Available: true, Detail: filepath.Join(p.repoRoot, "src", "core")},
		{Value: runtimeDeployed, Label: "Deployed stdlib", Available: deployed, Detail: p.deployedRoot},
		{Value: runtimeNuGet, Label: "NuGet packages", Available: nuget, Detail: nugetDetail},
	}
}

// nugetReady reports whether the NuGet runtime can convert: a feed and a version, and for a published release the
// go2cs of that release. A prerelease is a pack of this clone, which the clone's own converter converts against.
func nugetReady(source, version, releasedConverter string) bool {
	return source != "" && version != "" && (isPrereleaseVersion(version) || releasedConverter != "")
}

// isPrereleaseVersion reports whether a go.* package version carries a prerelease suffix (1.26.12.1-local.1): a
// pack of a clone, never a published release.
func isPrereleaseVersion(version string) bool {
	return strings.Contains(version, "-")
}

// lookupReleasedConverter is findReleasedConverter, replaceable in tests.
var lookupReleasedConverter = findReleasedConverter

// releasedConverterProbeTimeout bounds one `go2cs -version` of an installed converter.
const releasedConverterProbeTimeout = 20 * time.Second

// findReleasedConverter returns the installed go2cs whose go2cs.release is version, looking on PATH and in the
// dotnet tools folder `dotnet tool install -g` uses, or "" and the refusal naming what it found and the exact
// install command. Building the release's converter from the clone is not offered: a release's go2cs is built at
// its record commit with the release flag, so a build of the tag or of master reports another release, and the
// installed tool is the very binary the release shipped.
func findReleasedConverter(version string) (string, string) {
	var candidates []string
	if path, err := exec.LookPath("go2cs"); err == nil {
		candidates = append(candidates, path)
	}
	if home, err := os.UserHomeDir(); err == nil {
		name := "go2cs"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		candidates = append(candidates, filepath.Join(home, ".dotnet", "tools", name))
	}

	var found []string
	seen := map[string]bool{}
	for _, candidate := range candidates {
		if absolute, err := filepath.Abs(candidate); err == nil {
			candidate = absolute
		}
		if seen[candidate] {
			continue
		}
		seen[candidate] = true
		if info, err := os.Stat(candidate); err != nil || info.IsDir() {
			continue
		}
		release := installedConverterRelease(candidate)
		if release == version {
			return candidate, ""
		}
		if release == "" {
			release = "no go2cs.release"
		}
		found = append(found, fmt.Sprintf("%s reports %s", candidate, release))
	}

	installed := "no go2cs is on PATH or in the dotnet tools folder"
	if len(found) > 0 {
		installed = strings.Join(found, "; ")
	}
	return "", fmt.Sprintf("NuGet runtime is unavailable: it converts with the go2cs release whose packages it restores, %s, "+
		"and no installed go2cs is that release (%s). Install it with `dotnet tool install -g go2cs --version %s` "+
		"(over another release: `dotnet tool update -g go2cs --version %s`), or choose the core runtime, which converts "+
		"with this clone's converter", version, installed, version, version)
}

// installedConverterRelease is the go2cs.release line of `<converter> -version`, or "".
func installedConverterRelease(converter string) string {
	ctx, cancel := context.WithTimeout(context.Background(), releasedConverterProbeTimeout)
	defer cancel()
	output, err := exec.CommandContext(ctx, converter, "-version").Output()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(output), "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "go2cs.release="); ok {
			return value
		}
	}
	return ""
}

func validRuntimeRoot(root string) bool {
	if root == "" {
		return false
	}
	for _, required := range []string{
		filepath.Join("core", "VERSION"),
		filepath.Join("core", "golib", "golib.csproj"),
		filepath.Join("gen", "go2cs-gen", "go2cs-gen.csproj"),
	} {
		if info, err := os.Stat(filepath.Join(root, required)); err != nil || info.IsDir() {
			return false
		}
	}
	return true
}

func prepareRuntimeProject(project, configRoot string, runtime runtimeConfiguration) error {
	if runtime.mode != runtimeNuGet {
		return nil
	}

	content, err := os.ReadFile(project)
	if err != nil {
		return err
	}
	converted := projectReferencePattern.ReplaceAllStringFunc(string(content), func(reference string) string {
		match := projectReferencePattern.FindStringSubmatch(reference)
		if len(match) != 3 {
			return reference
		}
		packageID, ok := packageIDForProjectReference(match[2])
		if !ok {
			return reference
		}
		private := ""
		if packageID == "go.gen" {
			private = ` PrivateAssets="all"`
		}
		return fmt.Sprintf(`%s<PackageReference Include="%s" Version="%s"%s />`,
			match[1], packageID, runtime.nugetVersion, private)
	})
	if converted == string(content) && !strings.Contains(converted, `<PackageReference Include="go.`) {
		return fmt.Errorf("generated project contained no go2cs project references to convert to NuGet packages")
	}
	if converted != string(content) {
		if err := os.WriteFile(project, []byte(converted), 0o600); err != nil {
			return err
		}
	}

	config := fmt.Sprintf(`<configuration>
  <packageSources>
    <clear />
    <add key="go2cs" value="%s" />
    <add key="nuget.org" value="https://api.nuget.org/v3/index.json" protocolVersion="3" />
  </packageSources>
</configuration>
`, htmlEscape(runtime.nugetSource))
	return os.WriteFile(filepath.Join(configRoot, "NuGet.config"), []byte(config), 0o600)
}

// runtimeMSBuildArgs are the options a lesson's build and its `dotnet run` share.
//
// Lessons build in Release. It takes as long as Debug, also the first build of Core source, and a program that computes
// runs about twice as fast on the NuGet packages and four times as fast on Core source.
func runtimeMSBuildArgs(runtime runtimeConfiguration) []string {
	args := []string{"-c", "Release"}

	if runtime.projectRoot != "" {
		args = append(args, "-p:go2csPath="+runtime.projectRoot+string(filepath.Separator))
	}

	if runtime.mode == runtimeNuGet && runtime.nugetVersion != "" {
		args = append(args, "-p:GoStdLibVersion="+runtime.nugetVersion)
	}

	return args
}

func packageIDForProjectReference(reference string) (string, bool) {
	normalized := strings.ToLower(strings.ReplaceAll(reference, `\`, "/"))
	switch {
	case strings.Contains(normalized, "gen/go2cs-gen/"):
		return "go.gen", true
	case strings.Contains(normalized, "core/golib/"):
		return "go.lib", true
	}

	// The converted standard library has one home — core/ — so one marker covers every
	// stdlib project reference (the historical go-src-converted/ spelling retired 2026-08-01).
	const marker = "core/"

	if index := strings.Index(normalized, marker); index >= 0 {
		relative := strings.TrimSuffix(normalized[index+len(marker):], ".csproj")
		directory := filepath.ToSlash(filepath.Dir(relative))
		if directory == "." || directory == "" {
			return "", false
		}
		return "go." + strings.ReplaceAll(directory, "/", "."), true
	}

	return "", false
}
