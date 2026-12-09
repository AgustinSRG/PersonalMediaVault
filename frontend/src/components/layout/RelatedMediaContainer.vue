<template>
    <div class="album-container" tabindex="-1" @keydown="onHeaderKeyDown">
        <div v-if="!loading && loaded" class="album-header">
            <div class="album-header-title">
                <div class="album-title"><i class="fas fa-photo-film"></i> {{ $t("Related media") }}</div>
                <button type="button" :title="$t('Close')" class="album-header-btn album-close-btn" @click="closePage">
                    <i class="fas fa-times"></i>
                </button>
            </div>

            <div class="album-header-controls">
                <div class="album-buttons">
                    <button type="button" :title="$t('Loop')" class="album-header-btn" :class="{ toggled: loop }" @click="toggleLoop">
                        <i class="fas fa-repeat"></i>
                    </button>

                    <button type="button" :title="$t('Random')" class="album-header-btn" :class="{ toggled: random }" @click="toggleRandom">
                        <i class="fas fa-shuffle"></i>
                    </button>

                    <button
                        v-if="canWrite && relatedMediaList.length < 256"
                        type="button"
                        :title="$t('Add media')"
                        class="album-header-btn"
                        @click="addRelatedMedia"
                    >
                        <i class="fas fa-plus"></i>
                    </button>
                </div>
                <div class="album-post-text">{{ renderedCurrentPos }} / {{ relatedMediaList.length + 1 }}</div>
            </div>
        </div>

        <div v-if="!loading && relatedMediaSelf" class="related-media-self">
            <a
                :key="relatedMediaSelf.pos"
                :href="getMediaURL(relatedMediaSelf)"
                target="_blank"
                rel="noopener noreferrer"
                class="album-body-item"
                :class="{
                    current: relatedMediaSelf.pos === currentPos,
                }"
                :title="relatedMediaSelf.title || $t('Untitled')"
                @click="clickMedia(relatedMediaSelf, $event)"
            >
                <MediaItemAlbumThumbnail :item="relatedMediaSelf" :display-position="true"></MediaItemAlbumThumbnail>

                <div class="album-body-item-title">
                    {{ relatedMediaSelf.title || $t("Untitled") }}
                </div>
            </a>
        </div>

        <div
            v-show="!loading && loaded"
            ref="listBody"
            class="album-body related-media-body"
            :class="{ 'is-dragging': dragging }"
            tabindex="-1"
            @scroll.passive="onScroll"
            @keydown="onBodyKeyDown"
        >
            <a
                v-for="item in relatedMediaList"
                :key="item.pos"
                :href="getMediaURL(item)"
                target="_blank"
                rel="noopener noreferrer"
                class="album-body-item"
                :class="{
                    current: item.pos === currentPos,
                    dragging: item.pos === draggingPosition,
                    'dragging-over': item.pos === draggingOverPosition,
                }"
                :title="item.title || $t('Untitled')"
                @click="clickMedia(item, $event)"
                @dragstart="onDrag(item, $event)"
            >
                <MediaItemAlbumThumbnail :item="item" :display-position="true"></MediaItemAlbumThumbnail>

                <div class="album-body-item-title">
                    {{ item.title || $t("Untitled") }}
                </div>

                <button
                    v-if="canWrite"
                    type="button"
                    :title="$t('Options')"
                    class="album-body-btn"
                    @click="showOptions(item, item.pos, $event)"
                    @mousedown="stopPropagationEvent"
                    @touchstart="stopPropagationEvent"
                >
                    <i class="fas fa-bars"></i>
                </button>
            </a>
            <div
                v-if="dragging && relatedMediaList.length > 0 && draggingOverPosition > relatedMediaList[relatedMediaList.length - 1].pos"
                class="dragging-padding-bottom"
            ></div>
        </div>

        <div
            v-if="dragging && draggingItem"
            class="album-dragging-helper"
            :style="{ top: mouseY - 65 + 'px', left: mouseX - 65 + 'px' }"
            @click="stopPropagationEvent"
        >
            <div
                :href="getMediaURL(draggingItem)"
                target="_blank"
                rel="noopener noreferrer"
                class="album-body-item"
                :class="{ current: draggingItem.pos === currentPos }"
                :title="draggingItem.title || $t('Untitled')"
            >
                <MediaItemAlbumThumbnail :item="draggingItem" :display-position="true"></MediaItemAlbumThumbnail>

                <div class="album-body-item-title">
                    {{ draggingItem.title || $t("Untitled") }}
                </div>

                <button v-if="canWrite" type="button" :title="$t('Options')" class="album-body-btn" disabled>
                    <i class="fas fa-bars"></i>
                </button>
            </div>
        </div>

        <AlbumContextMenu
            v-if="contextShown"
            v-model:shown="contextShown"
            :media-index="contextIndex"
            :album-length="listLength"
            :x="contextX"
            :y="contextY"
            @move-up="moveMediaUp"
            @move-down="moveMediaDown"
            @move-top="moveMediaTop"
            @move-bottom="moveMediaBottom"
            @change-pos="changeMediaPos"
            @media-remove="removeMedia"
        ></AlbumContextMenu>

        <AddRelatedMediaModal
            v-if="displayUpload"
            v-model:display="displayUpload"
            :mid="relatedMediaId"
            :related-media="relatedMediaList"
            @add-media="onAddMedia"
        ></AddRelatedMediaModal>

        <RelatedMediaGoToPosModal v-if="displayGoPos" v-model:display="displayGoPos"></RelatedMediaGoToPosModal>

        <RelatedMediaMovePosModal
            v-model:display="displayMovePos"
            :position-to-move="positionToMove"
            :list-length="listLength"
            @move="moveMedia"
        ></RelatedMediaMovePosModal>

        <ErrorMessageModal v-if="errorDisplay" v-model:display="errorDisplay" :message="error"></ErrorMessageModal>

        <LoadingOverlay v-if="loading"></LoadingOverlay>
    </div>
