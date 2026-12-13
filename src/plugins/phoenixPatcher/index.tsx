/*
 * Vencord, a Discord client mod
 * Copyright (c) 2026 Vendicated and contributors
 * SPDX-License-Identifier: GPL-3.0-or-later
 */

import { isPluginEnabled } from "@api/PluginManager";
import SettingsPlugin from "@plugins/_core/settings";
import { Devs } from "@utils/constants";
import { removeFromArray } from "@utils/misc";
import definePlugin, { IconProps } from "@utils/types";
import { React } from "@webpack/common";

import PhoenixTab from "./components/PhoenixTab";
import { phoenixSettings } from "./settings";

const ENTRY_KEY = "vencord_phoenix_patcher";

function PhoenixIcon({ width = 20, height = 20, className }: IconProps) {
    return (
        <svg
            width={width}
            height={height}
            viewBox="0 0 24 24"
            fill="currentColor"
            className={className}
            aria-hidden="true"
        >
            <path d="M12.76 2.13a.75.75 0 0 0-1.15.4c-.62 2.18-1.95 3.63-3.43 5.18C6.35 9.63 4.5 11.58 4.5 14.5a7.5 7.5 0 0 0 15 0c0-3.44-1.85-6.24-3.7-8.28a18.8 18.8 0 0 0-3.04-4.09ZM12 20a5.5 5.5 0 0 1-5.5-5.5c0-2.06 1.3-3.55 3.06-5.4.85-.89 1.77-1.86 2.52-3.02.98 1.24 2.08 2.68 2.9 4.2.7 1.3 1.02 2.55 1.02 4.22A5.5 5.5 0 0 1 12 20Zm-.25-7.5c-.97 1.1-1.75 2.03-1.75 3.25a2.5 2.5 0 0 0 5 0c0-1.6-.9-2.8-1.97-3.9a.75.75 0 0 0-1.08.02c-.07.07-.14.15-.2.23v.4Z" />
        </svg>
    );
}

export default definePlugin({
    name: "PhoenixPatcher",
    description: "ErlikDiscord — Downloads, patches, and launches Discord Phoenix directly from Discord Settings (Windows).",
    authors: [Devs.Ven],
    tags: ["Developers", "Utility"],
    enabledByDefault: true,
    settings: phoenixSettings,

    settingsAboutComponent: () => (
        <div style={{ lineHeight: 1.5 }}>
            ErlikDiscord Phoenix Patcher arayüzü Kullanıcı Ayarları içinde <strong>Deneyimler (Experiments)</strong> bölümünün
            hemen altındaki <strong>Phoenix</strong> sekmesinde bulunur. (Deneyimler kapalıysa <strong>Vencord Settings</strong>{" "}
            bölümünün altında görünür.)
        </div>
    ),

    start() {
        removeFromArray(SettingsPlugin.customEntries, e => e.key === ENTRY_KEY);
        SettingsPlugin.customEntries.push({
            key: ENTRY_KEY,
            title: "Phoenix",
            panelTitle: "ErlikDiscord — Discord Phoenix",
            Component: PhoenixTab,
            Icon: PhoenixIcon,
            placement: {
                afterKeyPattern: /experiment/i,
                replaceKeyPattern: /phoenix/i,
                fallbackToVencord: true,
                whenSectionHasPredicate: () => isPluginEnabled("Experiments"),
            },
        });
    },

    stop() {
        removeFromArray(SettingsPlugin.customEntries, e => e.key === ENTRY_KEY);
    },
});
