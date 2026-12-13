# WinGet Packaging (`ETLMadness.GoFlow`)

Running [`../scripts/Build-Windows.ps1`](../scripts/Build-Windows.ps1) (on Windows) or [`../scripts/build-windows.sh`](../scripts/build-windows.sh) (on Linux/macOS/FreeBSD) automatically builds Windows artifacts and generates a complete multi-file **WinGet 1.6.0** manifest directory under:

```text
packaging/dist/winget/e/ETLMadness/GoFlow/<version>/
├── ETLMadness.GoFlow.yaml
├── ETLMadness.GoFlow.installer.yaml
└── ETLMadness.GoFlow.locale.en-US.yaml
```

*(Notice the path `manifests/e/ETLMadness/GoFlow/<version>/` matches the exact directory hierarchy required by [`microsoft/winget-pkgs`](https://github.com/microsoft/winget-pkgs).)*

---

## Supported Installers in the Manifest

1. **Portable `.zip` (`InstallerType: zip` + `NestedInstallerType: portable`)**
   - Always built with zero external dependencies (supports both user and machine WinGet scopes automatically).
   - Extracts into `%LOCALAPPDATA%\Microsoft\WinGet\Packages\ETLMadness.GoFlow_...` (or `%ProgramFiles%\WinGet\Packages\...` with `--scope machine`) and exposes `flow`, `crypto_tool`, and `db_importer` via WinGet `Links` (at the end of `PATH`).

2. **Machine-scope Windows Installer `.msi` (`Scope: machine`, `InstallerType: wix`)**
   - Built as `go-flow-<version>-windows-<arch>.msi` with WiX Toolset.
   - Installs under `C:\Program Files\ETL Madness\Flow\` and appends its `bin\` directory to the end of the machine `PATH`. Installation requires Administrator privileges.

3. **Current-user Windows Installer `.msi` (`Scope: user`, `InstallerType: wix`)**
   - Built as `go-flow-<version>-windows-<arch>-user.msi` with a separate product and upgrade identity.
   - Installs under `%LOCALAPPDATA%\Programs\ETL Madness\Flow\` and appends its `bin\` directory to the end of the current user's `PATH`. It does not require Administrator privileges.

---

## Validating & Testing Locally on Windows

```powershell
# 1. Build Windows .zip, both .msi scopes (if WiX installed), and WinGet manifests
.\packaging\scripts\Build-Windows.ps1 -Format all -Arch amd64

# 2. Validate WinGet manifest schema & rules
winget validate --manifest .\packaging\dist\winget\e\ETLMadness\GoFlow\1.2.2\

# 3. Enable local manifest installs (one-time admin setting) & test install
winget settings --enable LocalManifestFiles
winget install --manifest .\packaging\dist\winget\e\ETLMadness\GoFlow\1.2.2\

# Inspect machine/user MSI metadata and scope-specific PATH behavior
.\packaging\scripts\WindowsMsi.Tests.ps1 `
  -MachineMsi .\packaging\dist\go-flow-1.2.2-windows-amd64.msi `
  -UserMsi .\packaging\dist\go-flow-1.2.2-windows-amd64-user.msi
```

---

## Prerequisites to Build `.msi`

If WiX is not yet installed on Windows, install WiX v5/v6 via the .NET SDK in one command:

```powershell
dotnet tool install --global wix
```

Or via Chocolatey:

```powershell
choco install wixtoolset -y
```

The `wixl` backend is not supported because it cannot compile the MSI environment and registry entries required by these installers. On non-Windows hosts, MSI builds require an environment with the WiX `wix` CLI; ZIP builds do not require WiX.
