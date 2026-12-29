<template>
    <YesNoModal
        v-model:display="display"
        :title="$t('Reset all keyboard shortcuts')"
        :message="
            $t('Do you want to reset all changes made to all keyboard shortcuts?') + ' ' + $t('This will restore the default configuration')
        "
        @yes="emit('confirm')"
    ></YesNoModal>
</template>

<script setup lang="ts">
import YesNoModal from "@/components/modals/common/YesNoModal.vue";
import { useI18n } from "@/composables/use-i18n";

// Translation function
const { $t } = useI18n();

// Display model
const display = defineModel<boolean>("display");

// Events
const emit = defineEmits<{
    /**
     * The user confirmed the action
     */
    (e: "confirm"): void;
}>();
</script>
