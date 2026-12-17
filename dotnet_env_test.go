package flowcore

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPrepareDotnetScriptEnv_UsesWorkDirPerRunIsolationAndDisjointCache(t *testing.T) {
	workDir := t.TempDir()
	validUserHome := t.TempDir()

	homeKey := homeEnvKey()
	baseEnv := []string{
		homeKey + "=" + validUserHome,
		"PATH=" + os.Getenv("PATH"),
	}

	envVars, cliHome, scriptCacheDir := prepareDotnetScriptEnv(baseEnv, workDir)
	wantHome := filepath.Join(workDir, ".dotnet_home")
	if cliHome != wantHome {
		t.Fatalf("cliHome = %q; want %q", cliHome, wantHome)
	}
	wantCache := filepath.Join(wantHome, "script-cache")
	if scriptCacheDir != wantCache {
		t.Fatalf("scriptCacheDir = %q; want %q", scriptCacheDir, wantCache)
	}
	if got := getEnvVar(envVars, "DOTNET_SCRIPT_CACHE_LOCATION"); got != wantCache {
		t.Fatalf("DOTNET_SCRIPT_CACHE_LOCATION = %q; want %q", got, wantCache)
	}

	// TMPDIR/TEMP/TMP must be inside <workDir>/.dotnet_home/tmp (NOT equal to workDir itself,
	// preventing dotnet-script on FreeBSD/Unix from colliding with <workDir>/flow_script_*.csx).
	wantTmp := filepath.Join(wantHome, "tmp")
	for _, k := range []string{"TMPDIR", "TEMP", "TMP"} {
		if got := getEnvVar(envVars, k); got != wantTmp {
			t.Fatalf("%s = %q; want disjoint %q", k, got, wantTmp)
		}
	}
	scriptCandidate := filepath.Join(workDir, "flow_script_12345.csx")
	if strings.HasPrefix(scriptCandidate, wantTmp) || strings.HasPrefix(scriptCandidate, wantCache) {
		t.Fatalf("script file %q must not share prefix with TMPDIR %q or cache %q", scriptCandidate, wantTmp, wantCache)
	}

	if got := getEnvVar(envVars, "DOTNET_CLI_HOME"); got != wantHome {
		t.Fatalf("DOTNET_CLI_HOME = %q; want %q", got, wantHome)
	}
	if got := getEnvVar(envVars, homeKey); got != wantHome {
		t.Fatalf("%s = %q; want %q", homeKey, got, wantHome)
	}
	wantNuget := filepath.Join(wantHome, ".nuget", "packages")
	if got := getEnvVar(envVars, "NUGET_PACKAGES"); got != wantNuget {
		t.Fatalf("NUGET_PACKAGES = %q; want %q", got, wantNuget)
	}
	for _, k := range []string{
		"DOTNET_SKIP_FIRST_TIME_EXPERIENCE",
		"DOTNET_NOLOGO",
		"DOTNET_CLI_TELEMETRY_OPTOUT",
		"MSBUILDDISABLENODEREUSE",
		"DOTNET_CLI_DO_NOT_USE_MSBUILD_SERVER",
	} {
		if got := getEnvVar(envVars, k); got != "1" {
			t.Fatalf("%s = %q; want 1", k, got)
		}
	}
	if got := getEnvVar(envVars, "FLOW_JOB_DIR"); got != workDir {
		t.Fatalf("FLOW_JOB_DIR = %q; want %q", got, workDir)
	}
}

func TestPrepareDotnetScriptEnv_WorkDirPreservesExplicitNugetOverride(t *testing.T) {
	workDir := t.TempDir()
	customNuget := filepath.Join(t.TempDir(), "shared-nuget")

	homeKey := homeEnvKey()
	baseEnv := []string{
		homeKey + "=/",
		"NUGET_PACKAGES=" + customNuget,
	}

	envVars, cliHome, _ := prepareDotnetScriptEnv(baseEnv, workDir)
	wantHome := filepath.Join(workDir, ".dotnet_home")
	if cliHome != wantHome {
		t.Fatalf("cliHome = %q; want %q", cliHome, wantHome)
	}
	if got := getEnvVar(envVars, "NUGET_PACKAGES"); got != customNuget {
		t.Fatalf("NUGET_PACKAGES = %q; want explicit override %q", got, customNuget)
	}
}

