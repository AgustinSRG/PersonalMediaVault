<template>
    <YesNoModal
        v-model:display="display"
        :title="$t('Save changes')"
        :message="$t('Do you want to save the changes you made?')"
        @yes="emit('yes')"
        @no="emit('no')"
    ></YesNoModal>
</template>

<script setup lang="ts">
import YesNoModal from "./common/YesNoModal.vue";
import { useI18n } from "@/composables/use-i18n";

// Translation function
const { $t } = useI18n();

// Display model
const display = defineModel<boolean>("display");

// Events
const emit = defineEmits<{
    /**
     * The user chose yes
     */
    (e: "yes"): void;

    /**
     * The user chose no
     */
    (e: "no"): void;
}>();
</script>
