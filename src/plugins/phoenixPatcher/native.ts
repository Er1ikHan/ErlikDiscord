/*
 * Vencord, a Discord client mod
 * Copyright (c) 2026 Vendicated and contributors
 * SPDX-License-Identifier: GPL-3.0-or-later
 */

import { spawn } from "child_process";
import { createHash } from "crypto";
import { app, dialog, type IpcMainInvokeEvent, shell } from "electron";
import { createReadStream, createWriteStream, existsSync } from "fs";
import { copyFile, mkdir, mkdtemp, readFile, rename, rm, stat, writeFile } from "fs/promises";
import { tmpdir } from "os";
import { basename, dirname, join, resolve } from "path";
import { Readable } from "stream";
import { pipeline } from "stream/promises";
import { createBrotliDecompress } from "zlib";

import { desktopFiles, desktopZip } from "./patcher/desktop/archive";
import { downloadDesktopPackage, getDesktopPackage } from "./patcher/desktop/download";
import { patchExperimentSettings } from "./patcher/desktop/experiments/settings";
import type { Bytes } from "./patcher/shared/binary";
import type {
    InstalledPhoenixMeta,
    PatchExecutableResult,
    PhoenixEnvironmentInfo,
    PhoenixInstallStatus,
    PhoenixJobKind,
    PhoenixJobState,
    PhoenixLatestInfo,
    StartExportZipOptions,
    StartInstallOptions,
    WindowsArch,
} from "./types";

const META_FILENAME = ".vencord-phoenix.json";
const EXECUTABLE_NAMES = ["DiscordDevelopment.exe", "Discord.exe"] as const;

let activeAbortController: AbortController | null = null;
let jobCounter = 0;

let currentJob: PhoenixJobState = createIdleJob();

function createIdleJob(): PhoenixJobState {
    return {
        active: false,
        id: null,
        kind: null,
        phase: "",
        status: "",
        completed: 0,
        total: 0,
        percent: 0,
        warnings: [],
        error: null,
        done: false,
        resultPath: null,
        installedVersion: null,
    };
}

function getDefaultArch(): WindowsArch {
    return process.arch === "arm64" ? "arm64" : "x64";
}

function getDefaultInstallDir(): string {
    const localAppData = process.env.LOCALAPPDATA || app.getPath("appData");
    const primary = join(localAppData, "ErlikDiscordPhoenix");
    const legacy = join(localAppData, "VencordPhoenix");
    if (existsSync(primary)) return primary;
    if (existsSync(legacy)) return legacy;
    return primary;
}

function resolveInstallDir(input?: string): string {
    const trimmed = input?.trim();
    return resolve(trimmed || getDefaultInstallDir());
}

function findExecutableInDir(dir: string): string | undefined {
    for (const exe of EXECUTABLE_NAMES) {
        const full = join(dir, exe);
        if (existsSync(full)) return full;
    }
    return undefined;
}

function updateJob(patch: Partial<PhoenixJobState>) {
    currentJob = {
        ...currentJob,
        ...patch,
    };
    if (currentJob.total > 0) {
        currentJob.percent = Math.min(100, Math.max(0, Math.round((currentJob.completed / currentJob.total) * 100)));
    }
}

function isAbortError(error: unknown): boolean {
    if (!(error instanceof Error)) return false;
    return error.name === "AbortError" || error.message.toLowerCase().includes("abort");
}

function formatFsError(error: unknown): string {
    const err = error as NodeJS.ErrnoException | undefined;
    if (err?.code === "EBUSY" || err?.code === "EPERM" || err?.code === "EACCES") {
        return "Dosyalar şu anda kullanımda veya erişim engellendi. Çalışan Discord Phoenix penceresini kapatıp tekrar deneyin.";
    }
    return error instanceof Error ? error.message : String(error);
}

async function computeFileSha256(filePath: string, signal: AbortSignal): Promise<{ sha256: string; size: number; }> {
    const fileStats = await stat(filePath);
    const hash = createHash("sha256");
    const stream = createReadStream(filePath);
    let readBytes = 0;

    const onAbort = () => stream.destroy(new DOMException("Aborted", "AbortError"));
    signal.addEventListener("abort", onAbort, { once: true });

    try {
        for await (const chunk of stream) {
            if (signal.aborted) throw new DOMException("Aborted", "AbortError");
            const buf = chunk as Buffer;
            hash.update(buf);
            readBytes += buf.length;
            updateJob({
                phase: "Doğrulanıyor",
                status: "Yerel .distro dosyası doğrulanıyor…",
                completed: readBytes,
                total: fileStats.size,
            });
        }
        return { sha256: hash.digest("hex"), size: fileStats.size };
    } finally {
        signal.removeEventListener("abort", onAbort);
    }
}

