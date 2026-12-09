// Prev-next composable

"use strict";

import type { MediaListItem } from "@/api/models";
import { getCurrentAlbumMediaPositionContext } from "@/global-state/album";
import { getCurrentRelatedMediaId, getRelatedMediaPositionContext } from "@/global-state/related-media";
import type { Ref } from "vue";
import { ref } from "vue";
import { onApplicationEvent } from "./on-app-event";
import { EVENT_NAME_CURRENT_ALBUM_MEDIA_POSITION_UPDATED, EVENT_NAME_RELATED_MEDIA_POSITION_UPDATED } from "@/global-state/app-events";

/**
 * Prev-next composable
 */
export type PrevNextComposable = {
    /**
     * Previous element
     */
    prev: Ref<MediaListItem | null>;

    /**
     * Next element
     */
    next: Ref<MediaListItem | null>;
};

/**
 * Gets prev-next composable
 * @returns The prev-next composable
 */
export function usePrevNext(): PrevNextComposable {
    const initialContext = getCurrentRelatedMediaId() >= 0 ? getRelatedMediaPositionContext() : getCurrentAlbumMediaPositionContext();

    // Previous element
    const prev = ref(initialContext.prev);

    // Next element
    const next = ref(initialContext.next);

    const updateContext = () => {
        const ctx = getCurrentRelatedMediaId() >= 0 ? getRelatedMediaPositionContext() : getCurrentAlbumMediaPositionContext();

        prev.value = ctx.prev;
        next.value = ctx.next;
    };

    onApplicationEvent(EVENT_NAME_CURRENT_ALBUM_MEDIA_POSITION_UPDATED, updateContext);
    onApplicationEvent(EVENT_NAME_RELATED_MEDIA_POSITION_UPDATED, updateContext);

    return {
        prev,
        next,
    };
}
