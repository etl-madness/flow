package flow

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPrepareDotnetScriptEnv_UsesWorkDirPerRunIsolation(t *testing.T) {
	workDir := t.TempDir()
	validUserHome := t.TempDir()

	homeKey := homeEnvKey()
	baseEnv := []string{
		homeKey + "=" + validUserHome,
		"PATH=" + os.Getenv("PATH"),
	}

	envVars, cliHome := prepareDotnetScriptEnv(baseEnv, workDir)
	wantHome := filepath.Join(workDir, ".dotnet_home")
	if cliHome != wantHome {
		t.Fatalf("cliHome = %q; want %q", cliHome, wantHome)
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
	if got := getEnvVar(envVars, "DOTNET_SKIP_FIRST_TIME_EXPERIENCE"); got != "1" {
		t.Fatalf("DOTNET_SKIP_FIRST_TIME_EXPERIENCE = %q; want 1", got)
	}
	if got := getEnvVar(envVars, "DOTNET_NOLOGO"); got != "1" {
		t.Fatalf("DOTNET_NOLOGO = %q; want 1", got)
	}
	if got := getEnvVar(envVars, "DOTNET_CLI_TELEMETRY_OPTOUT"); got != "1" {
		t.Fatalf("DOTNET_CLI_TELEMETRY_OPTOUT = %q; want 1", got)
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

	envVars, cliHome := prepareDotnetScriptEnv(baseEnv, workDir)
	wantHome := filepath.Join(workDir, ".dotnet_home")
	if cliHome != wantHome {
		t.Fatalf("cliHome = %q; want %q", cliHome, wantHome)
	}
	if got := getEnvVar(envVars, "NUGET_PACKAGES"); got != customNuget {
		t.Fatalf("NUGET_PACKAGES = %q; want explicit override %q", got, customNuget)
	}
}

func TestPrepareDotnetScriptEnv_StandaloneFallbackWhenHomeMissingOrUnwritable(t *testing.T) {
	// Create a regular file so any attempt to create <file>/.dotnet fails on all OSes (Windows & Unix).
	blockingFile := filepath.Join(t.TempDir(), "not_a_dir")
	if err := os.WriteFile(blockingFile, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}

	homeKey := homeEnvKey()
	baseEnv := []string{
		homeKey + "=" + blockingFile,
		"PATH=" + os.Getenv("PATH"),
	}

	envVars, cliHome := prepareDotnetScriptEnv(baseEnv, "")
	if cliHome == "" || cliHome == blockingFile {
		t.Fatalf("expected non-empty fallback cliHome != %q, got %q", blockingFile, cliHome)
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

	envVars, cliHome := prepareDotnetScriptEnv(baseEnv, "")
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

func TestBuildDotnetScriptCommand_ResolvesToolsDirWhenDotnetInPath(t *testing.T) {
	fakePathDir := t.TempDir()
	cliHome := t.TempDir()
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
	cmd := buildDotnetScriptCommand(context.Background(), nil, cliHome, "sample.csx")
	if filepath.Clean(cmd.Path) != filepath.Clean(fakeDotnetScript) {
		t.Fatalf("cmd.Path = %q; want %q", cmd.Path, fakeDotnetScript)
	}
}
