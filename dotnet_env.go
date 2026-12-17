package flowcore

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
//   - Isolates DOTNET_CLI_HOME, HOME/USERPROFILE, NUGET_PACKAGES, XDG_CACHE_HOME,
//     DOTNET_SCRIPT_CACHE_LOCATION, and TMPDIR/TEMP/TMP into dedicated subdirectories under
//     <workDir>/.dotnet_home when workDir is set. Keeping TMPDIR and DOTNET_SCRIPT_CACHE_LOCATION
//     disjoint from workDir prevents dotnet-script on FreeBSD/Unix/Windows from treating the
//     temporary flow_script_*.csx file itself as its temp folder (<file>.csx/execution-cache).
//   - Falls back to a writable directory under os.TempDir() when workDir is empty and HOME is
//     unset, '/', or unwritable.
func prepareDotnetScriptEnv(baseEnv []string, workDir string) ([]string, string, string) {
	envVars := applyWorkDirEnv(baseEnv, workDir)

	homeKey := homeEnvKey()
	origHome := strings.TrimSpace(getEnvVar(envVars, homeKey))
	dotnetCLIHome := strings.TrimSpace(getEnvVar(envVars, "DOTNET_CLI_HOME"))
	trimmedWorkDir := strings.TrimSpace(workDir)

	var cliHome string
	var scriptCacheDir string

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

			// Place TMPDIR/TEMP/TMP and XDG_CACHE_HOME inside dedicated subdirectories of cliHome
			// (still confined inside workDir when cliHome is <workDir>/.dotnet_home), strictly
			// disjoint from <workDir>/flow_script_*.csx so dotnet-script never collides with the .csx file.
			dotnetTmpDir := filepath.Join(cliHome, "tmp")
			if err := os.MkdirAll(dotnetTmpDir, 0700); err == nil {
				envVars = setEnvVar(envVars, "TMPDIR", dotnetTmpDir)
				envVars = setEnvVar(envVars, "TEMP", dotnetTmpDir)
				envVars = setEnvVar(envVars, "TMP", dotnetTmpDir)
			}
			xdgCacheDir := filepath.Join(cliHome, "cache")
			if err := os.MkdirAll(xdgCacheDir, 0700); err == nil {
				envVars = setEnvVar(envVars, "XDG_CACHE_HOME", xdgCacheDir)
			}

			explicitScriptCache := strings.TrimSpace(getEnvVar(envVars, "DOTNET_SCRIPT_CACHE_LOCATION"))
			if explicitScriptCache != "" && ensureWritableDir(explicitScriptCache) {
				scriptCacheDir = filepath.Clean(explicitScriptCache)
			} else {
				candCache := filepath.Join(cliHome, "script-cache")
				if ensureWritableDir(candCache) {
					scriptCacheDir = filepath.Clean(candCache)
					envVars = setEnvVar(envVars, "DOTNET_SCRIPT_CACHE_LOCATION", scriptCacheDir)
				}
			}

			nugetPkgs := strings.TrimSpace(getEnvVar(envVars, "NUGET_PACKAGES"))
			if nugetPkgs == "" || !ensureWritableDir(nugetPkgs) {
				nugetFallback := filepath.Join(cliHome, ".nuget", "packages")
				_ = os.MkdirAll(nugetFallback, 0700)
				envVars = setEnvVar(envVars, "NUGET_PACKAGES", nugetFallback)
			}
		}
	} else {
		origUsable := isUsableDotnetHome(origHome)
		switch {
		case dotnetCLIHome != "" && isUsableDotnetHome(dotnetCLIHome):
			cliHome = filepath.Clean(dotnetCLIHome)
			if !origUsable {
				envVars = setEnvVar(envVars, homeKey, cliHome)
			}
		case origUsable:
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
			if !origUsable {
				dotnetTmpDir := filepath.Join(cliHome, "tmp")
				if err := os.MkdirAll(dotnetTmpDir, 0700); err == nil {
					envVars = setEnvVar(envVars, "TMPDIR", dotnetTmpDir)
					envVars = setEnvVar(envVars, "TEMP", dotnetTmpDir)
					envVars = setEnvVar(envVars, "TMP", dotnetTmpDir)
				}
				xdgCacheDir := filepath.Join(cliHome, "cache")
				if err := os.MkdirAll(xdgCacheDir, 0700); err == nil {
					envVars = setEnvVar(envVars, "XDG_CACHE_HOME", xdgCacheDir)
				}
			}

			explicitScriptCache := strings.TrimSpace(getEnvVar(envVars, "DOTNET_SCRIPT_CACHE_LOCATION"))
			if explicitScriptCache != "" && ensureWritableDir(explicitScriptCache) {
				scriptCacheDir = filepath.Clean(explicitScriptCache)
			} else {
				candCache := filepath.Join(cliHome, ".dotnet", "script-cache")
				if ensureWritableDir(candCache) {
					scriptCacheDir = filepath.Clean(candCache)
					envVars = setEnvVar(envVars, "DOTNET_SCRIPT_CACHE_LOCATION", scriptCacheDir)
				}
			}

			nugetPkgs := strings.TrimSpace(getEnvVar(envVars, "NUGET_PACKAGES"))
			if (nugetPkgs != "" && !ensureWritableDir(nugetPkgs)) || (nugetPkgs == "" && !origUsable) {
				nugetFallback := filepath.Join(cliHome, ".nuget", "packages")
				_ = os.MkdirAll(nugetFallback, 0700)
				envVars = setEnvVar(envVars, "NUGET_PACKAGES", nugetFallback)
			}
		}
	}

	envVars = setEnvVarDefault(envVars, "DOTNET_SKIP_FIRST_TIME_EXPERIENCE", "1")
	envVars = setEnvVarDefault(envVars, "DOTNET_NOLOGO", "1")
	envVars = setEnvVarDefault(envVars, "DOTNET_CLI_TELEMETRY_OPTOUT", "1")
	envVars = setEnvVarDefault(envVars, "MSBUILDDISABLENODEREUSE", "1")
	envVars = setEnvVarDefault(envVars, "DOTNET_CLI_DO_NOT_USE_MSBUILD_SERVER", "1")

	return envVars, cliHome, scriptCacheDir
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

