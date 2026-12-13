/*
 * Vencord, a Discord client mod
 * Copyright (c) 2026 Vendicated and contributors
 * SPDX-License-Identifier: GPL-3.0-or-later
 */

import "@plugins/phoenixPatcher/styles.css";

import { Button } from "@components/Button";
import { Card } from "@components/Card";
import { Divider } from "@components/Divider";
import { ExpandableSection } from "@components/ExpandableCard";
import { Flex } from "@components/Flex";
import { FormSwitch } from "@components/FormSwitch";
import { Heading } from "@components/Heading";
import { Margins } from "@components/margins";
import { Paragraph } from "@components/Paragraph";
import { SettingsTab, wrapTab } from "@components/settings/tabs/BaseTab";
import { phoenixSettings } from "@plugins/phoenixPatcher/settings";
import type {
    PhoenixEnvironmentInfo,
    PhoenixInstallStatus,
    PhoenixJobState,
    PhoenixLatestInfo,
    WindowsArch,
} from "@plugins/phoenixPatcher/types";
import { IS_WINDOWS } from "@utils/constants";
import { classes } from "@utils/misc";
import type { PluginNative } from "@utils/types";
import { Alerts, React, Select, showToast, TextInput, useCallback, useEffect, useState } from "@webpack/common";

const Native = (!IS_WEB
    ? VencordNative.pluginHelpers.PhoenixPatcher
    : undefined) as PluginNative<typeof import("../native")> | undefined;

function formatBytes(bytes: number): string {
    if (!Number.isFinite(bytes) || bytes <= 0) return "0 B";
    const units = ["B", "KB", "MB", "GB"];
    let value = bytes;
    let idx = 0;
    while (value >= 1024 && idx < units.length - 1) {
        value /= 1024;
        idx++;
    }
    return `${value.toFixed(idx === 0 ? 0 : 1)} ${units[idx]}`;
}

