// Volume composable

"use strict";

import { getPlayerMuted, getPlayerVolume, getVolumeMultiplier, setPlayerMuted, setPlayerVolume } from "@/local-storage/player-preferences";
import type { Ref } from "vue";
import { computed, ref, watch } from "vue";
import { onApplicationEvent } from "./on-app-event";
import { EVENT_NAME_VOLUME_MULTIPLIER_UPDATED } from "@/global-state/app-events";
import type { HelpTooltipType } from "@/utils/player-tooltip";
import { isTouchDevice } from "@/utils/touch";
import { isVaultLocked } from "@/global-state/auth";
import { isPlayerVisible } from "@/global-state/navigation";
import { useKeyboardShortcuts } from "./use-keyboard-shortcuts";

/**
 * Volume composable type
 */
export type ComposablePlayerVolume = {
    /**
     * Volume ref
     */
    volume: Ref<number>;

    /**
     * True to display the volume control
     */
    volumeShown: Ref<boolean>;

    /**
     * Volume multiplier
     */
    volumeMultiplier: Ref<number>;

    /**
     * Effective volume
     */
    effectiveVolume: Ref<number>;

    /**
     * Volume muted?
     */
    muted: Ref<boolean>;

    /**
     * Function to call when the volume is updated by the user
     */
    onUserVolumeUpdated: () => void;

    /**
     * Changes the volume
     * @param v The new volume
     */
    changeVolume: (v: number) => void;

    /**
     * Function to call when the muted setting is updated by the user
     */
    onUserMutedUpdated: () => void;

    /**
     * Toggles the muted state
     */
    toggleMuted: () => void;
};

/**
 * Gets the composable for the plater volume
 * @param mid The media ID ref
 * @param helpTooltip The help tooltip ref
 * @param interactWithControls Function to indicate user interaction with controls
 * @returns The composable
 */
export function usePlayerVolume(
    mid: Ref<number>,
    helpTooltip: Ref<HelpTooltipType>,
    interactWithControls: () => void,
): ComposablePlayerVolume {
    // Current volume
    const volume = ref(getPlayerVolume());

    // Volume control shown?
    const volumeShown = ref(isTouchDevice());

    // Volume multiplier
    const volumeMultiplier = ref(getVolumeMultiplier(mid.value));

    onApplicationEvent(EVENT_NAME_VOLUME_MULTIPLIER_UPDATED, (mediaIdChanged: number, newMultiplier: number) => {
        if (mid.value !== mediaIdChanged) {
            return;
        }

        volumeMultiplier.value = newMultiplier;
        helpTooltip.value = "volume";
    });

    watch(mid, () => {
        volumeMultiplier.value = getVolumeMultiplier(mid.value);
    });

    // Effective volume
    const effectiveVolume = computed<number>(() => Math.max(0, Math.min(1, volume.value * volumeMultiplier.value)));

    /**
     * Called when the volume is updated by the user
     */
    const onUserVolumeUpdated = () => {
        setPlayerVolume(volume.value);
        volumeShown.value = true;
        helpTooltip.value = "volume";
    };

    // Muted?
    const muted = ref(getPlayerMuted());

    /**
     * Called when the muted state is changed by the user
     */
    const onUserMutedUpdated = () => {
        setPlayerMuted(muted.value);
        volumeShown.value = true;
        helpTooltip.value = "volume";
    };

    /**
     * Changes the volume
     * @param v The new volume
     */
    const changeVolume = (v: number) => {
        volume.value = v;
        onUserVolumeUpdated();
    };

    /**
     * Toggles the muted state
     */
    const toggleMuted = () => {
        muted.value = !muted.value;
        onUserMutedUpdated();
    };

    // Keyboard shortcuts
    useKeyboardShortcuts(
        {
            toggleMute: () => {
                toggleMuted();
                interactWithControls();
                return true;
            },
            volumeUp: () => {
                changeVolume(Math.min(1, volume.value + 0.05));

                if (muted.value) {
                    muted.value = false;
                    onUserMutedUpdated();
                }

                interactWithControls();

                return true;
            },
            volumeUpSmall: () => {
                changeVolume(Math.min(1, volume.value + 0.01));

                if (muted.value) {
                    muted.value = false;
                    onUserMutedUpdated();
                }

                interactWithControls();

                return true;
            },
            volumeDown: () => {
                changeVolume(Math.max(0, volume.value - 0.05));

                if (muted.value) {
                    muted.value = false;
                    onUserMutedUpdated();
                }

                interactWithControls();

                return true;
            },
            volumeDownSmall: () => {
                changeVolume(Math.max(0, volume.value - 0.01));

                if (muted.value) {
                    muted.value = false;
                    onUserMutedUpdated();
                }

                interactWithControls();

                return true;
            },
        },
        () => !isVaultLocked() && isPlayerVisible(),
    );

    return {
        volume,
        volumeShown,
        volumeMultiplier,
        effectiveVolume,
        muted,
        onUserVolumeUpdated,
        changeVolume,
        onUserMutedUpdated,
        toggleMuted,
    };
}
