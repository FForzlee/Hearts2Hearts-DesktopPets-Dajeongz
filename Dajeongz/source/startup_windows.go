package main

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

const (
	trayArgument = "--tray"
	runKey       = `Software\Microsoft\Windows\CurrentVersion\Run`
	maxRunChars  = 260
)

var (
	shlwapi       = syscall.NewLazyDLL("shlwapi.dll")
	shGetValue    = shlwapi.NewProc("SHGetValueW")
	shSetValue    = shlwapi.NewProc("SHSetValueW")
	shDeleteValue = shlwapi.NewProc("SHDeleteValueW")
)

// The current user's Run entry is the setting. Reading it never creates a key.
type startupEntry struct {
	key, name, command string
}

func currentStartupEntry() (startupEntry, error) {
	exe, err := os.Executable()
	if err != nil {
		return startupEntry{}, err
	}
	return startupEntry{runKey, "Dajeongz", `"` + exe + `" ` + trayArgument}, nil
}

func (e startupEntry) enabled() (bool, error) {
	var kind uint32
	var data [maxRunChars + 1]uint16
	size := uint32(unsafe.Sizeof(data))
	status, _, _ := shGetValue.Call(syscall.HKEY_CURRENT_USER,
		uintptr(unsafe.Pointer(utf16(e.key))), uintptr(unsafe.Pointer(utf16(e.name))),
		uintptr(unsafe.Pointer(&kind)), uintptr(unsafe.Pointer(&data[0])), uintptr(unsafe.Pointer(&size)))
	switch syscall.Errno(status) {
	case syscall.ERROR_FILE_NOT_FOUND, syscall.ERROR_PATH_NOT_FOUND:
		return false, nil
	case 0:
		if kind != syscall.REG_SZ || !strings.EqualFold(syscall.UTF16ToString(data[:]), e.command) {
			return false, fmt.Errorf("已有同名启动项指向其他命令，请先检查 Windows 启动项。")
		}
		return true, nil
	default:
		return false, syscall.Errno(status)
	}
}

func (e startupEntry) toggle() error {
	enabled, err := e.enabled()
	if err != nil {
		return err
	}
	key, name := utf16(e.key), utf16(e.name)
	var status uintptr
	if enabled {
		status, _, _ = shDeleteValue.Call(syscall.HKEY_CURRENT_USER,
			uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(name)))
	} else {
		data := syscall.StringToUTF16(e.command)
		if len(data)-1 > maxRunChars {
			return fmt.Errorf("启动命令过长，请将程序移至路径较短的文件夹。")
		}
		status, _, _ = shSetValue.Call(syscall.HKEY_CURRENT_USER,
			uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(name)), syscall.REG_SZ,
			uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)*2))
	}
	if status != 0 {
		return syscall.Errno(status)
	}
	return nil
}

func appendSettingsMenu(menu uintptr) {
	submenu, _, _ := createPopupMenu.Call()
	if submenu == 0 {
		return
	}
	var flags uintptr
	if entry, err := currentStartupEntry(); err == nil {
		if enabled, _ := entry.enabled(); enabled {
			flags = 0x0008 // MF_CHECKED
		}
	}
	appendMenuLabel(submenu, flags, menuAutoStart, "开机自启动")
	if !appendMenuLabel(menu, 0x0010, submenu, "设置") { // MF_POPUP
		destroyMenu.Call(submenu)
	}
}

func toggleAutoStart(owner uintptr) {
	entry, err := currentStartupEntry()
	if err == nil {
		err = entry.toggle()
	}
	if err != nil {
		showWarning(owner, "无法更改开机自启动设置。\n\n"+err.Error())
	}
}