func TestPrepareDotnetScriptEnv_StandaloneFallbackWhenHomeMissingOrUnwritable(t *testing.T) {
	blockingFile := filepath.Join(t.TempDir(), "not_a_dir")
	if err := os.WriteFile(blockingFile, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}

	homeKey := homeEnvKey()
	baseEnv := []string{
		homeKey + "=" + blockingFile,
		"PATH=" + os.Getenv("PATH"),
	}

	envVars, cliHome, scriptCacheDir := prepareDotnetScriptEnv(baseEnv, "")
	if cliHome == "" || cliHome == blockingFile {
		t.Fatalf("expected non-empty fallback cliHome != %q, got %q", blockingFile, cliHome)
	}
	if scriptCacheDir == "" {
		t.Fatal("expected non-empty scriptCacheDir")
	}
	if got := getEnvVar(envVars, "DOTNET_CLI_HOME"); got != cliHome {
		t.Fatalf("DOTNET_CLI_HOME = %q; want %q", got, cliHome)
	}
	if got := getEnvVar(envVars, homeKey); got != cliHome {
		t.Fatalf("%s = %q; want %q", homeKey, got, cliHome)
	}
	if got := getEnvVar(envVars, "NUGET_PACKAGES"); got == "" {
		t.Fatal("expected NUGET_PACKAGES fallback to be set when home is unwritable")
	}
}

func TestPrepareDotnetScriptEnv_HonorsExplicitWritableDotnetCLIHome(t *testing.T) {
	customCLIHome := t.TempDir()
	blockingFile := filepath.Join(t.TempDir(), "unwritable_home")
	if err := os.WriteFile(blockingFile, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}

	homeKey := homeEnvKey()
	baseEnv := []string{
		homeKey + "=" + blockingFile,
		"DOTNET_CLI_HOME=" + customCLIHome,
		"DOTNET_NOLOGO=0",
	}

	envVars, cliHome, _ := prepareDotnetScriptEnv(baseEnv, "")
	wantClean := filepath.Clean(customCLIHome)
	if cliHome != wantClean {
		t.Fatalf("cliHome = %q; want %q", cliHome, wantClean)
	}
	if got := getEnvVar(envVars, "DOTNET_CLI_HOME"); got != customCLIHome && got != wantClean {
		t.Fatalf("DOTNET_CLI_HOME = %q; want %q", got, wantClean)
	}
	if got := getEnvVar(envVars, homeKey); got != wantClean {
		t.Fatalf("%s = %q; want %q", homeKey, got, wantClean)
	}
	if got := getEnvVar(envVars, "DOTNET_NOLOGO"); got != "0" {
		t.Fatalf("expected explicit DOTNET_NOLOGO=0 to be preserved, got %q", got)
	}
}

