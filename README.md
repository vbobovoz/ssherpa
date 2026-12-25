<h1 align="center">
  <img src="assets/emblem.png" width="88" alt="">
  <br>
  ssherpa
</h1>

<p align="center">
  <a href="https://github.com/vbobovoz/ssherpa/releases"><img src="https://img.shields.io/github/v/release/vbobovoz/ssherpa?color=f97316" alt="Latest release"></a>
  <a href="https://github.com/vbobovoz/ssherpa/actions/workflows/ci.yml"><img src="https://github.com/vbobovoz/ssherpa/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/vbobovoz/ssherpa?logo=go&amp;logoColor=white" alt="Go version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/vbobovoz/ssherpa?color=14b8a6" alt="License"></a>
</p>

<p align="center">A keyboard-first SSH connection manager for your terminal. Organize hosts, connect instantly, manage SSH keys and transfer files over SFTP. Built with Go and Bubble Tea</p>

![A mountain guide overlooking a trail of lights across the Himalayas](assets/ssherpa.webp)

## Install or update

**macOS & Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/vbobovoz/ssherpa/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/vbobovoz/ssherpa/main/scripts/install.ps1)))
```

Run the same command again to update to the latest release.

### Install a specific version

Replace `v0.2.1` with a published tag.

```sh
# macOS & Linux
curl -fsSL https://raw.githubusercontent.com/vbobovoz/ssherpa/main/scripts/install.sh | sh -s -- v0.2.1
```

```powershell
# Windows PowerShell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/vbobovoz/ssherpa/main/scripts/install.ps1))) -Version v0.2.1
```

## Uninstall

Quit ssherpa, then remove the executable.

```sh
# macOS & Linux
rm "$HOME/.local/bin/ssherpa"
```

```powershell
# Windows PowerShell
Remove-Item -LiteralPath "$env:LOCALAPPDATA\ssherpa\ssherpa.exe"
```

If you added `%LOCALAPPDATA%\ssherpa` to your Windows user Path, remove that entry too.

## Versioning

The PR title determines the next version after merge into `main`.

| Prefix | SemVer bump | From `v0.2.1` |
| --- | --- | --- |
| `fix:`, `perf:` | Patch | `v0.2.2` |
| `feat:` | Minor | `v0.3.0` |
| Any type with `!`, e.g. `feat!:` | Major | `v1.0.0` |

Scopes are optional (`fix(ssh):`). Other prefixes skip publication.

[Releases](https://github.com/vbobovoz/ssherpa/releases) · [MIT License](LICENSE)
