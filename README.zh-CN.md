<!--
File: README.zh-CN.md
Created: 2026-12-18
Description: Introduces the mcmod CLI in Chinese.
-->

# mcmod

[English](./README.md)

`mcmod` 是一个根据 `packspec.json` 构建 Minecraft 整合包的命令行工具。
它支持 NeoForge 和 Fabric，可从 CurseForge、GitHub Releases、其他 Git
仓库中的 packspec、本地 JAR 或直接网址解析模组。工具会写入依赖锁、下载并校验
选中的 JAR，然后生成客户端和服务端 ZIP。

## 快速开始

使用 Go 1.26 或更新版本安装：

```sh
go install github.com/orangeboyChen/mcmod-cli/cmd/mcmod@latest
```

在包含 `packspec.json` 的目录中运行：

```sh
mcmod validate
mcmod lock
mcmod build
```

使用 CurseForge 模组时，先运行 `mcmod set cf-key <key>` 配置 API 密钥。
`mcmod lock` 将依赖写入 `locks/dependencies/`；`mcmod build` 将 ZIP
写入 `releases/`。

更多用法见 [packspec 格式](./docs/001-spec.md)和[命令说明](./docs/002-cli-overview.md)。

`mcmod build` 会检查依赖版本和 Mod 声明的互斥关系。启动游戏前，请查看内嵌 JAR
重复类、缺失类引用和 Mixin 冲突的警告。
