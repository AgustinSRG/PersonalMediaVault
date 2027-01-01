<template>
    <ModalDialogContainer ref="container" v-model:display="display" :static="true" :lock-close="true">
        <div class="modal-dialog modal-md" role="document">
            <div class="modal-header">
                <div class="modal-title text-center"><i class="fa fa-spinner fa-spin"></i> {{ $t("Loading") }}...</div>
            </div>
            <div class="modal-body text-center">
                {{ message }}
            </div>
        </div>
    </ModalDialogContainer>
</template>

<script setup lang="ts">
import ModalDialogContainer from "@/components/modals/common/ModalDialogContainer.vue";
import { useI18n } from "@/composables/use-i18n";

// Translation function
const { $t } = useI18n();

// Display model
const display = defineModel<boolean>("display");

// Props
defineProps({
    /**
     * Loading message
     */
    message: {
        type: String,
        required: true,
    },
});
</script>