async function downloadAndVerifyDistro(
    arch: WindowsArch,
    destPath: string,
    signal: AbortSignal
): Promise<PhoenixLatestInfo> {
    updateJob({
        phase: "Manifest",
        status: "Discord Phoenix sürüm bilgisi kontrol ediliyor…",
        completed: 0,
        total: 0,
        percent: 0,
    });

    const pkg = await getDesktopPackage("win", arch, signal);
    const download = await downloadDesktopPackage(pkg, signal);

    const hash = createHash("sha256");
    const out = createWriteStream(destPath);
    const reader = download.body.getReader();
    let downloaded = 0;

    updateJob({
        phase: "İndiriliyor",
        status: `Discord Phoenix v${pkg.version} (${arch}) indiriliyor…`,
        completed: 0,
        total: pkg.size,
    });

    try {
        while (true) {
            if (signal.aborted) throw new DOMException("Aborted", "AbortError");
            const { done, value } = await reader.read();
            if (done) break;
            if (!value?.length) continue;

            hash.update(value);
            if (!out.write(value)) {
                await new Promise<void>((res, rej) => {
                    const onDrain = () => {
                        cleanup();
                        res();
                    };
                    const onErr = (err: Error) => {
                        cleanup();
                        rej(err);
                    };
                    const cleanup = () => {
                        out.off("drain", onDrain);
                        out.off("error", onErr);
                    };
                    out.once("drain", onDrain);
                    out.once("error", onErr);
                });
            }
            downloaded += value.byteLength;
            updateJob({
                completed: downloaded,
                total: pkg.size,
            });
        }

        await new Promise<void>((res, rej) => {
            out.end((err?: Error | null) => (err ? rej(err) : res()));
        });
    } catch (error) {
        out.destroy();
        await reader.cancel().catch(() => undefined);
        throw error;
    }

    const actualSha256 = hash.digest("hex");
    if (actualSha256 !== pkg.sha256) {
        throw new Error(`SHA-256 doğrulaması başarısız (beklenen ${pkg.sha256.slice(0, 12)}…, alınan ${actualSha256.slice(0, 12)}…).`);
    }

    return {
        version: pkg.version,
        size: pkg.size,
        sha256: pkg.sha256,
        filename: pkg.filename,
    };
}

function createDecompressedTarStream(distroPath: string, compressedSize: number, signal: AbortSignal) {
    const rawStream = createReadStream(distroPath);
    const brotli = createBrotliDecompress();
    let compressedRead = 0;

    rawStream.on("data", chunk => {
        compressedRead += (chunk as Buffer).length;
    });
    rawStream.on("error", err => brotli.destroy(err));

    const onAbort = () => {
        const abortErr = new DOMException("Aborted", "AbortError");
        rawStream.destroy(abortErr);
        brotli.destroy(abortErr);
    };
    signal.addEventListener("abort", onAbort, { once: true });

    rawStream.pipe(brotli);

    const tarStream = Readable.toWeb(brotli) as unknown as ReadableStream<Bytes>;

    return {
        tarStream,
        getProgress: () => ({ completed: compressedRead, total: compressedSize }),
        cleanup: () => {
            signal.removeEventListener("abort", onAbort);
            rawStream.destroy();
            brotli.destroy();
        },
    };
}

