package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	coreFolderName          = "ErlikDiscordCore"
	legacyCoreFolderName    = "VencordPhoenixCore"
	phoenixFolderName       = "ErlikDiscordPhoenix"
	legacyPhoenixFolderName = "VencordPhoenix"
	companionExeName        = "ErlikDiscord.exe"
)

// Required by Discord Phoenix's DISCORD_LAUNCHER_PATH capability handshake
var discordLauncherCapabilityMarker = "discord-launcher-capability-version=2;"

var embeddedPayloadNames = []string{
	"patcher.js",
	"preload.js",
	"renderer.js",
	"renderer.css",
}

type PhoenixMeta struct {
	Version    string `json:"version"`
	Arch       string `json:"arch"`
	Executable string `json:"executable"`
	PatchedAt  string `json:"patchedAt"`
}

type SystemStatus struct {
	DiscordFound     bool
	DiscordDir       string
	DiscordBranch    string
	VencordInjected  bool
	PhoenixInstalled bool
	PhoenixDir       string
	PhoenixExe       string
	PhoenixVersion   string
}

func getCoreDir() string {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		home, _ := os.UserHomeDir()
		appData = filepath.Join(home, "AppData", "Roaming")
	}
	return filepath.Join(appData, coreFolderName)
}

func getLegacyCoreDir() string {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		home, _ := os.UserHomeDir()
		appData = filepath.Join(home, "AppData", "Roaming")
	}
	return filepath.Join(appData, legacyCoreFolderName)
}

func getPhoenixDir() string {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		home, _ := os.UserHomeDir()
		localAppData = filepath.Join(home, "AppData", "Local")
	}
	primary := filepath.Join(localAppData, phoenixFolderName)
	legacy := filepath.Join(localAppData, legacyPhoenixFolderName)
	if _, err := os.Stat(primary); err == nil {
		return primary
	}
	if _, err := os.Stat(legacy); err == nil {
		return legacy
	}
	return primary
}

func findDiscordRoots() []struct {
	Branch string
	Dir    string
} {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		return nil
	}
	candidates := []struct {
		Branch string
		Name   string
	}{
		{"Discord Stable", "Discord"},
		{"Discord PTB", "DiscordPTB"},
		{"Discord Canary", "DiscordCanary"},
	}
	var found []struct {
		Branch string
		Dir    string
	}
	for _, c := range candidates {
		dir := filepath.Join(localAppData, c.Name)
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			if len(findAppResourceDirs(dir)) > 0 {
				found = append(found, struct {
					Branch string
					Dir    string
				}{Branch: c.Branch, Dir: dir})
			}
		}
	}
	return found
}

func findAppResourceDirs(discordDir string) []string {
	entries, err := os.ReadDir(discordDir)
	if err != nil {
		return nil
	}
	var dirs []string
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "app-") {
			continue
		}
		resDir := filepath.Join(discordDir, entry.Name(), "resources")
		if info, err := os.Stat(resDir); err == nil && info.IsDir() {
			dirs = append(dirs, resDir)
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(dirs)))
	return dirs
}

func findPhoenixExe() (string, string, *PhoenixMeta) {
	dir := getPhoenixDir()
	var meta *PhoenixMeta
	if raw, err := os.ReadFile(filepath.Join(dir, ".vencord-phoenix.json")); err == nil {
		var m PhoenixMeta
		if json.Unmarshal(raw, &m) == nil {
			meta = &m
		}
	}
	for _, name := range []string{"DiscordDevelopment.exe", "Discord.exe"} {
		full := filepath.Join(dir, name)
		if info, err := os.Stat(full); err == nil && !info.IsDir() {
			return dir, full, meta
		}
	}
	return dir, "", meta
}

func DetectStatus() SystemStatus {
	st := SystemStatus{}
	roots := findDiscordRoots()
	if len(roots) > 0 {
		st.DiscordFound = true
		st.DiscordBranch = roots[0].Branch
		st.DiscordDir = roots[0].Dir
		for _, resDir := range findAppResourceDirs(roots[0].Dir) {
			if _, err := os.Stat(filepath.Join(resDir, "_app.asar")); err == nil {
				st.VencordInjected = true
				break
			}
			if _, err := os.Stat(filepath.Join(resDir, "app", "index.js")); err == nil {
				st.VencordInjected = true
				break
			}
		}
	}
	pDir, pExe, meta := findPhoenixExe()
	st.PhoenixDir = pDir
	if pExe != "" {
		st.PhoenixInstalled = true
		st.PhoenixExe = pExe
		if meta != nil {
			st.PhoenixVersion = meta.Version
		}
	}
	return st
}

func isProcessRunning(exeName string) bool {
	snap, _, _ := procCreateToolhelp32Snapshot.Call(th32csSnapProcess, 0)
	if snap == ^uintptr(0) || snap == 0 {
		return false
	}
	defer procCloseHandle.Call(snap)

	var pe processEntry32W
	pe.DwSize = uint32(unsafe.Sizeof(pe))
	r, _, _ := procProcess32FirstW.Call(snap, uintptr(unsafe.Pointer(&pe)))
	for r != 0 {
		name := syscall.UTF16ToString(pe.SzExeFile[:])
		if strings.EqualFold(name, exeName) {
			return true
		}
		r, _, _ = procProcess32NextW.Call(snap, uintptr(unsafe.Pointer(&pe)))
	}
	return false
}

