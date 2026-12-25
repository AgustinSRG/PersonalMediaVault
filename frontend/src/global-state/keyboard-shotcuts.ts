// Keyboard shortcut logic

"use strict";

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
                        key: "S",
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
        getName: ($t) => $t("Media Player"),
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

const OVERRIDES: KeyboardShortcutId[][] = [
    ["togglePlay", "toggleFit"],
    ["timeSlices", "imageNotes"],
];
