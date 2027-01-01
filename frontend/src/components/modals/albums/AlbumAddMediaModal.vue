<template>
    <ModalDialogContainer ref="container" v-model:display="display" :lock-close="busy" :static="true" @scroll.passive="onPageScroll">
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
                <div v-if="!isUpload" class="modal-title">
                    {{ $t("Search media to add to the album") }}
                </div>
                <div v-if="isUpload" class="modal-title">
                    {{ $t("Upload media to add to the album") }}
                </div>
                <button class="modal-close-btn" :title="$t('Close')" @click="close">
                    <i class="fas fa-times"></i>
                </button>
            </div>
            <div class="modal-body no-padding">
                <div class="horizontal-filter-menu two-child modal-top-menu">
                    <a
                        href="javascript:;"
                        class="horizontal-filter-menu-item"
                        :title="$t('Upload')"
                        :class="{ selected: isUpload }"
                        @click="changeToUpload"
                        ><i class="fas fa-upload"></i> {{ $t("Upload") }}</a
                    >
                    <a
                        href="javascript:;"
                        class="horizontal-filter-menu-item"
                        :title="$t('Search')"
                        :class="{ selected: !isUpload }"
                        @click="changeToSearch"
                        ><i class="fas fa-search"></i> {{ $t("Search") }}</a
                    >
                </div>
                <PageSearch
                    v-if="!isUpload"
                    :in-modal="true"
                    :min="false"
                    :no-album="aid"
                    :page-size="pageSize"
                    :display-titles="displayTitles"
                    :row-size="rowSize"
                    :row-size-min="rowSizeMin"
                    :min-items-size="minItemSize"
                    :max-items-size="maxItemSize"
                    :scroll-key="scrollKey"
                    @select-media="selectMedia"
                ></PageSearch>
                <PageUpload v-if="isUpload" :in-modal="true" :fixed-album="aid" @media-go="close"></PageUpload>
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
            :message="$t('The process of adding the media to the album is still in progress')"
        ></LoadingStatusModal>

        <ErrorMessageModal v-if="errorDisplay" v-model:display="errorDisplay" :message="error"></ErrorMessageModal>
    </ModalDialogContainer>
</template>

<script setup lang="ts">
import ModalDialogContainer from "@/components/modals/common/ModalDialogContainer.vue";
import { ref, useTemplateRef } from "vue";
import PageSearch from "@/components/pages/PageSearch.vue";
import PageUpload from "@/components/pages/PageUpload.vue";
import { makeApiRequest } from "@asanrom/request-browser";
import { emitAppEvent, EVENT_NAME_ADVANCED_SEARCH_GO_TOP, EVENT_NAME_ADVANCED_SEARCH_SCROLL } from "@/global-state/app-events";
import { apiAlbumsAddMediaToAlbum } from "@/api/api-albums";
import type { MediaListItem } from "@/api/models";
import { useI18n } from "@/composables/use-i18n";
import { useModal } from "@/composables/use-modal";
import { usePagePreferences } from "@/composables/use-page-preferences";
import { useCommonRequestErrors } from "@/composables/use-common-request-errors";
import { showSnackBar } from "@/global-state/snack-bar";
import { refreshAlbumsList } from "@/global-state/albums";
import { indicateAlbumMetadataChanged } from "@/global-state/album";
import { getUniqueStringId } from "@/utils/unique-id.ts";
import { useRequestId } from "@/composables/use-request-id";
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
     * Album ID
     */
    aid: {
        type: Number,
        required: true,
    },
});

// Upload or search?
const isUpload = ref(true);

/**
 * Changes to upload mode
 */
const changeToUpload = () => {
    isUpload.value = true;
};

/**
 * Changes to search mode
 */
const changeToSearch = () => {
    isUpload.value = false;
};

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
 * Called when the user selects a media element
 * @param m The media element
 * @param callback The callback
 */
const selectMedia = (m: MediaListItem, callback: () => void) => {
    if (busy.value) {
        return;
    }

    const albumId = props.aid;

    busy.value = true;

    setNamedTimeout(busyRequestId, LOADER_DISPLAY_DELAY, () => {
        busyDisplay.value = true;
    });

    makeApiRequest(apiAlbumsAddMediaToAlbum(albumId, m.id))
        .onSuccess(() => {
            clearNamedTimeout(busyRequestId);

            busy.value = false;
            busyDisplay.value = false;

            showSnackBar($t("Successfully added to album"));

            indicateAlbumMetadataChanged(albumId, true);

            callback();
        })
        .onRequestError((err, handleErr) => {
            clearNamedTimeout(busyRequestId);

            busy.value = false;
            busyDisplay.value = false;

            handleErr(err, {
                unauthorized,
                maxSizeReached: () => {
                    setError($t("The album reached the limit of 1024 elements. Please, consider creating another album."));
                },
                badRequest,
                accessDenied,
                notFound: () => {
                    notFound();
                    refreshAlbumsList(true);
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

    if (!isUpload.value) {
        emitAppEvent(EVENT_NAME_ADVANCED_SEARCH_SCROLL, e, scrollKey);
    }
};

/**
 * Scrolls to the top
 */
const goTop = () => {
    if (!isUpload.value) {
        emitAppEvent(EVENT_NAME_ADVANCED_SEARCH_GO_TOP, scrollKey);
    }

    scrollToTop();
};
</script>
