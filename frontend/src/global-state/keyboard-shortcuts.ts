// Keyboard shortcut logic

"use strict";

import { getPreferredKeyboardShortcuts } from "@/local-storage/app-preferences";
import { addGlobalKeyboardHandler } from "./keyboard";

/**
 * Keyboard shortcut configured key
 */
export type KeyboardShortcutKey = {
    /**
     * The key (must match KeyboardEvent.key)
     * See: https://developer.mozilla.org/en-US/docs/Web/API/UI_Events/Keyboard_event_key_values
     */
    key: string;

    /**
     * Control key must be pressed?
     */
    control?: boolean;

    /**
     * Alt key must be pressed?
     */
    alt?: boolean;

    /**
     * Shift key must be pressed?
     */
    shift?: boolean;
};

/**
 * Keyboard shortcut default configuration
 */
type KeyboardShortcutDefaultConfig = {
    /**
     * Keys the name of the keyboard shortcut
     * @param $t The translation function
     * @returns The name
     */
    getName($t: (k: string) => string): string;

    /**
     * List of keys to trigger the shortcut
     */
    keys: KeyboardShortcutKey[];

    /**
     * Priority
     */
    priority?: number;
};

/**
 * Keyboard shortcut group
 */
type KeyboardShortcutGroup = {
    /**
     * Keys the name of the keyboard shortcut
     * @param $t The translation function
     * @returns The name
     */
    getName($t: (k: string) => string): string;

    /**
     * Default priority for the group
     */
    priority: number;

    /**
     * Registry of shortcuts for the group
     */
    shortcuts: Record<string, KeyboardShortcutDefaultConfig>;
};

const PRIORITY_BASE = 0;
const PRIORITY_PAGE = 10;
const PRIORITY_PLAYER = 100;

/**
 * Keyboard shortcuts registry
 */