</template>

<script setup lang="ts">
import { apiRelatedMediaAdd, apiRelatedMediaMove, apiRelatedMediaRemove } from "@/api/api-media-related";
import type { MediaListItem, PositionedMediaListItem } from "@/api/models";
import { onApplicationEvent } from "@/composables/on-app-event";
import { onDocumentEvent } from "@/composables/on-document-event";
import { useCommonRequestErrors } from "@/composables/use-common-request-errors";
import { useGlobalKeyboardHandler } from "@/composables/use-global-keyboard-handler";
import { useI18n } from "@/composables/use-i18n";
import { useInterval } from "@/composables/use-interval";
import { useUserPermissions } from "@/composables/use-user-permissions";
import type { AlbumMediaPositionContext } from "@/global-state/album";
import {
    emitAppEvent,
    EVENT_NAME_RELATED_MEDIA_LOADING,
    EVENT_NAME_RELATED_MEDIA_POSITION_UPDATED,
    EVENT_NAME_RELATED_MEDIA_UPDATED,
} from "@/global-state/app-events";
import { isVaultLocked } from "@/global-state/auth";
import { getNavigationStatus, navigationClickOnMedia, navigationCloseRelatedMedia } from "@/global-state/navigation";
import {
    getCurrentRelatedMediaId,
    getRelatedMediaList,
    getRelatedMediaPositionContext,
    getRelatedMediaSelf,
    isRelatedMediaLoading,
    refreshRelatedMedia,
    relatedMediaToggleLoop,
    relatedMediaToggleRandom,
    updateRelatedMediaPositionStatus,
} from "@/global-state/related-media";
import { showSnackBar } from "@/global-state/snack-bar";
import { getFrontendUrl } from "@/utils/api";
import { isTouchDevice } from "@/utils/touch";
import { makeApiRequest } from "@asanrom/request-browser";
import { computed, defineAsyncComponent, nextTick, onMounted, ref, useTemplateRef } from "vue";
import LoadingOverlay from "./LoadingOverlay.vue";
import { stopPropagationEvent } from "@/utils/events.ts";
import MediaItemAlbumThumbnail from "../utils/MediaItemAlbumThumbnail.vue";
import AlbumContextMenu from "../utils/AlbumContextMenu.vue";

const RelatedMediaGoToPosModal = defineAsyncComponent({
    loader: () => import("@/components/modals/RelatedMediaGoToPosModal.vue"),
});

const RelatedMediaMovePosModal = defineAsyncComponent({
    loader: () => import("@/components/modals/RelatedMediaMovePosModal.vue"),
});

const AddRelatedMediaModal = defineAsyncComponent({
    loader: () => import("@/components/modals/AddRelatedMediaModal.vue"),
});

const ErrorMessageModal = defineAsyncComponent({
    loader: () => import("@/components/modals/ErrorMessageModal.vue"),
});

