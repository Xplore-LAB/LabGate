# LabGate

**通过 SSH 自助注册 Windows 本地账号**　·　[English](README.en.md)　·　[使用指南](docs/USAGE.md)　·　[部署与回退](docs/WINDOWS.md)　·　[安全说明](SECURITY.md)

Self-service Windows account registration over SSH for research labs, classrooms and shared GPU workstations.

新成员用一条 SSH 命令就能在共享 GPU 工作站上注册账号。密码由本人设置，管理员无需分发初始密码。

LabGate 复用 Windows OpenSSH 的现有端口。共享入口 `labjoin` 只显示注册表单。注册完成后，连接自动关闭，成员改用自己的普通账号登录。整个流程无需网页前端或专用客户端。

<a href="docs/images/signup.png"><img src="docs/images/signup.png" width="680" alt="LabGate 中文终端演示。用户选择 nova26 作为用户名，输入两次密码后获得个人 SSH 登录命令。"></a>

*本地演示使用虚构信息。[查看窄屏重试示例](docs/images/retry.png)*

## 第一次使用

如果管理员已经开放注册，直接在 Windows、macOS 或 Linux 的交互终端操作。把下方示例地址 `192.0.2.10` 换成管理员提供的地址。首次连接时，先向管理员核对 SSH 主机指纹。

**1. 进入注册表单**

```sh
ssh labjoin@192.0.2.10
```

先输入管理员单独提供的**组内口令**。进入表单后，填写姓名和自选的用户名，再输入两次**个人密码**。密码至少 6 个字符，输入时不显示字符。注册需要交互终端，请勿添加 `-T`。

**2. 用个人账号登录**

看到「注册成功」后，在自己的终端执行屏幕给出的命令。以下以用户名 `nova26` 为例。

```sh
ssh nova26@192.0.2.10
```

输入刚设置的个人密码即可。以后直接使用这条命令。遇到重名、断线或密码认证问题，可查阅[使用指南](docs/USAGE.md)。

## 本地体验

在装有 **Go 1.26 或更高版本**的 Windows x64 电脑上，下载源码，在含 `go.mod` 的目录打开 PowerShell。

```powershell
go run -tags preview .
```

首次运行需要下载 Go 依赖。演示版编译时排除了开户服务和 Windows 账号管理代码，无需管理员权限，也不会连接工作站。请使用虚构信息，可以故意输错第二次密码，体验重试流程。

## 管理员部署

> **开发预览版 · `0.1.0-dev`**
>
> 针对已有工作站适配的版本已完成真实注册和个人登录测试。仓库提供的通用安装流程仍需在全新 Windows 环境中验证。请先在隔离测试机上演练部署和回退，保留本地管理员控制台。[查看测试范围](docs/REVIEW.md)

目标环境为使用本地账号的独立 Windows x64 工作站，系统盘为 C 盘，已运行 Windows OpenSSH Server。预装使用 64 位 Windows PowerShell 5.1。请准备一个私有 IPv4 地址和可信客户端网段。

### 编译并预览 SSH 规则

在仓库根目录运行以下命令。最后一行仅输出配置片段，不创建账号、不安装服务，也不重启 SSH。

```powershell
go mod download
go mod verify
go build -trimpath -buildvcs=false -o bin/labgate.exe .
.\deploy\Initialize-LabGate.ps1 -Server 192.168.33.8 -Network 192.168.33.0/24
```

上面的地址和网段仅用于演示。若脚本被本机执行策略拦截，请先查看[预览说明](docs/USAGE.md)。正式预装前，请阅读[Windows 部署与回退指南](docs/WINDOWS.md)。预装后注册账号仍处于禁用状态。管理员需合并并检查 SSH 规则，确认原有管理员仍能登录，再在隔离环境中启用和验收。

### 账号如何创建

| 环节 | 工作方式 |
| --- | --- |
| SSH 入口 | OpenSSH 对 `labjoin` 强制运行 `labgate.exe signup`。模板禁止该账号执行自选命令、使用 SFTP 或转发端口。 |
| 本机通信 | 表单通过受访问控制的 Windows 命名管道提交请求，使用 TLS 1.3 验证服务实例。无需另开网络端口。 |
| 创建账号 | `LabGateEnroll` 以 `LocalSystem` 身份调用 Windows 账号 API。新账号先禁用，加入普通用户组和 `labmembers` 后才启用。 |

### 开放注册前

- **限制访问范围。** 组内口令可以重复使用。姓名由本人填写，系统无法验证身份或限制每人只注册一次。只向可信网络开放，成员离组时更换入口口令。
- **检查其他服务。** SSH 规则只作用于 SSH 会话。请另外核查共享目录、SMB 和其他接受 Windows 本地账号的服务。个人文件的访问范围取决于本机权限配置。
- **核对本机策略。** LabGate 要求个人密码至少 6 个字符。Windows 可能有更严格的密码策略，部署工具不会修改这些设置。
- **了解注册限额。** 每次注册限时 4 分钟。每个服务实例每 60 分钟最多成功注册 6 个账号，按滚动时间窗口计数。重启服务会清空计数。

## 开发与测试

测试使用模拟开户回调和临时本机命名管道，不创建 Windows 用户。完整测试需要当前用户有权创建和连接临时管道。

```powershell
go test -tags preview ./...
go test ./...
go vet ./...
.\deploy\Test-Preview.ps1
```

如需单独构建演示程序，在项目根目录运行以下命令。

```powershell
go build -trimpath -buildvcs=false -tags preview -o bin/LabGate-Demo.exe .
```

## 许可证

项目采用 [MIT 许可证](LICENSE)。依赖组件及其版权声明见[第三方许可](THIRD_PARTY.md)。
