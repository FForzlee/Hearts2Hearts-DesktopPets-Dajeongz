# Hearts2Hearts Desktop Pets · Dajeongz V1.0

[简体中文](README.md)

**Hearts2Hearts (하츠투하츠)** is an eight-member South Korean girl group under SM Entertainment. The group debuted on February 24, 2025, with its first single album, *The Chase*. Its members are Jiwoo, Carmen, Yuha, Stella, Juun, A-na, Ian, and Ye-on.

**Dajeongz (다정즈)** is the fan name for the Stella and Ian pairing. It combines `Da` from Stella’s Korean name, Dahyun, and Ian’s surname, `Jeong`. This fan project turns their respective characters, Stella’s STELLNYANG and Ian’s JEONG DDANG KONG, into desktop pets.

## About the app

JEONG DDANG KONG and STELLNYANG are two Windows desktop pets. Each appears in its own transparent, always-on-top window. They look toward the mouse pointer, wave, and jump. You can drag them together or move them separately. Their animations and icons are built into the app.

## Download and run

1. Open [GitHub Releases](https://github.com/FForzlee/Hearts2Hearts-DesktopPets-Dajeongz/releases/latest) and download `Dajeongz - Windows x64.zip`.
2. Extract the ZIP and double-click `Dajeongz.exe`. The app runs on Windows 10 and 11 x64 (Intel or AMD). You do not need to install Go, Codex, or Python to run it.

To update, quit the old version from the system tray and extract the new ZIP. Starting with v0.2.1, the executable is named `Dajeongz.exe`. If an existing shortcut points to the old file, update it to the new executable’s path.

Right-click a pet or the tray icon and check **Settings → Start at sign-in** (设置 → 开机自启动). This option is off by default. When enabled, Dajeongz starts silently in the system tray when you sign in to Windows. Click the tray icon to show the pet. If you previously added a startup shortcut, press `Win + R`, open `shell:startup`, and remove the old Dajeongz shortcut first to avoid launching twice.

## Features and controls

The app’s menu labels are in Chinese. The table includes the original labels for reference.

| Feature | How it works |
| --- | --- |
| Manual launch | When you double-click the EXE, only JEONG DDANG KONG appears. STELLNYANG stays hidden. KONG waves from the right side of the primary monitor’s work area, centered vertically and 12 pixels from the right edge. |
| Display mode | Right-click and open **Show pets** (显示角色). Choose **Both** (两只一起), **Only JEONG DDANG KONG** (仅显示 JEONG DDANG KONG), or **Only STELLNYANG** (仅显示 STELLNYANG). The pet leaving waves, runs off, and fades out. When both return, press either pet during the entrance to stop them in place and drag. You can also switch directly between the two single-pet modes. |
| Mouse interaction | When the pointer comes near, each pet looks toward it in one of 16 directions. STELLNYANG’s hood, ears, and musical-note accessory turn with its head. Click either pet to make it wave immediately. With both visible, an idle companion has a 30% chance to look over, pause for about 300 ms, and wave back once. Both share an 8-second reply cooldown. Drags and menu actions do not trigger replies. |
| Drag and lock | Hold the left mouse button to drag a pet. It plays a running animation in the direction of movement. **Lock both pets together** (锁定两只桌宠) is on by default and applies in two-pet mode. You can drag a single pet independently and your lock setting carries over when both return. |
| Snap to the screen edges | Drag to any corner or to the midpoint of the left or right edge of the monitor under the pointer. The window sits 12 pixels from the side of the work area, clear of the taskbar. The middle positions center the window vertically. The top corners leave 12 pixels above the window, and the bottom corners leave 24 pixels below. A locked pair snaps as a group. In single-pet mode or with locking off, only the pet you drag snaps. |
| Engage or release a snap | The window or group snaps when it comes within 32 pixels of the target on both axes. Pull inward by more than 48 pixels to release. At either midpoint you can also drag up or down by more than 48 pixels. Drag back toward the target to snap again. |
| Align the pets | With locking off, drag one pet nearly level with its companion to line up their feet, or close to the same vertical line to align their centers. Snapping to the screen edges takes priority. |
| Reset positions | Right-click and select **Reset positions** (重置位置). In two-pet mode, both pets return to the lower-right corner of the primary monitor and lock together again, with KONG on the left and STELLNYANG on the right. A single pet returns to the lower-right corner of its current monitor. |
| Monitor changes | If a monitor is disconnected or the work area shrinks, pets left off-screen return to a visible work area. |
| Idle | The pets stay still most of the time and blink roughly every 9–14 seconds. |
| Random actions | Both pets share a 20-second action interval. When both are idle, there is a 10% chance they will nod to each other. Otherwise a visible idle pet waves, jumps, waits, cheers, stretches, or peeks. |
| Manual actions | Right-click a pet to play an action or return to idle. **Stretch** (伸懒腰) takes about 1.6 seconds. **Peek** (探头张望) takes about 1.4 seconds and alternates sides. **Wait** (等待) and **Cheer** (加油) each last 10 seconds. |
| Nod to each other | In two-pet mode, select **Nod to each other** (相视点头). Both pets look at each other in place. The one you clicked nods first, and its partner follows about 200 ms later. The sequence lasts about 1.5 seconds. Click, drag, or open a pet’s menu to interrupt it. |
| Hide and show | **Quickly left-click the same pet three times** to hide both pets on the third release. This also works in single-pet mode. You can also right-click and select **Hide temporarily** (暂时隐藏). Animations pause while hidden. Click the tray icon or right-click it and select **Show desktop pets** (显示桌宠) to restore the current display mode and restart the random-action countdown. If the icon is hidden, click the taskbar’s `^` first. |
| Quit | Select **Quit desktop pets** (退出桌宠) from either pet’s context menu or the system tray menu. |

## Source and assets

These files are in `Dajeongz/source/`.

| File | Purpose |
| --- | --- |
| `main_windows.go` | Window, menu, tray, dragging, and animation logic |
| `startup_windows.go` | Start-at-sign-in menu and Windows startup entry for the current user |
| `kong-desktop.png` | JEONG DDANG KONG animation frames |
| `stellnyang.png` | STELLNYANG animation frames |
| `kong-daily.png`, `stell-daily.png` | Each pet’s stretch, peek, and nod frames |
| `daily_windows.go` | Daily action timings and paired nods |
| `kong.ico` | Windows icon source file |
| `kong_windows_amd64.syso` | Icon resource embedded in the EXE during linking |
| `build.cmd` | Local Windows build script |

The app calls the Win32 API from Go and uses `UpdateLayeredWindow` to draw the transparent windows. A separate window handles the tray menu. While running, the app periodically refreshes the visible pet windows and requests that they stay on top.

## Build from source

1. Install Go 1.24 or later, then reopen Command Prompt.
2. On Windows, open `Dajeongz/source`, quit the desktop pets if they’re running, and run `build.cmd`.
3. When the build finishes, double-click `Dajeongz.exe` in the parent folder.

To customize behavior, edit `automaticActionInterval` (time between random actions) or `lookRadius` (how close the pointer must be for a pet to look toward it) in `main_windows.go`, then rebuild. The `replyChance`, `replyPause`, and `replyCooldown` constants control the chance, pause, and cooldown for companion replies.

The release EXE was built on Windows for x64 using `build.cmd`.
