# Wax Heads 简体中文补丁

Steam 版《Wax Heads》非官方简体中文补丁。译文依据英文原版制作，保留原版标题画面，乐队和专辑名称尽量与封套对应。无需安装 Python 或 Go。

[下载最新安装器](https://github.com/aspi-rin/wax-heads-zh/releases/latest) · [术语与翻译风格](data/glossary.md)

| 系统 | 下载 | 验证情况 |
| --- | --- | --- |
| macOS · Apple Silicon | [Mac 安装器 ZIP](https://github.com/aspi-rin/wax-heads-zh/releases/latest/download/WaxHeads-zh-installer-macos-arm64.zip) | Steam 1.0.7，Build 26411456 |
| Windows · x64 | [Windows 安装器 EXE](https://github.com/aspi-rin/wax-heads-zh/releases/latest/download/WaxHeads-zh-installer.exe) | 实验版，需要相同资源版本的独立 PCK，尚未实机验证 |

## 安装与还原

1. 退出游戏。使用已有的正版 Steam 安装，留出约 2 GB 可用空间。
2. Mac 用户解压后双击安装器，程序默认查找 Steam 主库。程序未经 Apple 公证。Windows 用户把 EXE 放进含有游戏独立 PCK 文件的目录，再双击运行。
3. 输入 `1` 并回车安装。看到安装完成后，从 Steam 启动游戏。每次启动默认选择简体中文。
4. 想还原时，再次运行同一个安装器，输入 `2` 并回车。

已安装此前 Echo 版的玩家可直接使用本安装器还原。若当前已是完整重译版，无需重装。游戏只有内嵌资源的 EXE 时，此安装器不适用。

安装器在本地从原版生成补丁，保留相邻的 `.waxcn-original` 原版备份和 `.waxcn-receipt` 校验记录。请保留这两个文件。所在磁盘须支持硬链接。安装器校验英文目录和计数脚本，版本不匹配会停止。还原前还会核对游戏包和备份的 SHA-256。Steam 更新导致校验失败时，请先通过 Steam 验证游戏文件，避免拿旧备份覆盖新版。

### 自定义 Steam 库

可将游戏目录或 PCK 的完整路径作为第二个参数。以下两行分别为安装和还原。

```sh
./WaxHeads-zh-installer install "/Volumes/Games/steamapps/common/Wax Heads"
./WaxHeads-zh-installer restore "/Volumes/Games/steamapps/common/Wax Heads"
```

Windows 在 PowerShell 中使用 `.\WaxHeads-zh-installer.exe install "D:\SteamLibrary\steamapps\common\Wax Heads"`，还原时将 `install` 改为 `restore`。

## 汉化范围

- 9,940 条本地化条目和 16 条额外运行时文本，覆盖界面、对白、唱片文案、小志、新闻等。保留原版美术、录音、图片内嵌文字及部分专名。
- 译文经过 AI 辅助起草及对照英文逐句重译润色。没有走完全部剧情分支，欢迎附截图和触发场景反馈错译、排版或解谜问题。
- 阅读成就按对应英文对白的词数累计，保留游戏原有判定。不会写入 Steam 成就或回填历史进度。Mac 引擎测试逐条核对了 36 份资源中的 9,404 条对白，计数全部相符，未测试实际达标弹窗。

## 从源码构建

使用 Go 1.24 或更高版本、POSIX shell、zip 和 shasum，在仓库根目录执行 `./build.sh`。脚本运行单元测试，并将两种安装器和校验文件输出到 `dist/`。构建时需要下载 Go 依赖，成品可离线运行。

- `data/zh.json` 的 lines 按特定版本英文 PO 的条目顺序排列，请勿增删或重排。extra 保存额外运行时文本键与译文，words 保存计数映射。
- `catalog.go` 在安装时从玩家本机读取英文目录并生成 Godot 的 MO 文件。仓库不附带完整英文目录、游戏包、字体或音频。
- `patch.go` 处理资源包和阅读计数，`data/reader.gd` 注册中文资源和系统字体回退，`main.go` 负责命令行、备份和还原。

本项目与游戏开发商、发行商无隶属关系。游戏及相关素材权利归各自权利人所有。
