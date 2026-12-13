package main

import (
	"flag"
	"os"
	"strings"
)

func main() {
	// Keep Phoenix launcher capability marker embedded in binary
	if os.Getenv("ERLIK_CHECK_CAP") == "1" {
		_, _ = os.Stdout.WriteString(discordLauncherCapabilityMarker)
		return
	}

	tray := flag.Bool("tray", false, "Run invisible System Tray helper while Phoenix is active")
	distribution := flag.String("distribution", "", "Discord launcher handoff distribution (app/phoenix)")
	install := flag.Bool("install", false, "Install ErlikDiscord into Discord")
	restore := flag.Bool("restore", false, "Restore Discord to clean original state")
	restoreAll := flag.Bool("restore-all", false, "Restore clean Discord and remove Phoenix folder")
	launchVencord := flag.Bool("launch-vencord", false, "Switch to ErlikDiscord (Vencord)")
	launchClean := flag.Bool("launch-clean", false, "Restore clean Discord and launch it")
	launchPhoenix := flag.Bool("launch-phoenix", false, "Launch Phoenix with tray helper")
	noLaunch := flag.Bool("no-launch", false, "Do not launch Discord after install/restore")
	flag.Parse()

	switch {
	case *tray:
		runTrayHelper()
	case strings.EqualFold(*distribution, "app"):
		runSwitchPrompt()
	case strings.EqualFold(*distribution, "phoenix"):
		if err := LaunchPhoenixWithTray(false); err != nil {
			messageBox(0, "ErlikDiscord", err.Error(), 0x10)
			os.Exit(1)
		}
	case *install:
		if err := InstallVencord(!*noLaunch); err != nil {
			messageBox(0, "ErlikDiscord Installer", err.Error(), 0x10)
			os.Exit(1)
		}
	case *restoreAll:
		if err := RestoreCleanDiscord(true, !*noLaunch); err != nil {
			messageBox(0, "ErlikDiscord Restorer", err.Error(), 0x10)
			os.Exit(1)
		}
	case *restore:
		if err := RestoreCleanDiscord(false, !*noLaunch); err != nil {
			messageBox(0, "ErlikDiscord Restorer", err.Error(), 0x10)
			os.Exit(1)
		}
	case *launchVencord:
		if err := LaunchVencordDiscord(); err != nil {
			messageBox(0, "ErlikDiscord", err.Error(), 0x10)
			os.Exit(1)
		}
	case *launchClean:
		if err := RestoreCleanDiscord(false, true); err != nil {
			messageBox(0, "ErlikDiscord", err.Error(), 0x10)
			os.Exit(1)
		}
	case *launchPhoenix:
		if err := LaunchPhoenixWithTray(true); err != nil {
			messageBox(0, "ErlikDiscord", err.Error(), 0x10)
			os.Exit(1)
		}
	default:
		runManagerGUI()
	}
}