func dotnetScriptArgs(scriptCacheDir, tempPath string) []string {
	return dotnetScriptArgsForOS(runtime.GOOS, scriptCacheDir, tempPath)
}

func dotnetScriptArgsForOS(goos, _, tempPath string) []string {
	switch goos {
	case "windows", "linux", "darwin":
		return []string{"--no-cache", tempPath}
	default:
		// Upstream dotnet-script's ScriptEnvironment.GetPlatformIdentifier() only checks
		// "osx" and "linux", misidentifying FreeBSD/OpenBSD/other Unix platforms as "win"
		// (IsWindows == true). That causes FileUtils.GetPathToScriptTempFolder(file.csx, cache)
		// to return the .csx file path itself even when -p / DOTNET_SCRIPT_CACHE_LOCATION is set,
		// failing with DirectoryNotFoundException on '<file>.csx/execution-cache'.
		// Invoking `--no-cache eval '#load "<tempPath>"'` routes through ExecuteCodeCommand
		// while preserving full #r "nuget:...", #load, async/await, and file/line stack traces.
		slashPath := filepath.ToSlash(tempPath)
		escaped := strings.ReplaceAll(slashPath, `"`, `\"`)
		return []string{"--no-cache", "eval", fmt.Sprintf(`#load "%s"`, escaped)}
	}
}

// buildDotnetScriptCommand resolves dotnet-script from PATH or standard tool directories
// (when dotnet is installed on PATH), falling back to `dotnet script ...`.
func buildDotnetScriptCommand(ctx context.Context, origEnv []string, cliHome, scriptCacheDir, tempPath string) *exec.Cmd {
	scriptArgs := dotnetScriptArgs(scriptCacheDir, tempPath)
	if scriptPath, err := exec.LookPath("dotnet-script"); err == nil {
		return exec.CommandContext(ctx, scriptPath, scriptArgs...)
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
				return exec.CommandContext(ctx, cand, scriptArgs...)
			}
		}
		dotnetArgs := append([]string{"script"}, scriptArgs...)
		return exec.CommandContext(ctx, dotnetPath, dotnetArgs...)
	}

	dotnetArgs := append([]string{"script"}, scriptArgs...)
	return exec.CommandContext(ctx, "dotnet", dotnetArgs...)
}
