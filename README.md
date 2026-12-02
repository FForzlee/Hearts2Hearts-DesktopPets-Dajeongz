# Hearts2Hearts Desktop Pets · Dajeongz

[English](README.en.md)

**Hearts2Hearts（하츠투하츠）** 是韩国 SM Entertainment 旗下的八人女子组合，于 2025 年 2 月 24 日发行首张单曲专辑《The Chase》并正式出道。成员包括 Jiwoo、Carmen、Yuha、Stella、Juun、A-na、Ian 和 Ye-on。

**Dajeongz（다정즈）** 是粉丝给成员 Stella 和 Ian 这对 CP 起的名字，取自 Stella 的韩文名 Dahyun 中的 `Da` 和 Ian 的姓氏 `Jeong`。本项目以她们各自的角色为灵感，把 Stella 的 STELLNYANG 和 Ian 的 JEONG DDANG KONG 做成了桌宠。

## 程序介绍

JEONG DDANG KONG 和 STELLNYANG 是一对 Windows 桌宠，各自显示在独立的透明置顶窗口中。它们会看向鼠标、挥手和跳跃，可以一起拖动，也可以分别摆放。动画和图标都已嵌入程序。

## 下载与运行

1. 打开 [GitHub Releases](https://github.com/FForzlee/Hearts2Hearts-DesktopPets-Dajeongz/releases/latest)，下载 `JEONG DDANG KONG - Windows x64.zip`。
2. 解压 ZIP，双击 `JEONG DDANG KONG.exe`。支持 Windows 10 和 11 x64（Intel 或 AMD），运行时无需安装 Go、Codex 或 Python。

更新时，先从系统托盘退出旧版，再替换原来的同名 EXE。只要文件路径不变，已有的开机启动快捷方式就能继续使用。

如需登录 Windows 后自动启动，给 EXE 创建快捷方式，按 `Win + R` 输入 `shell:startup`，再把快捷方式放进打开的文件夹。

## 功能与操作

| 功能 | 操作与效果 |
| --- | --- |
| 双宠启动 | 两只桌宠默认出现在桌面右下方并播放欢迎动画。启动时拖动任意一只即可打断动画。 |
| 单宠模式 | 右键勾选「仅显示 JEONG DDANG KONG」。两只会挥手告别，STELLNYANG 跑开并淡出。取消勾选后，STELLNYANG 跑回来并逐渐显现。 |
| 鼠标互动 | 鼠标靠近时，角色会从 16 个方向中选一个看过去。STELLNYANG 的头套、耳朵和音符发饰也会随头转动。单击角色可触发挥手。 |
| 拖动与锁定 | 按住鼠标左键拖动，角色会朝移动方向播放奔跑动画。「锁定两只桌宠」默认勾选，双宠模式下拖一只会带着另一只一起移动。 |
| 自动吸附 | 取消锁定后可分别拖动。两只靠近同一水平线时会对齐脚底，靠近同一竖线时会对齐中心。 |
| 重置位置 | 右键选择「重置位置」，回到本次启动时的位置，并重新锁定两只桌宠。 |
| 待机 | 大部分时间保持静止，约每 9–14 秒眨一次眼。 |
| 随机动作 | 两只共用一个 20 秒计时器。空闲时随机选一只可见角色，播放挥手、跳跃、等待、加油或沮丧中的一个动作。 |
| 手动动作 | 右键可选「恢复待机」「挥手」「跳一下」「等待」「加油」「沮丧」。等待、加油和沮丧每次播放 10 秒。 |
| 隐藏与恢复 | 右键选择「暂时隐藏」。恢复时，单击任务栏右下角的桌宠托盘图标，或右键选择「显示桌宠」。如果图标被折叠，先点任务栏上的 `^`。 |
| 退出 | 从桌宠或系统托盘的右键菜单选择「退出桌宠」。 |

## 源码与资源

以下文件位于 `JEONG DDANG KONG - Windows x64/source/`。

| 文件 | 用途 |
| --- | --- |
| `main_windows.go` | 窗口、菜单、托盘、拖动与动画逻辑 |
| `kong-desktop.png` | JEONG DDANG KONG 动画帧 |
| `stellnyang.png` | STELLNYANG 动画帧 |
| `kong.ico` | Windows 图标源文件 |
| `kong_windows_amd64.syso` | 链接时嵌入 EXE 的图标资源 |
| `build.cmd` | Windows 本地编译脚本 |

程序通过 Go 调用 Win32 API，用 `UpdateLayeredWindow` 绘制透明窗口。托盘菜单由独立窗口处理。程序运行时会定期刷新可见的桌宠窗口，并重新请求置顶。

## 本地编译

1. 安装 Go 1.24 或更新版本，然后重新打开命令提示符。
2. 在 Windows 上打开 `JEONG DDANG KONG - Windows x64/source`，退出正在运行的桌宠，然后运行 `build.cmd`。
3. 编译完成后，双击上一级目录中的 `JEONG DDANG KONG.exe`。

如需调整行为，可在 `main_windows.go` 中修改 `automaticActionInterval`（随机动作间隔）和 `lookRadius`（鼠标注视范围），然后重新编译。

发行包中的 EXE 在 Linux 上交叉编译为 Windows x64。已核对编译和压缩包内容，Windows 桌面交互尚未实机验证。