function PhoenixTabContent() {
    const settings = phoenixSettings.use(["installDir", "arch", "enableExperiments", "closeDiscordOnLaunch", "showPhoenixSwitcher"]);

    const [env, setEnv] = useState<PhoenixEnvironmentInfo | null>(null);
    const [status, setStatus] = useState<PhoenixInstallStatus | null>(null);
    const [latest, setLatest] = useState<PhoenixLatestInfo | null>(null);
    const [latestError, setLatestError] = useState<string | null>(null);
    const [checkingLatest, setCheckingLatest] = useState(false);
    const [job, setJob] = useState<PhoenixJobState | null>(null);

    const [localDistroPath, setLocalDistroPath] = useState("");
    const [localDistroSha, setLocalDistroSha] = useState("");
    const [exeMessage, setExeMessage] = useState<string | null>(null);
    const [exeError, setExeError] = useState<string | null>(null);

    const resolvedArch: WindowsArch = settings.arch === "arm64" || settings.arch === "x64"
        ? settings.arch
        : (env?.defaultArch ?? "x64");

    const effectiveInstallDir = settings.installDir.trim() || env?.defaultInstallDir || "";

    const refreshStatus = useCallback(async () => {
        if (!Native) return;
        const [envInfo, installStatus, jobState] = await Promise.all([
            Native.getEnvironmentInfo(),
            Native.getInstallStatus(settings.installDir),
            Native.getJobState(),
        ]);
        setEnv(envInfo);
        setStatus(installStatus);
        setJob(jobState);
    }, [settings.installDir]);

    const checkLatest = useCallback(async (archToCheck: WindowsArch) => {
        if (!Native) return;
        setCheckingLatest(true);
        setLatestError(null);
        try {
            const info = await Native.checkLatestVersion(archToCheck);
            setLatest(info);
        } catch (err) {
            setLatestError(err instanceof Error ? err.message : String(err));
        } finally {
            setCheckingLatest(false);
        }
    }, []);

    useEffect(() => {
        if (!Native || !IS_WINDOWS) return;
        void refreshStatus();
    }, [refreshStatus]);

    useEffect(() => {
        if (!Native || !IS_WINDOWS || !env) return;
        void checkLatest(resolvedArch);
    }, [env, resolvedArch, checkLatest]);

    useEffect(() => {
        if (!Native || !job?.active) return;
        const timer = setInterval(async () => {
            try {
                const next = await Native.getJobState();
                setJob(next);
                if (!next.active) {
                    await refreshStatus();
                    if (next.error) {
                        showToast({ text: next.error, variant: "critical" });
                    } else if (next.done) {
                        showToast({ text: next.status || "İşlem tamamlandı.", variant: "success" });
                    }
                }
            } catch {
                // ignore transient IPC polling error
            }
        }, 200);
        return () => clearInterval(timer);
    }, [job?.active, refreshStatus]);

    if (IS_WEB || !IS_WINDOWS || !Native) {
        return (
            <SettingsTab>
                <Card variant="warning">
                    <Heading className={Margins.bottom8}>Windows Masaüstü Gerekli</Heading>
                    <Paragraph>
                        Discord Phoenix Patcher yalnızca Windows masaüstü Vencord istemcisinde çalışır.
                    </Paragraph>
                </Card>
            </SettingsTab>
        );
    }

    const busy = Boolean(job?.active);
    const installedVersion = status?.metadata?.version ?? null;
    const hasUpdate = Boolean(status?.installed && latest && installedVersion !== latest.version);

    const handleInstallOrUpdate = async (launchAfter: boolean, overrideLocalDistro?: string, overrideSha?: string) => {
        try {
            await Native.startInstallOrUpdate({
                installDir: settings.installDir,
                arch: resolvedArch,
                experiments: settings.enableExperiments,
                launchAfter,
                closeDiscord: settings.closeDiscordOnLaunch,
                showSwitcher: settings.showPhoenixSwitcher,
                localDistroPath: overrideLocalDistro,
                expectedSha256: overrideSha,
            });
            setJob(await Native.getJobState());
        } catch (err) {
            showToast({ text: err instanceof Error ? err.message : String(err), variant: "critical" });
        }
    };

    const handleLaunch = async () => {
        try {
            await Native.launchPhoenix({
                installDir: settings.installDir,
                closeDiscord: settings.closeDiscordOnLaunch,
                showSwitcher: settings.showPhoenixSwitcher,
            });
            showToast({ text: "Discord Phoenix başlatılıyor…", variant: "success" });
        } catch (err) {
            showToast({ text: err instanceof Error ? err.message : String(err), variant: "critical" });
        }
    };

    const handleSwitchToCleanDiscord = async () => {
        const confirmed = await Alerts.confirm({
            title: "Orijinal Temiz Discord'a Geç",
            body: "Discord kapatılacak, ErlikDiscord (Vencord) enjeksiyonu kaldırılarak orijinal temiz Discord istemcisi başlatılacak. İstediğiniz zaman ErlikDiscord.exe ile tek tıkla geri dönebilirsiniz. Devam edilsin mi?",
            confirmText: "Temiz Discord'u Başlat",
            cancelText: "Vazgeç",
        });
        if (!confirmed) return;

        try {
            await Native.switchToCleanDiscord(settings.installDir);
        } catch (err) {
            showToast({ text: err instanceof Error ? err.message : String(err), variant: "critical" });
        }
    };

    const handleOpenManager = async () => {
        try {
            await Native.openManagerApp(settings.installDir);
        } catch (err) {
            showToast({ text: err instanceof Error ? err.message : String(err), variant: "critical" });
        }
    };

    const handlePrimaryAction = async () => {
        if (busy) return;
        if (status?.installed && !hasUpdate) {
            await handleLaunch();
            return;
        }
        await handleInstallOrUpdate(true);
    };

    const handlePickInstallDir = async () => {
        const picked = await Native.pickDirectory(effectiveInstallDir);
        if (picked) {
            phoenixSettings.store.installDir = picked;
        }
    };

    const handleExportZip = async (overrideLocalDistro?: string, overrideSha?: string) => {
        const defaultName = latest?.filename ?? `discord-phoenix-win-${resolvedArch}.zip`;
        const outputPath = await Native.pickSaveFile({
            title: "Patched Phoenix ZIP Kaydet",
            defaultPath: defaultName,
            filters: [{ name: "ZIP Arşivi", extensions: ["zip"] }],
        });
        if (!outputPath) return;

        try {
            await Native.startExportZip({
                outputPath,
                arch: resolvedArch,
                experiments: settings.enableExperiments,
                localDistroPath: overrideLocalDistro,
                expectedSha256: overrideSha,
            });
            setJob(await Native.getJobState());
        } catch (err) {
            showToast({ text: err instanceof Error ? err.message : String(err), variant: "critical" });
        }
    };

    const handlePickLocalDistro = async () => {
        const picked = await Native.pickFile({
            title: "full.distro Dosyası Seç",
            filters: [
                { name: "Discord Distro", extensions: ["distro"] },
                { name: "Tüm Dosyalar", extensions: ["*"] },
            ],
        });
        if (picked) setLocalDistroPath(picked);
    };

    const handlePatchExistingExe = async () => {
        setExeMessage(null);
        setExeError(null);

        const inputPath = await Native.pickFile({
            title: "Patchlenecek Phoenix .exe Dosyasını Seç",
            defaultPath: status?.executablePath ?? effectiveInstallDir,
            filters: [{ name: "Windows Uygulaması", extensions: ["exe"] }],
        });
        if (!inputPath) return;

        const outputPath = await Native.pickSaveFile({
            title: "Patched .exe Çıktı Konumunu Seç",
            defaultPath: inputPath,
            filters: [{ name: "Windows Uygulaması", extensions: ["exe"] }],
        });
        if (!outputPath) return;

        try {
            const res = await Native.patchLocalExecutable({ inputPath, outputPath });
            const msg = res.backupPath
                ? `Experiments patchlendi: ${res.outputPath} (yedek: ${res.backupPath})`
                : `Experiments patchlendi: ${res.outputPath}`;
            setExeMessage(msg);
            showToast({ text: "Experiments patchi uygulandı.", variant: "success" });
        } catch (err) {
            const msg = err instanceof Error ? err.message : String(err);
            setExeError(msg);
            showToast({ text: msg, variant: "critical" });
        }
    };

    const handleUninstall = async () => {
        const confirmed = await Alerts.confirm({
            title: "Phoenix Kurulumunu Kaldır",
            body: `Bu işlem "${effectiveInstallDir}" klasöründeki patched Phoenix kurulumunu silecek. Devam edilsin mi?`,
            confirmText: "Kaldır",
            cancelText: "Vazgeç",
        });
        if (!confirmed) return;

        try {
            await Native.uninstallPhoenix(settings.installDir);
            await refreshStatus();
            showToast({ text: "Phoenix kurulumu kaldırıldı.", variant: "success" });
        } catch (err) {
            showToast({ text: err instanceof Error ? err.message : String(err), variant: "critical" });
        }
    };

    const primaryLabel = !status?.installed
        ? "Phoenix'i Kur ve Başlat"
        : hasUpdate
            ? `v${latest!.version} Sürümüne Güncelle ve Başlat`
            : "Phoenix'e Geç (Başlat)";

    return (
        <SettingsTab>
            <Card className={Margins.bottom16}>
                <div className={classes("vc-phoenix-header-row", Margins.bottom16)}>
                    <div>
                        <Heading tag="h3">ErlikDiscord — Discord Phoenix (Windows)</Heading>
                        <Paragraph size="sm" style={{ color: "var(--text-muted)" }}>
                            Resmi Discord Phoenix (Rust/GPUI) istemcisini indirir, erişim kapısını kaldırır ve tek tıkla başlatır.
                        </Paragraph>
                    </div>
                    <span className={classes("vc-phoenix-badge", status?.installed ? "vc-phoenix-badge-success" : "vc-phoenix-badge-warn")}>
                        {status?.installed
                            ? (hasUpdate ? "Güncelleme Mevcut" : "Kurulu ve Güncel")
                            : "Kurulu Değil"}
                    </span>
                </div>

                <div className={classes("vc-phoenix-grid", Margins.bottom16)}>
                    <div className="vc-phoenix-stat">
                        <div className="vc-phoenix-stat-label">Kurulu Sürüm</div>
                        <div className="vc-phoenix-stat-value">
                            {status?.installed ? `v${installedVersion ?? "bilinmiyor"}` : "Yok"}
                        </div>
                    </div>
                    <div className="vc-phoenix-stat">
                        <div className="vc-phoenix-stat-label">En Güncel Sürüm (Discord CDN)</div>
                        <div className="vc-phoenix-stat-value">
                            {checkingLatest
                                ? "Kontrol ediliyor…"
                                : latest
                                    ? `v${latest.version} (${formatBytes(latest.size)})`
                                    : (latestError ? "Alınamadı" : "—")}
                        </div>
                    </div>
                    <div className="vc-phoenix-stat">
                        <div className="vc-phoenix-stat-label">Hedef Mimari</div>
                        <div className="vc-phoenix-stat-value">Windows {resolvedArch.toUpperCase()}</div>
                    </div>
                </div>

                {latestError && (
                    <Card variant="danger" className={Margins.bottom16}>
                        <Paragraph size="sm">Manifest kontrol hatası: {latestError}</Paragraph>
                    </Card>
                )}

                <Flex gap="8px" flexWrap="wrap">
                    <Button variant="positive" disabled={busy} onClick={handlePrimaryAction}>
                        {primaryLabel}
                    </Button>

                    {status?.installed && hasUpdate && (
                        <Button variant="secondary" disabled={busy} onClick={handleLaunch}>
                            Mevcut Sürümü Başlat
                        </Button>
                    )}

                    <Button variant="secondary" disabled={busy || checkingLatest} onClick={() => checkLatest(resolvedArch)}>
                        Güncelleme Kontrol Et
                    </Button>

                    {status?.installed && (
                        <>
                            <Button variant="secondary" disabled={busy} onClick={() => handleInstallOrUpdate(false)}>
                                Yeniden İndir & Patchle
                            </Button>
                            <Button variant="secondary" onClick={() => Native.openFolder(effectiveInstallDir)}>
                                Klasörü Aç
                            </Button>
                            <Button variant="dangerSecondary" disabled={busy} onClick={handleUninstall}>
                                Kaldır
                            </Button>
                        </>
                    )}

                    {env?.switcherAvailable && (
                        <>
                            <Button variant="secondary" disabled={busy} onClick={handleSwitchToCleanDiscord}>
                                Orijinal Temiz Discord'a Geç
                            </Button>
                            <Button variant="secondary" onClick={handleOpenManager}>
                                ErlikDiscord Yöneticisi (.exe) Aç
                            </Button>
                        </>
                    )}
                </Flex>

                <Card variant="info" className={Margins.top16}>
                    <Paragraph size="sm">
                        Not: Discord Phoenix tamamen Rust/GPUI ile yazılmış ayrı bir istemcidir (Electron/Chromium kullanmaz);
                        bu nedenle Vencord eklentileri yalnızca standart ErlikDiscord (Electron) tarafında çalışır.
                        Phoenix açıkken Ayarlar → Phoenix → <strong>Switch Back</strong> veya sağ alt sistem tepsisindeki{" "}
                        <strong>ErlikDiscord</strong> simgesinden tek tıkla Vencord veya Orijinal Discord'a geri dönebilirsiniz.
                    </Paragraph>
                </Card>
            </Card>

            {(job?.active || job?.error || job?.done || (job?.warnings.length ?? 0) > 0) && (
                <Card variant={job?.error ? "danger" : "normal"} className={Margins.bottom16}>
                    <div className={classes("vc-phoenix-header-row", Margins.bottom8)}>
                        <Heading tag="h4">{job?.phase || "Durum"}</Heading>
                        {job?.active && (
                            <Button size="small" variant="dangerSecondary" onClick={() => Native.cancelJob()}>
                                İptal Et
                            </Button>
                        )}
                    </div>

                    {job?.status && <Paragraph size="sm" className={Margins.bottom8}>{job.status}</Paragraph>}

                    {(job?.active || job?.done) && (
                        <>
                            <div className={classes("vc-phoenix-progress-track", Margins.bottom8)}>
                                <div className="vc-phoenix-progress-fill" style={{ width: `${job.percent}%` }} />
                            </div>
                            <Paragraph size="sm" style={{ color: "var(--text-muted)" }}>
                                %{job.percent}
                                {job.total > 0 && job.phase === "İndiriliyor"
                                    ? ` (${formatBytes(job.completed)} / ${formatBytes(job.total)})`
                                    : ""}
                            </Paragraph>
                        </>
                    )}

                    {job?.error && <Paragraph size="sm">{job.error}</Paragraph>}

                    {job?.warnings.map((w, idx) => (
                        <Card key={idx} variant="warning" className={Margins.top8}>
                            <Paragraph size="sm">{w}</Paragraph>
                        </Card>
                    ))}
                </Card>
            )}

            <Card className={Margins.bottom16}>
                <Heading tag="h4" className={Margins.bottom16}>Kurulum ve Başlatma Ayarları</Heading>

                <div className={Margins.bottom16}>
                    <Paragraph size="sm" weight="medium" className={Margins.bottom8}>Kurulum Klasörü</Paragraph>
                    <div className="vc-phoenix-path-row">
                        <div className="vc-phoenix-path-box">{effectiveInstallDir || "%LOCALAPPDATA%\\ErlikDiscordPhoenix"}</div>
                        <Button size="small" variant="secondary" disabled={busy} onClick={handlePickInstallDir}>
                            Klasör Seç…
                        </Button>
                        {settings.installDir.trim() && (
                            <Button size="small" variant="secondary" disabled={busy} onClick={() => phoenixSettings.store.installDir = ""}>
                                Varsayılana Sıfırla
                            </Button>
                        )}
                    </div>
                </div>

                <div className={Margins.bottom16}>
                    <Paragraph size="sm" weight="medium" className={Margins.bottom8}>Hedef Mimari</Paragraph>
                    <Select
                        options={[
                            { label: `Otomatik Algıla (${env?.defaultArch?.toUpperCase() ?? "X64"})`, value: "auto" },
                            { label: "Windows x64", value: "x64" },
                            { label: "Windows ARM64", value: "arm64" },
                        ]}
                        isSelected={v => v === settings.arch}
                        select={v => phoenixSettings.store.arch = v}
                        serialize={v => String(v)}
                        isDisabled={busy}
                    />
                </div>

                <FormSwitch
                    title="Discord Experiments'i Etkinleştir"
                    description="Patchleme sırasında Phoenix ikili dosyasında gizli Experiments ayarlar sekmesini açar."
                    value={settings.enableExperiments}
                    onChange={v => phoenixSettings.store.enableExperiments = v}
                    disabled={busy}
                />

                <FormSwitch
                    title="Phoenix açılınca mevcut Discord'u kapat"
                    description="Kapalı bırakıldığında mevcut Discord ve Phoenix yan yana bağımsız çalışır."
                    value={settings.closeDiscordOnLaunch}
                    onChange={v => phoenixSettings.store.closeDiscordOnLaunch = v}
                />

                <FormSwitch
                    title="Phoenix açıldığında sistem tepsisinde hızlı geçiş simgesi göster"
                    description="Üstte yüzen çubuk açmadan, sağ alt sistem tepsisinden tek tıkla ErlikDiscord (Vencord) veya Orijinal Discord'a dönmenizi sağlar."
                    value={settings.showPhoenixSwitcher}
                    onChange={v => phoenixSettings.store.showPhoenixSwitcher = v}
                    hideBorder
                />
            </Card>

            <ExpandableSection
                renderContent={() => (
                    <div className="vc-phoenix-tool-block">
                        <div>
                            <Heading tag="h5" className={Margins.bottom8}>Patched ZIP Dışa Aktar</Heading>
                            <Paragraph size="sm" className={Margins.bottom8} style={{ color: "var(--text-muted)" }}>
                                En güncel Windows Phoenix sürümünü indirir, patchler ve taşınabilir bir `.zip` arşivi olarak kaydeder.
                            </Paragraph>
                            <Button size="small" variant="secondary" disabled={busy} onClick={() => handleExportZip()}>
                                Patched ZIP Oluştur…
                            </Button>
                        </div>

                        <Divider className={classes(Margins.top8, Margins.bottom8)} />

                        <div>
                            <Heading tag="h5" className={Margins.bottom8}>Yerel full.distro Dosyasını Patchle (Offline)</Heading>
                            <Paragraph size="sm" className={Margins.bottom8} style={{ color: "var(--text-muted)" }}>
                                Önceden indirilmiş bir `full.distro` paketini internet bağlantısı olmadan patchleyip kurun veya ZIP olarak kaydedin.
                            </Paragraph>
                            <div className={classes("vc-phoenix-path-row", Margins.bottom8)}>
                                <div className="vc-phoenix-path-box">{localDistroPath || "Henüz full.distro seçilmedi"}</div>
                                <Button size="small" variant="secondary" disabled={busy} onClick={handlePickLocalDistro}>
                                    Dosya Seç…
                                </Button>
                            </div>
                            <div className={Margins.bottom8}>
                                <TextInput
                                    value={localDistroSha}
                                    onChange={setLocalDistroSha}
                                    placeholder="İsteğe bağlı SHA-256 hash (boş bırakılabilir)"
                                    disabled={busy}
                                />
                            </div>
                            <Flex gap="8px" flexWrap="wrap">
                                <Button
                                    size="small"
                                    variant="primary"
                                    disabled={busy || !localDistroPath}
                                    onClick={() => handleInstallOrUpdate(false, localDistroPath, localDistroSha || undefined)}
                                >
                                    Kurulum Klasörüne Patchle
                                </Button>
                                <Button
                                    size="small"
                                    variant="secondary"
                                    disabled={busy || !localDistroPath}
                                    onClick={() => handleExportZip(localDistroPath, localDistroSha || undefined)}
                                >
                                    ZIP Olarak Dışa Aktar
                                </Button>
                            </Flex>
                        </div>

                        <Divider className={classes(Margins.top8, Margins.bottom8)} />

                        <div>
                            <Heading tag="h5" className={Margins.bottom8}>Mevcut Phoenix .exe Experiments Patchle</Heading>
                            <Paragraph size="sm" className={Margins.bottom8} style={{ color: "var(--text-muted)" }}>
                                Zaten Phoenix erişiminiz varsa mevcut `DiscordDevelopment.exe` dosyasının yalnızca Experiments bölümünü açar. Üzerine yazarken `.bak` yedeği alır.
                            </Paragraph>
                            <Button size="small" variant="secondary" disabled={busy} onClick={handlePatchExistingExe}>
                                Mevcut .exe Seç ve Patchle…
                            </Button>
                            {exeMessage && (
                                <Card variant="success" className={Margins.top8}>
                                    <Paragraph size="sm">{exeMessage}</Paragraph>
                                </Card>
                            )}
                            {exeError && (
                                <Card variant="danger" className={Margins.top8}>
                                    <Paragraph size="sm">{exeError}</Paragraph>
                                </Card>
                            )}
                        </div>
                    </div>
                )}
            >
                <Heading tag="h4">Gelişmiş Araçlar (ZIP / Offline .distro / Mevcut .exe)</Heading>
            </ExpandableSection>
        </SettingsTab>
    );
}

export default wrapTab(PhoenixTabContent, "Phoenix");
