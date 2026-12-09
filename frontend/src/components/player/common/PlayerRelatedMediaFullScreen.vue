<template>
    <div class="player-album-container" tabindex="-1">
        <div v-if="!loading && loaded" class="album-header">
            <div class="album-header-title">
                <div class="album-title"><i class="fas fa-list-ol"></i> {{ $t("Related media") }}</div>
                <button type="button" :title="$t('Close')" class="album-header-btn album-close-btn" @click="close">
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
                </div>
                <div class="album-post-text">{{ renderedCurrentPos }} / {{ albumListLength }}</div>
            </div>
        </div>

        <div v-show="!loading && loaded" ref="albumBody" class="album-body" tabindex="-1">
            <div
                v-for="item in relatedMediaList"
                :key="item.pos"
                class="album-body-item"
                :class="{ current: item.pos === currentPos }"
                :title="item.title || $t('Untitled')"
                tabindex="0"
                @click="clickMedia(item)"
                @keydown="clickOnEnter"
            >
                <MediaItemAlbumThumbnail :item="item" :display-position="true"></MediaItemAlbumThumbnail>

                <div class="album-body-item-title no-btn">
                    {{ item.title || $t("Untitled") }}
                </div>
            </div>
        </div>

        <div v-if="loading" class="album-loader">
            <div class="loading-overlay-loader">
                <div></div>
                <div></div>
                <div></div>
                <div></div>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, useTemplateRef } from "vue";
import MediaItemAlbumThumbnail from "@/components/utils/MediaItemAlbumThumbnail.vue";
import type { MediaListItem, PositionedMediaListItem } from "@/api/models";
import {
    EVENT_NAME_RELATED_MEDIA_LOADING,
    EVENT_NAME_RELATED_MEDIA_POSITION_UPDATED,
    EVENT_NAME_RELATED_MEDIA_UPDATED,
} from "@/global-state/app-events";
import { useI18n } from "@/composables/use-i18n";
import { onApplicationEvent } from "@/composables/on-app-event";
import { clickOnEnter } from "@/utils/events";
import type { AlbumMediaPositionContext } from "@/global-state/album";
import { showSnackBar } from "@/global-state/snack-bar";
import { navigationClickOnMedia } from "@/global-state/navigation";
import {
    getCurrentRelatedMediaId,
    getRelatedMediaList,
    getRelatedMediaPositionContext,
    getRelatedMediaSelf,
    isRelatedMediaLoading,
    relatedMediaToggleLoop,
} from "@/global-state/related-media";

// Emits
const emit = defineEmits<{
    /**
     * Emitted when closed
     */
    (e: "close"): void;
}>();

// Translation
const { $t } = useI18n();

// True if list was loaded
const loaded = ref(!!getRelatedMediaSelf());

// Current related media ID
const relatedMediaId = ref(getCurrentRelatedMediaId());

// Length of the list
const albumListLength = ref(getRelatedMediaList().length + 1);

// List of items
const relatedMediaList = ref<PositionedMediaListItem[]>([]);

// Loading status
const loading = ref(isRelatedMediaLoading());

onApplicationEvent(EVENT_NAME_RELATED_MEDIA_LOADING, (l) => {
    if (l) {
        if (relatedMediaId.value !== getCurrentRelatedMediaId()) {
            loading.value = true;
        }
    } else {
        loading.value = false;
    }
});

// Initial media position context
const initialMediaPositionContext = getRelatedMediaPositionContext();

// Current position
const currentPos = ref(initialMediaPositionContext.pos);

// Rendered current position (to display it to the user)
const renderedCurrentPos = computed<string>(() => {
    if (currentPos.value < 0) {
        return "?";
    } else {
        return "" + (currentPos.value + 1);
    }
});

// Loop
const loop = ref(initialMediaPositionContext.loop);

// Random
const random = ref(initialMediaPositionContext.random);

/**
 * Updates the list
 */
const updateRelatedMediaList = () => {
    if (loaded.value) {
        const list: PositionedMediaListItem[] = [];

        const rSelf = getRelatedMediaSelf();
        list.push({
            pos: 0,
            id: rSelf.id,
            type: rSelf.type,
            title: rSelf.title,
            thumbnail: rSelf.thumbnail,
            duration: rSelf.duration,
            tags: rSelf.tags,
        });

        getRelatedMediaList().forEach((m, i) => {
            list.push({
                pos: i + 1,
                id: m.id,
                type: m.type,
                title: m.title,
                thumbnail: m.thumbnail,
                duration: m.duration,
                tags: m.tags,
            });
        });

        relatedMediaList.value = list;
    }
};

updateRelatedMediaList();

onApplicationEvent(EVENT_NAME_RELATED_MEDIA_UPDATED, (self: MediaListItem, list: MediaListItem[]) => {
    relatedMediaId.value = getCurrentRelatedMediaId();
    loaded.value = !!self;
    albumListLength.value = list ? list.length + 1 : 1;

    updateRelatedMediaList();
});

/**
 * Called when the position changes
 */
const onPosUpdate = (ctx: AlbumMediaPositionContext) => {
    loop.value = ctx.loop;
    random.value = ctx.random;
    currentPos.value = ctx.pos;

    nextTick(scrollToSelected);
};

onMounted(() => {
    onPosUpdate(getRelatedMediaPositionContext());
});

onApplicationEvent(EVENT_NAME_RELATED_MEDIA_POSITION_UPDATED, onPosUpdate);

// Ref to the album body element
const albumBody = useTemplateRef("albumBody");

/**
 * Scrolls to the selected media
 */
const scrollToSelected = () => {
    const cont = albumBody.value;

    if (!cont) {
        return;
    }

    const contBounds = cont.getBoundingClientRect();

    const el = cont.querySelector(".album-body-item.current") as HTMLElement;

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
 * Automatically focuses the container
 */
const autoFocus = () => {
    nextTick(() => {
        albumBody.value?.focus();
    });
};

onMounted(autoFocus);

/**
 * Toggles the album loop
 */
const toggleLoop = () => {
    if (relatedMediaToggleLoop()) {
        showSnackBar($t("Loop enabled"));
    } else {
        showSnackBar($t("Loop disabled"));
    }
};

/**
 * Toggles the album random order
 */
const toggleRandom = () => {
    if (relatedMediaToggleLoop()) {
        showSnackBar($t("Shuffle enabled"));
    } else {
        showSnackBar($t("Shuffle disabled"));
    }
};

/**
 * Closes the album menu
 */
const close = () => {
    emit("close");
};

/**
 * Clicks on media element
 * @param item The media element
 */
const clickMedia = (item: MediaListItem) => {
    navigationClickOnMedia(item.id, false);
    close();
};
</script>
