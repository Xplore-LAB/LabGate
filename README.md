![LabGate · 从注册入口 labjoin 到个人账号 nova26](docs/images/labgate.svg)

<p align="center">
  <a href="README.en.md"><strong>English</strong></a> ·
  <a href="#成员注册">成员注册</a> ·
  <a href="#本地演示">本地演示</a> ·
  <a href="#管理员部署">管理员部署</a> ·
  <a href="SECURITY.md">安全说明</a>
</p>

<p align="center">
  <strong><a href="https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz">下载 Linux x64 免编译部署包</a></strong> ·
  <strong><a href="https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip">下载 Windows x64 免编译部署包</a></strong> ·
  <a href="https://github.com/Xplore-LAB/LabGate/releases/tag/v0.1.0-preview.2">预发布版 v0.1.0-preview.2</a>
</p>

# 通过 SSH 自助注册 Linux 和 Windows 本地账号

**实验室共用一台 GPU 工作站，每个人用自己的账号。** LabGate 在现有的 OpenSSH 端口提供注册入口 `labjoin`。这个账号只打开注册表单，注册成功后显示个人登录命令并断开连接。

新成员在自己的 SSH 客户端里选择用户名并设置密码。管理员无需逐个创建账号，也无需分发初始密码。

<p align="center">
  <a href="docs/REVIEW.md" title="开发预览版与验证范围"><img src="docs/images/badges/preview.svg" width="87" height="26" alt="Preview"></a>
  <a href="docs/LINUX.md" title="Ubuntu 24.04 LTS"><img src="docs/images/badges/linux.svg" width="94" height="26" alt="Linux x64"></a>
  <a href="docs/WINDOWS.md" title="Windows x64 部署指南"><img src="docs/images/badges/windows.svg" width="107" height="26" alt="Windows x64"></a>
  <a href="go.mod" title="Go 1.26+ 模块依赖"><img src="docs/images/badges/go.svg" width="78" height="26" alt="Go 1.26+"></a>
  <a href="LICENSE" title="MIT 许可证"><img src="docs/images/badges/mit.svg" width="61" height="26" alt="MIT"></a>
</p>

<p align="center">
  <picture>
    <source media="(prefers-reduced-motion: reduce)" srcset="docs/images/signup.png">
    <img src="docs/images/registration.gif" width="632" alt="LabGate 本地演示。输入虚构姓名和用户名 nova26，两次输入的密码均隐藏。最后显示示例命令 ssh nova26@192.0.2.10，未创建真实账号。">
  </picture>
  <br>
  <sub>本地演示，使用虚构信息 · <a href="docs/images/signup.png">静态截图</a> · <a href="docs/images/retry.png">密码重试</a> · <a href="internal/labgate/demo.go">演示源码</a></sub>
</p>

## <picture><img src="docs/images/icons/register.svg" width="34" height="26" align="absmiddle" alt=""></picture>成员注册

如果工作站已启用 LabGate，直接在 Windows、macOS 或 Linux 终端操作，无需下载源码。请把 `192.0.2.10` 换成工作站地址，首次连接时向管理员核对 SSH 主机指纹。

**1. 用组内口令进入注册表单**

```sh
ssh labjoin@192.0.2.10
```

SSH 提示输入密码时，填写管理员提供的**组内口令**。进入表单后，填写姓名和用户名，再输入两次**个人密码**。个人密码至少 6 个字符，输入时隐藏。请保留交互终端，命令中不要加 `-T`。

**2. 用个人账号登录**

看到「注册成功」后，回到本机终端，执行表单给出的命令。如果用户名是 `nova26`，以后只需运行这条命令。

```sh
ssh nova26@192.0.2.10
```

输入刚设置的个人密码。登录后可运行 `whoami` 核对身份。

<details>
<summary><strong>用户名和密码有什么要求？连接中断怎么办？</strong></summary>

| 情况 | 说明 |
| --- | --- |
| 填写姓名 | 2 至 40 个字符，例如李小明 |
| 选择用户名 | 2 至 20 位小写英文字母或数字，以字母开头 |
| 设置个人密码 | 至少 6 个字符，两次输入须一致。主机密码策略可能更严格 |
| 提交后断开 | 注册成功会自动断开。若没看到结果，先用个人账号试登录，避免重复注册 |
| `Permission denied (publickey)` | 核对入口名、工作站地址和允许访问的网络，请管理员检查该账号的密码认证配置 |