const KeyboardShortcutsRegistry = {
    general: {
        getName: ($t) => $t("General"),
        priority: PRIORITY_BASE,
        shortcuts: {
            menu: {
                getName: ($t) => $t("Open the menu"),
                keys: [
                    {
                        key: "M",
                        control: true,
                    },
                ],
            },
            search: {
                getName: ($t) => $t("Search"),
                keys: [
                    {
                        key: "F",
                        control: true,
                    },
                ],
            },
            help: {
                getName: ($t) => $t("Open help menu"),
                keys: [
                    {
                        key: "H",
                        control: true,
                        shift: true,
                    },
                ],
            },
            vaultSettings: {
                getName: ($t) => $t("Open vault settings"),
                keys: [
                    {
                        key: "S",
                        control: true,
                    },
                ],
            },
            accountSettings: {
                getName: ($t) => $t("Open account settings"),
                keys: [
                    {
                        key: "S",
                        control: true,
                        shift: true,
                    },
                ],
            },
            closeVault: {
                getName: ($t) => $t("Close vault"),
                keys: [
                    {
                        key: "Q",
                        control: true,
                    },
                ],
            },
        },
    },
    player: {
        getName: ($t) => $t("Player (Common)"),
        priority: PRIORITY_PLAYER,
        shortcuts: {
            toggleAutoNext: {
                getName: ($t) => $t("Toggle auto next"),
                keys: [
                    {
                        key: "X",
                    },
                ],
            },
            toggleFullScreen: {
                getName: ($t) => $t("Toggle full screen"),
                keys: [
                    {
                        key: "F",
                    },
                ],
            },
            togglePlayerControlVisibility: {
                getName: ($t) => $t("Hide or show player controls"),
                keys: [
                    {
                        key: "C",
                    },
                ],
            },
            playerConfig: {
                getName: ($t) => $t("Show player configuration"),
                keys: [
                    {
                        key: "S",
                    },
                ],
            },
        },
    },
    audioVideo: {
        getName: ($t) => $t("Audios and videos"),
        priority: PRIORITY_PLAYER,
        shortcuts: {
            togglePlay: {
                getName: ($t) => $t("Play / Pause"),
                keys: [
                    {
                        key: " ",
                    },
                    {
                        key: "Enter",
                    },
                    {
                        key: "K",
                    },
                ],
            },
            fastForward: {
                getName: ($t) => $t("Fast forward 5 seconds"),
                keys: [
                    {
                        key: "ArrowRight",
                    },
                ],
            },
            fastForwardSingleFrame: {
                getName: ($t) => $t("Fast forward a single frame (only when paused)"),
                keys: [
                    {
                        key: ",",
                    },
                ],
            },
            rewind: {
                getName: ($t) => $t("Rewind 5 seconds"),
                keys: [
                    {
                        key: "ArrowLeft",
                    },
                ],
            },
            rewindSingleFrame: {
                getName: ($t) => $t("Rewind a single frame (only when paused)"),
                keys: [
                    {
                        key: ".",
                    },
                ],
            },
            nextTimeSlice: {
                getName: ($t) => $t("Skip to the next time slice"),
                keys: [
                    {
                        key: "J",
                    },
                ],
            },
            backBeginTimeSlice: {
                getName: ($t) => $t("Go back to the beginning of the time slice"),
                keys: [
                    {
                        key: "B",
                    },
                ],
            },
            resetTime: {
                getName: ($t) => $t("Go to the beginning of the video / audio"),
                keys: [
                    {
                        key: "Home",
                    },
                ],
            },
            goEnding: {
                getName: ($t) => $t("Go to the end of the video / audio"),
                keys: [
                    {
                        key: "End",
                    },
                ],
            },
            volumeUp: {
                getName: ($t) => $t("Increase volume by 5%"),
                keys: [
                    {
                        key: "ArrowUp",
                    },
                ],
            },
            volumeUpSmall: {
                getName: ($t) => $t("Increase volume by 1%"),
                keys: [
                    {
                        key: "ArrowUp",
                        shift: true,
                    },
                ],
            },
            volumeDown: {
                getName: ($t) => $t("Decrease volume by 5%"),
                keys: [
                    {
                        key: "ArrowDown",
                    },
                ],
            },
            volumeDownSmall: {
                getName: ($t) => $t("Decrease volume by 1%"),
                keys: [
                    {
                        key: "ArrowDown",
                        shift: true,
                    },
                ],
            },
            toggleMute: {
                getName: ($t) => $t("Mute / Unmute"),
                keys: [
                    {
                        key: "M",
                    },
                ],
            },
            toggleLoop: {
                getName: ($t) => $t("Toggle loop"),
                keys: [
                    {
                        key: "L",
                    },
                ],
            },
            toggleSliceLoop: {
                getName: ($t) => $t("Toggle slice loop"),
                keys: [
                    {
                        key: "V",
                    },
                ],
            },
            timeSlices: {
                getName: ($t) => $t("Open time slices editor"),
                keys: [
                    {
                        key: "N",
                    },
                ],
            },
        },
    },
    image: {
        getName: ($t) => $t("Images"),
        priority: PRIORITY_PLAYER,
        shortcuts: {
            toggleFit: {
                getName: ($t) => $t("Fit image into viewport size"),
                keys: [
                    {
                        key: " ",
                    },
                    {
                        key: "Enter",
                    },
                    {
                        key: "K",
                    },
                ],
            },
            scaleUp: {
                getName: ($t) => $t("Increment image scale by 10%"),
                keys: [
                    {
                        key: "+",
                        control: true,
                    },
                ],
            },
            scaleUpSmall: {
                getName: ($t) => $t("Increment image scale by 1%"),
                keys: [
                    {
                        key: "+",
                        control: true,
                        shift: true,
                    },
                ],
            },
            scaleDown: {
                getName: ($t) => $t("Decrement image scale by 10%"),
                keys: [
                    {
                        key: "-",
                        control: true,
                    },
                ],
            },
            scaleDownSmall: {
                getName: ($t) => $t("Decrement image scale by 1%"),
                keys: [
                    {
                        key: "-",
                        control: true,
                        shift: true,
                    },
                ],
            },
            resetScale: {
                getName: ($t) => $t("Reset image scale"),
                keys: [
                    {
                        key: "Z",
                    },
                ],
            },
            imageNotes: {
                getName: ($t) => $t("Edit Image notes"),
                keys: [
                    {
                        key: "N",
                    },
                ],
            },
        },
    },
    media: {
        getName: ($t) => $t("Other media actions"),
        priority: PRIORITY_PLAYER,
        shortcuts: {
            mediaEditor: {
                getName: ($t) => $t("Open media information"),
                keys: [
                    {
                        key: "E",
                    },
                ],
            },
            mediaTags: {
                getName: ($t) => $t("Show media tags"),
                keys: [
                    {
                        key: "T",
                    },
                ],
            },
            mediaDescription: {
                getName: ($t) => $t("Show media description"),
                keys: [
                    {
                        key: "I",
                    },
                ],
            },
            openMediaAlbums: {
                getName: ($t) => $t("Add current media to an album"),
                keys: [
                    {
                        key: "A",
                    },
                ],
            },
            openRelatedMedia: {
                getName: ($t) => $t("Open related media list"),
                keys: [
                    {
                        key: "P",
                    },
                ],
            },
            deleteMedia: {
                getName: ($t) => $t("Delete media"),
                keys: [
                    {
                        key: "Delete",
                    },
                ],
            },
        },
    },
    listsAndPages: {
        getName: ($t) => $t("Media lists and pages"),
        priority: PRIORITY_PAGE,
        shortcuts: {
            next: {
                getName: ($t) => $t("Go to next"),
                keys: [
                    {
                        key: "ArrowRight",
                    },
                    {
                        key: "ArrowRight",
                        shift: true,
                    },
                    {
                        key: "PageDown",
                    },
                ],
            },
            previous: {
                getName: ($t) => $t("Go to previous"),
                keys: [
                    {
                        key: "ArrowLeft",
                    },
                    {
                        key: "ArrowLeft",
                        shift: true,
                    },
                    {
                        key: "PageUp",
                    },
                ],
            },
            goFirst: {
                getName: ($t) => $t("Go to the first element"),
                keys: [
                    {
                        key: "Home",
                    },
                    {
                        key: "Home",
                        shift: true,
                    },
                ],
            },
            goLast: {
                getName: ($t) => $t("Go to the last element"),
                keys: [
                    {
                        key: "End",
                    },
                    {
                        key: "End",
                        shift: true,
                    },
                ],
            },
            goToPosition: {
                getName: ($t) => $t("Go to position"),
                keys: [
                    {
                        key: "G",
                    },
                ],
            },
            toggleAlbumLoop: {
                getName: ($t) => $t("Toggle album loop"),
                keys: [
                    {
                        key: "L",
                        shift: true,
                    },
                ],
            },
            toggleAlbumShuffle: {
                getName: ($t) => $t("Toggle album shuffle"),
                keys: [
                    {
                        key: "R",
                        shift: true,
                    },
                ],
            },
            albumFav: {
                getName: ($t) => $t("Add or remove album to favorites"),
                keys: [
                    {
                        key: "F",
                        shift: true,
                    },
                ],
            },
            createAlbum: {
                getName: ($t) => $t("Create new album (while in album list)"),
                keys: [
                    {
                        key: "+",
                    },
                ],
            },
            reroll: {
                getName: ($t) => $t("Reroll page results"),
                keys: [
                    {
                        key: "R",
                    },
                ],
            },
            closePage: {
                getName: ($t) => $t("Close page at the right (in the split view mode)"),
                keys: [
                    {
                        key: "Q",
                    },
                ],
            },
            closePlayer: {
                getName: ($t) => $t("Close player (in the split view mode)"),
                keys: [
                    {
                        key: "Backspace",
                    },
                ],
            },
        },
    },
} satisfies Record<string, KeyboardShortcutGroup>;