// Translation
const { $t } = useI18n();

// User permissions
const { canWrite } = useUserPermissions();

// Reference to the album body element
const listBody = useTemplateRef("listBody");

// Display the upload modal?
const displayUpload = defineModel<boolean>("displayUpload");

/**
 * Opens the modal to add related media
 */
const addRelatedMedia = () => {
    displayUpload.value = true;
};

onMounted(() => {
    if (displayUpload.value) {
        displayUpload.value = false;
    }
});

// Loading flag
const loading = ref(isRelatedMediaLoading());

// Related media ID
const relatedMediaId = ref(getCurrentRelatedMediaId());

// Metadata of the self related media
const relatedMediaSelf = ref<PositionedMediaListItem>(null);

// Related media list
const relatedMediaList = ref<PositionedMediaListItem[]>([]);

// List length
const listLength = computed<number>(() => {
    return 1 + relatedMediaList.value.length;
});

// True if list was loaded
const loaded = ref(!!getRelatedMediaSelf());

// True if the album list must be scrolled
const mustScroll = ref(true);

// Initial media position context
const initialMediaPositionContext = getRelatedMediaPositionContext();

// Current position in the album
const currentPos = ref(initialMediaPositionContext.pos);

// Rendered current position (to display)
const renderedCurrentPos = computed(() => {
    if (currentPos.value < 0) {
        return "?";
    } else {
        return "" + (currentPos.value + 1);
    }
});

// ID of the current media
const currentPosMedia = ref(currentPos.value >= 0 ? getNavigationStatus().media : -1);

// Loop option
const loop = ref(initialMediaPositionContext.loop);

// Random order option
const random = ref(initialMediaPositionContext.random);

onApplicationEvent(EVENT_NAME_RELATED_MEDIA_UPDATED, (rSelf) => {
    const rMediaId = getCurrentRelatedMediaId();

    if (rMediaId !== relatedMediaId.value) {
        mustScroll.value = true;
    }

    relatedMediaId.value = rMediaId;

    loaded.value = !!rSelf;

    updateRelatedMediaList(!mustScroll.value);
});

onApplicationEvent(EVENT_NAME_RELATED_MEDIA_LOADING, (l) => {
    if (l) {
        if (relatedMediaId.value !== getCurrentRelatedMediaId()) {
            loading.value = true;
        }
    } else {
        loading.value = false;
    }
});

/**
 * Updates related media list
 * @param preserveWindowScroll True to preserve scroll
 */
const updateRelatedMediaList = (preserveWindowScroll?: boolean) => {
    currentMenuOpen.value = -1;

    let currentScroll = 0;

    const conEl = listBody.value;

    if (conEl) {
        currentScroll = conEl.scrollTop;
    }

    if (loaded.value) {
        const rSelf = getRelatedMediaSelf();
        relatedMediaSelf.value = {
            pos: 0,
            id: rSelf.id,
            type: rSelf.type,
            title: rSelf.title,
            thumbnail: rSelf.thumbnail,
            duration: rSelf.duration,
            tags: rSelf.tags,
        };

        relatedMediaList.value = getRelatedMediaList().map((m, i) => {
            return {
                pos: i + 1,
                id: m.id,
                type: m.type,
                title: m.title,
                thumbnail: m.thumbnail,
                duration: m.duration,
                tags: m.tags,
            };
        });

        if (preserveWindowScroll) {
            nextTick(() => {
                const conEl = listBody.value;

                if (conEl) {
                    conEl.scrollTop = Math.min(currentScroll, conEl.scrollHeight - conEl.getBoundingClientRect().height);
                }
            });
        }
    }
};

/**
 * Call when list position updates
 */
const onListPosUpdate = (ctx: AlbumMediaPositionContext) => {
    loop.value = ctx.loop;
    random.value = ctx.random;

    let newMustScroll = false;

    const newPosMedia = ctx.pos >= 0 ? getNavigationStatus().media : -1;

    if (mustScroll.value || currentPosMedia.value !== newPosMedia) {
        mustScroll.value = false;
        newMustScroll = true;
    }

    currentPos.value = ctx.pos;
    currentPosMedia.value = newPosMedia;

    if (newMustScroll && currentPos.value >= 0) {
        nextTick(() => {
            scrollToSelected();
        });
    }
};

onApplicationEvent(EVENT_NAME_RELATED_MEDIA_POSITION_UPDATED, onListPosUpdate);

