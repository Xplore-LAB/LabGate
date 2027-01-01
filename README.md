![LabGate · 从注册入口 labjoin 到个人账号 nova26](docs/images/labgate.svg)

<p align="center">
  <a href="README.en.md"><strong>English</strong></a> ·
  <a href="#本地演示">本地演示</a> ·
  <a href="#成员注册">成员注册</a> ·
  <a href="#管理员部署">管理员部署</a> ·
  <a href="SECURITY.md">安全说明</a>
</p>

# 通过 SSH 自助注册 Windows 本地账号

**实验室共用一台 GPU 工作站，每个人用自己的账号。** 新成员通过 SSH 连接 `labjoin`，在 LabGate 表单中自选用户名并设置密码。注册成功后，终端显示个人登录命令，注册连接随即关闭。

LabGate 复用现有的 Windows OpenSSH 端口，无需搭建网站或安装专用客户端。管理员完成配置后，便可省去逐个创建用户和分发初始密码的工作。

*Self-service Windows account provisioning over SSH for research labs and shared GPU workstations.*

<p align="center">
  <a href="docs/images/signup.png"><img src="docs/images/signup.png" width="628" alt="LabGate 本地演示。李小明选择用户名 nova26，输入两次隐藏的密码，终端显示个人 SSH 登录命令。"></a>
</p>
<p align="center">
  开发预览版 · <code>0.1.0-dev</code> · <a href="docs/images/retry.png">查看密码重试</a> · <a href="LICENSE">MIT</a>
</p>

## 本地演示

在装有 Git 和 **Go 1.26 或更高版本**的 Windows x64 电脑上打开 PowerShell。演示无需管理员权限，也无需配置 SSH。

```powershell
git clone https://github.com/Xplore-LAB/LabGate.git
cd LabGate
go run -tags preview .
```

