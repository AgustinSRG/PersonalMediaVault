// Related media global state

"use strict";

import type { MediaListItem } from "@/api/models";
import type { AlbumMediaPositionContext } from "./album";
import {
    addAppEventListener,
    emitAppEvent,
    EVENT_NAME_AUTH_CHANGED,
    EVENT_NAME_NAV_STATUS_CHANGED,
    EVENT_NAME_RELATED_MEDIA_LOADING,
    EVENT_NAME_RELATED_MEDIA_POSITION_UPDATED,
    EVENT_NAME_RELATED_MEDIA_UPDATED,
    EVENT_NAME_UNAUTHORIZED,
} from "./app-events";
import { getUniqueStringId } from "@/utils/unique-id";
import { abortNamedApiRequest, makeNamedApiRequest } from "@asanrom/request-browser";
import { clearNamedTimeout, setNamedTimeout } from "@/utils/named-timeouts";
import { getNavigationStatus, navigationCloseRelatedMedia } from "./navigation";
import { loadRelatedMediaNextPreFetch } from "./next-pre-fetch";
import { isVaultLocked } from "./auth";
import { LOAD_RETRY_DELAY } from "@/constants";
import { loadCurrentMedia } from "./media";
import { apiGetRelatedMedia } from "@/api/api-media-related";
import { getRandomListJump } from "@/utils/random";

/**
 * Current related media state
 */
const CurrentRelatedMediaState = {
    /**
     * Current related media ID,
     * or -1 if no related media selected.
     */
    id: -1,

    /**
     * Loading status of the current related media
     */
    loading: false,

    /**
     * Self basic metadata
     */
    self: null as MediaListItem | null,

    /**
     * List of related media
     */
    related: [] as MediaListItem[],
};

/**
 * Gets the ID of the current related media list
 * @returns The ID or -1 if none selected
 */
export function getCurrentRelatedMediaId(): number {
    return CurrentRelatedMediaState.id;
}

/**
 * Checks if related media list is loading
 * @returns True if loading
 */
export function isRelatedMediaLoading(): boolean {
    return CurrentRelatedMediaState.loading;
}

/**
 * Sets the loading status of the related media list
 * @param loading The loading status
 */
function setRelatedMediaLoading(loading: boolean) {
    CurrentRelatedMediaState.loading = loading;
    emitAppEvent(EVENT_NAME_RELATED_MEDIA_LOADING, loading);
}

/**
 * Gets the self-metadata of the related media
 * @returns The metadata, or null if none selected (or not loaded yet)
 */
export function getRelatedMediaSelf(): MediaListItem | null {
    return CurrentRelatedMediaState.self;
}

/**
 * Returns the related media list
 * @returns The related media list
 */
export function getRelatedMediaList(): MediaListItem[] {
    return CurrentRelatedMediaState.related;
}

/**
 * Sets related media data
 * @param self Self basic metadata
 * @param related List of related media
 */
function setRelatedMediaData(self: MediaListItem | null, related?: MediaListItem[]) {
    CurrentRelatedMediaState.self = self;
    CurrentRelatedMediaState.related = related || [];

    emitAppEvent(EVENT_NAME_RELATED_MEDIA_UPDATED, self, CurrentRelatedMediaState.related);
}

/**
 * Request ID for the related media load process
 */
const REQUEST_ID_RELATED_MEDIA_LOAD = getUniqueStringId();

/**
 * Loads related media
 */
function loadRelatedMedia() {
    if (CurrentRelatedMediaState.id < 0) {
        clearNamedTimeout(REQUEST_ID_RELATED_MEDIA_LOAD);
        abortNamedApiRequest(REQUEST_ID_RELATED_MEDIA_LOAD);

        setRelatedMediaData(null);

        setRelatedMediaLoading(false);

        updateRelatedMediaPositionStatus();

        return;
    }

    setRelatedMediaLoading(true);

    if (isVaultLocked()) {
        return; // Vault is locked
    }

    const id = CurrentRelatedMediaState.id;

    clearNamedTimeout(REQUEST_ID_RELATED_MEDIA_LOAD);
    makeNamedApiRequest(REQUEST_ID_RELATED_MEDIA_LOAD, apiGetRelatedMedia(id))
        .onSuccess((response) => {
            setRelatedMediaData(response.self, response.related);

            setRelatedMediaLoading(false);

            updateRelatedMediaPositionStatus();
        })
        .onRequestError((err, handleErr) => {
            handleErr(err, {
                unauthorized: () => {
                    emitAppEvent(EVENT_NAME_UNAUTHORIZED);
                },
                notFound: () => {
                    setRelatedMediaData(null);

                    setRelatedMediaLoading(false);

                    navigationCloseRelatedMedia();

                    loadCurrentMedia();
                },
                temporalError: () => {
                    // Retry
                    setNamedTimeout(REQUEST_ID_RELATED_MEDIA_LOAD, LOAD_RETRY_DELAY, loadRelatedMedia);
                },
            });
        })
        .onUnexpectedError((err) => {
            console.error(err);
            // Retry
            setNamedTimeout(REQUEST_ID_RELATED_MEDIA_LOAD, LOAD_RETRY_DELAY, loadRelatedMedia);
        });
}

/**
 * Refreshes current related media list, reloading it from the server
 */
export function refreshRelatedMedia() {
    loadRelatedMedia();
}

/**
 * Position status in the related media list
 */