async function runInstallJob(opts: StartInstallOptions, jobId: string, signal: AbortSignal) {
    const installDir = resolveInstallDir(opts.installDir);
    const parentDir = dirname(installDir);
    await mkdir(parentDir, { recursive: true });

    const tempRoot = await mkdtemp(join(tmpdir(), "vencord-phoenix-"));
    const stagingDir = await mkdtemp(join(parentDir, ".phoenix-staging-"));
    let backupDir: string | null = null;

    try {
        let distroPath: string;
        let version = "local";
        let sha256 = "";
        let compressedSize = 0;

        if (opts.localDistroPath) {
            distroPath = resolve(opts.localDistroPath);
            const verified = await computeFileSha256(distroPath, signal);
            compressedSize = verified.size;
            sha256 = verified.sha256;
            const expected = opts.expectedSha256?.trim().toLowerCase().replace(/^sha256-/, "");
            if (expected && sha256 !== expected) {
                throw new Error(`Yerel dosya SHA-256 eşleşmedi (beklenen ${expected.slice(0, 12)}…, alınan ${sha256.slice(0, 12)}…).`);
            }
            const nameMatch = basename(dirname(distroPath)).match(/^\d+(?:\.\d+)+$/);
            if (nameMatch) version = nameMatch[0];
        } else {
            distroPath = join(tempRoot, "full.distro");
            const pkg = await downloadAndVerifyDistro(opts.arch, distroPath, signal);
            version = pkg.version;
            sha256 = pkg.sha256;
            compressedSize = pkg.size;
        }

        if (signal.aborted) throw new DOMException("Aborted", "AbortError");

        updateJob({
            phase: "Açılıyor ve Patchleniyor",
            status: "Arşiv açılıyor ve Phoenix kapısı patchleniyor…",
            completed: 0,
            total: compressedSize,
        });

        const { tarStream, getProgress, cleanup } = createDecompressedTarStream(distroPath, compressedSize, signal);

        try {
            for await (const entry of desktopFiles(tarStream, "win", opts.arch, {
                experiments: opts.experiments,
                onProgress: p => {
                    const prog = getProgress();
                    updateJob({
                        status: p.status,
                        completed: prog.completed,
                        total: prog.total,
                    });
                },
                onWarning: msg => {
                    updateJob({ warnings: [...currentJob.warnings, msg] });
                },
            })) {
                if (signal.aborted) throw new DOMException("Aborted", "AbortError");

                const targetPath = join(stagingDir, entry.name);
                await mkdir(dirname(targetPath), { recursive: true });
                await pipeline(Readable.fromWeb(entry.file as never), createWriteStream(targetPath), { signal });

                const prog = getProgress();
                updateJob({
                    status: `Çıkarılıyor: ${entry.name}`,
                    completed: prog.completed,
                    total: prog.total,
                });
            }
        } finally {
            cleanup();
        }

        const executablePath = findExecutableInDir(stagingDir);
        if (!executablePath) {
            throw new Error("Çıkarılan arşivde DiscordDevelopment.exe veya Discord.exe bulunamadı.");
        }

        const meta: InstalledPhoenixMeta = {
            version,
            arch: opts.arch,
            sha256,
            experiments: opts.experiments,
            executable: basename(executablePath),
            patchedAt: new Date().toISOString(),
        };
        await writeFile(join(stagingDir, META_FILENAME), JSON.stringify(meta, null, 2), "utf-8");

        updateJob({
            phase: "Kuruluyor",
            status: "Kurulum klasörüne taşınıyor…",
            completed: compressedSize,
            total: compressedSize,
        });

        if (existsSync(installDir)) {
            backupDir = join(parentDir, `.phoenix-backup-${Date.now()}`);
            try {
                await rename(installDir, backupDir);
            } catch (err) {
                throw new Error(formatFsError(err));
            }
        }

        try {
            await rename(stagingDir, installDir);
        } catch (err) {
            if (backupDir && existsSync(backupDir) && !existsSync(installDir)) {
                await rename(backupDir, installDir).catch(() => undefined);
            }
            throw new Error(formatFsError(err));
        }

        if (backupDir && existsSync(backupDir)) {
            await rm(backupDir, { recursive: true, force: true }).catch(() => undefined);
        }

        if (opts.launchAfter) {
            const installedExe = findExecutableInDir(installDir);
            if (installedExe) {
                spawnDetachedPhoenix(installedExe, installDir, opts.closeDiscord, opts.showSwitcher ?? true);
            }
        }

        if (currentJob.id === jobId) {
            updateJob({
                active: false,
                phase: "Tamamlandı",
                status: `Discord Phoenix v${version} hazır.`,
                completed: 100,
                total: 100,
                percent: 100,
                done: true,
                resultPath: installDir,
                installedVersion: version,
            });
        }
    } catch (error) {
        if (currentJob.id === jobId) {
            updateJob({
                active: false,
                phase: isAbortError(error) ? "İptal Edildi" : "Hata",
                status: isAbortError(error) ? "İşlem iptal edildi." : "",
                error: isAbortError(error) ? "İşlem kullanıcı tarafından iptal edildi." : formatFsError(error),
                done: false,
            });
        }
    } finally {
        await rm(tempRoot, { recursive: true, force: true }).catch(() => undefined);
        await rm(stagingDir, { recursive: true, force: true }).catch(() => undefined);
        if (activeAbortController?.signal === signal) {
            activeAbortController = null;
        }
    }
}