/**
 * Keyboard shortcut group ID
 */
export type KeyboardShortcutGroupId = keyof typeof KeyboardShortcutsRegistry;

/**
 * Keyboard shortcut ID
 */
export type KeyboardShortcutId = {
    [G in KeyboardShortcutGroupId]: keyof (typeof KeyboardShortcutsRegistry)[G]["shortcuts"];
}[KeyboardShortcutGroupId];

/**
 * Conflict overrides
 * Groups of shortcuts that do not conflict with each other
 */
const CONFLICT_OVERRIDES: KeyboardShortcutId[][] = [
    ["togglePlay", "toggleFit"],
    ["timeSlices", "imageNotes"],
];

/**
 * Keyboard shortcut handler
 * Must return true to indicate the shortcut was handled
 */
export type KeyboardShortcutHandler = () => boolean;

/**
 * Keyboard shortcut status
 */
type KeyboardShortcutStatus = {
    /**
     * ID
     */
    id: string;

    /**
     * Group
     */
    group: KeyboardShortcutGroup;

    /**
     * Default configuration
     */
    defaultConfig: KeyboardShortcutDefaultConfig;

    /**
     * List of keys to trigger the shortcut
     */
    keys: KeyboardShortcutKey[];

    /**
     * True if the configure keys are the default ones
     */
    isDefault: boolean;

    /**
     * Priority
     */
    priority: number;

    /**
     * Handlers
     */
    handlers: KeyboardShortcutHandler[];
};