func TestBuildDotnetScriptCommand_ResolvesToolsDirAndPassesCacheFlags(t *testing.T) {
	fakePathDir := t.TempDir()
	cliHome := t.TempDir()
	cacheDir := filepath.Join(cliHome, "script-cache")
	toolsDir := filepath.Join(cliHome, ".dotnet", "tools")
	if err := os.MkdirAll(toolsDir, 0755); err != nil {
		t.Fatal(err)
	}

	dotnetName := "dotnet"
	if runtime.GOOS == "windows" {
		dotnetName = "dotnet.exe"
	}
	fakeDotnet := filepath.Join(fakePathDir, dotnetName)
	if err := os.WriteFile(fakeDotnet, []byte("stub"), 0755); err != nil {
		t.Fatal(err)
	}

	fakeDotnetScript := filepath.Join(toolsDir, dotnetScriptExeName())
	if err := os.WriteFile(fakeDotnetScript, []byte("stub"), 0755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PATH", fakePathDir)
	cmd := buildDotnetScriptCommand(context.Background(), nil, cliHome, cacheDir, "sample.csx")
	if filepath.Clean(cmd.Path) != filepath.Clean(fakeDotnetScript) {
		t.Fatalf("cmd.Path = %q; want %q", cmd.Path, fakeDotnetScript)
	}
	wantArgs := []string{fakeDotnetScript, "--no-cache", "sample.csx"}
	if len(cmd.Args) != len(wantArgs) {
		t.Fatalf("cmd.Args = %v; want %v", cmd.Args, wantArgs)
	}
	for i := range wantArgs {
		if filepath.Clean(cmd.Args[i]) != filepath.Clean(wantArgs[i]) {
			t.Fatalf("cmd.Args[%d] = %q; want %q", i, cmd.Args[i], wantArgs[i])
		}
	}

	// Verify FreeBSD / OpenBSD uses `eval '#load "<path>"'` to bypass upstream dotnet-script's
	// broken IsWindows==true GetPathToScriptTempFolder on non-Linux/non-macOS Unix platforms.
	bsdArgs := dotnetScriptArgsForOS("freebsd", "/var/db/cache", "/var/db/jobs/flow_script_123.csx")
	wantBSD := []string{"--no-cache", "eval", `#load "/var/db/jobs/flow_script_123.csx"`}
	if len(bsdArgs) != len(wantBSD) {
		t.Fatalf("bsdArgs = %v; want %v", bsdArgs, wantBSD)
	}
	for i := range wantBSD {
		if bsdArgs[i] != wantBSD[i] {
			t.Fatalf("bsdArgs[%d] = %q; want %q", i, bsdArgs[i], wantBSD[i])
		}
	}
}

func TestExecuteScriptNode_LiveCSXInWorkDirAndCleanRemoval(t *testing.T) {
	if _, err := exec.LookPath("dotnet"); err != nil {
		if _, err2 := exec.LookPath("dotnet-script"); err2 != nil {
			t.Skip("dotnet / dotnet-script not installed")
		}
	}
	// Verify dotnet-script is actually installed in PATH or ~/.dotnet/tools before running live CSX
	hasDotnetScript := false
	if _, err := exec.LookPath("dotnet-script"); err == nil {
		hasDotnetScript = true
	} else if home := os.Getenv(homeEnvKey()); home != "" {
		if isExecutableFile(filepath.Join(home, ".dotnet", "tools", dotnetScriptExeName())) {
			hasDotnetScript = true
		}
	}
	if !hasDotnetScript {
		t.Skip("dotnet-script tool not installed")
	}

	workDir, err := os.MkdirTemp("", "flow-live-csx-job-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(workDir)

	reg := NewRegistry()
	reg.SetWorkDir(workDir)
	execEngine := NewExecutor(reg)
	execEngine.SetWorkDir(workDir)

	var results []ScriptResult
	s1 := ScriptItem{
		ID:        "GET_HOSTNAME",
		Language:  "csx",
		OutputVar: "HOSTNAME",
		Code:      `using System; Console.Write("test-host.rsyslab.com");`,
	}
	if execEngine.executeScriptNode(context.Background(), s1, &results) {
		t.Fatalf("GET_HOSTNAME csx failed: %+v", results)
	}
	if got := reg.GetVarString("HOSTNAME"); got != "test-host.rsyslab.com" {
		t.Fatalf("HOSTNAME = %q; want %q", got, "test-host.rsyslab.com")
	}

	s2 := ScriptItem{
		ID:        "ENCODE_HOSTNAME_HEADER",
		Language:  "csx",
		OutputVar: "HOSTNAME_BASE64",
		Code:      `using System; using System.Text; Console.Write(Convert.ToBase64String(Encoding.UTF8.GetBytes(Environment.GetEnvironmentVariable("HOSTNAME"))));`,
	}
	if execEngine.executeScriptNode(context.Background(), s2, &results) {
		t.Fatalf("ENCODE_HOSTNAME_HEADER csx failed: %+v", results)
	}
	if got := reg.GetVarString("HOSTNAME_BASE64"); got != "dGVzdC1ob3N0LnJzeXNsYWIuY29t" {
		t.Fatalf("HOSTNAME_BASE64 = %q; want %q", got, "dGVzdC1ob3N0LnJzeXNsYWIuY29t")
	}

	// Verify immediate directory cleanup succeeds (no lingering MSBuild server handles or collisions)
	if err := os.RemoveAll(workDir); err != nil {
		t.Fatalf("expected immediate os.RemoveAll(workDir) to succeed, got: %v", err)
	}
}
