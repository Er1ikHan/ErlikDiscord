/*
 * Vencord, a Discord client mod
 * Copyright (c) 2026 Vendicated and contributors
 * SPDX-License-Identifier: GPL-3.0-or-later
 */

export type WindowsArch = "x64" | "arm64";

export interface PhoenixEnvironmentInfo {
    isWindows: boolean;
    defaultArch: WindowsArch;
    defaultInstallDir: string;
    switcherAvailable: boolean;
}

export interface InstalledPhoenixMeta {
    version: string;
    arch: WindowsArch;
    sha256: string;
    experiments: boolean;
    executable: string;
    patchedAt: string;
}

export interface PhoenixInstallStatus {
    installed: boolean;
    installDir: string;
    executablePath?: string;
    metadata?: InstalledPhoenixMeta;
}

export interface PhoenixLatestInfo {
    version: string;
    size: number;
    sha256: string;
    filename: string;
}

export type PhoenixJobKind = "install" | "exportZip";

export interface PhoenixJobState {
    active: boolean;
    id: string | null;
    kind: PhoenixJobKind | null;
    phase: string;
    status: string;
    completed: number;
    total: number;
    percent: number;
    warnings: string[];
    error: string | null;
    done: boolean;
    resultPath: string | null;
    installedVersion: string | null;
}

export interface StartInstallOptions {
    installDir: string;
    arch: WindowsArch;
    experiments: boolean;
    launchAfter: boolean;
    closeDiscord: boolean;
    showSwitcher?: boolean;
    localDistroPath?: string;
    expectedSha256?: string;
}

export interface StartExportZipOptions {
    outputPath: string;
    arch: WindowsArch;
    experiments: boolean;
    localDistroPath?: string;
    expectedSha256?: string;
}

export interface PatchExecutableResult {
    outputPath: string;
    backupPath?: string;
}