func isPhoenixRunning() bool {
	return isProcessRunning("DiscordDevelopment.exe")
}

func killProcessAndWait(exeName string) {
	if !isProcessRunning(exeName) {
		return
	}
	cmd := exec.Command("taskkill", "/F", "/IM", exeName)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	_ = cmd.Run()

	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		if !isProcessRunning(exeName) {
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
}

func buildVencordAsar(patcherPath string) ([]byte, error) {
	escapedPath, err := json.Marshal(patcherPath)
	if err != nil {
		return nil, err
	}
	indexJS := []byte(fmt.Sprintf("require(%s)", string(escapedPath)))
	packageJSON := []byte("{\n\t\"name\": \"discord\",\n\t\"main\": \"index.js\"\n}")

	headerObj := map[string]any{
		"files": map[string]any{
			"index.js": map[string]any{
				"size":   len(indexJS),
				"offset": "0",
			},
			"package.json": map[string]any{
				"size":   len(packageJSON),
				"offset": fmt.Sprintf("%d", len(indexJS)),
			},
		},
	}
	headerJSON, err := json.Marshal(headerObj)
	if err != nil {
		return nil, err
	}

	padLen := (4 - (len(headerJSON) % 4)) % 4
	paddedJSONLen := len(headerJSON) + padLen

	out := make([]byte, 0, 16+paddedJSONLen+len(indexJS)+len(packageJSON))
	var hdr [16]byte
	binary.LittleEndian.PutUint32(hdr[0:4], 4)
	binary.LittleEndian.PutUint32(hdr[4:8], uint32(paddedJSONLen+8))
	binary.LittleEndian.PutUint32(hdr[8:12], uint32(paddedJSONLen+4))
	binary.LittleEndian.PutUint32(hdr[12:16], uint32(len(headerJSON)))

	out = append(out, hdr[:]...)
	out = append(out, headerJSON...)
	for i := 0; i < padLen; i++ {
		out = append(out, 0)
	}
	out = append(out, indexJS...)
	out = append(out, packageJSON...)
	return out, nil
}

func copySelfTo(targetPath string) error {
	selfPath, err := os.Executable()
	if err != nil {
		return err
	}
	selfAbs, _ := filepath.Abs(selfPath)
	targetAbs, _ := filepath.Abs(targetPath)
	if strings.EqualFold(selfAbs, targetAbs) {
		return nil
	}

	src, err := os.Open(selfAbs)
	if err != nil {
		return err
	}
	defer src.Close()

	tmp := targetAbs + ".tmp"
	dst, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := dst.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	_ = os.Remove(targetAbs)
	return os.Rename(tmp, targetAbs)
}

func launchStandardDiscord(discordDir string) error {
	updateExe := filepath.Join(discordDir, "Update.exe")
	if info, err := os.Stat(updateExe); err == nil && !info.IsDir() {
		exeName := filepath.Base(discordDir) + ".exe"
		if strings.EqualFold(filepath.Base(discordDir), "Discord") {
			exeName = "Discord.exe"
		}
		cmd := exec.Command(updateExe, "--processStart", exeName)
		cmd.Dir = discordDir
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000008}
		return cmd.Start()
	}

	for _, resDir := range findAppResourceDirs(discordDir) {
		appDir := filepath.Dir(resDir)
		for _, candidate := range []string{"Discord.exe", "DiscordPTB.exe", "DiscordCanary.exe"} {
			exe := filepath.Join(appDir, candidate)
			if info, err := os.Stat(exe); err == nil && !info.IsDir() {
				cmd := exec.Command(exe)
				cmd.Dir = appDir
				cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000008}
				return cmd.Start()
			}
		}
	}
	return errors.New("Discord çalıştırılabilir dosyası bulunamadı")
}