async function runExportZipJob(opts: StartExportZipOptions, jobId: string, signal: AbortSignal) {
    const outputPath = resolve(opts.outputPath);
    const tempRoot = await mkdtemp(join(tmpdir(), "vencord-phoenix-zip-"));

    try {
        let distroPath: string;
        let compressedSize = 0;

        if (opts.localDistroPath) {
            distroPath = resolve(opts.localDistroPath);
            const verified = await computeFileSha256(distroPath, signal);
            compressedSize = verified.size;
            const expected = opts.expectedSha256?.trim().toLowerCase().replace(/^sha256-/, "");
            if (expected && verified.sha256 !== expected) {
                throw new Error(`Yerel dosya SHA-256 eşleşmedi (beklenen ${expected.slice(0, 12)}…, alınan ${verified.sha256.slice(0, 12)}…).`);
            }
        } else {
            distroPath = join(tempRoot, "full.distro");
            const pkg = await downloadAndVerifyDistro(opts.arch, distroPath, signal);
            compressedSize = pkg.size;
        }

        if (signal.aborted) throw new DOMException("Aborted", "AbortError");

        updateJob({
            phase: "ZIP Oluşturuluyor",
            status: "Arşiv patchlenip ZIP olarak sıkıştırılıyor…",
            completed: 0,
            total: compressedSize,
        });

        const { tarStream, getProgress, cleanup } = createDecompressedTarStream(distroPath, compressedSize, signal);

        let zipBlob: Blob;
        try {
            zipBlob = await desktopZip(tarStream, "win", opts.arch, {
                experiments: opts.experiments,
                compress: true,
                onProgress: p => {
                    const prog = getProgress();
                    updateJob({
                        status: p.status,
                        completed: prog.completed,
                        total: prog.total || compressedSize,
                    });
                },
                onWarning: msg => {
                    updateJob({ warnings: [...currentJob.warnings, msg] });
                },
            });
        } finally {
            cleanup();
        }

        if (signal.aborted) throw new DOMException("Aborted", "AbortError");

        await mkdir(dirname(outputPath), { recursive: true });
        const stagingZip = join(dirname(outputPath), `.phoenix-zip-${Date.now()}.tmp`);
        try {
            await pipeline(Readable.fromWeb(zipBlob.stream() as never), createWriteStream(stagingZip), { signal });
            await rename(stagingZip, outputPath);
        } catch (err) {
            await rm(stagingZip, { force: true }).catch(() => undefined);
            throw err;
        }

        if (currentJob.id === jobId) {
            updateJob({
                active: false,
                phase: "Tamamlandı",
                status: `Patched ZIP kaydedildi: ${basename(outputPath)}`,
                completed: 100,
                total: 100,
                percent: 100,
                done: true,
                resultPath: outputPath,
            });
        }
    } catch (error) {
        if (currentJob.id === jobId) {
            updateJob({
                active: false,
                phase: isAbortError(error) ? "İptal Edildi" : "Hata",
                status: isAbortError(error) ? "İşlem iptal edildi." : "",
                error: isAbortError(error) ? "İşlem kullanıcı tarafından iptal edildi." : formatFsError(error),
                done: false,
            });
        }
    } finally {
        await rm(tempRoot, { recursive: true, force: true }).catch(() => undefined);
        if (activeAbortController?.signal === signal) {
            activeAbortController = null;
        }
    }
}

function findCompanionExe(installDir?: string): string | null {
    const appData = process.env.APPDATA || app.getPath("appData");
    const candidates = [
        join(appData, "ErlikDiscordCore", "ErlikDiscord.exe"),
        join(appData, "VencordPhoenixCore", "VencordPhoenix.exe"),
        installDir ? join(installDir, "ErlikDiscord.exe") : "",
        join(dirname(process.execPath), "ErlikDiscord.exe"),
    ].filter(Boolean);

    for (const candidate of candidates) {
        if (existsSync(candidate)) return candidate;
    }
    return null;
}

