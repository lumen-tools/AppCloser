//go:build !gui

package main

import (
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"fyne.io/systray"
)

// runTray shows the tray icon and monitors. It uses no GUI toolkit, so it
// stays small; the settings window is a separate process.
func runTray(openSettings bool) {
	if !instanceLock("tray", func(msg string) {
		switch msg {
		case "show":
			openSettingsWindow()
		case "quit":
			quitTray()
		} // other messages (e.g. "ping") only check that the tray runs
	}) {
		// Already running: just open the settings window there.
		sendInstance("tray", "show")
		return
	}
	loadConfig()
	// Monitoring must not depend on the tray icon (e.g. a taskbar that is not
	// ready yet at login), so it starts first.
	go runMonitor(sendNotification, reloadIfChanged, true, externalMonitorActive)
	if autostartEnabled() {
		ensureBackground()
	}
	if openSettings {
		openSettingsWindow()
	}
	// A click on the icon opens the settings window; on macOS a click on a
	// menu bar item opens its menu, as usual there. This must be set before
	// systray.Run: on Linux the library tells the panel whether a click opens
	// the menu (ItemIsMenu) right at start, in parallel to trayReady, so
	// setting it there made a left click open the menu instead most of the
	// time.
	if runtime.GOOS != "darwin" {
		systray.SetOnTapped(openSettingsWindow)
	}
	systray.Run(trayReady, nil)
	// Only reached if the tray icon could not be created: keep monitoring.
	select {}
}

func trayReady() {
	paused := snapshot().Paused
	setTrayIcon(paused)
	systray.SetTooltip("AppCloser")
	mOpen := systray.AddMenuItem("Open settings", "")
	mPause := systray.AddMenuItemCheckbox("Pause monitoring", "", paused)
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit AppCloser", "")

	go func() {
		for {
			select {
			case <-mOpen.ClickedCh:
				openSettingsWindow()
			case <-mPause.ClickedCh:
				updateConfig(func(c *Config) { c.Paused = !c.Paused })
			case <-mQuit.ClickedCh:
				quitTray()
			}
		}
	}()

	// Keep icon and menu in sync with changes made in the settings window.
	go func() {
		for range time.Tick(time.Second) {
			reloadIfChanged()
			if p := snapshot().Paused; p != paused {
				paused = p
				setTrayIcon(p)
				if p {
					mPause.Check()
				} else {
					mPause.Uncheck()
				}
			}
		}
	}()
}

func openSettingsWindow() {
	// Windows: take the foreground right that the click on the tray icon gave
	// to this process, pass it on to the settings process, and raise the
	// settings window from here as well (only this process surely may).
	claimForeground()
	allowForeground()
	defer raiseSettingsWindow()
	if sendInstance("settings", "show") {
		return
	}
	// A double-click reports two clicks. If the settings process started by
	// the first one is still starting up (it cannot receive messages yet), do
	// not start a second one: the window opens by itself once it is ready.
	settingsMu.Lock()
	defer settingsMu.Unlock()
	if settingsStarting && time.Since(settingsStartedAt) < 10*time.Second {
		return
	}
	cmd := exec.Command(exePath(settingsExe))
	cmd.Env = origEnv
	if cmd.Start() == nil {
		settingsStarting, settingsStartedAt = true, time.Now()
		go func() {
			cmd.Wait()
			settingsMu.Lock()
			settingsStarting = false
			settingsMu.Unlock()
		}()
	}
}

var (
	settingsMu        sync.Mutex
	settingsStarting  bool // a settings process started by the tray still runs
	settingsStartedAt time.Time
)

func quitTray() {
	stopBackground()
	sendInstance("settings", "quit")
	systray.Quit()
	endAll()
	os.Exit(0)
}
