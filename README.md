<div align="center">

<img src="docs/images/wordmark.svg" alt="LabGate" width="75%">

<p><strong>共享算力，独立账号</strong><br>
<em>Self-service SSH accounts for shared GPU servers</em></p>

[![GitHub Stars][badge-stars]](https://github.com/Xplore-LAB/LabGate/stargazers) [![GitHub Watchers][badge-watchers]](https://github.com/Xplore-LAB/LabGate/watchers) [![GitHub Forks][badge-forks]](https://github.com/Xplore-LAB/LabGate/forks) [![Go 1.26+][badge-go]](go.mod) [![MIT License][badge-license]](LICENSE)

[![GitHub Release][badge-release]](https://github.com/Xplore-LAB/LabGate/releases/tag/v0.1.0-preview.2) [![下载 Linux x64][badge-linux]](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz "下载 Linux x64") [![下载 Windows x64][badge-win]](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip "下载 Windows x64")

[English](README.en.md) | [中文文档](README.md) | [成员注册](#成员注册) | [管理员部署](#管理员部署)

</div>

## ⚡ 项目概述

新同学入组，常常要等管理员创建账号、分发初始密码。多人共用一个账号，又容易覆盖彼此的配置。GPU 跑满时，进程列表里全是同一个用户名，想协调使用时间也不知道该联系谁。

**LabGate** 是面向实验室和课题组的 SSH 自助注册工具。管理员在 Linux 或 Windows 工作站上部署一次，成员就能用一条 SSH 命令打开注册表单，自行设置用户名和密码，以后用个人账号登录。

注册和登录共用现有的 OpenSSH 端口。公共入口 `labjoin` 只用于注册，完成后会显示个人登录命令并自动断开。

<p align="center">
  <a name="本地演示"></a>
  <picture>
    <source media="(prefers-reduced-motion: reduce)" srcset="docs/images/signup.png">
    <img src="docs/images/registration.gif" width="600" alt="注册演示。输入姓名、用户名 nova26 和两次隐藏的密码，最后显示个人 SSH 登录命令。">
  </picture>
  <br>
  <sub>本地演示　·　<a href="docs/images/signup.png">静态截图</a>　·　<a href="docs/images/retry.png">密码重试</a></sub>
</p>

<details>
<summary><strong>在自己的电脑上试用注册表单</strong></summary>

下载页面顶部对应平台的预编译包，按[发布页](https://github.com/Xplore-LAB/LabGate/releases/tag/v0.1.0-preview.2)核对 SHA-256 并完整解压。演示无需管理员权限或 SSH 服务。

- **Linux x64**　在解压目录运行 `./bin/labgate-demo`。
- **Windows x64**　双击 `bin\LabGate-Demo.exe`，演示结束后按回车退出。

[查看演示源码](internal/labgate/demo.go)

</details>

## 🎯 使用场景

| 场景 | 使用方式 |
| --- | --- |
| 高校实验室迎新 | 管理员提供注册地址和组内口令，新成员各自开户，省去逐个建号和分发密码的工作。 |
| 课题组共用 GPU 服务器 | 成员用个人账号启动训练。查看进程所属的用户名，就能知道该找谁协调 GPU 使用时间。 |
| 教学实验室开课 | 学生在第一次上机时自行注册，把代码和作业保存在各自的个人目录里。 |
| 小型 AI 团队共用工作站 | 开发者分别管理自己的实验代码、终端配置和虚拟环境，减少相互干扰。 |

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

按工作站系统下载预编译包，无需安装 Go 或 Git。

| 工作站 | 下载 | 部署指南 |
| --- | --- | --- |
| Ubuntu 24.04 LTS x64 | [Linux · tar.gz](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz) | [Linux 指南](docs/LINUX.md) |
| Windows x64 | [Windows · ZIP](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip) | [Windows 指南](docs/WINDOWS.md) |

1. **校验并解压**　对照 [SHA256SUMS.txt](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/SHA256SUMS.txt) 核对部署包，完整解压后打开 `START-HERE.txt`。
2. **预览并预装**　填入工作站地址和允许的客户端网段。确认规则再预装，注册入口保持禁用。
3. **验证后开放**　备份并合并 SSH 配置，检查管理员登录和注册权限，再用测试账号走完注册与登录流程。

<details>
<summary><strong>Linux x64 · Ubuntu 24.04 LTS 部署命令</strong></summary>

#### 1. 下载并检查部署包

将 [Linux x64 预编译包](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz) 与 [SHA256SUMS.txt](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/SHA256SUMS.txt) 放到仅管理员可写的新目录。适用于使用本地账号、systemd 和 OpenSSH Server 的 Ubuntu 24.04 x64 主机。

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

核对地址、强制命令和转发限制后，在同一个 Bash 窗口运行预装。

```bash
sudo bash deploy/linux/stage.sh "$server" "$network"
```

#### 3. 合并规则，验证后开放

按 [Linux 指南](docs/LINUX.md) 备份 `sshd_config`，将 `/etc/labgate/sshd.fragment` 的内容合并到文件末尾。检查 SSH 规则、服务和管理员登录，设置组内口令并启用 `labjoin`，再测试注册与登录。

</details>

<details>
<summary><strong>Windows x64 · PowerShell 5.1 部署命令</strong></summary>

#### 1. 下载并检查部署包

下载 [LabGate-v0.1.0-preview.2-windows-x64.zip](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip) 和 [SHA256SUMS.txt](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/SHA256SUMS.txt)。

准备一台未加入域的 Windows x64 工作站，系统盘为 C 盘，Windows OpenSSH Server 已启动。按[校验说明](docs/WINDOWS.md)核对 ZIP 的 SHA-256，完整解压到新目录。以管理员身份打开 **64 位 Windows PowerShell 5.1**，进入同时包含 `bin` 和 `deploy` 的目录。

```powershell
.\bin\labgate.exe version
.\deploy\Test-Preview.ps1
```

应看到 `LabGate 0.1.0-preview.2` 和 `Preview policy checks passed.`。

#### 2. 设置地址并预装

将 `$server` 换成工作站的私有 IPv4 地址，`$network` 换成允许注册的客户端网段。首次建议用一台测试电脑的 IP 加 `/32`。先预览规则。

```powershell
$server = '192.168.33.8'
$network = '192.168.33.20/32'
.\deploy\Initialize-LabGate.ps1 -Server $server -Network $network
```

确认地址、`Match User labjoin` 和 `ForceCommand` 规则正确后，在同一窗口运行下方命令，按提示设置至少 20 个字符的组内口令。

```powershell
.\deploy\Initialize-LabGate.ps1 -Server $server -Network $network -Stage
```

#### 3. 合并规则，验证后开放

按 [Windows 指南](docs/WINDOWS.md) 备份 `sshd_config`，合并 `C:\ProgramData\LabGate\labgate.conf` 中的规则。检查配置和管理员登录，启动服务、重启 SSH 并启用 `labjoin`，再用测试客户端完成[注册与登录](#成员注册)。

</details>

## <a name="参与开发"></a>🛠️ 参与开发

[程序入口](main.go) · [核心源码与测试](internal/labgate) · [部署脚本](deploy) · [提交问题](https://github.com/Xplore-LAB/LabGate/issues)

提交问题时请附上版本和复现步骤。

<details>
<summary><strong>从源码运行、构建和测试（仅开发者需要 Go）</strong></summary>

在 Linux 或 Windows x64 上安装 Git 和 Go 1.26 或更高版本。

```sh
git clone https://github.com/Xplore-LAB/LabGate.git
cd LabGate
go mod download
go mod verify
go run -tags preview .
```

在 Linux x64 上，克隆仓库后执行下列命令。

```bash
go test -tags preview ./...
go test ./...
go vet ./...
go build -trimpath -buildvcs=false -o bin/labgate .
go build -trimpath -buildvcs=false -tags preview -o bin/labgate-demo .
```

在 Windows x64 上运行。完整测试需要当前用户有权创建和连接临时本机命名管道。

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

[MIT 许可证](LICENSE) · [安全说明](SECURITY.md) · [第三方许可](docs/licenses/README.md) · [English — Linux and Windows account provisioning over SSH](README.en.md)

[badge-stars]: https://img.shields.io/github/stars/Xplore-LAB/LabGate?style=flat-square&color=DAA520
[badge-watchers]: https://img.shields.io/github/watchers/Xplore-LAB/LabGate?style=flat-square
[badge-forks]: https://img.shields.io/github/forks/Xplore-LAB/LabGate?style=flat-square
[badge-go]: https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat-square&logo=go&logoColor=white
[badge-license]: https://img.shields.io/github/license/Xplore-LAB/LabGate?style=flat-square
[badge-release]: https://img.shields.io/github/v/release/Xplore-LAB/LabGate?include_prereleases&style=flat-square&logo=github&logoColor=white&label=release
[badge-linux]: https://img.shields.io/badge/Linux-x64-E95420?style=flat-square&logo=linux&logoColor=white
[badge-win]: https://img.shields.io/badge/Windows-x64-0078D4?style=flat-square&logo=data:image/svg%2Bxml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgZmlsbD0id2hpdGUiPjxwYXRoIGQ9Ik0wIDBoMTEuNHYxMS40SDB6TTEyLjYgMEgyNHYxMS40SDEyLjZ6TTAgMTIuNmgxMS40VjI0SDB6bTEyLjYgMEgyNFYyNEgxMi42eiIvPjwvc3ZnPg%3D%3D
