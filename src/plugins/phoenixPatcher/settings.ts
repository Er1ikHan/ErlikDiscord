/*
 * Vencord, a Discord client mod
 * Copyright (c) 2026 Vendicated and contributors
 * SPDX-License-Identifier: GPL-3.0-or-later
 */

import { definePluginSettings } from "@api/Settings";
import { OptionType } from "@utils/types";

export const phoenixSettings = definePluginSettings({
    installDir: {
        type: OptionType.STRING,
        description: "Phoenix kurulum klasörü (boş bırakılırsa %LOCALAPPDATA%\\ErlikDiscordPhoenix kullanılır)",
        default: "",
    },
    arch: {
        type: OptionType.SELECT,
        description: "Windows mimarisi",
        options: [
            { label: "Otomatik Algıla", value: "auto", default: true },
            { label: "Windows x64", value: "x64" },
            { label: "Windows ARM64", value: "arm64" },
        ] as const,
    },
    enableExperiments: {
        type: OptionType.BOOLEAN,
        description: "Patch sırasında Discord Experiments ayarlarını Phoenix istemcisinde etkinleştir",
        default: true,
    },
    closeDiscordOnLaunch: {
        type: OptionType.BOOLEAN,
        description: "Phoenix açıldığında mevcut Discord istemcisini kapat (kapalıysa yan yana çalışır)",
        default: false,
    },
    showPhoenixSwitcher: {
        type: OptionType.BOOLEAN,
        description: "Phoenix açıldığında sistem tepsisinde (System Tray) Vencord / Orijinal Discord hızlı geçiş simgesini göster",
        default: true,
    },
});
