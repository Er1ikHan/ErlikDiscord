# Vencord Phoenix

**Vencord** ile **Discord Phoenix** (Rust masaüstü istemcisi) ve **Orijinal Temiz Discord** arasında **tek tıkla kurulum, patchleme ve geçiş** sağlayan Windows odaklı birleşik mod ve yönetici aracı.

> **Upstream Temeller:** Bu proje [Vendicated/Vencord](https://github.com/Vendicated/Vencord) ve [Vendicated/DiscordPhoenixPatcher](https://github.com/Vendicated/DiscordPhoenixPatcher) projelerinin Windows masaüstü özelliklerini tek bir eklenti (`PhoenixPatcher`) ve tek dosyalık bir Windows yöneticisi (`VencordPhoenix.exe`) altında birleştirir.

---

## Özellikler

- **Tek `.exe` ile Kurulum & Geri Alma (`VencordPhoenix.exe`):**
  - Bağımsız, kurulum gerektirmeyen Windows uygulaması (`go build -trimpath`, sıfır harici bağımlılık).
  - Derlenmiş Vencord paketini kendi içine gömülü taşır; tek tıkla Discord'a kurar.
  - Tek tıkla Discord'u `%100` temiz orijinal haline (`_app.asar` → `app.asar`) geri çevirir.
- **Vencord İçinde Yerleşik `PhoenixPatcher` Eklentisi:**
  - Discord içinde **Kullanıcı Ayarları → Deneyimler (Experiments) → Phoenix** sekmesi altında görünür (Deneyimler kapalıysa **Vencord Settings** altında açılır).
  - Resmi Discord CDN'den en güncel Windows Phoenix (`x64` / `ARM64`) sürümünü indirir, SHA-256 doğrular, hesap erişim kapısını ve (isteğe bağlı) **Experiments** ayarlarını patchler.
  - Tek tıkla **"Phoenix'i Kur ve Başlat"**, **"Güncelle"**, **"Orijinal Temiz Discord'a Geç"** ve **"Yönetici (.exe) Aç"** aksiyonları sunar.
  - Gelişmiş araçlar: Taşınabilir Patched `.zip` dışa aktarma, offline yerel `full.distro` patchleme, mevcut `.exe` Experiments patchleme (`.bak` yedeği ile).
- **Phoenix Hızlı Geçiş Çubuğu & Sistem Tepsisi (`--switcher`):**
  - Discord Phoenix açıldığında üstte sürüklenebilir, gizlenebilir (System Tray) kompakt bir geçiş çubuğu açılır:
    - **Vencord'a Geç:** Phoenix'i kapatıp Vencord'lu Discord'u başlatır.
    - **Orijinal Discord:** Phoenix'i kapatıp Vencord enjeksiyonunu temizleyerek saf orijinal Discord'u açar.
    - **Yönetici:** Tam yönetici penceresini açar.
  - Phoenix kapatıldığında geçiş çubuğu otomatik olarak kapanır.

---

## Hızlı Başlangıç (Son Kullanıcılar İçin)

1. [Releases](../../releases) sayfasından **`VencordPhoenix.exe`** dosyasını indirin.
2. Çalıştırın ve **"Vencord + Phoenix Patcher Kur / Güncelle"** butonuna tıklayın.
   - Bu işlem Vencord çekirdek dosyalarını `%APPDATA%\VencordPhoenixCore\` klasörüne çıkarır, Discord'u enjekte eder ve otomatik başlatır.
3. Discord açıldığında **Kullanıcı Ayarları → Deneyimler → Phoenix** sekmesine gidin ve **"Phoenix'i Kur ve Başlat"** butonuna basın.
4. Phoenix açıldığında üstteki geçiş çubuğundan veya sistem tepsisi simgesinden istediğiniz an **Vencord'a** ya da **Orijinal Temiz Discord'a** dönebilirsiniz.

### Tek Tıkla Orijinal Temiz Discord'a Dönme

- **Yönetici Penceresi ile:** `VencordPhoenix.exe` uygulamasını açın → **"Orijinal Temiz Discord'a Çevir (Tek Tık)"** butonuna tıklayın. (İsterseniz indirilen `%LOCALAPPDATA%\VencordPhoenix` klasörünü de aynı anda silebilirsiniz.)
- **Vencord İçinden:** **Ayarlar → Deneyimler → Phoenix → "Orijinal Temiz Discord'a Geç"** butonuna tıklayın.
- **Phoenix İçinden:** Üstteki hızlı geçiş çubuğundan **"Orijinal Discord"** butonuna tıklayın.

---

## Komut Satırı Parametreleri (`VencordPhoenix.exe`)

| Parametre | Açıklama |
| --- | --- |
| *(parametresiz)* | Yönetici GUI penceresini açar |
| `--install` | Vencord-Phoenix'i Discord'a kurar ve Discord'u başlatır |
| `--restore` | Discord'u temiz orijinal haline döndürür ve başlatır |
| `--restore-all` | Discord'u temizler ve `%LOCALAPPDATA%\VencordPhoenix` klasörünü de siler |
| `--launch-vencord` | Phoenix'i kapatıp Vencord'lu Discord'u başlatır |
| `--launch-clean` | Temiz orijinal Discord'u başlatır |
| `--launch-phoenix` | Kurulu Discord Phoenix'i hızlı geçiş çubuğuyla başlatır |
| `--switcher` | Yalnızca yüzen geçiş çubuğunu ve sistem tepsisini başlatır |
| `--no-launch` | `--install` / `--restore` sonrası Discord'u otomatik başlatmaz |

---

## Kaynaktan Derleme (Geliştiriciler İçin)

### Gereksinimler
- **Node.js** 22+ ve **Corepack (`pnpm`)**
- **Go** 1.24+ (Windows `.exe` derlemesi için)

### Adımlar

```powershell
# 1. Bağımlılıkları kurun
corepack pnpm install

# 2. TypeScript + Desktop bundle + VencordPhoenix.exe derleyin
.\scripts\buildRelease.ps1
```

Derleme sonunda tek dosyalık çalıştırılabilir uygulama `release\VencordPhoenix.exe` konumunda oluşturulur (kaynak haritası `.map` dosyaları veya yerel makine yolları `.exe` içine gömülmez).

---

## Lisans ve Üçüncü Taraf Bildirimleri

- Bu depo kökünde [MIT License](LICENSE) ile paylaşılmaktadır.
- İçerdiği upstream kodların lisansları (`GPL-3.0-or-later` ve `ISC`) [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) dosyasında belirtilmiştir.