/**
 * Keyboard shortcuts state
 */
const KS_STATE = {
    /**
     * Map of states of keyboard shortcuts
     */
    shortcuts: new Map<KeyboardShortcutId, KeyboardShortcutStatus>(),

    /**
     * Fast access map
     */
    fastAccess: new Map<string, KeyboardShortcutStatus[]>(),
};

/**
 * Loads keyboard shortcuts, initializing the state
 */
export function loadKeyboardShortcuts() {
    KS_STATE.fastAccess.clear();

    const preferredShortcutKeys = getPreferredKeyboardShortcuts();

    const groupIds = Object.keys(KeyboardShortcutsRegistry) as KeyboardShortcutGroupId[];

    for (const groupId of groupIds) {
        const group = KeyboardShortcutsRegistry[groupId] as KeyboardShortcutGroup;

        const shortcutIds = Object.keys(group.shortcuts) as KeyboardShortcutId[];

        for (const shortcutId of shortcutIds) {
            const defaultConfig = group.shortcuts[shortcutId];

            const customKeys = preferredShortcutKeys[shortcutId] || null;

            let status = KS_STATE.shortcuts.get(shortcutId);

            if (!status) {
                status = {
                    id: shortcutId,
                    group,
                    defaultConfig,
                    priority: defaultConfig.priority ?? group.priority,
                    keys: customKeys ?? defaultConfig.keys,
                    isDefault: !customKeys,
                    handlers: [],
                };

                KS_STATE.shortcuts.set(shortcutId, status);
            } else {
                status.keys = customKeys ?? defaultConfig.keys;
                status.isDefault = !customKeys;
            }

            for (const keyDef of status.keys) {
                const key = keyDef.key.toUpperCase();

                let fastAccess = KS_STATE.fastAccess.get(key);

                if (!fastAccess) {
                    fastAccess = [];
                    KS_STATE.fastAccess.set(key, fastAccess);
                }

                fastAccess.push(status);
            }
        }
    }

    // Sort fast access by priority

    KS_STATE.fastAccess.forEach((list) =>
        list.sort((a, b) => {
            if (a.priority > b.priority) {
                return -1;
            } else if (a.priority < b.priority) {
                return 1;
            } else {
                return 0;
            }
        }),
    );
}

/**
 * Checks if event matches shortcut key
 * @param e The event
 * @param key The shortcut key
 * @returns True if it matches
 */
function matchesShortcutKeyEvent(e: KeyboardEvent, key: KeyboardShortcutKey): boolean {
    if (e.key.toUpperCase() !== key.key.toUpperCase()) {
        return false;
    }

    if (!!key.control !== !!e.ctrlKey || !!key.alt !== !!e.altKey || !!key.shift !== !!e.shiftKey) {
        return false;
    }

    return true;
}

/**
 * Checks if event matches shortcut
 * @param e The event
 * @param keys The list of shortcut keys
 * @returns True if it matches
 */
