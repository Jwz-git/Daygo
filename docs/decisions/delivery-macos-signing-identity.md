# delivery macOS 签名身份：持久化自签名稳定证书，保住 TCC 授权跨更新

> **状态：已决定并实现**（打包脚本与 CI 身份检查）。发布工作流依赖 `release` 环境中的固定自签名证书。
> 用户确认的范围与限制见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)；Developer ID、公证与
> Gatekeeper 材料未独立核验。发布链路现状见 [delivery 模块册](../modules/delivery.md)。

## 1. 决策

**症状**：从 Terminal 启动开发版时录制正常；打包安装后点录制只持续几秒就停，重新打包安装仍不行。

**根因**：macOS TCC 把屏幕录制授权绑定到 App 的 **designated requirement (DR)**，DR 取决于签名方式：

- **ad-hoc 签名**（`codesign -s -`）：DR 退化为 `cdhash H"..."`，每次构建都变，旧授权被孤立，开关静默失效；
- **证书签名**（包括自签名）：DR 为 `identifier "io.github.jwz-git.Daygo" and certificate leaf ...`，跨重构稳定。

Terminal 启动能录制，是 responsible process 机制把权限归因到已授权的 Terminal，掩盖了 App 自身缺授权。

**决定**：采用**持久化自签名稳定证书**，无需 Apple 付费账号即可获得稳定 DR。它**不公证、不构成正式分发身份**：
Gatekeeper 仍提示未识别开发者，标准对外分发仍需 Developer ID + 公证。

`certificate leaf` 锚定证书本身，因此**每个发布版本都必须用同一张证书签名**，授权才能跨更新保留。
Sparkle 的更新信任锚是另一把不变的 EdDSA 密钥（见[自动更新决策](delivery-auto-update.md)）。
从旧 ad-hoc 包升到首个自签名包时 DR 会变，预计需重授权一次。

## 2. 三条签名路径

[`package-macos.sh`](../../scripts/package-macos.sh) 按环境变量选择，优先级递减：

| 变量 | 路径 | 用途 | 标志 |
|---|---|---|---|
| `DAYGO_SIGN_IDENTITY` | Developer ID | 分发 | `--options runtime --timestamp`，可接 `DAYGO_NOTARY_PROFILE` 公证 |
| `DAYGO_DEV_SIGN_IDENTITY` | 自签名 | 稳定 TCC | `--identifier io.github.jwz-git.Daygo`，无 timestamp / runtime / 公证 |
| （都不设） | ad-hoc | 一次性冒烟 | `--sign -`，授权不跨重构 |

## 3. 证书生成

[`scripts/dev-cert-macos.sh`](../../scripts/dev-cert-macos.sh)（幂等）生成带 `codeSigning` EKU 与 `digitalSignature` keyUsage 的自签名证书，
导入 login keychain，并预授权 codesign 非交互使用私钥。证书无需设为受信任：信任只影响 Gatekeeper，不影响 DR 匹配。

```bash
./scripts/dev-cert-macos.sh                                   # 建证书（一次）
DAYGO_DEV_SIGN_IDENTITY="Daygo Dev" ./scripts/package-macos.sh # 稳定签名打包
```

安装后授权一次并重启 Daygo。

### 3.1 CI 持久化（发布用同一张证书）

- **导出**（一次性，本地）：`DAYGO_DEV_CERT_P12_OUT=/path/outside/repo/daygo-dev.p12 ./scripts/dev-cert-macos.sh`
  同时写出带口令的 p12 与单独的 `.password` 文件，权限均为 `0600`，终端不打印内容。脚本拒绝写进仓库，
  也拒绝在同名身份已存在时另生成一张 CI 证书。当时本机导入 OpenSSL 3 默认 PBES2/SHA-256 容器时出现
  `MAC verification failed`，脚本因此改用已验证可导入的 3DES PKCS#12。
- **Secrets**：`release` 环境的 `DAYGO_DEV_CERT_P12_BASE64`、`DAYGO_DEV_CERT_P12_PASSWORD`。Base64 只是传输编码，不是加密。
- **[发布工作流](../../.github/workflows/publish-release.yml)**：secret 缺失即失败，禁止发布 ad-hoc 包；导入临时 keychain 后核对固定证书的
  SHA-256 指纹，再挂载最终 DMG 核对应用签名与 DR，合格后才上传；`always()` 步骤删除临时 keychain。

**安全考量**：私钥泄露时攻击者可签出满足 Daygo DR 的二进制，但仍需另一把 EdDSA 私钥才能通过 Sparkle 校验，
且该证书不是 Apple 身份。这两项验证依赖不同的密钥。

## 4. 验证边界

- **本机与 CI**。2026-09-25 固定证书的 PKCS#12 在本机和临时钥匙串均导入成功，签临时可执行文件后 DR 包含
  `identifier "io.github.jwz-git.Daygo" and certificate leaf`。v1.0.0–v1.0.2 的发布任务含 §3.1 的指纹与 DR 检查并成功，
  运行链接见 [delivery 执行册](../modules/delivery.md#当前状态与证据)；没有另行下载安装包核对。
- **跨版本验收**。安装后授权、重启生效、换构建后保持授权，以及连续两版 CI 产物 DR 一致、Sparkle 升级后
  无须重新授权且 Console 无签名拒绝，属于[用户确认](../09-roadmap.md#911-本轮验收记录与证据边界)范围，缺逐项真机记录。
- 干净机 Gatekeeper / 公证可行性，以及同一身份下密钥与录制授权跨重启、升级的保持，属 [G-native](../09-roadmap.md#94-全局门禁与阻塞范围)。
- 换用 Developer ID 时 DR 会改变，录制授权预计再迁移一次；Sparkle 安装与钥匙串身份也须实测。
