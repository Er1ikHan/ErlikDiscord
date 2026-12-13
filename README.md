# ErlikDiscord

**ErlikDiscord**; [Vendicated/Vencord](https://github.com/Vendicated/Vencord) ile [Vendicated/DiscordPhoenixPatcher](https://github.com/Vendicated/DiscordPhoenixPatcher) projelerini Windows üzerinde tek bir yerleşik eklenti (`PhoenixPatcher`) ve tek dosyalık yöneticide (`ErlikDiscord.exe`) birleştirir.

---

## Önemli Teknik Not (Vencord ve Discord Phoenix)

- **Standart Discord (Electron):** ErlikDiscord (`Vencord` + tüm eklentiler + `PhoenixPatcher`) burada çalışır.
- **Discord Phoenix (`DiscordDevelopment.exe`):** Discord tarafından **Rust / GPUI** ile sıfırdan yazılmış tamamen farklı bir masaüstü istemcisidir (Electron/Chromium veya V8 içermez). Bu nedenle **Vencord JS eklentileri Phoenix içinde çalışmaz**; Phoenix'e geçildiğinde saf, hızlandırılmış Rust istemcisi (Experiments kilidi açık şekilde) çalışır.
- İstediğiniz zaman **Phoenix Ayarları → Phoenix → Switch Back** üzerinden, **sağ alt sistem tepsisindeki (System Tray) ErlikDiscord simgesinden** veya **`ErlikDiscord.exe`** içinden tek tıkla ErlikDiscord'a (Vencord) ya da %100 temiz Orijinal Discord'a geri dönebilirsiniz.

---

## Özellikler

- **Tek Dosyalık Yönetici (`ErlikDiscord.exe`):**
  - Bağımsız, kurulumsuz Windows uygulaması (`go build -trimpath`, sıfır harici bağımlılık).
  - Derlenmiş Vencord paketini gömülü taşır; tek tıkla Discord'a kurar.
  - Tek tıkla Discord'u `%100` temiz orijinal haline (`_app.asar` → `app.asar`) döndürür.
- **Vencord İçinde Yerleşik `PhoenixPatcher` Eklentisi:**
  - **Kullanıcı Ayarları → Deneyimler (Experiments) → Phoenix** sekmesi altında açılır (Deneyimler kapalıysa **Vencord Settings** altında görünür).
  - Resmi Discord CDN'den en güncel Windows Phoenix (`x64` / `ARM64`) paketini indirir, SHA-256 doğrular, hesap kapısını ve (isteğe bağlı) **Experiments** ayarlarını patchler.
  - Gelişmiş araçlar: Taşınabilir Patched `.zip` dışa aktarma, offline yerel `full.distro` patchleme, mevcut `.exe` Experiments patchleme (`.bak` yedeği ile).
- **Phoenix'ten Sorunsuz Geri Geçiş:**
  - **Ayarlar İçinden (`Switch Back`):** Phoenix başlatılırken `DISCORD_LAUNCHER_PATH` protokolü ile `ErlikDiscord.exe` bağlanır; Phoenix içinde Ayarlar → Phoenix → **Switch Back** yaptığınızda karşınıza tek tıkla **"ErlikDiscord (Vencord)'a Geç"** / **"Orijinal Temiz Discord'a Geç"** seçimi gelir.
  - **Sistem Tepsisi (`--tray`):** Üstte ekranı kaplayan yüzen çubuk olmadan, sağ alt sistem tepsisinden tek tıkla geçiş yapmanızı sağlar.

---

## Hızlı Başlangıç

1. [Releases](../../releases) sayfasından **`ErlikDiscord.exe`** dosyasını indirin.
2. Çalıştırın ve **"ErlikDiscord (Vencord + Phoenix) Kur / Güncelle"** butonuna tıklayın.
   - Çekirdek dosyalar `%APPDATA%\ErlikDiscordCore\` klasörüne çıkarılır ve Discord otomatik açılır.
3. Discord içinde **Kullanıcı Ayarları → Deneyimler → Phoenix** sekmesinden **"Phoenix'i Kur ve Başlat"** diyerek Phoenix'e geçin.
4. Geri dönmek için Phoenix içinde **Ayarlar → Phoenix → Switch Back** kullanın, sağ alt sistem tepsisindeki **ErlikDiscord** simgesine tıklayın veya **`ErlikDiscord.exe`** dosyasını açın.

### Tek Tıkla Orijinal Temiz Discord'a Dönme

- `ErlikDiscord.exe` → **"Orijinal Temiz Discord'a Çevir (Tek Tık)"**
- veya Vencord içinde **Ayarlar → Deneyimler → Phoenix → "Orijinal Temiz Discord'a Geç"**

---

## Komut Satırı Parametreleri (`ErlikDiscord.exe`)

| Parametre | Açıklama |
| --- | --- |
| *(parametresiz)* | ErlikDiscord Yönetici penceresini açar |
| `--install` | ErlikDiscord'u Discord'a kurar ve başlatır |
| `--restore` | Discord'u orijinal temiz haline döndürür ve başlatır |
| `--restore-all` | Discord'u temizler ve indirilen Phoenix klasörünü de siler |
| `--launch-vencord` | Phoenix'i kapatıp ErlikDiscord (Vencord)'u başlatır |
| `--launch-clean` | Temiz orijinal Discord'u başlatır |
| `--launch-phoenix` | Kurulu Discord Phoenix'i başlatır |
| `--tray` | Sistem tepsisi hızlı geçiş yardımcısını başlatır |
| `--distribution=app` | Phoenix içinden "Switch Back" tetiklendiğinde geçiş penceresini açar |
| `--no-launch` | `--install` / `--restore` sonrası Discord'u otomatik başlatmaz |

---

## Kaynaktan Derleme

### Gereksinimler
- **Node.js** 22+ ve **Corepack (`pnpm`)**
- **Go** 1.24+

```powershell
corepack pnpm install
.\scripts\buildRelease.ps1
```

Çıktı: `release\ErlikDiscord.exe` (kaynak haritası `.map` dosyaları ve yerel makine yolları `.exe` içine gömülmez).

---

## Lisans ve Üçüncü Taraf Bildirimleri

- Kök depo [MIT License](LICENSE) ile lisanslanmıştır.
- İçerdiği upstream kodların lisansları (`GPL-3.0-or-later` ve `ISC`) [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) dosyasında yer alır.
