# Hearts2Hearts Desktop Pets · Dajeongz

[简体中文](README.md)

**Hearts2Hearts (하츠투하츠)** is an eight-member South Korean girl group under SM Entertainment. The group debuted on February 24, 2025, with its first single album, *The Chase*. Its members are Jiwoo, Carmen, Yuha, Stella, Juun, A-na, Ian, and Ye-on.

**Dajeongz (다정즈)** is the fan name for the Stella and Ian pairing. It combines `Da` from Stella’s Korean name, Dahyun, and Ian’s surname, `Jeong`. This fan project turns their respective characters, Stella’s STELLNYANG and Ian’s JEONG DDANG KONG, into desktop pets.

## About the app

JEONG DDANG KONG and STELLNYANG are two Windows desktop pets. Each appears in its own transparent, always-on-top window. They look toward the mouse pointer, wave, and jump. You can drag them together or move them separately. Their animations and icons are built into the app.

## Download and run

1. Open [GitHub Releases](https://github.com/FForzlee/Hearts2Hearts-DesktopPets-Dajeongz/releases/latest) and download `JEONG DDANG KONG - Windows x64.zip`.
2. Extract the ZIP and double-click `JEONG DDANG KONG.exe`. The app runs on Windows 10 and 11 x64 (Intel or AMD). You do not need to install Go, Codex, or Python to run it.

To update, quit the old version from the system tray and replace the existing EXE. Any startup shortcut will still work as long as the file path stays the same.

To launch the app when you sign in to Windows, create a shortcut to the EXE, press `Win + R`, enter `shell:startup`, and move the shortcut into the folder that opens.

## Features and controls

The app’s menu labels are in Chinese. The table includes the original labels for reference.

| Feature | How it works |
| --- | --- |
| Launch with both pets | Both pets appear in the lower-right corner and play a welcome animation. Drag either pet during startup to interrupt the animation. |
| Display mode | Right-click and open **Show pets** (显示角色). Choose **Both** (两只一起), **Only JEONG DDANG KONG** (仅显示 JEONG DDANG KONG), or **Only STELLNYANG** (仅显示 STELLNYANG). The pet leaving waves, runs off, and fades out. When you return to both, the other pet runs into view beside the one already on screen. You can also switch directly between the two single-pet modes. |
| Mouse interaction | When the pointer comes near, each pet looks toward it in one of 16 directions. STELLNYANG’s hood, ears, and musical-note accessory turn with its head. Click either pet to make it wave immediately. With both visible, an idle companion has a 30% chance to look over, pause for about 300 ms, and wave back once. Both share an 8-second reply cooldown. Drags and menu actions do not trigger replies. |
| Drag and lock | Hold the left mouse button to drag a pet. It plays a running animation in the direction of movement. **Lock both pets together** (锁定两只桌宠) is on by default and applies in two-pet mode. You can drag a single pet independently and your lock setting carries over when both return. |
| Snap into alignment | With both pets visible, turn off locking to drag them separately. Their feet snap into alignment when nearly level, and their centers snap into alignment when nearly on the same vertical line. |
| Reset positions | Right-click and select **Reset positions** (重置位置). With both pets visible, this returns them to their startup positions and locks them together again. In single-pet mode, it returns the visible pet to its startup position. |
| Idle | The pets stay still most of the time and blink roughly every 9–14 seconds. |
| Random actions | Both pets share a 20-second action interval. When idle, the app randomly chooses a visible pet to wave, jump, wait, cheer, or look dejected. |
| Manual actions | Right-click to select **Return to idle** (恢复待机), **Wave** (挥手), **Jump** (跳一下), **Wait** (等待), **Cheer** (加油), or **Look dejected** (沮丧). The last three run for 10 seconds each. |
| Hide and show | Right-click and select **Hide temporarily** (暂时隐藏) to pause animations while the pets are hidden. Click the tray icon or right-click it and select **Show desktop pets** (显示桌宠) to restore the current display mode and restart the random-action countdown. If the icon is hidden, click the taskbar’s `^` first. |
| Quit | Select **Quit desktop pets** (退出桌宠) from either pet’s context menu or the system tray menu. |

## Source and assets

These files are in `JEONG DDANG KONG - Windows x64/source/`.

| File | Purpose |
| --- | --- |
| `main_windows.go` | Window, menu, tray, dragging, and animation logic |
| `kong-desktop.png` | JEONG DDANG KONG animation frames |
| `stellnyang.png` | STELLNYANG animation frames |
| `kong.ico` | Windows icon source file |
| `kong_windows_amd64.syso` | Icon resource embedded in the EXE during linking |
| `build.cmd` | Local Windows build script |

The app calls the Win32 API from Go and uses `UpdateLayeredWindow` to draw the transparent windows. A separate window handles the tray menu. While running, the app periodically refreshes the visible pet windows and requests that they stay on top.

## Build from source

1. Install Go 1.24 or later, then reopen Command Prompt.
2. On Windows, open `JEONG DDANG KONG - Windows x64/source`, quit the desktop pets if they’re running, and run `build.cmd`.
3. When the build finishes, double-click `JEONG DDANG KONG.exe` in the parent folder.

To customize behavior, edit `automaticActionInterval` (time between random actions) or `lookRadius` (how close the pointer must be for a pet to look toward it) in `main_windows.go`, then rebuild. The `replyChance`, `replyPause`, and `replyCooldown` constants control the chance, pause, and cooldown for companion replies.

The release EXE was cross-compiled for Windows x64 on Linux. The build and ZIP contents were checked. Desktop interactions have yet to be tested on Windows.