function spawnDetachedPhoenix(exePath: string, installDir: string, closeDiscord: boolean, showSwitcher = true) {
    const companion = findCompanionExe(installDir);
    const launchEnv = companion
        ? {
            ...process.env,
            DISCORD_LAUNCHER_PATH: companion,
            DISCORD_LAUNCHER_INVOKED_AT_MS: String(Date.now()),
        }
        : process.env;

    const child = spawn(exePath, [], {
        cwd: installDir,
        env: launchEnv,
        detached: true,
        stdio: "ignore",
    });
    child.unref();

    if (showSwitcher && companion) {
        const trayHelper = spawn(companion, ["--tray"], {
            cwd: dirname(companion),
            detached: true,
            stdio: "ignore",
        });
        trayHelper.unref();
    }

    if (closeDiscord) {
        setTimeout(() => {
            app.quit();
        }, 350);
    }
}

export async function getEnvironmentInfo(_: IpcMainInvokeEvent): Promise<PhoenixEnvironmentInfo> {
    return {
        isWindows: process.platform === "win32",
        defaultArch: getDefaultArch(),
        defaultInstallDir: getDefaultInstallDir(),
        switcherAvailable: Boolean(findCompanionExe()),
    };
}

export async function getInstallStatus(_: IpcMainInvokeEvent, installDirInput?: string): Promise<PhoenixInstallStatus> {
    const installDir = resolveInstallDir(installDirInput);
    const executablePath = findExecutableInDir(installDir);
    const metaPath = join(installDir, META_FILENAME);

    let metadata: InstalledPhoenixMeta | undefined;
    if (existsSync(metaPath)) {
        try {
            const raw = await readFile(metaPath, "utf-8");
            metadata = JSON.parse(raw) as InstalledPhoenixMeta;
        } catch {
            metadata = undefined;
        }
    }

    return {
        installed: Boolean(executablePath),
        installDir,
        executablePath,
        metadata,
    };
}

export async function checkLatestVersion(_: IpcMainInvokeEvent, arch: WindowsArch): Promise<PhoenixLatestInfo> {
    const pkg = await getDesktopPackage("win", arch);
    return {
        version: pkg.version,
        size: pkg.size,
        sha256: pkg.sha256,
        filename: pkg.filename,
    };
}

export async function getJobState(_: IpcMainInvokeEvent): Promise<PhoenixJobState> {
    return currentJob;
}

export async function cancelJob(_: IpcMainInvokeEvent): Promise<boolean> {
    if (!activeAbortController) return false;
    activeAbortController.abort();
    return true;
}

function startBackgroundJob(kind: PhoenixJobKind, status: string, runner: (jobId: string, signal: AbortSignal) => Promise<void>) {
    if (currentJob.active) {
        throw new Error("Zaten devam eden bir Phoenix Patcher işlemi var.");
    }

    const id = `job-${++jobCounter}-${Date.now()}`;
    const controller = new AbortController();
    activeAbortController = controller;

    currentJob = {
        active: true,
        id,
        kind,
        phase: "Başlatılıyor",
        status,
        completed: 0,
        total: 0,
        percent: 0,
        warnings: [],
        error: null,
        done: false,
        resultPath: null,
        installedVersion: null,
    };

    void runner(id, controller.signal);
    return id;
}

export async function startInstallOrUpdate(_: IpcMainInvokeEvent, opts: StartInstallOptions): Promise<string> {
    return startBackgroundJob("install", "Phoenix kurulumu başlatılıyor…", (jobId, signal) =>
        runInstallJob(opts, jobId, signal)
    );
}

export async function startExportZip(_: IpcMainInvokeEvent, opts: StartExportZipOptions): Promise<string> {
    return startBackgroundJob("exportZip", "ZIP paketi hazırlanıyor…", (jobId, signal) =>
        runExportZipJob(opts, jobId, signal)
    );
}

export async function patchLocalExecutable(
    _: IpcMainInvokeEvent,
    opts: { inputPath: string; outputPath: string; }
): Promise<PatchExecutableResult> {
    const inputPath = resolve(opts.inputPath);
    const outputPath = resolve(opts.outputPath);

    const bytes = new Uint8Array(await readFile(inputPath));
    patchExperimentSettings(bytes);

    let backupPath: string | undefined;
    if (inputPath.toLowerCase() === outputPath.toLowerCase()) {
        backupPath = `${outputPath}.bak`;
        await copyFile(inputPath, backupPath);
    }

    const staging = join(dirname(outputPath), `.phoenix-exe-${Date.now()}.tmp`);
    try {
        await writeFile(staging, bytes);
        await rename(staging, outputPath);
    } catch (err) {
        await rm(staging, { force: true }).catch(() => undefined);
        throw new Error(formatFsError(err));
    }

    return { outputPath, backupPath };
}