onMounted(() => {
    updateRelatedMediaList();

    mustScroll.value = true;

    onListPosUpdate(getRelatedMediaPositionContext());
});

/**
 * Closes the page
 */
const closePage = () => {
    navigationCloseRelatedMedia();
};

/**
 * Toggles the loop option
 */
const toggleLoop = () => {
    if (relatedMediaToggleLoop()) {
        showSnackBar($t("Loop enabled"));
    } else {
        showSnackBar($t("Loop disabled"));
    }
};

/**
 * Toggles the random option
 */
const toggleRandom = () => {
    if (relatedMediaToggleRandom()) {
        showSnackBar($t("Shuffle enabled"));
    } else {
        showSnackBar($t("Shuffle disabled"));
    }
};

// Displays the modal to go to a position in the list
const displayGoPos = ref(false);

// Position of the item the context menu is open for
const currentMenuOpen = ref(-1);

// True if context menu shown
const contextShown = ref(false);

// Index of the media for the context menu
const contextIndex = ref(-1);

// X coordinate of context menu
const contextX = ref(0);

// Y coordinate of context menu
const contextY = ref(0);

// Displays the modal to move a media to another position
const displayMovePos = ref(false);

// Media position to move for the modal
const positionToMove = ref(0);

/**
 * Closes the context menu
 */
const closeOptionsMenu = () => {
    if (contextShown.value) {
        contextShown.value = false;
    }
};

/**
 * Shows the context menu
 * @param item The media item
 * @param i The index of the item
 * @param event The mouse event
 */
const showOptions = (item: PositionedMediaListItem, i: number, event: MouseEvent) => {
    event.preventDefault();
    event.stopPropagation();

    if (contextShown.value && currentMenuOpen.value === item.pos) {
        currentMenuOpen.value = -1;
        contextShown.value = false;
    } else {
        currentMenuOpen.value = item.pos;
        contextShown.value = true;
        contextIndex.value = i;

        const targetRect = (event.target as HTMLElement).getBoundingClientRect();

        contextX.value = targetRect.left + targetRect.width;

        if (targetRect.top > window.innerHeight / 2) {
            contextY.value = targetRect.top;
        } else {
            contextY.value = targetRect.top + targetRect.height;
        }
    }
};

/**
 * Moves the selected media up one position
 * @param i The index of the media
 */
const moveMediaUp = (i: number) => {
    if (i > 1) {
        moveMedia(i - 1, i - 2);
    }
};

/**
 * Moves the selected media to the top
 * @param i The index of the media
 */
const moveMediaTop = (i: number) => {
    if (i > 1) {
        moveMedia(i - 1, 0);
    }
};

/**
 * Moves the selected media down one position
 * @param i The index of the media
 */
const moveMediaDown = (i: number) => {
    if (i < relatedMediaList.value.length) {
        moveMedia(i - 1, i);
    }
};

/**
 * Moves the selected media to the bottom
 * @param i The index of the media
 */
const moveMediaBottom = (i: number) => {
    if (i < relatedMediaList.value.length) {
        moveMedia(i - 1, relatedMediaList.value.length);
    }
};

/**
 * Opens a modal to change the position of a media element
 * @param i The index of the media
 */
const changeMediaPos = (i: number) => {
    positionToMove.value = i;
    displayMovePos.value = true;
};

// Request error
const { error, errorDisplay, setError, unauthorized, badRequest, accessDenied, notFound, serverError, networkError } =
    useCommonRequestErrors();

/**
 * Performs the request to add a media element
 * @param media Media element
 * @param callback Callback
 */
const onAddMedia = (media: MediaListItem, callback: () => void) => {
    const rMediaId = relatedMediaId.value;

    makeApiRequest(apiRelatedMediaAdd(rMediaId, media.id))
        .onSuccess(() => {
            showSnackBar($t("Successfully added to related media"));

            refreshRelatedMedia();

            callback();
        })
        .onRequestError((err, handleErr) => {
            handleErr(err, {
                unauthorized,
                maxSizeReached: () => {
                    setError($t("The related media list reached the limit of 256 elements."));
                },
                badRequest,
                accessDenied,
                notFound: () => {
                    notFound();
                    refreshRelatedMedia();
                },
                serverError,
                networkError,
            });
        })
        .onUnexpectedError((err) => {
            console.error(err);
            setError(err.message);
        });
};

/**
 * Performs the request to move a media
 * @param oldIndex Old media index
 * @param newIndex New media index
 */
