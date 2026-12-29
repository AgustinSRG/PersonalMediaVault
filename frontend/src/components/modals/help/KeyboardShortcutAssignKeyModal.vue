<template>
    <ModalDialogContainer ref="container" v-model:display="display">
        <form class="modal-dialog modal-md" role="document" @submit="submit">
            <div class="modal-header">
                <div class="modal-title">
                    {{ $t("Assign key to keyboard shortcut") }}
                </div>
                <button type="button" class="modal-close-btn" :title="$t('Close')" @click="close">
                    <i class="fas fa-times"></i>
                </button>
            </div>
            <div class="modal-body">
                <div class="form-group">
                    <label
                        >{{ $t("Keyboard shortcut") }}: <b>{{ shortcutName }}</b></label
                    >
                </div>

                <div class="form-group">
                    <div tabindex="0" class="key-selection-area auto-focus" @keydown="onKeyDown">
                        <div class="key-selection-label">
                            {{ selectedKey ? renderKeyboardKey(selectedKey, $t) : "(" + $t("No key selected yet") + ")" }}
                        </div>
                        <div class="key-selection-info">
                            {{ $t("Click here and press a key to select it") }}
                        </div>
                    </div>
                </div>

                <div v-if="duplicatedError" class="form-group form-error">{{ duplicatedError }}</div>
                <div v-else-if="conflictError" class="form-group form-error">{{ conflictError }}</div>
            </div>
            <div class="modal-footer no-padding">
                <button type="submit" :disabled="!selectedKey || !!duplicatedError" class="modal-footer-btn auto-focus">
                    <i v-if="editMode" class="fas fa-pencil-alt"></i>
                    <i v-else class="fas fa-plus"></i>
                    {{ editMode ? $t("Change key") : $t("Assign key") }}
                </button>
            </div>
        </form>
    </ModalDialogContainer>
</template>

<script setup lang="ts">
import ModalDialogContainer from "@/components/modals/common/ModalDialogContainer.vue";
import { computed, onMounted, ref, useTemplateRef, watch } from "vue";
import type { PropType } from "vue";
import { useI18n } from "@/composables/use-i18n";
import { useModal } from "@/composables/use-modal";
import type { KeyboardShortcutId, KeyboardShortcutKey } from "@/global-state/keyboard-shortcuts";
import { detectKeyboardShortcutConflict, keysAreEqual } from "@/global-state/keyboard-shortcuts";
import { detectKeyboardShortcutKey, renderKeyboardKey } from "@/utils/keyboard-keys";

// Translation function
const { $t } = useI18n();

// Display model
const display = defineModel<boolean>("display");

// Modal container
const container = useTemplateRef("container");

// Modal composable
const { close } = useModal(display, container);

// Props
const props = defineProps({
    /**
     * Shortcut ID
     */
    shortcutId: String as PropType<KeyboardShortcutId>,

    /**
     * Shortcut name
     */
    shortcutName: String,

    /**
     * Initial key value
     */
    initialKey: Object as PropType<KeyboardShortcutKey>,

    /**
     * Other keys of the shortcut
     */
    otherKeys: Array as PropType<KeyboardShortcutKey[]>,
});

// True if editing a key
const editMode = computed(() => !!props.initialKey);

// Events
const emit = defineEmits<{
    /**
     * Confirmation event
     */
    (e: "confirm", key: KeyboardShortcutKey): void;
}>();

// Selected key
const selectedKey = ref<KeyboardShortcutKey | null>(props.initialKey || null);

watch([() => props.initialKey], () => {
    selectedKey.value = props.initialKey || null;
});

/**
 * Event handler for 'submit'
 * @param e The event
 */
const submit = (e: Event) => {
    e.preventDefault();

    if (!selectedKey.value) {
        return;
    }

    emit("confirm", selectedKey.value);

    close();
};

// Duplicated error message
const duplicatedError = ref("");

// Conflict error message
const conflictError = ref("");

// Detects conflicts
const detectConflict = () => {
    duplicatedError.value = "";
    conflictError.value = "";

    const selected = selectedKey.value;

    if (!selected) {
        return;
    }

    const otherKeys = props.otherKeys || [];

    const found = otherKeys.find((k) => keysAreEqual(selected, k));

    if (found) {
        duplicatedError.value = $t("Error: The selected key is already assigned to the shortcut.");
        return;
    }

    const finalKeys: KeyboardShortcutKey[] = [selected];

    otherKeys.forEach((k) => {
        finalKeys.push(k);
    });

    const conflict = detectKeyboardShortcutConflict(props.shortcutId, finalKeys);

    if (conflict) {
        conflictError.value = $t("Warning: The current configuration has a conflict") + ": " + conflict.getName($t);
    }
};

onMounted(detectConflict);

/**
 * Keydown event handler
 * @param e The event
 */
const onKeyDown = (e: KeyboardEvent) => {
    const key = detectKeyboardShortcutKey(e);

    if (!key) {
        return;
    }

    e.preventDefault();
    e.stopPropagation();

    selectedKey.value = key;

    detectConflict();
};
</script>
