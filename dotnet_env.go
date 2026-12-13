package flow

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func homeEnvKey() string {
	if runtime.GOOS == "windows" {
		return "USERPROFILE"
	}
	return "HOME"
}

func dotnetScriptExeName() string {
	if runtime.GOOS == "windows" {
		return "dotnet-script.exe"
	}
	return "dotnet-script"
}

func envKeysEqual(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func getEnvVar(envVars []string, key string) string {
	val := ""
	for _, entry := range envVars {
		k, v, ok := strings.Cut(entry, "=")
		if ok && envKeysEqual(k, key) {
			val = v
		}
	}
	return val
}

func setEnvVar(envVars []string, key, val string) []string {
	out := make([]string, 0, len(envVars)+1)
	replaced := false
	for _, entry := range envVars {
		k, _, ok := strings.Cut(entry, "=")
		if ok && envKeysEqual(k, key) {
			if !replaced {
				out = append(out, key+"="+val)
				replaced = true
			}
			continue
		}
		out = append(out, entry)
	}
	if !replaced {
		out = append(out, key+"="+val)
	}
	return out
}

func setEnvVarDefault(envVars []string, key, defaultVal string) []string {
	if strings.TrimSpace(getEnvVar(envVars, key)) != "" {
		return envVars
	}
	return setEnvVar(envVars, key, defaultVal)
}

func ensureWritableDir(dir string) bool {
	trimmed := strings.TrimSpace(dir)
	if trimmed == "" {
		return false
	}
	if err := os.MkdirAll(trimmed, 0700); err != nil {
		return false
	}
	probe, err := os.CreateTemp(trimmed, ".flow_probe_*")
	if err != nil {
		return false
	}
	probePath := probe.Name()
	_ = probe.Close()
	_ = os.Remove(probePath)
	return true
}

func isUsableDotnetHome(dir string) bool {
	trimmed := strings.TrimSpace(dir)
	if trimmed == "" {
		return false
	}
	cleaned := filepath.Clean(trimmed)
	if runtime.GOOS != "windows" {
		switch cleaned {
		case "/", "/nonexistent", "/var/empty", "/dev/null":
			return false
		}
	}
	return ensureWritableDir(filepath.Join(cleaned, ".dotnet"))
}

func resolveFallbackDotnetHome() string {
	var cand string
	if uid := os.Getuid(); uid >= 0 {
		cand = filepath.Join(os.TempDir(), fmt.Sprintf("flow-dotnet-%d", uid))
	} else {
		cand = filepath.Join(os.TempDir(), "flow-dotnet")
	}
	if isUsableDotnetHome(cand) {
		return cand
	}
	if tmpDir, err := os.MkdirTemp("", "flow-dotnet-*"); err == nil {
		if isUsableDotnetHome(tmpDir) {
			return tmpDir
		}
	}
	return ""
}

// prepareDotnetScriptEnv configures environment variables for dotnet-script / csx child
// processes:
//   - When workDir is set (e.g. go-flowAPI per-job workspace), DOTNET_CLI_HOME, HOME/USERPROFILE,
//     and NUGET_PACKAGES default to <workDir>/.dotnet_home so all .NET state is isolated per run
//     and cleaned up automatically with the job workspace (while honoring explicit operator
//     overrides for DOTNET_CLI_HOME or NUGET_PACKAGES if configured and writable).
//   - When workDir is empty (standalone CLI), an unset or unwritable HOME/USERPROFILE falls back
//     to a writable directory under os.TempDir() so .NET never attempts '/.dotnet'.
func prepareDotnetScriptEnv(baseEnv []string, workDir string) ([]string, string) {
	envVars := applyWorkDirEnv(baseEnv, workDir)

	homeKey := homeEnvKey()
	origHome := strings.TrimSpace(getEnvVar(envVars, homeKey))
	dotnetCLIHome := strings.TrimSpace(getEnvVar(envVars, "DOTNET_CLI_HOME"))
	trimmedWorkDir := strings.TrimSpace(workDir)

	var cliHome string
	if trimmedWorkDir != "" {
		if dotnetCLIHome != "" && isUsableDotnetHome(dotnetCLIHome) {
			cliHome = filepath.Clean(dotnetCLIHome)
		} else {
			jobDotnetHome := filepath.Join(trimmedWorkDir, ".dotnet_home")
			if isUsableDotnetHome(jobDotnetHome) {
				cliHome = filepath.Clean(jobDotnetHome)
			} else if fallback := resolveFallbackDotnetHome(); fallback != "" {
				cliHome = filepath.Clean(fallback)
			}
		}
		if cliHome != "" {
			envVars = setEnvVar(envVars, "DOTNET_CLI_HOME", cliHome)
			envVars = setEnvVar(envVars, homeKey, cliHome)

			nugetPkgs := strings.TrimSpace(getEnvVar(envVars, "NUGET_PACKAGES"))
			if nugetPkgs == "" || !ensureWritableDir(nugetPkgs) {
				nugetFallback := filepath.Join(cliHome, ".nuget", "packages")
				_ = os.MkdirAll(nugetFallback, 0700)
				envVars = setEnvVar(envVars, "NUGET_PACKAGES", nugetFallback)
			}
		}
	} else {
		switch {
		case dotnetCLIHome != "" && isUsableDotnetHome(dotnetCLIHome):
			cliHome = filepath.Clean(dotnetCLIHome)
			if !isUsableDotnetHome(origHome) {
				envVars = setEnvVar(envVars, homeKey, cliHome)
			}
		case isUsableDotnetHome(origHome):
			cliHome = filepath.Clean(origHome)
			if dotnetCLIHome != "" {
				envVars = setEnvVar(envVars, "DOTNET_CLI_HOME", cliHome)
			}
		default:
			if fallback := resolveFallbackDotnetHome(); fallback != "" {
				cliHome = filepath.Clean(fallback)
				envVars = setEnvVar(envVars, "DOTNET_CLI_HOME", cliHome)
				envVars = setEnvVar(envVars, homeKey, cliHome)
			}
		}

		if cliHome != "" {
			nugetPkgs := strings.TrimSpace(getEnvVar(envVars, "NUGET_PACKAGES"))
			if (nugetPkgs != "" && !ensureWritableDir(nugetPkgs)) || (nugetPkgs == "" && !isUsableDotnetHome(origHome)) {
				nugetFallback := filepath.Join(cliHome, ".nuget", "packages")
				_ = os.MkdirAll(nugetFallback, 0700)
				envVars = setEnvVar(envVars, "NUGET_PACKAGES", nugetFallback)
			}
		}
	}

	envVars = setEnvVarDefault(envVars, "DOTNET_SKIP_FIRST_TIME_EXPERIENCE", "1")
	envVars = setEnvVarDefault(envVars, "DOTNET_NOLOGO", "1")
	envVars = setEnvVarDefault(envVars, "DOTNET_CLI_TELEMETRY_OPTOUT", "1")

	return envVars, cliHome
}

func isExecutableFile(path string) bool {
	if strings.TrimSpace(path) == "" {
		return false
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	if runtime.GOOS == "windows" {
		return true
	}
	return info.Mode()&0111 != 0
}

// buildDotnetScriptCommand resolves dotnet-script from PATH or standard tool directories
// (when dotnet is installed on PATH), falling back to `dotnet script <tempPath>`.
func buildDotnetScriptCommand(ctx context.Context, origEnv []string, cliHome, tempPath string) *exec.Cmd {
	if scriptPath, err := exec.LookPath("dotnet-script"); err == nil {
		return exec.CommandContext(ctx, scriptPath, tempPath)
	}

	if dotnetPath, err := exec.LookPath("dotnet"); err == nil {
		exeName := dotnetScriptExeName()
		var candidates []string
		if cliHome != "" {
			candidates = append(candidates, filepath.Join(cliHome, ".dotnet", "tools", exeName))
		}
		if origHome := strings.TrimSpace(getEnvVar(origEnv, homeEnvKey())); origHome != "" {
			candidates = append(candidates, filepath.Join(origHome, ".dotnet", "tools", exeName))
		}
		if procHome := strings.TrimSpace(os.Getenv(homeEnvKey())); procHome != "" {
			candidates = append(candidates, filepath.Join(procHome, ".dotnet", "tools", exeName))
		}
		if runtime.GOOS != "windows" {
			candidates = append(candidates,
				filepath.Join("/opt/dotnet-tools", exeName),
				filepath.Join("/usr/local/bin", exeName),
			)
		}
		for _, cand := range candidates {
			if isExecutableFile(cand) {
				return exec.CommandContext(ctx, cand, tempPath)
			}
		}
		return exec.CommandContext(ctx, dotnetPath, "script", tempPath)
	}

	return exec.CommandContext(ctx, "dotnet", "script", tempPath)
}
