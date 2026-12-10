<template>
    <table>
        <tbody>
            <tr class="tr-button" tabindex="0" @keydown="clickOnEnter" @click="goBack">
                <td>
                    <i class="fas fa-chevron-left icon-config"></i>
                    <b>{{ $t("Auto next") }} ({{ $t("Custom") }})</b>
                </td>
                <td class="td-right"></td>
            </tr>
            <tr>
                <td colspan="2">
                    <input v-model.number="autoNext" type="range" class="form-range" :min="0" :max="60" :step="1" />
                </td>
            </tr>

            <tr>
                <td colspan="2" class="custom-size-row">
                    <input v-model.number="autoNext" type="number" class="form-control custom-size-input" :min="1" :step="1" :max="3600" />
                    <b class="custom-size-unit">{{ autoNext === 1 ? $t("second") : $t("seconds") }}</b>
                </td>
            </tr>
        </tbody>
    </table>
</template>

<script setup lang="ts">
import { useI18n } from "@/composables/use-i18n";
import { clickOnEnter } from "@/utils/events";

// Translation
const { $t } = useI18n();

// Emits
const emit = defineEmits<{
    /**
     * Users requests to go back
     */
    (e: "go-back"): void;
}>();

// Auto-next delay
const autoNext = defineModel<number>("autoNext");

/**
 * Goes back to the parent page
 */
const goBack = () => {
    emit("go-back");
};
</script>
