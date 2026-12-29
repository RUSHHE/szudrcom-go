# szudrcom-go

深圳大学（SZU）宿舍区 Dr.COM 校园网自动登录与断线重连保活工具，使用 Go 编写，配套 OpenWrt / ImmortalWrt 软件包及 LuCI 网页管理界面。

> **说明**：本项目专用于**深大宿舍区 Dr.COM 认证**（`172.30.255.42`）。深大教学区已切换为深澜（Srun）认证，可直接使用 [BitSrunLoginGo](https://github.com/Mmx233/BitSrunLoginGo) 及其 ImmortalWrt 插件。

## 参考与致谢

- 架构设计与命令行/守护框架参考：[Mmx233/BitSrunLoginGo](https://github.com/Mmx233/BitSrunLoginGo)
- 深大宿舍区 Dr.COM 登录逻辑参考：[MattDong123/tools4szu/keepdrcom](https://github.com/MattDong123/tools4szu/tree/main/keepdrcom)
- OpenWrt / ImmortalWrt 打包与 LuCI 界面结构参考：[immortalwrt/packages/net/bitsrunlogin-go](https://github.com/immortalwrt/packages/tree/master/net/bitsrunlogin-go) 与 [immortalwrt/luci/applications/luci-app-bitsrunlogin-go](https://github.com/immortalwrt/luci/tree/master/applications/luci-app-bitsrunlogin-go)

## 功能特性

- **深大宿舍区 Dr.COM 专用**：
  - 通过 `http://172.30.255.42/drcom/chkstatus` 检测当前在线状态，在线时默认跳过重复登录，掉线后自动调用 `http://172.30.255.42:801/eportal/portal/login` 重新认证。
  - 支持可选的「强制重复登录」模式，每个检查周期均发送一次登录请求。
  - 自动处理深大 Dr.COM 返回的 GBK/GB18030 中文响应与 JSONP 空白字符，日志无乱码。
- **多源自动 IP 获取**：
  - 支持 `auto`（依次尝试 `chkstatus` → 深大测速页 `http://www1.szu.edu.cn/nc/speedtest/` → 认证页 HTML → 绑定网卡 IP）、`speedtest`、`chkstatus`、`portal`、`interface`、`manual` 六种模式。
- **专为路由器优化**：
  - 纯静态 Go 二进制，无运行时依赖，轻松交叉编译至 `mipsel_24kc`（如 MT7621）、`aarch64`、`arm`、`x86_64` 等路由器架构。
  - 默认直连校园网接口，绕过系统代理环境变量（`HTTP_PROXY` / `ALL_PROXY`），避免路由代理劫持内网认证请求。
  - 支持 Linux `SO_BINDTODEVICE` 单网卡 / 正则多网卡绑定、指数退避重试与 `SIGTERM`/`SIGINT` 优雅退出。
  - 自动识别 OpenWrt `/etc/TZ` 时区（如 `CST-8`），日志与状态时间正确显示本地时间。
  - 日志文件自动限容（默认 256 KB），避免长时间运行写满路由器内存 `tmpfs`。
- **完整 LuCI 网页管理**：
  - 位于 **服务 → 深大校园网 (Dr.COM)**，提供**设置**与**日志**两个标签页，顶部实时展示服务运行状态、校园网在线状态、当前 IP、在线账号及上次检测时间，并附带简体中文语言包。

## 目录结构

```text
szudrcom-go/
├── cmd/szudrcom/                    # 命令行入口
├── pkg/drcom/                       # 深大宿舍区 Dr.COM 协议实现与单元测试
├── internal/
│   ├── backoff/                     # 指数退避重试
│   ├── config/                      # YAML/JSON 配置、限容日志、OpenWrt 时区适配
│   ├── http_client/                 # 网卡绑定 (SO_BINDTODEVICE) 与直连 HTTP 客户端
│   └── login/                       # 守护模式、状态上报与登录调度
├── tools/                           # 网卡枚举与 IPv4 解析
├── openwrt/
│   ├── net/szudrcom-go/             # ImmortalWrt/OpenWrt 核心包 Makefile、UCI 配置与 procd 脚本
│   └── luci/luci-app-szudrcom-go/   # LuCI 网页界面、ACL、ucitrack 与简体中文翻译 (.po)
└── scripts/
    ├── build-openwrt.sh             # 一键交叉编译并生成 .apk 软件包
    └── mkapk.py                     # OpenWrt 25.12+ (apk-tools 3) 本地 .apk 打包工具
```

## 快速开始（OpenWrt / ImmortalWrt 路由器）

### 方式 A：直接下载 Release 安装包（推荐）

前往 [Releases](https://github.com/RUSHHE/szudrcom-go/releases) 下载对应路由器架构的 3 个安装包：
- `szudrcom-go`（按路由器架构选择：`mipsel_24kc` / `aarch64_cortex-a53` / `aarch64_generic` / `x86_64`）
- `luci-app-szudrcom-go`（全架构通用：`noarch` / `all`）
- `luci-i18n-szudrcom-go-zh-cn`（简体中文翻译，全架构通用）

#### OpenWrt / ImmortalWrt 25.12+（`apk` 软件包格式）
将 `.apk` 上传到路由器 `/tmp/` 后执行：
```sh
apk add --no-network --allow-untrusted --force-non-repository \
  /tmp/szudrcom-go-*.apk \
  /tmp/luci-app-szudrcom-go-*.apk \
  /tmp/luci-i18n-szudrcom-go-zh-cn-*.apk
```

#### OpenWrt / ImmortalWrt 21.02–24.10（`opkg` / `.ipk` 软件包格式）
将 `.ipk` 上传到路由器 `/tmp/` 后执行：
```sh
opkg install \
  /tmp/szudrcom-go_*.ipk \
  /tmp/luci-app-szudrcom-go_*.ipk \
  /tmp/luci-i18n-szudrcom-go-zh-cn_*.ipk
```

### 方式 B：自行交叉编译并打包 `.apk` 与 `.ipk`

```bash
# 默认一键构建 mipsel_24kc / aarch64_cortex-a53 / aarch64_generic / x86_64 的 .apk 和 .ipk
./scripts/build-openwrt.sh

# 或仅构建单个架构（例如 MT7621）
TARGETS="mipsel_24kc:mipsle:softfloat" ./scripts/build-openwrt.sh
```

常见架构对照：

| 路由器架构 | `GOARCH` | `GOMIPS` | 包架构后缀 |
| --- | --- | --- | --- |
| MT7621（Redmi AC2100、K2P 等） | `mipsle` | `softfloat` | `mipsel_24kc` |
| MT7981 / MT7986 / IPQ60xx | `arm64` | — | `aarch64_cortex-a53` |
| Rockchip / 树莓派 / 通用 ARM64 | `arm64` | — | `aarch64_generic` |
| x86_64 软路由 | `amd64` | — | `x86_64` |

构建产物位于 `dist/apk/` 与 `dist/ipk/` 目录。

### 配置与启用

**方式一：LuCI 网页界面（推荐）**
1. 登录路由器后台，进入 **服务 → 深大校园网 (Dr.COM)**。
2. 填入 **用户名**（深大校园卡号）和 **密码**，其余默认参数（`172.30.255.42`、端口 `801`、自动 IP 探测、60 秒检测周期）开箱即用。
3. 勾选 **启用** 并点击 **保存并应用**。

**方式二：SSH 命令行（UCI）**
```sh
uci set szudrcom-go.config.username='你的校园卡号'
uci set szudrcom-go.config.password='你的密码'
uci set szudrcom-go.config.enabled='1'
uci commit szudrcom-go
/etc/init.d/szudrcom-go restart
```

### 卸载

```sh
# OpenWrt / ImmortalWrt 25.12+ (apk)
apk del luci-i18n-szudrcom-go-zh-cn luci-app-szudrcom-go szudrcom-go

# OpenWrt / ImmortalWrt 21.02–24.10 (opkg)
opkg remove luci-i18n-szudrcom-go-zh-cn luci-app-szudrcom-go szudrcom-go
```

## 集成到 OpenWrt / ImmortalWrt 固件编译

仓库中的 `openwrt/` 目录遵循官方 feed 结构，可直接复制到源码树中编译：
- `openwrt/net/szudrcom-go` → `feeds/packages/net/szudrcom-go`
- `openwrt/luci/luci-app-szudrcom-go` → `feeds/luci/applications/luci-app-szudrcom-go`

在 `make menuconfig` 中勾选 `LuCI → Applications → luci-app-szudrcom-go` 即可。

## 独立命令行使用（Linux / macOS / Windows）

```bash
# 编译本机可执行文件
go build -trimpath -ldflags "-s -w" -o szudrcom-go ./cmd/szudrcom

# 首次运行自动生成默认 Config.yaml
./szudrcom-go

# 只读查询当前深大 Dr.COM 在线状态（不发送登录/注销请求）
./szudrcom-go --status

# 指定网卡查询或登录（Linux）
./szudrcom-go --config ./Config.yaml --interface wan --debug

# 单次检查/登录（不进入守护循环）
./szudrcom-go --config ./Config.yaml --once

# 手动注销当前 IP
./szudrcom-go --logout
```

### `Config.yaml` 配置示例

```yaml
form:
  portal_host: "172.30.255.42"
  login_port: 801
  username: ""              # 校园卡号
  password: ""              # 密码
  account_prefix: ",0,"     # user_account 前缀
  user_type: ""             # 可选运营商后缀，一般留空
  wlan_user_ip: ""          # 留空自动探测
  wlan_user_mac: "000000000000"
meta:
  ip_detect_mode: "auto"    # auto / speedtest / chkstatus / portal / interface / manual
  speedtest_url: "http://www1.szu.edu.cn/nc/speedtest/"
  login_method: "1"
  js_version: "4.1.3"
  terminal_type: "1"
  lang: "zh-cn"
  force_login: false        # 设为 true 时即使在线也每周期发送登录请求
settings:
  basic:
    https: false
    skip_cert_verify: false
    use_proxy: false        # 默认直连校园网，忽略系统代理环境变量
    timeout: 5
    interfaces: ""          # 可填网卡正则以启用多网卡模式
    interfaces_interval: 0
    dns_server: ""
  guardian:
    enable: true
    duration: 60            # 检查间隔（秒）
  backoff:
    enable: false
    max_retries: 0
    initial_duration: 2
    max_duration: 300
    exponent_factor: 1
  log:
    debug_level: false
    write_file: false
    log_path: "./"
    log_name: "szudrcom-go.log"
    max_size_kb: 256
  custom_header:
    User-Agent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/116.0.5845.141 Safari/537.36"
```

## 运行测试

```bash
go test -v ./...
```

## 开源协议

本项目基于 [GPL-3.0-only](https://www.gnu.org/licenses/gpl-3.0.html) 协议开源。