func InstallVencord(launchAfter bool) error {
	roots := findDiscordRoots()
	if len(roots) == 0 {
		return errors.New("Sistemde Discord kurulumu bulunamadı (%LOCALAPPDATA%\\Discord)")
	}

	killProcessAndWait("Discord.exe")
	killProcessAndWait("DiscordPTB.exe")
	killProcessAndWait("DiscordCanary.exe")

	coreDir := getCoreDir()
	if err := os.MkdirAll(coreDir, 0o755); err != nil {
		return fmt.Errorf("çekirdek klasör oluşturulamadı: %w", err)
	}

	for _, name := range embeddedPayloadNames {
		data, err := embeddedFiles.ReadFile("embedded/" + name)
		if err != nil {
			return fmt.Errorf("gömülü dosya okunamadı (%s): %w", name, err)
		}
		if err := os.WriteFile(filepath.Join(coreDir, name), data, 0o644); err != nil {
			return fmt.Errorf("dosya yazılamadı (%s): %w", name, err)
		}
	}

	_ = copySelfTo(filepath.Join(coreDir, companionExeName))

	// Clean up legacy VencordPhoenixCore payload files if present
	legacyDir := getLegacyCoreDir()
	for _, name := range embeddedPayloadNames {
		_ = os.Remove(filepath.Join(legacyDir, name))
	}

	patcherPath := filepath.Join(coreDir, "patcher.js")
	asarBytes, err := buildVencordAsar(patcherPath)
	if err != nil {
		return err
	}

	for _, root := range roots {
		for _, resDir := range findAppResourceDirs(root.Dir) {
			appAsar := filepath.Join(resDir, "app.asar")
			backupAsar := filepath.Join(resDir, "_app.asar")
			_ = os.RemoveAll(filepath.Join(resDir, "app"))

			if _, err := os.Stat(backupAsar); os.IsNotExist(err) {
				if info, err := os.Stat(appAsar); err == nil && info.Size() > 10240 {
					if err := os.Rename(appAsar, backupAsar); err != nil {
						return fmt.Errorf("app.asar yedeklenemedi (%s): %w", resDir, err)
					}
				}
			}

			if err := os.WriteFile(appAsar, asarBytes, 0o644); err != nil {
				return fmt.Errorf("Vencord app.asar yazılamadı (%s): %w", resDir, err)
			}
		}
	}

	if launchAfter {
		return launchStandardDiscord(roots[0].Dir)
	}
	return nil
}

func RestoreCleanDiscord(removePhoenix bool, launchAfter bool) error {
	roots := findDiscordRoots()
	if len(roots) == 0 {
		return errors.New("Sistemde Discord kurulumu bulunamadı")
	}

	killProcessAndWait("Discord.exe")
	killProcessAndWait("DiscordPTB.exe")
	killProcessAndWait("DiscordCanary.exe")
	killProcessAndWait("DiscordDevelopment.exe")

	for _, root := range roots {
		for _, resDir := range findAppResourceDirs(root.Dir) {
			appAsar := filepath.Join(resDir, "app.asar")
			backupAsar := filepath.Join(resDir, "_app.asar")
			_ = os.RemoveAll(filepath.Join(resDir, "app"))

			if info, err := os.Stat(backupAsar); err == nil && !info.IsDir() {
				_ = os.Remove(appAsar)
				if err := os.Rename(backupAsar, appAsar); err != nil {
					return fmt.Errorf("orijinal _app.asar geri yüklenemedi (%s): %w", resDir, err)
				}
			}
		}
	}

	coreDir := getCoreDir()
	for _, name := range embeddedPayloadNames {
		_ = os.Remove(filepath.Join(coreDir, name))
	}
	legacyDir := getLegacyCoreDir()
	for _, name := range embeddedPayloadNames {
		_ = os.Remove(filepath.Join(legacyDir, name))
	}

	if removePhoenix {
		localAppData := os.Getenv("LOCALAPPDATA")
		if localAppData != "" {
			_ = os.RemoveAll(filepath.Join(localAppData, phoenixFolderName))
			_ = os.RemoveAll(filepath.Join(localAppData, legacyPhoenixFolderName))
		}
	}

	if launchAfter {
		return launchStandardDiscord(roots[0].Dir)
	}
	return nil
}

func LaunchVencordDiscord() error {
	roots := findDiscordRoots()
	if len(roots) == 0 {
		return errors.New("Discord kurulumu bulunamadı")
	}
	killProcessAndWait("DiscordDevelopment.exe")

	st := DetectStatus()
	if !st.VencordInjected {
		return InstallVencord(true)
	}
	return launchStandardDiscord(roots[0].Dir)
}

func LaunchPhoenixWithTray(closeDiscord bool) error {
	pDir, pExe, _ := findPhoenixExe()
	if pExe == "" {
		return errors.New("Phoenix henüz kurulmamış. Önce Vencord > Ayarlar > Deneyimler > Phoenix sekmesinden Phoenix'i kurun")
	}

	if closeDiscord {
		killProcessAndWait("Discord.exe")
	}

	companionPath := filepath.Join(getCoreDir(), companionExeName)
	if _, err := os.Stat(companionPath); err != nil {
		if self, sErr := os.Executable(); sErr == nil {
			companionPath = self
		}
	}

	cmd := exec.Command(pExe)
	cmd.Dir = pDir
	cmd.Env = append(
		os.Environ(),
		"DISCORD_LAUNCHER_PATH="+companionPath,
		fmt.Sprintf("DISCORD_LAUNCHER_INVOKED_AT_MS=%d", time.Now().UnixMilli()),
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000008}
	if err := cmd.Start(); err != nil {
		return err
	}

	sw := exec.Command(companionPath, "--tray")
	sw.Dir = filepath.Dir(companionPath)
	sw.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000008}
	_ = sw.Start()
	return nil
}

func OpenManagerProcess() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exePath)
	cmd.Dir = filepath.Dir(exePath)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000008}
	return cmd.Start()
}
