<div align="center">

<img src="docs/images/wordmark.svg" alt="LabGate" width="75%">

<p>共用一台 GPU 工作站，每个人都有自己的账号。<br>
<em>Self-service SSH accounts for shared GPU workstations</em></p>

[![GitHub Stars][badge-stars]](https://github.com/Xplore-LAB/LabGate/stargazers) [![GitHub Watchers][badge-watchers]](https://github.com/Xplore-LAB/LabGate/watchers) [![GitHub Forks][badge-forks]](https://github.com/Xplore-LAB/LabGate/forks) [![Go 1.26+][badge-go]](go.mod) [![MIT License][badge-license]](LICENSE)

[![GitHub Release][badge-release]](https://github.com/Xplore-LAB/LabGate/releases/tag/v0.1.0-preview.2) [![下载 Linux x64][badge-linux]](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz "下载 Linux x64") [![下载 Windows x64][badge-win]](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip "下载 Windows x64")

[English](README.en.md) | [中文文档](README.md) | [成员注册](#成员注册) | [管理员部署](#管理员部署)

</div>

## ⚡ 项目概述

**LabGate** 让实验室成员通过 SSH 自助注册 Linux 或 Windows 本地账号。管理员在共享算力工作站上部署一次，新成员就能在终端里选用户名、设密码，随后用自己的账号登录。

注册和登录共用现有的 OpenSSH 端口。公共账号 `labjoin` 只打开注册表单，注册完成后自动断开。

<p align="center">
  <a name="本地演示"></a>
  <picture>
    <source media="(prefers-reduced-motion: reduce)" srcset="docs/images/signup.png">
    <img src="docs/images/registration.gif" width="600" alt="注册演示。输入姓名、用户名 nova26 和两次隐藏的密码，最后显示个人 SSH 登录命令。">
  </picture>
  <br>
  <sub>本地演示，未创建真实账号　·　<a href="docs/images/signup.png">静态截图</a>　·　<a href="docs/images/retry.png">密码重试</a></sub>
</p>

<details>
<summary><strong>在自己的电脑上试用注册表单</strong></summary>

下载页面顶部对应平台的预编译包，按[发布页](https://github.com/Xplore-LAB/LabGate/releases/tag/v0.1.0-preview.2)核对 SHA-256 并完整解压。演示无需管理员权限或 SSH 服务。请只输入虚构信息。

- **Linux x64**　在解压目录运行 `./bin/labgate-demo`。
- **Windows x64**　双击 `bin\LabGate-Demo.exe`，演示结束后按回车退出。

[查看演示源码](internal/labgate/demo.go)

</details>

## <a name="成员注册"></a>🔑 成员注册

如果工作站已经部署了 LabGate，**成员无需下载任何文件**。在自己的终端操作，把示例中的 `192.0.2.10` 换成管理员提供的工作站地址。

**1. 打开注册表单**

```sh
ssh labjoin@192.0.2.10
```

首次连接时向管理员核对主机指纹。SSH 提示输入密码时填写**组内口令**。进入表单后填写姓名、用户名，再输入两次**个人密码**。密码输入时不显示字符。

**2. 登录个人账号**

注册成功后，复制终端给出的命令。例如，用户名为 `nova26` 的成员以后这样登录。

```sh
ssh nova26@192.0.2.10
```

输入刚设置的个人密码。登录后可以用 `whoami` 核对身份。

<details>
<summary><strong>用户名、密码和常见连接问题</strong></summary>

| 项目 | 说明 |
| --- | --- |
| 姓名 | 2 至 40 个字符，例如李小明 |
| 用户名 | 2 至 20 位小写英文字母或数字，以字母开头 |
| 个人密码 | 至少 6 个字符，两次输入须一致。主机策略可能更严格 |
| 提示需要交互终端 | 去掉 `-T` 再连接，保留交互终端以隐藏密码输入 |
| 提交后断开 | 注册完成会自动断开。若没看到结果，先尝试用个人账号登录 |
| `Permission denied (publickey)` | 核对入口名、地址和允许访问的网络，请管理员检查密码认证配置 |

更多问题见[成员使用指南](docs/USAGE.md)。

</details>

## <a name="管理员部署"></a>🚀 管理员部署

两个平台都提供免编译包，部署无需安装 Go 或 Git。选择工作站对应的系统。

| 工作站 | 下载 | 部署与回退 |
| --- | --- | --- |
| Ubuntu 24.04 LTS x64 | [Linux · tar.gz](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz) | [Linux 指南](docs/LINUX.md) |
| Windows x64 | [Windows · ZIP](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip) | [Windows 指南](docs/WINDOWS.md) |

> [!IMPORTANT]
> [v0.1.0-preview.2](https://github.com/Xplore-LAB/LabGate/releases/tag/v0.1.0-preview.2) 是未签名的预发布版。完整登录和回退仍需在全新主机验证。请先在隔离虚拟机测试，保留快照和本地管理员控制台。[验证范围](docs/REVIEW.md)

1. **校验并解压**　对照 [SHA256SUMS.txt](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/SHA256SUMS.txt) 核对部署包，完整解压后打开 `START-HERE.txt`。
2. **预览并预装**　填入工作站地址和允许的客户端网段。确认规则再预装，注册入口保持禁用。
3. **验证后开放**　备份并合并 SSH 配置，检查管理员登录和注册权限，再用测试账号走完注册与登录流程。

<details>
<summary><strong>Linux x64 · Ubuntu 24.04 LTS 部署命令</strong></summary>

#### 1. 下载并检查部署包

将 [Linux x64 预编译包](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz) 与 [SHA256SUMS.txt](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/SHA256SUMS.txt) 放到仅管理员可写的新目录。适用于使用本地账号、systemd 和 OpenSSH Server 的 Ubuntu 24.04 x64 主机。无需 Go 或 Git。

```bash
grep '  LabGate-v0\.1\.0-preview\.2-linux-x64\.tar\.gz$' SHA256SUMS.txt | sha256sum -c - &&
tar -xzf LabGate-v0.1.0-preview.2-linux-x64.tar.gz &&
cd LabGate-v0.1.0-preview.2-linux-x64 &&
./bin/labgate version
```

#### 2. 设置地址并预装

把示例替换成工作站 IP 和允许的客户端网段，首次建议只放行测试机的 `/32`。先查看规则。

```bash
server=192.168.33.8
network=192.168.33.20/32
./bin/labgate plan "$server" "$network"
```

核对地址、强制命令和转发限制后，在同一个 Bash 窗口运行预装。入口保持锁定，现有 SSH 配置不变。

```bash
sudo bash deploy/linux/stage.sh "$server" "$network"
```

#### 3. 合并规则，验证后开放

按 [Linux 部署指南](docs/LINUX.md) 备份配置，将 `/etc/labgate/sshd.fragment` 合并到主配置末尾。先验证允许与拒绝的连接、管理员登录和系统服务，再设置组内口令，在隔离网络启用 `labjoin`。用测试账号验证注册及个人登录。

</details>

<details>
<summary><strong>Windows x64 · PowerShell 5.1 部署命令</strong></summary>

#### 1. 下载并检查部署包

下载 [LabGate-v0.1.0-preview.2-windows-x64.zip](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip) 和 [SHA256SUMS.txt](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/SHA256SUMS.txt)。选择带 `windows-x64` 的 ZIP，GitHub 自动生成的 `Source code` 只含源码。**部署无需 Git 或 Go。**

准备一台未加入域的 Windows x64 工作站，系统盘为 C 盘，Windows OpenSSH Server 已启动。按[校验说明](docs/WINDOWS.md)核对 ZIP 的 SHA-256，完整解压到新目录。以管理员身份打开 **64 位 Windows PowerShell 5.1**，进入同时包含 `bin` 和 `deploy` 的目录。

```powershell
.\bin\labgate.exe version
.\deploy\Test-Preview.ps1
```

应看到 `LabGate 0.1.0-preview.2` 和 `Preview policy checks passed.`。如果脚本被阻止或检查失败，请先查看[部署指南](docs/WINDOWS.md)，暂勿预装。

#### 2. 设置地址并预装

将 `$server` 换成工作站的私有 IPv4 地址，`$network` 换成允许注册的客户端网段。首次建议用一台测试电脑的 IP 加 `/32`。先预览规则，这一步不更改系统。

```powershell
$server = '192.168.33.8'
$network = '192.168.33.20/32'
.\deploy\Initialize-LabGate.ps1 -Server $server -Network $network
```

确认地址、`Match User labjoin` 和 `ForceCommand` 规则正确后，在同一窗口运行下方命令，按提示设置至少 20 个字符的组内口令。

```powershell
.\deploy\Initialize-LabGate.ps1 -Server $server -Network $network -Stage
```

预装会创建禁用的注册账号、专用组和手动启动的服务，生成 `C:\ProgramData\LabGate\labgate.conf`。现有 SSH 配置保持不变。

#### 3. 合并规则，验证后开放

先备份实际使用的 `sshd_config`。按[启用与回退步骤](docs/WINDOWS.md)手动合并生成的规则，检查语法、有效权限及管理员登录，再启动服务、重启 SSH 并在隔离环境启用 `labjoin`。**不要用配置片段覆盖整个文件。**

用测试客户端按[成员注册](#成员注册)完成一次注册和个人登录，核实公共入口只能填写表单。验收通过后，再向成员提供真实地址、主机指纹和单独传递的组内口令。

</details>

## <a name="工作原理"></a>🔒 权限与限制

- **公共入口**　`labjoin` 只用于注册。组内口令应至少 20 个字符，Linux 由管理员核对长度。请仅向可信网段开放，成员离组时更换口令。
- **个人账号**　新账号加入 `labmembers`，按主机权限访问文件。管理员还需检查共享目录、SMB 和其他接受本机账号的服务。GPU 分配、任务排队和资源隔离需另行配置。
- **注册限额**　每次注册限时 4 分钟。每个服务实例在连续 60 分钟内最多成功开户 6 次，服务重启后重新计数。姓名由本人填写，组内口令无法保证一人一号。

<details>
<summary><strong>查看注册流程和权限边界</strong></summary>

[终端表单](internal/labgate/form.go)只提交姓名、用户名和密码。成员无法指定用户组或权限级别。

| 平台 | 入口与本机通信 | 账号创建 |
| --- | --- | --- |
| Linux | [专用登录程序](internal/labgate/run_linux.go)检查连接地址，[Unix 套接字](internal/labgate/service_linux.go)核对双方身份 | [开户程序](internal/labgate/accounts_linux.go)先创建过期用户，核对组并设置密码后才启用 |
| Windows | [入口规则](deploy/gate.rules)强制打开表单，[命名管道](internal/labgate/service_windows.go)限制调用方，TLS 1.3 验证[服务身份](internal/labgate/identity.go) | [开户服务](internal/labgate/accounts_windows.go)以 LocalSystem 运行，将禁用账号加入 Users 和 labmembers 后才启用 |

</details>

## <a name="参与开发"></a>🛠️ 参与开发

[程序入口](main.go) · [核心源码与测试](internal/labgate) · [部署脚本](deploy) · [提交问题](https://github.com/Xplore-LAB/LabGate/issues)

欢迎附上版本、复现步骤和脱敏输出。涉及安全问题时，请按[安全说明](SECURITY.md)私下报告。

<details>
<summary><strong>从源码运行、构建和测试（仅开发者需要 Go）</strong></summary>

在 Linux 或 Windows x64 上安装 Git 和 Go 1.26 或更高版本。以下命令仅用于源码开发。

```sh
git clone https://github.com/Xplore-LAB/LabGate.git
cd LabGate
go mod download
go mod verify
go run -tags preview .
```

在 Linux x64 上，克隆仓库后执行下列命令。单元测试使用模拟的账号管理命令。

```bash
go test -tags preview ./...
go test ./...
go vet ./...
go build -trimpath -buildvcs=false -o bin/labgate .
go build -trimpath -buildvcs=false -tags preview -o bin/labgate-demo .
```

在 Windows x64 上运行。测试模拟开户，不创建 Windows 用户。完整测试需要当前用户有权创建和连接临时本机命名管道。

```powershell
go test -tags preview ./...
go test ./...
go vet ./...
go build -trimpath -buildvcs=false -o bin/labgate.exe .
.\deploy\Test-Preview.ps1
```

只需分发表单演示时，使用 `preview` 构建标记。

```powershell
go build -trimpath -buildvcs=false -tags preview -o bin/LabGate-Demo.exe .
```

</details>

[MIT 许可证](LICENSE) · [第三方许可](docs/licenses/README.md) · [English — Linux and Windows account provisioning over SSH](README.en.md)

[badge-stars]: https://img.shields.io/github/stars/Xplore-LAB/LabGate?style=flat-square&color=DAA520
[badge-watchers]: https://img.shields.io/github/watchers/Xplore-LAB/LabGate?style=flat-square
[badge-forks]: https://img.shields.io/github/forks/Xplore-LAB/LabGate?style=flat-square
[badge-go]: https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat-square&logo=go&logoColor=white
[badge-license]: https://img.shields.io/github/license/Xplore-LAB/LabGate?style=flat-square
[badge-release]: https://img.shields.io/github/v/release/Xplore-LAB/LabGate?include_prereleases&style=flat-square&logo=github&logoColor=white&label=release
[badge-linux]: https://img.shields.io/badge/Linux-x64-E95420?style=flat-square&logo=linux&logoColor=white
[badge-win]: https://img.shields.io/badge/Windows-x64-0078D4?style=flat-square&logo=data:image/svg%2Bxml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgZmlsbD0id2hpdGUiPjxwYXRoIGQ9Ik0wIDBoMTEuNHYxMS40SDB6TTEyLjYgMEgyNHYxMS40SDEyLjZ6TTAgMTIuNmgxMS40VjI0SDB6bTEyLjYgMEgyNFYyNEgxMi42eiIvPjwvc3ZnPg%3D%3D