const moveMedia = (oldIndex: number, newIndex: number) => {
    const relatedMediaList = getRelatedMediaList();

    if (relatedMediaList.length === 0) {
        return;
    }

    if (oldIndex < 0 || oldIndex >= relatedMediaList.length) {
        return;
    }

    const rMediaId = relatedMediaId.value;
    const mediaId = relatedMediaList[oldIndex].id;

    relatedMediaList.splice(newIndex, 0, relatedMediaList.splice(oldIndex, 1)[0]);

    emitAppEvent(EVENT_NAME_RELATED_MEDIA_UPDATED, getRelatedMediaSelf(), relatedMediaList);

    updateRelatedMediaPositionStatus();

    // Update in server

    makeApiRequest(apiRelatedMediaMove(rMediaId, mediaId, newIndex))
        .onRequestError((err, handleErr) => {
            // Revert changes
            refreshRelatedMedia();
            // Show error
            handleErr(err, {
                unauthorized,
                maxSizeReached: () => {
                    setError($t("The album reached the limit of 1024 elements. Please, consider creating another album."));
                },
                badRequest,
                accessDenied,
                notFound: () => {
                    notFound();
                    refreshRelatedMedia();
                },
                serverError,
                networkError,
            });
        })
        .onUnexpectedError((err) => {
            console.error(err);
            setError(err.message);
        });
};

/**
 * Removes the selected media from the list
 * @param i The index of the media
 */
const removeMedia = (i: number) => {
    const media = relatedMediaList.value[i - 1];

    if (!media) {
        return;
    }

    const rMediaId = relatedMediaId.value;

    makeApiRequest(apiRelatedMediaRemove(rMediaId, media.id))
        .onSuccess(() => {
            showSnackBar($t("Successfully removed from related media list"));
            refreshRelatedMedia();
        })
        .onRequestError((err, handleErr) => {
            handleErr(err, {
                unauthorized,
                accessDenied,
                notFound: () => {
                    notFound();
                    refreshRelatedMedia();
                },
                serverError,
                networkError,
            });
        })
        .onUnexpectedError((err) => {
            console.error(err);
            setError(err.message);
        });
};

// True if an element is being dragged
const dragging = ref(false);

// Position of the element being dragged
const draggingPosition = ref(-1);

// Item being dragged
const draggingItem = ref<PositionedMediaListItem | null>(null);

// Position being dragged over
const draggingOverPosition = ref(-1);

// Current position of the mouse while dragging
const mouseX = ref(0);
const mouseY = ref(0);

// Interval to check the dragging position
const dragCheckInterval = useInterval();

// Delay to check the dragging position (milliseconds)
const DRAG_CHECK_DELAY = 40;

/**
 * Handler for 'dragstart' on a media element
 * @param item The media item
 * @param e The drag event
 */
const onDrag = (item: PositionedMediaListItem, e: DragEvent) => {
    e.preventDefault();

    if (isTouchDevice()) {
        return; // Disabled for touch devices
    }

    if (!canWrite.value) {
        return; // Cannot alter the album
    }

    dragging.value = true;
    draggingItem.value = item;
    draggingPosition.value = item.pos;
    draggingOverPosition.value = item.pos;

    dragCheckInterval.set(onDragCheck, DRAG_CHECK_DELAY);
};

/**
 * Gets the URL for a media element
 * @param item The media item
 * @returns The URL
 */
const getMediaURL = (item: PositionedMediaListItem) => {
    return getFrontendUrl({
        media: item.id,
        rmi: relatedMediaId.value,
    });
};

/**
 * Handler for when a media item is clicked
 * @param item The media item
 * @param e The click event
 */
const clickMedia = (item: PositionedMediaListItem, e?: MouseEvent) => {
    if (e) {
        e.preventDefault();
    }

    navigationClickOnMedia(item.id, false);
};

/**
 * Scrolls container to selected element
 */
const scrollToSelected = () => {
    const cont = listBody.value;

    if (!cont) {
        return;
    }

    const contBounds = cont.getBoundingClientRect();

    const el = cont.querySelector(".album-body-item.current");

    if (!el) {
        return;
    }

    const elBounds = el.getBoundingClientRect();
    const elTopRel = elBounds.top - contBounds.top + cont.scrollTop;

    const expectedTop = contBounds.height / 2 - elBounds.height / 2;

    const scroll = Math.max(0, Math.min(cont.scrollHeight - contBounds.height, elTopRel - expectedTop));

    cont.scrollTop = scroll;
};