也可以[下载源码 ZIP](https://github.com/Xplore-LAB/LabGate/archive/refs/heads/main.zip)，解压后在含 `go.mod` 的目录运行最后一行。首次编译可能需要下载 Go 依赖。

**用虚构信息试一次。** 选择用户名 `nova26`，故意输错一次确认密码。表单会保留姓名和用户名，只要求重填密码。两次输入一致后，终端会显示以下结果。

```text
DEMO  模拟完成，未创建任何账号。
示例命令仅供参考。
ssh nova26@192.0.2.10
```

`preview` 构建排除了 Windows 账号管理和注册服务代码。按回车即可退出，无需执行示例命令。

## 成员注册

如果课题组已经启用 LabGate，直接在 Windows、macOS 或 Linux 的交互终端操作。将下方 `192.0.2.10` 换成工作站地址，首次连接时向管理员核对 SSH 主机指纹。

### 1. 用组内口令注册

```sh
ssh labjoin@192.0.2.10
```

在 SSH 密码提示处输入管理员单独提供的**组内口令**。`labjoin` 只应打开注册表单。请保留交互终端，命令中不要加 `-T`。

| 表单字段 | 填写要求 |
| --- | --- |
| 真实姓名 | 2 至 40 个字符，例如李小明 |
| 用户名 | 2 至 20 位小写英文字母或数字，以字母开头，例如 `nova26` |
| 个人密码 | 至少 6 个字符，输入时隐藏。Windows 本机策略可能更严格 |
| 确认密码 | 再次输入个人密码，按回车提交 |

### 2. 用个人账号登录

看到「注册成功」后，注册连接会自动关闭。回到本机终端，执行表单给出的命令。以下以 `nova26` 为例。

```sh
ssh nova26@192.0.2.10
```

这次输入**自己刚设置的个人密码**。登录后可用 `whoami` 确认当前身份。今后直接用个人账号连接。

如果提交后意外断线，先尝试用个人账号登录。遇到重名、密码策略或 `Permission denied (publickey)` 等问题，请查看[使用指南与故障排查](docs/USAGE.md)。

## 工作原理

LabGate 负责实验室算力共享中的账号注册。每位成员获得一个普通本地账号，在共享 GPU 服务器上以自己的 Windows 身份运行程序。文件访问由 Windows 权限控制，GPU 分配、作业排队和资源隔离需另行配置。

| 组件 | 职责与权限 |
| --- | --- |
| [OpenSSH 入口](deploy/gate.rules) | 普通账号 `labjoin` 通过 `ForceCommand` 运行 `labgate.exe signup`。入口规则禁止执行其他命令，也禁用 SFTP 和端口转发。 |
| [终端表单](form_windows.go) | 校验姓名、用户名和两次密码输入。表单只提交姓名、用户名和密码，无法指定用户组或权限级别。 |
| [本机通信](service_windows.go) | Windows 命名管道的访问权限限定了谁能提交请求。表单通过 TLS 1.3 验证[服务实例身份](identity.go)。 |
| [账号创建](accounts_windows.go) | `LabGateEnroll` 以 `LocalSystem` 身份运行。新账号初始为禁用状态，加入本地 Users 组和 `labmembers` 后才启用。 |

## 管理员部署

> [!IMPORTANT]
> 当前为开发预览版。我们已在一台现有工作站上用定制版本完成真实注册和个人登录测试。仓库中的通用安装和回退流程尚未在全新 Windows 环境中完整验证。请先在隔离虚拟机中演练，保留快照和本地管理员控制台。[查看测试范围](docs/REVIEW.md)

### 环境要求

- 未加入域的 Windows x64 工作站，系统盘为 C 盘，使用本地账号。
- 已启动 Windows OpenSSH Server。预装脚本使用 64 位 Windows PowerShell 5.1。
- 工作站有私有 IPv4 地址，客户端来自一个可信的私有网段（`/16` 至 `/32`）。

### 编译并预览 SSH 规则

在源码根目录执行。下面的地址和网段仅供示例。最后一行只打印配置片段，不创建账号、不安装服务，也不重启 SSH。

```powershell
go mod download
go mod verify
go build -trimpath -buildvcs=false -o bin/labgate.exe .
.\bin\labgate.exe version
.\deploy\Initialize-LabGate.ps1 -Server 192.168.33.8 -Network 192.168.33.0/24
```

确认输出包含 `LabGate 0.1.0-dev`、`Match User labjoin` 和指向 `labgate.exe signup` 的 `ForceCommand` 规则。预览成功后，按[部署与回退指南](docs/WINDOWS.md)预装。预装后 `labjoin` 仍处于禁用状态。请手动合并规则并确认管理员仍能登录，再在隔离环境中启用注册、逐项验收。

### 开放注册前

- **限制入口。** 预装时单独设置至少 20 个字符的组内口令。口令可重复使用，姓名由成员自填，无法保证一人一号。仅向可信网段开放，成员离组时轮换口令。
- **验证权限。** 确认 `labjoin` 只能打开表单，个人账号可以正常登录。SSH 规则仅约束 SSH 会话，请另行核查 SMB、共享目录和其他接受本机凭据的服务。
- **安排批次。** 每次注册限时 4 分钟。每个服务实例在任意连续的 60 分钟内最多成功注册 6 个账号，重启服务会清空计数。

## 参与开发

在 Windows x64 上运行以下检查。测试模拟开户过程，不会创建 Windows 用户。完整测试需要当前用户有权创建和连接临时本机命名管道。

```powershell
go test -tags preview ./...
go test ./...
go vet ./...
.\deploy\Test-Preview.ps1
```

如需独立的演示程序，可使用 `preview` 构建标记。

```powershell
go build -trimpath -buildvcs=false -tags preview -o bin/LabGate-Demo.exe .
```

欢迎通过 [Issues](https://github.com/Xplore-LAB/LabGate/issues) 反馈问题。请附上 Windows、OpenSSH 和 Go 版本、最小复现步骤与脱敏后的输出。安全问题请遵循[私下报告说明](SECURITY.md)。

LabGate 采用 [MIT 许可证](LICENSE)。依赖组件及其版权声明见[第三方许可](THIRD_PARTY.md)。
