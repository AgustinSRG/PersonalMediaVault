<template>
    <ModalDialogContainer ref="container" v-model:display="display" :lock-close="busy">
        <form class="modal-dialog modal-md" role="document" @submit="submit">
            <div class="modal-header">
                <div class="modal-title">
                    {{ $t("Delete media") }}
                </div>
                <button type="button" class="modal-close-btn" :title="$t('Close')" @click="close">
                    <i class="fas fa-times"></i>
                </button>
            </div>
            <div class="modal-body">
                <table class="table no-margin no-border">
                    <tbody>
                        <tr>
                            <td class="text-right td-shrink no-padding">
                                <ToggleSwitch v-model:val="deleteConfirmation"></ToggleSwitch>
                            </td>
                            <td>
                                {{ $t("Remember. If you delete the media by accident you would have to re-upload it.") }}
                                <br />
                                {{ $t("Make sure you actually want to delete it.") }}
                            </td>
                        </tr>
                    </tbody>
                </table>
                <div class="form-error">{{ error }}</div>
            </div>
            <div class="modal-footer no-padding">
                <button :disabled="busy || !deleteConfirmation" type="submit" class="modal-footer-btn">
                    <LoadingIcon icon="fas fa-trash-alt" :loading="busy"></LoadingIcon> {{ $t("Delete media") }}
                </button>
            </div>
        </form>

        <AuthConfirmationModal
            v-if="displayAuthConfirmation"
            v-model:display="displayAuthConfirmation"
            :tfa="authConfirmationTfa"
            :cooldown="authConfirmationCooldown"
            :error="authConfirmationError"
            @confirm="performRequest"
        ></AuthConfirmationModal>
    </ModalDialogContainer>
</template>

<script setup lang="ts">
import ModalDialogContainer from "@/components/modals/common/ModalDialogContainer.vue";
import { EVENT_NAME_NAV_STATUS_CHANGED, EVENT_NAME_MEDIA_UPDATE } from "@/global-state/app-events";
import { makeApiRequest } from "@asanrom/request-browser";
import { ref, useTemplateRef, watch } from "vue";
import { apiMediaDeleteMedia } from "@/api/api-media-edit";
import LoadingIcon from "@/components/utils/LoadingIcon.vue";
import ToggleSwitch from "@/components/utils/ToggleSwitch.vue";
import AuthConfirmationModal from "@/components/modals/common/AuthConfirmationModal.vue";
import type { ProvidedAuthConfirmation } from "@/api/api-auth";
import { useI18n } from "@/composables/use-i18n";
import { useModal } from "@/composables/use-modal";
import { onApplicationEvent } from "@/composables/on-app-event";
import { useAuthConfirmation } from "@/composables/use-auth-confirmation";
import { useCommonRequestErrors } from "@/composables/use-common-request-errors";
import { showSnackBar } from "@/global-state/snack-bar";
import { refreshCurrentAlbum } from "@/global-state/album";
import { getCurrentMediaData } from "@/global-state/media";
import { getNavigationStatus, navigationOnDeleteMedia } from "@/global-state/navigation";
import { clearVolumeMultiplier } from "@/local-storage/player-preferences.ts";

// Translation function
const { $t } = useI18n();

// Display model
const display = defineModel<boolean>("display");

// Modal container
const container = useTemplateRef("container");

// Modal composable
const { close, forceClose } = useModal(display, container);

// Current media ID
const currentMedia = ref(getNavigationStatus().media);

onApplicationEvent(EVENT_NAME_NAV_STATUS_CHANGED, (navStatus) => {
    currentMedia.value = navStatus.media;
});

// Current media title
const currentMediaName = ref(getCurrentMediaData()?.title || "");

onApplicationEvent(EVENT_NAME_MEDIA_UPDATE, (mediaData) => {
    currentMediaName.value = mediaData?.title || "";
});

// Delete confirmation
const deleteConfirmation = ref(false);

// Auth confirmation
const {
    displayAuthConfirmation,
    authConfirmationCooldown,
    authConfirmationTfa,
    authConfirmationError,
    requiredAuthConfirmationPassword,
    invalidPassword,
    requiredAuthConfirmationTfa,
    invalidTfaCode,
    cooldown,
} = useAuthConfirmation();

// Busy (request in progress)
const busy = ref(false);

// Request error
const { error, unauthorized, accessDenied, serverError, networkError } = useCommonRequestErrors();

// Resets the error messages
const resetErrors = () => {
    error.value = "";
};

// Reset error when modal opens
watch(display, () => {
    if (display.value) {
        deleteConfirmation.value = false;
        resetErrors();
    }
});

/**
 * Performs the request
 * @param confirmation The auth confirmation
 */
const performRequest = (confirmation: ProvidedAuthConfirmation) => {
    if (busy.value) {
        return;
    }

    resetErrors();

    const mediaId = currentMedia.value;
    const mediaName = currentMediaName.value;

    busy.value = true;

    makeApiRequest(apiMediaDeleteMedia(mediaId, confirmation))
        .onSuccess(() => {
            busy.value = false;

            showSnackBar($t("Media deleted") + ": " + mediaName);

            deleteConfirmation.value = false;

            forceClose();

            refreshCurrentAlbum();

            navigationOnDeleteMedia(mediaId);

            clearVolumeMultiplier(mediaId);
        })
        .onCancel(() => {
            busy.value = false;
        })
        .onRequestError((err, handleErr) => {
            busy.value = false;

            handleErr(err, {
                unauthorized,
                requiredAuthConfirmationPassword,
                invalidPassword,
                requiredAuthConfirmationTfa,
                invalidTfaCode,
                cooldown,
                accessDenied,
                notFound: () => {
                    // Already deleted

                    showSnackBar($t("Media deleted") + ": " + mediaName);

                    deleteConfirmation.value = false;

                    forceClose();

                    refreshCurrentAlbum();

                    navigationOnDeleteMedia(mediaId);
                },
                serverError,
                networkError,
            });
        })
        .onUnexpectedError((err) => {
            busy.value = false;

            error.value = err.message;

            console.error(err);
        });
};

/**
 * Event handler for 'submit'
 * @param e The event
 */
const submit = (e: Event) => {
    e.preventDefault();

    performRequest({});
};
</script>