/**
 * Checks the dragging position
 */
const onDragCheck = () => {
    const con = listBody.value;

    if (!con) {
        return;
    }

    const conBounds = con.getBoundingClientRect();

    if (mouseX.value >= conBounds.left - 420) {
        // Auto scroll

        const relTop = (mouseY.value - conBounds.top) / (conBounds.height || 1);
        const scrollStep = Math.floor(conBounds.height / 10);

        if (relTop <= 0.1) {
            con.scrollTop = Math.max(0, con.scrollTop - scrollStep);
        } else if (relTop >= 0.9) {
            con.scrollTop = Math.min(con.scrollHeight - conBounds.height, con.scrollTop + scrollStep);
        }
    }

    // Check drop position
    checkDropPosition();
};

/**
 * Checks the position where the dragging element will be dropped
 */
const checkDropPosition = () => {
    const con = listBody.value;

    if (!con) {
        return;
    }

    const conBounds = con.getBoundingClientRect();

    if (relatedMediaList.value.length === 0) {
        return;
    }

    const item = con.querySelector(".album-body-item:not(.dragging)") as HTMLElement;

    if (!item) {
        return;
    }

    if (mouseX.value < conBounds.left - 420) {
        draggingOverPosition.value = -1;
        return;
    }

    const itemHeight = item.getBoundingClientRect().height;

    const firstPos = relatedMediaList.value[0].pos;
    const lastPos = relatedMediaList.value[relatedMediaList.value.length - 1].pos;
    const containerScrollTop = con.scrollTop;

    draggingOverPosition.value = Math.min(
        lastPos + 1,
        Math.max(firstPos, firstPos + Math.round((mouseY.value - conBounds.top + containerScrollTop) / itemHeight)),
    );
};

onDocumentEvent("mousemove", (e: MouseEvent) => {
    mouseX.value = e.pageX;
    mouseY.value = e.pageY;
});

onDocumentEvent("mouseup", () => {
    if (!dragging.value) {
        return;
    }

    dragCheckInterval.clear();

    // Check drop position

    checkDropPosition();

    // Move element if needed

    if (draggingOverPosition.value >= 0 && draggingPosition.value >= 0) {
        const initialPosition = draggingPosition.value;
        const finalPosition =
            draggingOverPosition.value > draggingPosition.value ? draggingOverPosition.value - 1 : draggingOverPosition.value;

        if (initialPosition !== finalPosition) {
            moveMedia(initialPosition - 1, finalPosition - 1);
        }
    }

    // Reset dragging
    dragging.value = false;
    draggingPosition.value = -1;
    draggingOverPosition.value = -1;
});

/**
 * Event handler for 'keydown' on the header element
 * @param e The keyboard event
 */
const onHeaderKeyDown = (e: KeyboardEvent) => {
    if (e.key === "ArrowUp" || e.key === "ArrowDown") {
        e.stopPropagation();

        listBody.value?.focus();
    }
};

/**
 * Event handler for 'scroll' on the list container
 * @param e The scroll event
 */
const onScroll = () => {
    closeOptionsMenu();
};

/**
 * Event handler for 'keydown' on the album body element
 * @param e The keyboard event
 */
const onBodyKeyDown = (e: KeyboardEvent) => {
    if (e.key === "ArrowUp" || e.key === "ArrowDown") {
        e.stopPropagation();
    }
};

// Priority for the global keyboard handler
const KEYBOARD_HANDLER_PRIORITY = 10;

// Global keyboard handler
useGlobalKeyboardHandler((event: KeyboardEvent): boolean => {
    if (isVaultLocked() || getNavigationStatus().layout !== "related-media" || !event.key || event.ctrlKey) {
        return false;
    }

    const completeList = relatedMediaList.value;

    switch (event.key) {
        case "l":
        case "L":
            toggleLoop();
            return true;
        case "r":
        case "R":
            toggleRandom();
            return true;

        case "q":
        case "Q":
            closePage();
            return true;
        case "g":
        case "G":
            displayGoPos.value = true;
            return true;
        case "Home":
            if (completeList.length > 0) {
                clickMedia(completeList[0]);
            }
            return true;
        case "End":
            if (completeList.length > 0) {
                clickMedia(completeList[completeList.length - 1]);
            }
            return true;
        default:
            return false;
    }
}, KEYBOARD_HANDLER_PRIORITY);
</script>
