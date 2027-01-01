<template>
    <ModalDialogContainer ref="container" v-model:display="display" :static="true" @scroll.passive="onPageScroll">
        <div
            class="modal-dialog modal-xl modal-height-100"
            role="document"
            :class="{ 'rounded-corners-cells': roundedCorners }"
            :style="{
                '--row-size': rowSize,
                '--row-size-min': rowSizeMin,
                '--min-cell-size': minItemSize + 'px',
                '--max-cell-size': maxItemSize + 'px',
                '--cell-padding': padding + 'px',
            }"
        >
            <div class="modal-header">
                <div class="modal-title">
                    {{ $t("Add related media") }}
                </div>
                <button class="modal-close-btn" :title="$t('Close')" @click="close">
                    <i class="fas fa-times"></i>
                </button>
            </div>
            <div class="modal-body no-padding">
                <PageSearch
                    :in-modal="true"
                    :default-search-by-current-image="true"
                    :min="false"
                    :no-album="-1"
                    :page-size="pageSize"
                    :display-titles="displayTitles"
                    :row-size="rowSize"
                    :row-size-min="rowSizeMin"
                    :min-items-size="minItemSize"
                    :max-items-size="maxItemSize"
                    :remove-media-from-list="mediaElements"
                    :scroll-key="scrollKey"
                    @select-media="selectMedia"
                ></PageSearch>
            </div>

            <div v-if="pageScroll > 0" class="modal-button-br-container">
                <button type="button" :title="$t('Go to the top')" class="modal-button-br" @click="goTop">
                    <i class="fas fa-angles-up"></i>
                </button>
            </div>
        </div>

        <LoadingStatusModal
            v-if="busyDisplay"
            v-model:display="busyDisplay"
            :message="$t('The process of adding the media to the list is still in progress')"
        ></LoadingStatusModal>

        <ErrorMessageModal v-if="errorDisplay" v-model:display="errorDisplay" :message="error"></ErrorMessageModal>
    </ModalDialogContainer>
</template>

<script setup lang="ts">
import ModalDialogContainer from "@/components/modals/common/ModalDialogContainer.vue";
import type { PropType } from "vue";
import { computed, ref, useTemplateRef } from "vue";
import PageSearch from "@/components/pages/PageSearch.vue";
import { emitAppEvent, EVENT_NAME_ADVANCED_SEARCH_GO_TOP, EVENT_NAME_ADVANCED_SEARCH_SCROLL } from "@/global-state/app-events";
import type { MediaListItem } from "@/api/models";
import { useI18n } from "@/composables/use-i18n";
import { useModal } from "@/composables/use-modal";
import { usePagePreferences } from "@/composables/use-page-preferences";
import { getUniqueStringId } from "@/utils/unique-id.ts";
import { apiRelatedMediaAdd } from "@/api/api-media-related";
import { refreshRelatedMedia } from "@/global-state/related-media";
import { showSnackBar } from "@/global-state/snack-bar";
import { makeApiRequest } from "@asanrom/request-browser";
import { useRequestId } from "@/composables/use-request-id";
import { useCommonRequestErrors } from "@/composables/use-common-request-errors";
import { clearNamedTimeout, setNamedTimeout } from "@/utils/named-timeouts";
import { LOADER_DISPLAY_DELAY } from "@/constants";
import ErrorMessageModal from "@/components/modals/common/ErrorMessageModal.vue";
import LoadingStatusModal from "@/components/modals/common/LoadingStatusModal.vue";

// Translation function
const { $t } = useI18n();

// Display model
const display = defineModel<boolean>("display");

// Modal container
const container = useTemplateRef("container");

// Modal composable
const { close, scrollToTop } = useModal(display, container);

// Props
const props = defineProps({
    /**
     * Media ID
     */
    mid: {
        type: Number,
        required: true,
    },

    /**
     * Related media array
     */
    relatedMedia: {
        type: Array as PropType<MediaListItem[]>,
        required: true,
    },
});

// Events
const emit = defineEmits<{
    /**
     * Emitted when media is added, indicating the list needs refresh
     */
    (e: "refresh"): void;
}>();

// Set of media elements not to show
const mediaElements = computed(() => new Set<number>((props.relatedMedia || []).map((e) => e.id).concat(props.mid)));

// Busy status
const busy = ref(false);

// Busy display status
const busyDisplay = ref(false);

// Busy request ID
const busyRequestId = useRequestId();

// Request error
const { error, errorDisplay, setError, unauthorized, badRequest, accessDenied, notFound, serverError, networkError } =
    useCommonRequestErrors();

/**
 * Performs the request to add a media element
 * @param media Media element
 * @param callback Callback
 */
const selectMedia = (media: MediaListItem, callback: () => void) => {
    if (busy.value) {
        return;
    }

    const rMediaId = props.mid;

    busy.value = true;

    setNamedTimeout(busyRequestId, LOADER_DISPLAY_DELAY, () => {
        busyDisplay.value = true;
    });

    makeApiRequest(apiRelatedMediaAdd(rMediaId, media.id))
        .onSuccess(() => {
            clearNamedTimeout(busyRequestId);

            busy.value = false;
            busyDisplay.value = false;

            showSnackBar($t("Successfully added to related media"));

            refreshRelatedMedia();

            callback();

            emit("refresh");
        })
        .onRequestError((err, handleErr) => {
            clearNamedTimeout(busyRequestId);

            busy.value = false;
            busyDisplay.value = false;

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
            clearNamedTimeout(busyRequestId);

            busy.value = false;
            busyDisplay.value = false;

            console.error(err);
            setError(err.message);
        });
};

// Page preferences
const { pageSize, rowSize, rowSizeMin, minItemSize, maxItemSize, padding, displayTitles, roundedCorners } = usePagePreferences("search");

// Page scroll
const pageScroll = ref(0);

// Scroll key
const scrollKey = getUniqueStringId();

/**
 * Event handler for 'scroll'
 * @param e The event
 */
const onPageScroll = (e: Event) => {
    pageScroll.value = (e.target as HTMLElement).scrollTop;

    emitAppEvent(EVENT_NAME_ADVANCED_SEARCH_SCROLL, e, scrollKey);
};

/**
 * Scrolls to the top
 */
const goTop = () => {
    emitAppEvent(EVENT_NAME_ADVANCED_SEARCH_GO_TOP, scrollKey);

    scrollToTop();
};
</script>
