# IP Report

跨平台 IP 上报工具，自动获取外网 IP 并上报到指定的 HTTP 接口。支持 **Windows / macOS / Linux**。

## 快速开始

### 1. 下载

从 [Releases](https://github.com/Anonymouslu/ipreport/releases) 下载对应平台的可执行文件。

### 2. 配置

编辑 `config.yaml`：

```yaml
server_url: "http://your-server.com/api/ip-report"
client_name: ""
report_interval: 300
heartbeat_interval: 1800
```

| 配置项 | 说明 | 默认值 |
|--------|------|--------|
| `server_url` | Spring Boot 上报接口地址 | 必填 |
| `client_name` | 自定义客户端名称，留空则用主机名 | - |
| `report_interval` | IP 检测间隔（秒） | 300 |
| `heartbeat_interval` | 无变化时心跳间隔（秒） | 1800 |

### 3. 运行

将可执行文件和 `config.yaml` 放在同一目录，双击运行。系统托盘会出现图标，右键可操作。

## 功能

- 自动检测外网 IP（多服务商容灾）
- IP 变化时立即上报，无变化时定时心跳
- 系统托盘图标，右键菜单操作
- 支持开机自动启动
- 配置文件修改后 5 秒内自动重载

## 上报数据格式

```json
{
  "clientId": "aa:bb:cc:dd:ee:ff",
  "hostname": "DESKTOP-ABC",
  "clientName": "张三的电脑",
  "ip": "123.45.67.89",
  "timestamp": "2026-06-15T10:30:00Z",
  "version": "1.0.0"
}
```

## 构建

需要 Go 1.21+：

```bash
# macOS/Linux
./build.sh

# Windows
build.bat
```

输出在 `build/` 目录下，覆盖 Windows/macOS/Linux 各架构。

## 项目结构

```
ipreport/
├── main.go              # 入口
├── config/              # YAML 配置加载与热重载
├── ip/                  # 外网 IP 检测
├── reporter/            # HTTP 上报
├── startup/             # 开机启动管理
├── tray/                # 系统托盘
├── icon/                # 托盘图标
├── config.yaml          # 默认配置
└── build.sh / build.bat # 构建脚本
```
