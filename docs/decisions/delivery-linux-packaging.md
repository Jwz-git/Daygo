# Linux Release 安装包

## 决策与范围

采用 Ubuntu 24.04 原生构建的 amd64 / arm64 `.deb`，由 Release published
工作流上传到同一 Release；版本沿用 `vX.Y.Z`，包版本和应用版本均为 `X.Y.Z`。
这是首条有限分发路径，不代表所有 Linux 发行版或桌面环境均已支持。
[原 Linux 分发候选](recording-screen-capture-linux.md#33-分发形态)中的 AppImage、Flatpak、rpm
继续保留。Linux 没有应用内更新引擎，appcast 只覆盖 macOS / Windows。

## 安装边界

系统包只安装 `/usr/bin/daygo`、桌面入口和图标，依赖系统 GTK4 / WebKitGTK 6.0、
Secret Service 命令行客户端与 FFmpeg（Linux 分段编码 / 读取，见[媒体决策](recording-linux-segment-codec.md)）。安装不启动应用、不启用 GNOME 扩展、不申请捕获权限，
升级与卸载不操作用户数据库、录制、设置或凭据。GNOME 捕获扩展仍由现有独立安装流程处理。
安装命令为 `sudo apt install ./Daygo-X.Y.Z-ubuntu-24.04-amd64.deb`（arm64 替换架构）。
文件名标明构建基线，包标识仍是 `daygo`，已有安装可用新版 `.deb` 直接升级。
打包在 `dist/` 仅生成当前架构的 `.deb`。Release 重跑时按安装包是否存在决定是否补建。

## 验证与回退

匿名夹具检查版本拒绝、元数据、目录布局、桌面入口、执行权限和产物仅有 `.deb`，并验证重跑判断和上传参数。
双架构的真实打包、安装与卸载，以及 v1.0.0–v1.0.2 的上传结果见
[delivery 执行册](../modules/delivery.md#当前状态与证据)。这些检查不覆盖真实桌面启动、捕获、常驻生命周期、钥环或跨版本升级；仍须 G-host / G-native 验收。
回退时移除 Linux job 与打包入口即可，其他平台发布链和用户数据格式不变。
