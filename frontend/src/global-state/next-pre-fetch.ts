// Next pre-fetch for media lists

"use strict";

import { apiMediaGetMedia } from "@/api/api-media";
import type { MediaData } from "@/api/models";
import { LOAD_RETRY_DELAY } from "@/constants";
import { clearNamedTimeout, setNamedTimeout } from "@/utils/named-timeouts";
import { getUniqueStringId } from "@/utils/unique-id";
import { abortNamedApiRequest, makeNamedApiRequest } from "@asanrom/request-browser";
import { emitAppEvent, EVENT_NAME_NEXT_PRE_FETCH, EVENT_NAME_UNAUTHORIZED } from "./app-events";
import { isVaultLocked } from "./auth";
import { getCurrentMediaId, provideCurrentMediaData } from "./media";
import type { AlbumMediaPositionContext } from "./album";
import { getCurrentAlbumMediaPositionContext } from "./album";
import { getCurrentRelatedMediaId, getRelatedMediaPositionContext } from "./related-media";

/**
 * State for pre-fetching the next media of the list
 */
const NextPrefetchState = {
    /**
     * Is the next element available for pre-fetch?
     */
    available: false,

    /**
     * Is the pre-fetch element being loaded?
     */
    loading: false,

    /**
     * Id of the media being loaded
     */
    id: -1,

    /**
     * Pre-fetched data
     */
    data: null as MediaData | null,
};

/**
 * Gets the media data of the next element in the list (pre-fetched)
 * @returns The metadata or null
 */
export function getNextPrefetchData(): MediaData | null {
    return NextPrefetchState.data;
}

// Request ID for pre-fetch
const REQUEST_ID_NEXT_PRE_FETCH = getUniqueStringId();

/**
 * Loads next pre-fetch for related media
 */
export function loadRelatedMediaNextPreFetch() {
    const relatedMediaId = getCurrentRelatedMediaId();

    if (relatedMediaId < 0) {
        return;
    }

    loadNextPreFetch(getRelatedMediaPositionContext());
}

/**
 * Loads next pre-fetch for album
 */
export function loadAlbumNextPreFetch() {
    const relatedMediaId = getCurrentRelatedMediaId();

    if (relatedMediaId >= 0) {
        return;
    }

    loadNextPreFetch(getCurrentAlbumMediaPositionContext());
}

/**
 * Pre-fetches the next media element for faster transition
 * @param positionContext The position context
 */
function loadNextPreFetch(positionContext: AlbumMediaPositionContext) {
    if (positionContext.next === null || positionContext.next.id === getCurrentMediaId()) {
        clearNamedTimeout(REQUEST_ID_NEXT_PRE_FETCH);
        abortNamedApiRequest(REQUEST_ID_NEXT_PRE_FETCH);

        NextPrefetchState.id = -1;
        NextPrefetchState.data = null;
        NextPrefetchState.loading = false;
        NextPrefetchState.available = false;
        emitAppEvent(EVENT_NAME_NEXT_PRE_FETCH);
        return;
    }

    const mediaId = positionContext.next.id;

    NextPrefetchState.id = mediaId;
    NextPrefetchState.data = null;
    NextPrefetchState.loading = true;
    NextPrefetchState.available = false;

    if (isVaultLocked()) {
        return; // Vault is locked
    }

    clearNamedTimeout(REQUEST_ID_NEXT_PRE_FETCH);
    makeNamedApiRequest(REQUEST_ID_NEXT_PRE_FETCH, apiMediaGetMedia(mediaId))
        .onSuccess((media) => {
            NextPrefetchState.data = media;
            NextPrefetchState.loading = false;
            NextPrefetchState.available = true;
            emitAppEvent(EVENT_NAME_NEXT_PRE_FETCH);
        })
        .onRequestError((err, handleErr) => {
            handleErr(err, {
                unauthorized: () => {
                    emitAppEvent(EVENT_NAME_UNAUTHORIZED);
                },
                notFound: () => {
                    NextPrefetchState.data = null;
                    NextPrefetchState.loading = false;
                    NextPrefetchState.available = true;
                    emitAppEvent(EVENT_NAME_NEXT_PRE_FETCH);
                },
                temporalError: () => {
                    // Retry
                    setNamedTimeout(REQUEST_ID_NEXT_PRE_FETCH, LOAD_RETRY_DELAY, () => {
                        loadNextPreFetch(positionContext);
                    });
                },
            });
        })
        .onUnexpectedError((err) => {
            console.error(err);
            // Retry
            setNamedTimeout(REQUEST_ID_NEXT_PRE_FETCH, LOAD_RETRY_DELAY, () => {
                loadNextPreFetch(positionContext);
            });
        });
}

/**
 * Checks if pre-fetch is available
 * @returns True if the pre-fetched data was set, so no load is needed
 */
export function checkNextPrefetch(): boolean {
    if (NextPrefetchState.available && NextPrefetchState.data && NextPrefetchState.data.id === getCurrentMediaId()) {
        provideCurrentMediaData(NextPrefetchState.data);
        return true;
    } else {
        return false;
    }
}
