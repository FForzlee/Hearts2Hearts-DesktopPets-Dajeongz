package main

import (
	"fmt"
	"os"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestStartupCommand(t *testing.T) {
	entry, err := currentStartupEntry()
	if err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if want := `"` + exe + `" --tray`; entry.command != want {
		t.Fatalf("startup command = %q, want %q", entry.command, want)
	}
}

func TestStartupToggle(t *testing.T) {
	// Never write to the real Windows startup key during tests.
	entry := startupEntry{
		key:     fmt.Sprintf(`Software\DajeongzTest-%d-%d`, os.Getpid(), time.Now().UnixNano()),
		name:    "Dajeongz",
		command: `"C:\桌宠 Test\Dajeongz.exe" --tray`,
	}
	t.Cleanup(func() {
		shDeleteValue.Call(syscall.HKEY_CURRENT_USER, uintptr(unsafe.Pointer(utf16(entry.key))), uintptr(unsafe.Pointer(utf16(entry.name))))
		shlwapi.NewProc("SHDeleteEmptyKeyW").Call(syscall.HKEY_CURRENT_USER, uintptr(unsafe.Pointer(utf16(entry.key))))
	})
	check := func(want bool) {
		t.Helper()
		if got, err := entry.enabled(); err != nil || got != want {
			t.Fatalf("enabled = %t, %v, want %t", got, err, want)
		}
	}
	check(false)
	if err := entry.toggle(); err != nil {
		t.Fatal(err)
	}
	check(true)
	other := entry
	other.command = `"C:\Other.exe"`
	if err := other.toggle(); err == nil {
		t.Fatal("changed a different startup command")
	}
	check(true)
	if err := entry.toggle(); err != nil {
		t.Fatal(err)
	}
	check(false)
}
