// АВР Бухгалтерия — открывает приложение приёмки АВР отдельным окном (Edge/Chrome в режиме приложения).
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

const appURL = "https://nurislamturgunbaev-lab.github.io/nurzaman-avr/buh/"

func browsers() []string {
	var out []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LocalAppData"} {
		b := os.Getenv(env)
		if b == "" {
			continue
		}
		out = append(out,
			filepath.Join(b, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(b, "Google", "Chrome", "Application", "chrome.exe"))
	}
	return out
}

func msg(text string) {
	u := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString("АВР Бухгалтерия")
	u.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x40)
}

func main() {
	prof := filepath.Join(os.Getenv("LocalAppData"), "NurzamanBuh")
	for _, b := range browsers() {
		if _, err := os.Stat(b); err == nil {
			cmd := exec.Command(b, "--app="+appURL, "--user-data-dir="+prof, "--window-size=1400,900", "--no-first-run", "--no-default-browser-check")
			if cmd.Start() == nil {
				return
			}
		}
	}
	msg("Не найден Microsoft Edge или Google Chrome.\nУстановите один из них и запустите программу снова.")
}
