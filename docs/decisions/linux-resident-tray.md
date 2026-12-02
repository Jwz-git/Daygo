# Linux 常驻窗口恢复入口

2026-12-02：为 Linux 关窗后的恢复入口，采用已有 Wails v3 SystemTray，
通过 StatusNotifierItem / DBusMenu 接入桌面宿主。不新增平台 IPC 实现；
代码位于唯一依赖 Wails 的 `internal/app` 宿主层。

本次只接入已有 Logo、打开主窗口与安全退出，文案沿用现有九语言状态栏资源。
主点击请求显示原窗口；桌面若将点击解释为展开菜单，可选择“打开 Daygo”。
关闭窗口仍只隐藏，托盘归应用持有并随真正退出销毁；退出沿用既有收尾逻辑。
不承诺完整 Linux System、录制控制菜单或自启支持，不改变其它平台适配。

GNOME 需要 AppIndicator / StatusNotifier 宿主。本机只读 D-Bus 查询确认
`org.kde.StatusNotifierWatcher` 已存在；没有宿主的桌面不保证能显示图标。
其它 Linux 桌面方案继续保留，不能以本次接入视为整体平台选型完成。

验收：关窗后原进程继续运行；点击托盘“打开 Daygo”重开同一窗口；切换语言后
菜单同步；退出走既有录制收尾。代码与构建验证不能代替这组真机交互验收。
回退：撤销 Linux 宿主的托盘接入，不改录制状态机、设置或数据库。
