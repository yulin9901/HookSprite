# HookSprite

中文说明 · [English](README.en.md)

HookSprite 是一个轻量的 Windows 桌面 Webhook 提醒工具。它接收备份任务、CI/CD、定时任务和其他自动化系统发出的 HTTP 请求，并立即显示 Windows 系统通知、声音提醒和可选的桌面角色。

当前程序版本为 1.0.0，程序目录和二进制名称仍沿用 Hook Reminder Native，以保持与现有安装包兼容。

## 功能

- 创建、编辑、启用、停用和删除多个 Hook。
- 每个 Hook 使用独立的地址、ID 和 Token。
- 支持 success、failed、warning、info 四种提醒状态。
- Windows 托盘通知和状态对应的声音提醒。
- 支持自定义 GIF/PNG 桌面角色。
- 待机、成功、失败、警告四种状态使用独立动画。
- 支持拖动位置、尺寸、透明度、置顶和鼠标穿透。
- 托盘后台运行和 Windows 开机启动。
- Windows 一键安装、便携运行和完整卸载。
- Bearer Token 鉴权、按 IP 限流和请求体大小限制。
- 不保存通知历史、任务结果、Webhook 内容或遥测数据。

## 安装

如果 GitHub Releases 中已有打包版本，请下载最新的 Hook-Reminder-Setup-*.exe 并运行。当前源码也可以自行构建安装包：

~~~powershell
.\scripts\build.ps1
~~~

默认目录：

- 程序目录：%LOCALAPPDATA%\Programs\Go Hook Reminder
- 配置和角色文件：%APPDATA%\HookReminder

安装程序会尝试为专用网络创建 Windows 防火墙入站规则。如果规则创建失败，本机请求仍可使用；远程服务器需要手动放行 TCP 18080。

## 快速开始

1. 启动 HookSprite。
2. 通过托盘菜单或桌面快捷方式打开配置页面。
3. 在“Hook 管理”中复制 Hook 地址和 Token。
4. 从需要触发提醒的任务服务器发送 POST 请求。

PowerShell 示例：

~~~powershell
$body = @{
  status   = "success"
  title    = "数据库备份完成"
  message  = "备份文件已经准备好。"
  host     = $env:COMPUTERNAME
  duration = "3m 12s"
} | ConvertTo-Json

Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:18080/hook/db-backup" -Headers @{ Authorization = "Bearer YOUR_HOOK_TOKEN" } -ContentType "application/json" -Body $body
~~~

curl 示例：

~~~bash
curl --fail --show-error \
  -X POST "http://WINDOWS_IP:18080/hook/db-backup" \
  -H "Authorization: Bearer YOUR_HOOK_TOKEN" \
  -H "Content-Type: application/json" \
  --data '{
    "status": "failed",
    "title": "数据库备份失败",
    "message": "备份命令退出码为 1。",
    "host": "backup-server-01"
  }'
~~~

鉴权成功并进入提醒队列时，接口返回 202 Accepted：

~~~json
{
  "ok": true,
  "accepted": true,
  "request_id": "..."
}
~~~

完整字段、状态别名、错误码和统一入口请查看 docs/API.md。

## 安全说明

默认监听地址为 0.0.0.0:18080，便于局域网内其他机器调用。请将每个 Hook Token 当作密码管理：

- 不要把 Token 或 %APPDATA%\HookReminder\config.json 提交到 Git。
- 仅在可信的专用网络中开放端口，并限制允许访问的服务器。
- 不要把 18080 端口直接暴露到公网。
- 内置监听器不负责 TLS。需要加密传输时，请放在可信 HTTPS 反向代理后面。
- 推荐使用 Authorization: Bearer <token> 或 X-Hook-Token: <token>。
- 查询参数 Token 仅用于兼容旧调用，可能被代理或日志系统记录。

服务限制请求体最大为 256 KiB，并且每个来源 IP 每分钟最多 60 次请求。

## 桌面角色

在“角色设置”中可以分别上传以下状态的 GIF 或 PNG：

- idle：待机状态
- success：成功状态
- failed：失败状态
- warning：警告状态

GIF 会播放动画，PNG 会以静态图片显示。当前默认角色是白发蓝瞳猫娘桌面宠物，内置待机呼吸、成功弹跳、失败摇晃和警告提醒动作。桌面角色采用无边框透明窗口，默认置顶并停靠在屏幕右下角；关闭鼠标穿透后可以拖动，释放后会带惯性并吸附到屏幕边缘。

角色支持 PetDex 风格的交互：左键拖动，双击打开主界面，右键轮换 idle、running、waving、waiting、review、jumping、success、warning、failed 状态。没有配置对应状态动画时，会回退到待机 GIF。自定义文件保存在 %APPDATA%\HookReminder\characters\custom。

## 开发与构建

环境要求：

- Windows 10/11 x64。
- Go 1.23 或更高版本。
- PowerShell 5.1 或更高版本。

运行测试：

~~~powershell
go test ./internal/core ./internal/webui
~~~

构建 Windows 程序、便携版、安装程序和卸载程序：

~~~powershell
.\scripts\build.ps1
~~~

构建产物位于 build\：

- HookReminder.exe：便携主程序
- Hook-Reminder-Portable-1.0.0.exe：便携版
- Hook-Reminder-Setup-1.0.0.exe：安装程序
- Uninstall.exe：卸载程序
- SHA256SUMS.txt：SHA-256 校验文件

构建脚本会先校验内嵌的 PowerShell 桌面助手，再执行 Go 测试和编译。build\ 目录及安装包载荷不会提交到 Git。

## 项目结构

~~~text
cmd/hookreminder/       Windows 桌面程序入口
cmd/installer/          自包含安装程序
cmd/uninstaller/        卸载程序
internal/core/          配置、监听器、鉴权和限流
internal/desktop/       Windows 托盘和桌面角色桥接
internal/webui/         本地配置页面和 API
internal/bundle/        角色资源、声音和 PowerShell 助手
docs/                   HTTP API 和界面文档
samples/                PowerShell 和 Shell 调用示例
scripts/                构建脚本
~~~

## 常见问题

### 返回 401

请从 Hook 编辑页面重新复制 Token，并确认请求头为 Authorization: Bearer YOUR_HOOK_TOKEN 或 X-Hook-Token。

### 返回 404

确认地址中的 Hook ID 完全正确，并确认 Hook 已启用。Hook ID 只允许小写字母、数字、下划线和短横线。

### 返回 202 但没有提示

先在“通知”页面发送内置测试通知，并确认系统通知、声音和桌面角色均已启用。如果安装版本较旧，请重新安装当前构建的安装包；桌面助手已经修复 Windows PowerShell 5.1 的编码兼容问题。

### 远程服务器无法连接

检查界面中的监听状态、Windows 网络配置文件和 TCP 18080 入站规则。可以先在本机测试：

~~~text
http://127.0.0.1:18080/healthz
~~~

## 隐私

HookSprite 只保存 Hook 配置、用户选择的角色文件和本地界面设置，不保存通知历史、任务输出、Webhook 请求内容或分析数据。

## 参与贡献

欢迎提交 Issue 和 Pull Request。请提供 Windows 版本、程序版本、去除 Token 后的请求地址、HTTP 状态码和复现步骤。请勿在 Issue 或 Pull Request 中提交真实 Token。

## 许可证

本项目采用 MIT License 开源。
