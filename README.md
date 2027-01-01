![LabGate · 从注册入口 labjoin 到个人账号 nova26](docs/images/labgate.svg)

<p align="center">
  <a href="README.en.md"><strong>English</strong></a> ·
  <a href="#成员注册">成员注册</a> ·
  <a href="#本地演示">本地演示</a> ·
  <a href="#管理员部署">管理员部署</a> ·
  <a href="SECURITY.md">安全说明</a>
</p>

# 通过 SSH 自助注册 Windows 本地账号

**实验室共用一台 GPU 工作站，每个人用自己的账号。** LabGate 在现有的 Windows OpenSSH 端口提供注册入口 `labjoin`。这个账号只打开注册表单，注册成功后显示个人登录命令并断开连接。

新成员在自己的 SSH 客户端里选择用户名并设置密码。管理员无需逐个创建账号，也无需分发初始密码。

<p align="center">
  <a href="docs/REVIEW.md" title="开发预览版与验证范围"><img src="docs/images/badges/preview.svg" width="87" height="26" alt="Preview"></a>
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
  <sub>本地演示，使用虚构信息 · <a href="docs/images/signup.png">静态截图</a> · <a href="docs/images/retry.png">密码重试</a> · <a href="internal/labgate/demo_windows.go">演示源码</a></sub>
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
| 设置个人密码 | 至少 6 个字符，两次输入须一致。Windows 本机策略可能更严格 |
| 提交后断开 | 注册成功会自动断开。若没看到结果，先用个人账号试登录，避免重复注册 |
| `Permission denied (publickey)` | 核对入口名、工作站地址和允许访问的网络，请管理员检查该账号的密码认证配置 |

更多问题见[使用指南与故障排查](docs/USAGE.md)。

</details>

## <picture><img src="docs/images/icons/demo.svg" width="34" height="26" align="absmiddle" alt=""></picture>本地演示

在装有 Git 和 **Go 1.26 或更高版本**的 Windows x64 电脑上打开 PowerShell。演示无需管理员权限或 SSH 服务。

```powershell
git clone https://github.com/Xplore-LAB/LabGate.git
cd LabGate
go run -tags preview .
```

也可[下载源码 ZIP](https://github.com/Xplore-LAB/LabGate/archive/refs/heads/main.zip)，解压后在含 `go.mod` 的目录运行最后一行。首次编译可能需要下载依赖。

用虚构信息填表。故意输错一次确认密码，表单会保留姓名和用户名，只让你重填密码。看到「模拟完成，未创建任何账号」后按回车退出。`preview` 构建不包含注册服务或 Windows 账号管理代码。

## <picture><img src="docs/images/icons/deploy.svg" width="34" height="26" align="absmiddle" alt=""></picture>管理员部署

> [!IMPORTANT]
> **开发预览版 `0.1.0-dev`。** 定制版已在现有工作站完成真实注册和个人登录测试。通用安装与回退流程尚未在全新 Windows 环境中完整验证。请先在隔离虚拟机中演练，保留快照和本地管理员控制台。[查看验证范围](docs/REVIEW.md)

- **主机**　未加入域的 Windows x64 工作站，系统盘为 C 盘，使用本地账号。
- **软件**　Windows OpenSSH Server 已启动，使用 64 位 Windows PowerShell 5.1 预装。
- **网络**　一个私有 IPv4 地址和一个可信的客户端内网网段（`/16` 至 `/32`）。

### 编译并预览 SSH 规则

在源码根目录运行以下命令。地址和网段仅供示例。预览不会创建账号、安装服务或重启 SSH。

```powershell
go mod download
go mod verify
go build -trimpath -buildvcs=false -o bin/labgate.exe .
.\bin\labgate.exe version
.\deploy\Initialize-LabGate.ps1 -Server 192.168.33.8 -Network 192.168.33.0/24
```

确认输出包含 `Match User labjoin` 和指向 `labgate.exe signup` 的 `ForceCommand` 规则。随后按[部署与回退指南](docs/WINDOWS.md)预装。入口账号此时仍处于禁用状态。手动合并规则并确认管理员仍可登录后，再在隔离环境中启用和验收。

### 开放注册前

- **访问范围。** 组内口令至少 20 个字符，可重复使用。姓名由成员自填，无法保证一人一号。仅向可信网段开放，成员离组时轮换口令。
- **权限检查。** 验证 `labjoin` 只能打开表单，个人账号能正常登录。SSH 规则只约束 SSH 会话。请另行核查 SMB、共享目录和其他接受本地账号的服务。
- **注册限额。** 每次注册限时 4 分钟，每个服务实例在任意连续 60 分钟内最多成功创建 6 个账号。重启服务会清空计数。

## <picture><img src="docs/images/icons/architecture.svg" width="34" height="26" align="absmiddle" alt=""></picture>工作原理

LabGate 负责实验室算力共享中的账号注册。课题组成员以各自的 Windows 身份运行程序，文件访问由 Windows 权限控制。GPU 分配、作业排队和资源隔离需另行配置。

| 组件 | 权限与职责 |
| --- | --- |
| [入口规则](deploy/gate.rules) | `labjoin` 是普通账号。`ForceCommand` 只允许启动注册表单，入口规则禁用 SFTP 和端口转发。 |
| [终端表单](internal/labgate/form_windows.go) | 只提交姓名、用户名和密码。成员无法指定用户组或权限级别。 |
| [本机通信](internal/labgate/service_windows.go) | 命名管道限制请求方，表单通过 TLS 1.3 验证[服务实例身份](internal/labgate/identity.go)。 |
| [账号创建](internal/labgate/accounts_windows.go) | `LabGateEnroll` 以 `LocalSystem` 运行。新账号加入本地 Users 组和 `labmembers` 后才启用。 |

## <picture><img src="docs/images/icons/contribute.svg" width="34" height="26" align="absmiddle" alt=""></picture>参与开发

[程序入口](main.go) · [核心源码与测试](internal/labgate) · [部署脚本](deploy)

欢迎通过 [Issues](https://github.com/Xplore-LAB/LabGate/issues) 提交可复现的问题。请附上相关版本、复现步骤与脱敏输出。涉及安全问题时，请按[安全说明](SECURITY.md)私下报告。

<details>
<summary><strong>运行测试与构建独立演示程序</strong></summary>

在 Windows x64 上运行。测试模拟开户，不创建 Windows 用户。完整测试需要当前用户有权创建和连接临时本机命名管道。

```powershell
go test -tags preview ./...
go test ./...
go vet ./...
.\deploy\Test-Preview.ps1
```

只需分发表单演示时，使用 `preview` 构建标记。

```powershell
go build -trimpath -buildvcs=false -tags preview -o bin/LabGate-Demo.exe .
```

</details>

[MIT 许可证](LICENSE) · [第三方许可](docs/licenses/README.md) · [English — Windows account provisioning over SSH](README.en.md)
