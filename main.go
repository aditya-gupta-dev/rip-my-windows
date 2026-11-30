package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	SM_CXSCREEN = 0
	SM_CYSCREEN = 1

	IDI_ERROR       = 32513
	IDI_QUESTION    = 32514
	IDI_WARNING     = 32515
	IDI_INFORMATION = 32516
)

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	user32   = syscall.NewLazyDLL("user32.dll")

	WIN_procSetConsoleCtrlHandler = kernel32.NewProc("SetConsoleCtrlHandler")
	WIN_procGetDC                 = user32.NewProc("GetDC")
	WIN_procSetCursorPos          = user32.NewProc("SetCursorPos")
	WIN_procReleaseDC             = user32.NewProc("ReleaseDC")
	WIN_procLoadIcon              = user32.NewProc("LoadIconW")
	WIN_procDrawIcon              = user32.NewProc("DrawIcon")
	WIN_procGetSystemMetrics      = user32.NewProc("GetSystemMetrics")
	WIN_procSetProcessDPIAware    = user32.NewProc("SetProcessDPIAware")
)

func showIcons(width, height uintptr) {

	hdc, _, err := WIN_procGetDC.Call(0)
	if hdc == 0 {
		fmt.Println("GetDC failed:", err)
		return
	}
	defer WIN_procReleaseDC.Call(0, hdc)

	iconIDs := []uintptr{IDI_ERROR, IDI_QUESTION, IDI_WARNING, IDI_INFORMATION}
	icons := make([]uintptr, 0, len(iconIDs))
	for _, id := range iconIDs {
		hIcon, _, _ := WIN_procLoadIcon.Call(0, id)
		if hIcon != 0 {
			icons = append(icons, hIcon)
		}
	}

	for {
		x := uintptr(rand.Intn(int(width)))
		y := uintptr(rand.Intn(int(height)))
		icon := icons[rand.Intn(len(icons))]

		WIN_procDrawIcon.Call(hdc, x, y, icon)
	}
}

func getResolution() (uintptr, uintptr) {
	WIN_procSetProcessDPIAware.Call()

	width, _, _ := WIN_procGetSystemMetrics.Call(SM_CXSCREEN)
	height, _, _ := WIN_procGetSystemMetrics.Call(SM_CYSCREEN)

	return width, height
}

func main() {
	WIN_procSetConsoleCtrlHandler.Call(0, 1)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		for range sigChan {
		}
	}()

	width, height := getResolution()
	go func() {
		for {
			x := uintptr(rand.Intn(int(width)))
			y := uintptr(rand.Intn(int(height)))
			_, _, _ = WIN_procSetCursorPos.Call(x, y)
			time.Sleep(1500 * time.Millisecond)
		}
	}()

	chn := make(chan struct{})
	for range 6 {
		go func() {
			showIcons(width, height)
		}()
	}
	<-chn
}