更多问题见[使用指南与故障排查](docs/USAGE.md)。

</details>

## <picture><img src="docs/images/icons/demo.svg" width="34" height="26" align="absmiddle" alt=""></picture>本地演示

**Linux x64** · [下载 Linux 部署包](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz)，完整解压后进入目录，运行 `./bin/labgate-demo`。无需 sudo。请使用虚构信息，演示不会创建账号。

**Windows x64** · [下载 Windows x64 部署包](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip)，完整解压后双击 `bin\LabGate-Demo.exe`。演示无需管理员权限、Go 或 SSH 服务。请只输入虚构信息，演示不会创建账号。按回车退出。

## <picture><img src="docs/images/icons/deploy.svg" width="34" height="26" align="absmiddle" alt=""></picture>管理员部署

> [!IMPORTANT]
> **v0.1.0-preview.2 为未签名的预发布版。** Linux 已在隔离文件系统验证开户。两端仍需在全新主机上验证完整登录与回退。请先在隔离虚拟机中测试，保留快照和本地管理员控制台。[验证范围](docs/REVIEW.md)

### Linux x64 · Ubuntu 24.04 LTS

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

### Windows x64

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

### 开放注册前

- **访问范围。** 组内口令应至少 20 个字符，Linux 由管理员核对长度，可重复使用。姓名由成员自填，无法保证一人一号。仅向可信网段开放，成员离组时轮换口令。
- **权限检查。** 验证 `labjoin` 只能打开表单，个人账号能正常登录。SSH 规则只约束 SSH 会话。请另行核查 SMB、共享目录和其他接受本地账号的服务。
- **注册限额。** 每次注册限时 4 分钟，每个服务实例在任意连续 60 分钟内最多成功创建 6 个账号。重启服务会清空计数。

## <picture><img src="docs/images/icons/architecture.svg" width="34" height="26" align="absmiddle" alt=""></picture>工作原理

LabGate 负责实验室算力共享中的账号注册。课题组成员以各自的系统账号运行程序，文件访问由主机权限控制。GPU 分配、作业排队和资源隔离需另行配置。

| 组件 | 权限与职责 |
| --- | --- |
| [Linux 入口](internal/labgate/run_linux.go) | OpenSSH 强制进入表单，专用登录程序再次检查来源和目标地址。 |
| [Linux 服务](internal/labgate/service_linux.go) | 双方通过 Unix 套接字核对对端身份。[开户程序](internal/labgate/accounts_linux.go)先创建过期用户，核对用户组并设置密码后再启用。 |
| [Windows 入口](deploy/gate.rules) | `labjoin` 是普通账号。`ForceCommand` 只允许启动注册表单，入口规则禁用 SFTP 和端口转发。 |
| [终端表单](internal/labgate/form.go) | 只提交姓名、用户名和密码。成员无法指定用户组或权限级别。 |
| [Windows 通信](internal/labgate/service_windows.go) | 命名管道限制请求方，表单通过 TLS 1.3 验证[服务实例身份](internal/labgate/identity.go)。 |
| [Windows 开户](internal/labgate/accounts_windows.go) | `LabGateEnroll` 以 `LocalSystem` 运行。新账号加入本地 Users 组和 `labmembers` 后才启用。 |

## <picture><img src="docs/images/icons/contribute.svg" width="34" height="26" align="absmiddle" alt=""></picture>参与开发

[程序入口](main.go) · [核心源码与测试](internal/labgate) · [部署脚本](deploy)

欢迎通过 [Issues](https://github.com/Xplore-LAB/LabGate/issues) 提交可复现的问题。请附上相关版本、复现步骤与脱敏输出。涉及安全问题时，请按[安全说明](SECURITY.md)私下报告。

<details>
<summary><strong>从源码运行、构建和测试（仅开发者需要 Go）</strong></summary>

在 Linux 或 Windows x64 上安装 Git 和 Go 1.26 或更高版本。以下命令仅用于源码开发。

```powershell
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
