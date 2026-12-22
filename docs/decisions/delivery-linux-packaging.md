# Linux Release 安装包

## 决策与范围

本次采用 Ubuntu 24.04 原生构建的 amd64 / arm64 `.deb`，由既有 Release published
工作流上传同一 Release；版本沿用 `vX.Y.Z`，包版本和应用版本均为 `X.Y.Z`。
这是首条有限分发路径，不代表所有 Linux 发行版或桌面环境均已支持。
[原 Linux 分发候选](recording-screen-capture-linux.md#33-分发形态)中的 AppImage、Flatpak、rpm
继续保留；本次不引入 Linux 应用内更新引擎，也不改变 macOS / Windows appcast。

## 安装边界

系统包只安装 `/usr/bin/daygo`、桌面入口和图标，依赖系统 GTK4 / WebKitGTK 6.0、
Secret Service 命令行客户端与 FFmpeg（Linux 分段编码 / 读取，见[媒体决策](recording-linux-segment-codec.md)）。安装不启动应用、不启用 GNOME 扩展、不申请捕获权限，
升级与卸载不操作用户数据库、录制、设置或凭据。GNOME 捕获扩展仍由现有独立安装流程处理。
安装命令为 `sudo apt install ./Daygo-X.Y.Z-ubuntu-24.04-amd64.deb`（arm64 替换架构）。
文件名标明构建基线，包标识仍是 `daygo`，已有安装可用新版 `.deb` 直接升级。
打包在 `dist/` 仅生成当前架构的 `.deb`。Release 重跑时按安装包是否存在决定是否补建。

## 验证与回退

匿名夹具检查版本拒绝、元数据、目录布局、桌面入口、执行权限和产物仅有 `.deb`，并验证重跑判断和上传参数。
本地 Ubuntu 24.04 amd64 / Go 1.26.11 已通过真实打包、解包、桌面入口、动态依赖及校验和检查。
[CI run 47000275883](https://github.com/Jwz-git/Daygo/actions/runs/47000275883)（`8f75d38`）
已在 amd64 / arm64 分别完成真实构建、校验和检查、系统安装、动态依赖检查和卸载。
[新包名 CI](https://github.com/Jwz-git/Daygo/actions/runs/47036264794)（`56198b3`）在两种 Ubuntu 24.04 架构上打包并验证 SHA-256、安装、动态依赖与卸载。
仅上传 `.deb` 的流程通过匿名夹具，并在真实 Release 中执行成功：[v1.0.0](https://github.com/Jwz-git/Daygo/actions/runs/47352952525)、[v1.0.1](https://github.com/Jwz-git/Daygo/actions/runs/49706790491)、[v1.0.2](https://github.com/Jwz-git/Daygo/actions/runs/49795579074) 的附件都只含两种架构的 `.deb`，没有校验文件。
这些检查不覆盖真实桌面启动、捕获、常驻生命周期、钥环或跨版本升级；仍须 G-host / G-native 验收。
回退时移除 Linux job 与打包入口即可，其他平台发布链和用户数据格式不变。
