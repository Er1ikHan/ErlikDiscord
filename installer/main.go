package main

import (
	"flag"
	"os"
)

func main() {
	switcher := flag.Bool("switcher", false, "Run floating Phoenix switcher bar")
	install := flag.Bool("install", false, "Install Vencord-Phoenix into Discord")
	restore := flag.Bool("restore", false, "Restore Discord to clean original state")
	restoreAll := flag.Bool("restore-all", false, "Restore clean Discord and remove VencordPhoenix folder")
	launchVencord := flag.Bool("launch-vencord", false, "Switch to Vencord Discord")
	launchClean := flag.Bool("launch-clean", false, "Restore clean Discord and launch it")
	launchPhoenix := flag.Bool("launch-phoenix", false, "Launch Phoenix with switcher")
	noLaunch := flag.Bool("no-launch", false, "Do not launch Discord after install/restore")
	flag.Parse()

	switch {
	case *switcher:
		runSwitcherGUI()
	case *install:
		if err := InstallVencord(!*noLaunch); err != nil {
			messageBox(0, "Vencord Phoenix Installer", err.Error(), 0x10)
			os.Exit(1)
		}
	case *restoreAll:
		if err := RestoreCleanDiscord(true, !*noLaunch); err != nil {
			messageBox(0, "Vencord Phoenix Restorer", err.Error(), 0x10)
			os.Exit(1)
		}
	case *restore:
		if err := RestoreCleanDiscord(false, !*noLaunch); err != nil {
			messageBox(0, "Vencord Phoenix Restorer", err.Error(), 0x10)
			os.Exit(1)
		}
	case *launchVencord:
		if err := LaunchVencordDiscord(); err != nil {
			messageBox(0, "Vencord Phoenix", err.Error(), 0x10)
			os.Exit(1)
		}
	case *launchClean:
		if err := RestoreCleanDiscord(false, true); err != nil {
			messageBox(0, "Vencord Phoenix", err.Error(), 0x10)
			os.Exit(1)
		}
	case *launchPhoenix:
		if err := LaunchPhoenixWithSwitcher(true); err != nil {
			messageBox(0, "Vencord Phoenix", err.Error(), 0x10)
			os.Exit(1)
		}
	default:
		runManagerGUI()
	}
}