function matchesShortcutEvent(e: KeyboardEvent, keys: KeyboardShortcutKey[]): boolean {
    for (const key of keys) {
        if (matchesShortcutKeyEvent(e, key)) {
            return true;
        }
    }

    return false;
}

/**
 * Function to handle global keyboard events
 * @param e The event
 * @returns true if handled, false otherwise
 */
function handleGlobalKeyboardEvent(e: KeyboardEvent): boolean {
    const shortcutList = KS_STATE.fastAccess.get(e.key.toUpperCase());

    if (!shortcutList) {
        return false;
    }

    for (const shortcut of shortcutList) {
        if (shortcut.handlers.length === 0) {
            continue; // Inactive
        }

        if (!matchesShortcutEvent(e, shortcut.keys)) {
            continue;
        }

        for (const handler of shortcut.handlers) {
            if (handler()) {
                // Handled
                return true;
            }
        }
    }

    return false;
}

/// Lowest priority for shortcuts
const KEYBOARD_SHORTCUTS_HANDLER_PRIORITY = -1;

/**
 * Initializes keyboard shortcuts
 */
export function initializeKeyboardShortcuts() {
    loadKeyboardShortcuts();

    addGlobalKeyboardHandler(handleGlobalKeyboardEvent, KEYBOARD_SHORTCUTS_HANDLER_PRIORITY);
}

/**
 * Adds a handler for a keyboard shortcut
 * @param shortcutId The shortcut ID
 * @param handler The handler function
 */
export function addKeyboardShortcutHandler(shortcutId: KeyboardShortcutId, handler: KeyboardShortcutHandler) {
    const status = KS_STATE.shortcuts.get(shortcutId);

    if (!status) {
        throw new Error("Invalid shortcut ID: " + shortcutId);
    }

    status.handlers.push(handler);
}

/**
 * Removes a handler for a keyboard shortcut
 * @param shortcutId The shortcut ID
 * @param handler The handler function
 */
export function removeKeyboardShortcutHandler(shortcutId: KeyboardShortcutId, handler: KeyboardShortcutHandler) {
    const status = KS_STATE.shortcuts.get(shortcutId);

    if (!status) {
        throw new Error("Invalid shortcut ID: " + shortcutId);
    }

    for (let i = 0; i < status.handlers.length; i++) {
        if (status.handlers[i] === handler) {
            status.handlers.splice(i, 1);
            return;
        }
    }
}

/**
 * Conflict info
 */
export type KeyboardShortcutConflict = {
    /**
     * ID
     */
    id: KeyboardShortcutId;

    /**
     * Name
     */
    getName($t: (k: string) => string): string;
};

/**
 * Checks if keys are equal
 * @param k1 Key 1
 * @param k2 Key 2
 * @returns True if equal
 */
export function keysAreEqual(k1: KeyboardShortcutKey, k2: KeyboardShortcutKey): boolean {
    if (k1.key.toUpperCase() !== k2.key.toUpperCase()) {
        return false;
    }

    return !!k1.control === !!k2.control && !!k1.alt === !!k2.alt && !!k1.shift === !!k2.shift;
}

/**
 * Detects conflict for a specific shortcut and configured keys
 * @param shortcutId The shortcut ID
 * @param keys The keys
 * @returns The shortcut of the conflict, or null
 */