export async function launchPhoenix(
    _: IpcMainInvokeEvent,
    opts: { installDir?: string; closeDiscord: boolean; showSwitcher?: boolean; }
): Promise<string> {
    const installDir = resolveInstallDir(opts.installDir);
    const exePath = findExecutableInDir(installDir);
    if (!exePath) {
        throw new Error(`Kurulum klasöründe Phoenix çalıştırılabilir dosyası bulunamadı (${installDir}).`);
    }

    spawnDetachedPhoenix(exePath, installDir, opts.closeDiscord, opts.showSwitcher ?? true);
    return exePath;
}

export async function switchToCleanDiscord(_: IpcMainInvokeEvent, installDir?: string): Promise<void> {
    const companion = findCompanionExe(installDir ? resolveInstallDir(installDir) : undefined);
    if (!companion) {
        throw new Error("ErlikDiscord.exe yardımcı uygulaması bulunamadı. Lütfen ErlikDiscord.exe ile kurulum yapın.");
    }

    const child = spawn(companion, ["--launch-clean"], {
        cwd: dirname(companion),
        detached: true,
        stdio: "ignore",
    });
    child.unref();

    setTimeout(() => {
        app.quit();
    }, 250);
}

export async function openManagerApp(_: IpcMainInvokeEvent, installDir?: string): Promise<void> {
    const companion = findCompanionExe(installDir ? resolveInstallDir(installDir) : undefined);
    if (!companion) {
        throw new Error("ErlikDiscord.exe bulunamadı.");
    }

    const child = spawn(companion, [], {
        cwd: dirname(companion),
        detached: true,
        stdio: "ignore",
    });
    child.unref();
}

export async function openFolder(_: IpcMainInvokeEvent, dirPath?: string): Promise<string> {
    const resolved = resolveInstallDir(dirPath);
    await mkdir(resolved, { recursive: true });
    return shell.openPath(resolved);
}

export async function uninstallPhoenix(_: IpcMainInvokeEvent, installDirInput?: string): Promise<void> {
    if (currentJob.active) {
        throw new Error("Aktif bir işlem devam ederken kurulum kaldırılamaz.");
    }
    const installDir = resolveInstallDir(installDirInput);
    if (!existsSync(installDir)) return;

    const hasMeta = existsSync(join(installDir, META_FILENAME));
    const hasExe = Boolean(findExecutableInDir(installDir));
    if (!hasMeta && !hasExe) {
        throw new Error("Güvenlik nedeniyle yalnızca geçerli bir Vencord Phoenix kurulum klasörü kaldırılabilir.");
    }

    try {
        await rm(installDir, { recursive: true, force: true });
    } catch (err) {
        throw new Error(formatFsError(err));
    }
}

export async function pickDirectory(_: IpcMainInvokeEvent, defaultPath?: string): Promise<string | null> {
    const res = await dialog.showOpenDialog({
        title: "Phoenix Kurulum Klasörünü Seç",
        defaultPath: defaultPath ? resolveInstallDir(defaultPath) : getDefaultInstallDir(),
        properties: ["openDirectory", "createDirectory"],
    });
    return res.canceled || !res.filePaths.length ? null : res.filePaths[0];
}

export async function pickFile(
    _: IpcMainInvokeEvent,
    opts: { title: string; filters: { name: string; extensions: string[]; }[]; defaultPath?: string; }
): Promise<string | null> {
    const res = await dialog.showOpenDialog({
        title: opts.title,
        defaultPath: opts.defaultPath,
        filters: opts.filters,
        properties: ["openFile"],
    });
    return res.canceled || !res.filePaths.length ? null : res.filePaths[0];
}

export async function pickSaveFile(
    _: IpcMainInvokeEvent,
    opts: { title: string; defaultPath?: string; filters: { name: string; extensions: string[]; }[]; }
): Promise<string | null> {
    const res = await dialog.showSaveDialog({
        title: opts.title,
        defaultPath: opts.defaultPath,
        filters: opts.filters,
    });
    return res.canceled || !res.filePath ? null : res.filePath;
}