const RelatedMediaPositionStatus: AlbumMediaPositionContext = {
    /**
     * Position of the current media in the current related media list.
     * -1 if the media is not in the related media list
     */
    pos: -1,

    /**
     * Previous element for the current media in the related media list
     */
    prev: null as MediaListItem | null,

    /**
     * Next element for the current media in the related media list
     */
    next: null as MediaListItem | null,

    /**
     * True if loop is enabled
     */
    loop: false,

    /**
     * True if order randomization is enabled
     */
    random: false,
};

/**
 * Gets the current related media position
 * @returns The media position
 */
export function getRelatedMediaPosition(): number {
    return RelatedMediaPositionStatus.pos;
}

/**
 * Gets the related media position context
 * @returns The position context
 */
export function getRelatedMediaPositionContext(): Readonly<AlbumMediaPositionContext> {
    return RelatedMediaPositionStatus;
}

/**
 * Gets related media by index
 * @param i Index
 * @returns The media metadata
 */
function getRelatedMediaByIndex(i: number): MediaListItem | null {
    if (i < 0) {
        return null;
    } else if (i === 0) {
        return CurrentRelatedMediaState.self;
    } else {
        return CurrentRelatedMediaState.related[i - 1] || null;
    }
}

/**
 * Updated the related media position status
 */
export function updateRelatedMediaPositionStatus() {
    const mediaId = getNavigationStatus().media;

    if (!CurrentRelatedMediaState.self || CurrentRelatedMediaState.loading) {
        RelatedMediaPositionStatus.pos = -1;
        RelatedMediaPositionStatus.prev = null;
        RelatedMediaPositionStatus.next = null;
        emitAppEvent(EVENT_NAME_RELATED_MEDIA_POSITION_UPDATED, RelatedMediaPositionStatus);
        loadRelatedMediaNextPreFetch();
        return;
    }

    let mediaPos = -1;

    if (CurrentRelatedMediaState.self.id === mediaId) {
        mediaPos = 0;
    } else {
        for (let i = 0; i < CurrentRelatedMediaState.related.length; i++) {
            if (mediaId === CurrentRelatedMediaState.related[i].id) {
                mediaPos = i + 1;
                break;
            }
        }
    }

    RelatedMediaPositionStatus.pos = mediaPos;

    if (mediaPos >= 0) {
        if (RelatedMediaPositionStatus.random) {
            const randomIndex = getRandomListJump(mediaPos, CurrentRelatedMediaState.related.length + 1);

            RelatedMediaPositionStatus.prev = null;
            RelatedMediaPositionStatus.next = getRelatedMediaByIndex(randomIndex);

            if (RelatedMediaPositionStatus.loop) {
                if (RelatedMediaPositionStatus.next === null) {
                    RelatedMediaPositionStatus.next = getRelatedMediaByIndex(0);
                }
            }
        } else {
            RelatedMediaPositionStatus.prev = getRelatedMediaByIndex(mediaPos - 1);
            RelatedMediaPositionStatus.next = getRelatedMediaByIndex(mediaPos + 1);

            if (RelatedMediaPositionStatus.loop) {
                if (RelatedMediaPositionStatus.prev === null) {
                    RelatedMediaPositionStatus.prev = getRelatedMediaByIndex(CurrentRelatedMediaState.related.length);
                }

                if (RelatedMediaPositionStatus.next === null) {
                    RelatedMediaPositionStatus.next = getRelatedMediaByIndex(0);
                }
            }
        }
    } else {
        RelatedMediaPositionStatus.prev = null;
        RelatedMediaPositionStatus.next = null;
    }

    emitAppEvent(EVENT_NAME_RELATED_MEDIA_POSITION_UPDATED, RelatedMediaPositionStatus);

    loadRelatedMediaNextPreFetch();
}

/**
 * Toggles loop option
 * @returns The current loop value
 */
export function relatedMediaToggleLoop(): boolean {
    RelatedMediaPositionStatus.loop = !RelatedMediaPositionStatus.loop;
    if (RelatedMediaPositionStatus.loop) {
        RelatedMediaPositionStatus.random = false;
    }

    updateRelatedMediaPositionStatus();

    return RelatedMediaPositionStatus.loop;
}

/**
 * Toggles order randomize option
 * @returns The current order randomize option value
 */
export function relatedMediaToggleRandom(): boolean {
    RelatedMediaPositionStatus.random = !RelatedMediaPositionStatus.random;
    if (RelatedMediaPositionStatus.random) {
        RelatedMediaPositionStatus.loop = false;
    }

    updateRelatedMediaPositionStatus();

    return RelatedMediaPositionStatus.random;
}

/**
 * Initializes related media state
 */
export function initializeRelatedMedia() {
    addAppEventListener(EVENT_NAME_AUTH_CHANGED, loadRelatedMedia);

    addAppEventListener(EVENT_NAME_NAV_STATUS_CHANGED, (navStatus) => {
        if (navStatus.relatedMediaId !== CurrentRelatedMediaState.id) {
            CurrentRelatedMediaState.id = navStatus.relatedMediaId;
            CurrentRelatedMediaState.self = null;
            CurrentRelatedMediaState.related = [];
            loadRelatedMedia();
        }

        updateRelatedMediaPositionStatus();
    });

    CurrentRelatedMediaState.id = getNavigationStatus().relatedMediaId;

    loadRelatedMedia();
}