export function detectKeyboardShortcutConflict(
    shortcutId: KeyboardShortcutId,
    keys: KeyboardShortcutKey[],
): KeyboardShortcutConflict | null {
    if (keys.length === 0) {
        return null;
    }

    const shortcutPriority = KS_STATE.shortcuts.get(shortcutId)?.priority || 0;

    const cantConflictSet = new Set<KeyboardShortcutId>();

    for (const oGroup of CONFLICT_OVERRIDES) {
        if (oGroup.includes(shortcutId)) {
            for (const id of oGroup) {
                if (id !== shortcutId) {
                    cantConflictSet.add(id);
                }
            }
        }
    }

    let hasFreeKey = false;
    let conflict: KeyboardShortcutConflict | null = null;

    for (let i = 0; i < keys.length; i++) {
        const key = keys[i];
        const keyUpper = key.key.toUpperCase();

        const shortcutList = KS_STATE.fastAccess.get(keyUpper);

        if (!shortcutList) {
            continue;
        }

        let keyConflict: KeyboardShortcutConflict | null = null;

        for (const shortcut of shortcutList) {
            if (shortcut.id === shortcutId) {
                continue;
            }

            if (cantConflictSet.has(shortcut.id as KeyboardShortcutId)) {
                continue;
            }

            if (!shortcut.keys.find((k) => keysAreEqual(k, key))) {
                continue; // Not same key
            }

            if (shortcut.priority <= shortcutPriority) {
                // Check that the shortcut is not blocked by us

                let hasOtherAvailableKey = false;

                for (const otherKey of shortcut.keys) {
                    if (keysAreEqual(otherKey, key)) {
                        continue;
                    }

                    const availList = KS_STATE.fastAccess.get(otherKey.key.toUpperCase()) || [];

                    const blocker = availList.find(
                        (b) => b.id !== shortcut.id && b.priority >= shortcut.priority && !!b.keys.find((k) => keysAreEqual(k, otherKey)),
                    );

                    if (!blocker) {
                        hasOtherAvailableKey = true;

                        break;
                    }
                }

                if (!hasOtherAvailableKey) {
                    // Conflicted key
                    return {
                        id: shortcut.id as KeyboardShortcutId,
                        getName: shortcut.defaultConfig.getName,
                    };
                }
            }

            if (shortcut.priority >= shortcutPriority) {
                // Conflicted key: Key blocked by higher priority shortcut
                keyConflict = {
                    id: shortcut.id as KeyboardShortcutId,
                    getName: shortcut.defaultConfig.getName,
                };

                if (!conflict) {
                    conflict = keyConflict;
                }
            }
        }

        if (!keyConflict) {
            hasFreeKey = true;
        }
    }

    return hasFreeKey ? null : conflict;
}

/**
 * Shortcut info
 */
export type KeyboardShortcutInfo = {
    /**
     * ID
     */
    id: KeyboardShortcutId;

    /**
     * Name
     */
    getName($t: (k: string) => string): string;

    /**
     * Keys
     */
    keys: KeyboardShortcutKey[];

    /**
     * Uses default keys?
     */
    isDefault: boolean;

    /**
     * Default keys
     */
    defaultKeys: KeyboardShortcutKey[];

    /**
     * Conflict
     */
    conflict?: KeyboardShortcutConflict;
};

/**
 * Shortcut group info
 */
export type KeyboardShortcutGroupInfo = {
    /**
     * Group ID
     */
    id: KeyboardShortcutGroupId;

    /**
     * Name
     */
    getName($t: (k: string) => string): string;

    /**
     * List of shortcuts
     */
    shortcuts: KeyboardShortcutInfo[];
};

/**
 * Gets keyboard shortcut information
 * @returns The information divided into groups
 */
export function getKeyboardShortcutsInfo(): KeyboardShortcutGroupInfo[] {
    const groupsInfo: KeyboardShortcutGroupInfo[] = [];
    const groupIds = Object.keys(KeyboardShortcutsRegistry) as KeyboardShortcutGroupId[];

    for (const groupId of groupIds) {
        const group = KeyboardShortcutsRegistry[groupId] as KeyboardShortcutGroup;

        const groupInfo: KeyboardShortcutGroupInfo = {
            id: groupId,
            getName: group.getName,
            shortcuts: [],
        };

        groupsInfo.push(groupInfo);

        const shortcutIds = Object.keys(group.shortcuts) as KeyboardShortcutId[];

        for (const shortcutId of shortcutIds) {
            const defaultConfig = group.shortcuts[shortcutId];

            const state = KS_STATE.shortcuts.get(shortcutId);

            if (!state) {
                continue;
            }

            const conflict = detectKeyboardShortcutConflict(shortcutId, state.keys);

            groupInfo.shortcuts.push({
                id: shortcutId,
                getName: defaultConfig.getName,
                keys: state.keys.slice(),
                isDefault: state.isDefault,
                defaultKeys: defaultConfig.keys.slice(),
                conflict,
            });
        }
    }

    return groupsInfo;
}
