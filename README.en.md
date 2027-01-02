<div align="center">

<img src="docs/images/wordmark.svg" alt="LabGate" width="75%">

<p>One shared GPU workstation. A personal account for every lab member.<br>
<em>Self-service SSH registration for Linux and Windows</em></p>

[![GitHub Stars][badge-stars]](https://github.com/Xplore-LAB/LabGate/stargazers) [![GitHub Watchers][badge-watchers]](https://github.com/Xplore-LAB/LabGate/watchers) [![GitHub Forks][badge-forks]](https://github.com/Xplore-LAB/LabGate/forks) [![Go 1.26+][badge-go]](go.mod) [![MIT License][badge-license]](LICENSE)

[![GitHub Release][badge-release]](https://github.com/Xplore-LAB/LabGate/releases/tag/v0.1.0-preview.2) [![Download Linux x64][badge-linux]](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz "Download Linux x64") [![Download Windows x64][badge-win]](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip "Download Windows x64")

[简体中文](README.md) | [English](README.en.md) | [Register](#registration) | [Deploy](#deployment)

</div>

## ⚡ Overview

New lab members often have to wait for an administrator to create accounts and send temporary passwords. Sharing a login makes it easy to overwrite a colleague’s settings. When every GPU job runs under the same username, it’s hard to tell whom to contact about a busy GPU.

**LabGate** lets researchers create their own local accounts over SSH. An administrator sets it up once on a shared Linux or Windows workstation. Members open the registration form with one SSH command, choose a username and password, then sign in with their own account.

Registration and sign-in share the existing OpenSSH port. The `labjoin` account opens only the form, displays the personal sign-in command and disconnects.

<p align="center">
  <a name="local-demo"></a>
  <picture>
    <source media="(prefers-reduced-motion: reduce)" srcset="docs/images/signup.png">
    <img src="docs/images/registration.gif" width="600" alt="A member enters a name, chooses nova26, confirms a hidden password and sees the personal SSH command.">
  </picture>
  <br>
  <sub>Local demo · <a href="docs/images/signup.png">Still image</a> · <a href="docs/images/retry.png">Password retry</a></sub>
</p>

<details>
<summary><strong>Try the form on your own computer</strong></summary>

Download the package for your platform above, check the SHA-256 digest on the [release page](https://github.com/Xplore-LAB/LabGate/releases/tag/v0.1.0-preview.2) and extract the archive. The demo needs no administrator privileges or SSH server.

- **Linux x64** — Run `./bin/labgate-demo` from the extracted directory.
- **Windows x64** — Double-click `bin\LabGate-Demo.exe` and press Enter to exit.

[View demo source](internal/labgate/demo.go)

</details>

## 🎯 Use cases

| Scenario | How LabGate helps |
| --- | --- |
| Onboarding new lab members | An administrator shares the registration address and enrollment password once. Each member creates an account and sets a personal password. |
| Sharing a research GPU server | Members start training jobs under their own accounts. Colleagues can check the process owner to see whom to contact about GPU time. |
| Teaching a lab course | Students register during their first session and keep code and assignments in their own home directories. |
| Sharing a workstation on a small AI team | Developers manage their own experiments, shell settings and virtual environments without overwriting one another’s configuration. |

## <a name="registration"></a>🔑 Registration

If your lab already runs LabGate, **you don't need to download anything**. Open a terminal and replace `192.0.2.10` with the workstation address from your administrator.

**1. Open the registration form**

```sh
ssh labjoin@192.0.2.10
```

Verify the host fingerprint with your administrator on first connection. Enter the **shared enrollment password** at the SSH prompt. In the form, enter your name and username, then type your **personal password** twice. Both entries are hidden.

**2. Sign in to your account**

Copy the command the form displays. For example, a member who chose `nova26` signs in with the following command.

```sh
ssh nova26@192.0.2.10
```

Enter your personal password. Run `whoami` to check your identity.

<details>
<summary><strong>Usernames, passwords and connection issues</strong></summary>

| Field or symptom | What to do |
| --- | --- |
| Name | Enter 2–40 characters. |
| Username | Use 2–20 lowercase ASCII letters or digits, starting with a letter. |
| Personal password | Enter at least 6 characters twice. The host may require more. |
| Interactive terminal required | Omit `-T` so the form can hide password input. |
| Disconnected after submission | The session closes after registration. If you missed the result, try signing in before registering again. |
| `Permission denied (publickey)` | Check the account, address and permitted network. Ask the administrator to verify password authentication. |

[Member guide in Chinese](docs/USAGE.md)

</details>

## <a name="deployment"></a>🚀 Deployment

Download the prebuilt package for your workstation. No Go or Git installation is required.

| Workstation | Download | Setup guide |
| --- | --- | --- |
| Ubuntu 24.04 LTS x64 | [Linux · tar.gz](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz) | [Linux guide](docs/LINUX.en.md) |
| Windows x64 | [Windows · ZIP](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip) | [Windows guide](docs/WINDOWS.en.md) |

1. **Verify and extract.** Check the archive against [SHA256SUMS.txt](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/SHA256SUMS.txt), extract it and open `START-HERE.txt`.
2. **Preview and stage.** Set the server address and trusted client subnet. Review the rules before staging. Registration stays disabled.
3. **Validate and activate.** Back up and merge SSH rules, confirm administrator access and gate restrictions, then test registration and personal sign-in.

<details>
<summary><strong>Linux x64 · Ubuntu 24.04 LTS · Bash commands</strong></summary>

#### 1. Download and check the package

Save the [Linux x64 archive](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz) and [SHA256SUMS.txt](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/SHA256SUMS.txt) in a new directory writable only by the administrator. Use a local-account Ubuntu 24.04 x64 host with systemd and OpenSSH Server.

```bash
grep '  LabGate-v0\.1\.0-preview\.2-linux-x64\.tar\.gz$' SHA256SUMS.txt | sha256sum -c - &&
tar -xzf LabGate-v0.1.0-preview.2-linux-x64.tar.gz &&
cd LabGate-v0.1.0-preview.2-linux-x64 &&
./bin/labgate version
```

#### 2. Set the addresses and stage the service

Replace the server and client addresses. Start with a single trusted client using a `/32`. Preview the rules first.

```bash
server=192.168.33.8
network=192.168.33.20/32
./bin/labgate plan "$server" "$network"
```

Review the addresses, forced command and forwarding restrictions. Stage in the same Bash session.

```bash
sudo bash deploy/linux/stage.sh "$server" "$network"
```

#### 3. Merge the rules and verify access

Follow the [Linux guide](docs/LINUX.en.md) to back up `sshd_config` and append `/etc/labgate/sshd.fragment`. Verify the SSH rules, service and administrator access. Set the enrollment password, enable `labjoin` and test registration and sign-in.

</details>

<details>
<summary><strong>Windows x64 · PowerShell 5.1 commands</strong></summary>

#### 1. Download and check the package

Download [LabGate-v0.1.0-preview.2-windows-x64.zip](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip) and [SHA256SUMS.txt](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/SHA256SUMS.txt).

Use a standalone Windows x64 workstation with a C: system drive, no domain membership and a running Windows OpenSSH Server. [Verify the ZIP checksum](docs/WINDOWS.en.md) and extract the entire archive into a fresh directory. Open **64-bit Windows PowerShell 5.1** as administrator in the directory containing `bin` and `deploy`.

```powershell
.\bin\labgate.exe version
.\deploy\Test-Preview.ps1
```

Look for `LabGate 0.1.0-preview.2` and `Preview policy checks passed.`.

#### 2. Set the addresses and stage the service

Replace `$server` with the workstation's private IPv4 address and `$network` with the trusted client subnet. Start with a single test client using its address followed by `/32`.

```powershell
$server = '192.168.33.8'
$network = '192.168.33.20/32'
.\deploy\Initialize-LabGate.ps1 -Server $server -Network $network
```

Verify the addresses, `Match User labjoin` and `ForceCommand`. Then run the next command in the same window. Enter a separate enrollment password of at least 20 characters when prompted.

```powershell
.\deploy\Initialize-LabGate.ps1 -Server $server -Network $network -Stage
```

#### 3. Merge the rules and verify access

Back up `sshd_config` and merge `C:\ProgramData\LabGate\labgate.conf` using the [Windows guide](docs/WINDOWS.en.md). Check the rules and administrator access, start the service, restart SSH and enable `labjoin`. Then [register and sign in](#registration) from the test client.

</details>

## <a name="contributing"></a>🛠️ Contributing

[Entry point](main.go) · [Source and tests](internal/labgate) · [Deployment scripts](deploy) · [Report an issue](https://github.com/Xplore-LAB/LabGate/issues)

Include the version and steps to reproduce the issue.

<details>
<summary><strong>Run, build and test from source (Go required for development only)</strong></summary>

For development on Linux or Windows x64, install Git and Go 1.26 or later.

```sh
git clone https://github.com/Xplore-LAB/LabGate.git
cd LabGate
go mod download
go mod verify
go run -tags preview .
```

On Linux x64, run these commands after cloning.

```bash
go test -tags preview ./...
go test ./...
go vet ./...
go build -trimpath -buildvcs=false -o bin/labgate .
go build -trimpath -buildvcs=false -tags preview -o bin/labgate-demo .
```

Run these checks on Windows x64. The full suite requires permission to create and connect to temporary local named pipes.

```powershell
go test -tags preview ./...
go test ./...
go vet ./...
go build -trimpath -buildvcs=false -o bin/labgate.exe .
.\deploy\Test-Preview.ps1
```

Use the `preview` build tag to distribute the form on its own.

```powershell
go build -trimpath -buildvcs=false -tags preview -o bin/LabGate-Demo.exe .
```

</details>

[MIT License](LICENSE) · [Security](SECURITY.md) · [Third-party notices](docs/licenses/README.md) · [简体中文](README.md)

[badge-stars]: https://img.shields.io/github/stars/Xplore-LAB/LabGate?style=flat-square&color=DAA520
[badge-watchers]: https://img.shields.io/github/watchers/Xplore-LAB/LabGate?style=flat-square
[badge-forks]: https://img.shields.io/github/forks/Xplore-LAB/LabGate?style=flat-square
[badge-go]: https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat-square&logo=go&logoColor=white
[badge-license]: https://img.shields.io/github/license/Xplore-LAB/LabGate?style=flat-square
[badge-release]: https://img.shields.io/github/v/release/Xplore-LAB/LabGate?include_prereleases&style=flat-square&logo=github&logoColor=white&label=release
[badge-linux]: https://img.shields.io/badge/Linux-x64-E95420?style=flat-square&logo=linux&logoColor=white
[badge-win]: https://img.shields.io/badge/Windows-x64-0078D4?style=flat-square&logo=data:image/svg%2Bxml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgZmlsbD0id2hpdGUiPjxwYXRoIGQ9Ik0wIDBoMTEuNHYxMS40SDB6TTEyLjYgMEgyNHYxMS40SDEyLjZ6TTAgMTIuNmgxMS40VjI0SDB6bTEyLjYgMEgyNFYyNEgxMi42eiIvPjwvc3ZnPg%3D%3D
