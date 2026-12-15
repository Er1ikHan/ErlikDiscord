# ErlikDiscord

[🇹🇷 Türkçe Açıklama](#turkce-aciklama)

**ErlikDiscord** combines [Vendicated/Vencord](https://github.com/Vendicated/Vencord) and [Vendicated/DiscordPhoenixPatcher](https://github.com/Vendicated/DiscordPhoenixPatcher) on Windows into a single built-in plugin (`PhoenixPatcher`) and a standalone single-file manager (`ErlikDiscord.exe`).

---

## Important Technical Note (Vencord & Discord Phoenix)

- **Standard Discord (Electron):** ErlikDiscord (`Vencord` + all plugins + `PhoenixPatcher`) runs here.
- **Discord Phoenix (`DiscordDevelopment.exe`):** A completely separate desktop client rewritten by Discord from scratch in **Rust / GPUI** (no Electron/Chromium or V8). Therefore **Vencord JS plugins do not run inside Phoenix**; switching to Phoenix runs the pure native Rust client with Experiments unlocked.
- Switch back anytime in one click to **ErlikDiscord (Vencord)** or **100% clean Original Discord** via **Phoenix Settings → Phoenix → Switch Back**, the **ErlikDiscord System Tray** icon, or **`ErlikDiscord.exe`**.

---

## Features

- **Single-File Manager (`ErlikDiscord.exe`):**
  - Portable, dependency-free Windows utility (`go build -trimpath`).
  - Bundles the compiled Vencord distribution and installs it into Discord in one click.
  - Restores Discord to 100% clean stock state (`_app.asar` → `app.asar`) in one click.
- **Built-in `PhoenixPatcher` Plugin inside Vencord:**
  - Located under **User Settings → Experiments → Phoenix** (or **Vencord Settings** if Experiments is disabled).
  - Downloads the latest official Windows Phoenix (`x64` / `ARM64`) build from Discord CDN, verifies SHA-256, and patches the account gate and optional **Experiments** flags.
  - Advanced tools: Portable patched `.zip` export, offline local `full.distro` patching, and existing `.exe` Experiments patching (with `.bak` backup).
- **Seamless Return from Phoenix:**
  - **In-App (`Switch Back`):** Sets `DISCORD_LAUNCHER_PATH` to `ErlikDiscord.exe` on launch; clicking **Settings → Phoenix → Switch Back** opens a 1-click prompt to switch to **ErlikDiscord (Vencord)** or **Clean Original Discord**.
  - **System Tray (`--tray`):** Lightweight tray icon for instant switching without floating overlay bars.

---

## Quick Start

1. Download **`ErlikDiscord.exe`** from [Releases](../../releases).
2. Run it and click **"ErlikDiscord (Vencord + Phoenix) Kur / Güncelle"**.
   - Core files extract to `%APPDATA%\ErlikDiscordCore\` and Discord opens automatically.
3. Open **User Settings → Experiments → Phoenix** inside Discord and click install & launch Phoenix.
4. To switch back anytime, use **Settings → Phoenix → Switch Back**, the **System Tray** icon, or **`ErlikDiscord.exe`**.

---

## Command-Line Arguments (`ErlikDiscord.exe`)

| Flag | Description |
| --- | --- |
| *(no args)* | Opens the ErlikDiscord Manager window |
| `--install` | Installs ErlikDiscord into Discord and launches |
| `--restore` | Restores clean original Discord and launches |
| `--restore-all` | Restores clean Discord and removes downloaded Phoenix files |
| `--launch-vencord` | Closes Phoenix and launches ErlikDiscord (Vencord) |
| `--launch-clean` | Launches clean original Discord |
| `--launch-phoenix` | Launches installed Discord Phoenix |
| `--tray` | Starts the System Tray quick-switcher |
| `--distribution=app` | Opens the switcher dialog when triggered by Phoenix Switch Back |
| `--no-launch` | Skips auto-launching Discord after `--install` / `--restore` |

---

## Building from Source

- **Node.js** 22+ & **Corepack (`pnpm`)**
- **Go** 1.24+

```powershell
corepack pnpm install
.\scripts\buildRelease.ps1
```

Output: `release\ErlikDiscord.exe` (without source maps or local machine paths embedded).

---

## License & Third-Party Notices

- Root repository is licensed under the [MIT License](LICENSE).
- Upstream components (`GPL-3.0-or-later` and `ISC`) are listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

---

<a id="turkce-aciklama"></a>
## 🇹🇷 Türkçe Açıklama

**ErlikDiscord**; [Vendicated/Vencord](https://github.com/Vendicated/Vencord) ile [Vendicated/DiscordPhoenixPatcher](https://github.com/Vendicated/DiscordPhoenixPatcher) projelerini Windows üzerinde tek bir yerleşik eklenti (`PhoenixPatcher`) ve tek dosyalık yöneticide (`ErlikDiscord.exe`) birleştirir.

### Önemli Teknik Not (Vencord ve Discord Phoenix)
- **Standart Discord (Electron):** ErlikDiscord (`Vencord` + tüm eklentiler + `PhoenixPatcher`) burada çalışır.
- **Discord Phoenix (`DiscordDevelopment.exe`):** Discord tarafından **Rust / GPUI** ile sıfırdan yazılmış ayrı istemcidir (V8/Electron içermez, bu nedenle JS eklentileri çalışmaz).
- İstediğiniz zaman **Phoenix Ayarları → Phoenix → Switch Back**, **sistem tepsisi (System Tray)** simgesi veya **`ErlikDiscord.exe`** üzerinden tek tıkla **ErlikDiscord (Vencord)** veya **%100 temiz Orijinal Discord**'a dönebilirsiniz.

### Özellikler & Hızlı Başlangıç
- **Tek Dosyalık Yönetici (`ErlikDiscord.exe`):** Bağımlılıksız Go uygulaması (`go build -trimpath`); tek tıkla kurulum ve tek tıkla temiz (`_app.asar` → `app.asar`) geri yükleme.
- **Yerleşik `PhoenixPatcher`:** **Kullanıcı Ayarları → Deneyimler (Experiments) → Phoenix** altından resmi CDN'den en güncel Phoenix sürümünü SHA-256 doğrulamalı indirir ve patchler (taşınabilir `.zip`, offline `full.distro`, `.bak` yedekli `.exe` patchleme).
- **Komut Satırı Parametreleri:** `--install`, `--restore`, `--restore-all`, `--launch-vencord`, `--launch-clean`, `--launch-phoenix`, `--tray`, `--distribution=app`, `--no-launch`.
- **Kaynaktan Derleme:** `corepack pnpm install` ardından `.\scripts\buildRelease.ps1` → `release\ErlikDiscord.exe`.