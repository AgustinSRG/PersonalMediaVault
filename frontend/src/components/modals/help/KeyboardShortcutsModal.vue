<template>
    <ModalDialogContainer ref="container" v-model:display="display">
        <div class="modal-dialog modal-lg" role="document">
            <div class="modal-header">
                <div class="modal-title">
                    {{ $t("Keyboard shortcuts") }}
                </div>
                <button class="modal-close-btn" :title="$t('Close')" @click="close">
                    <i class="fas fa-times"></i>
                </button>
            </div>
            <div class="modal-body">
                <div class="horizontal-filter-menu modal-top-menu">
                    <a
                        v-for="group in groups"
                        :key="group.id"
                        href="javascript:;"
                        class="horizontal-filter-menu-item"
                        :title="group.getName($t)"
                        :class="{ selected: page === group.id }"
                        @click="changePage(group.id)"
                        >{{ group.getName($t) }}</a
                    >
                </div>

                <div class="modal-body-content">
                    <p v-if="hasAnyConflicts" class="form-error">
                        {{ $t("Warning: The current configuration has conflicts") }}.
                        {{ $t("Some keyboard shortcuts may be broken") }}
                    </p>
                    <template v-for="group in groups" :key="group.id">
                        <div v-if="group.id === page" class="keyboard-shortcut-group">
                            <h3 class="keyboard-shortcut-group-title">{{ group.getName($t) }}</h3>
                            <div class="table-responsive">
                                <table class="table table-text-overflow keyboard-help-table">
                                    <thead>
                                        <tr>
                                            <th class="text-left shortcut-action-th">{{ $t("Action") }}</th>
                                            <th class="text-left">{{ $t("Assigned keys") }}</th>
                                        </tr>
                                    </thead>

                                    <tbody>
                                        <tr v-for="sc in group.shortcuts" :key="sc.id">
                                            <td>{{ sc.getName($t) }}</td>
                                            <td>
                                                <div class="shortcut-key-list">
                                                    <div v-for="(k, i) in sc.keys" :key="i" class="shortcut-key-list-element">
                                                        <div class="key-shortcut">{{ renderKeyboardKey(k, $t) }}</div>
                                                        <div class="key-shortcut-btn-container">
                                                            <button
                                                                type="button"
                                                                class="ks-table-btn"
                                                                :title="$t('Change key')"
                                                                @click="editKey(sc, i)"
                                                            >
                                                                <i class="fas fa-pencil-alt"></i>
                                                            </button>
                                                        </div>
                                                        <div class="key-shortcut-btn-container">
                                                            <button
                                                                type="button"
                                                                class="ks-table-btn"
                                                                :title="$t('Delete key')"
                                                                @click="deleteKey(sc, i)"
                                                            >
                                                                <i class="fas fa-trash-alt"></i>
                                                            </button>
                                                        </div>
                                                    </div>
                                                    <div v-if="sc.keys.length < MAX_KEYS_PER_SHORTCUT" class="shortcut-key-list-element">
                                                        <button type="button" class="ks-table-btn" @click="addKey(sc)">
                                                            <i class="fas fa-plus"></i>
                                                            {{ $t("Add key") }}
                                                        </button>
                                                        <button
                                                            v-if="!sc.isDefault"
                                                            type="button"
                                                            class="ks-table-btn"
                                                            @click="resetShortcut(sc)"
                                                        >
                                                            <i class="fas fa-broom"></i>
                                                            {{ $t("Reset") }}
                                                        </button>
                                                    </div>
                                                    <div v-if="sc.conflict" class="shortcut-key-conflict">
                                                        {{ $t("Conflict") }}: {{ sc.conflict.getName($t) }}
                                                    </div>
                                                </div>
                                            </td>
                                        </tr>
                                    </tbody>
                                </table>
                            </div>
                        </div>
                    </template>
                </div>

                <hr v-if="hasAnyChanges" />

                <div v-if="hasAnyChanges">
                    <button type="button" class="btn btn-danger btn-sm" @click="resetAll">
                        <i class="fas fa-trash-alt"></i>
                        {{ $t("Reset all keyboard shortcuts") }}
                    </button>
                </div>
            </div>
        </div>

        <KeyboardShortcutAssignKeyModal
            v-if="displayAssignKey"
            v-model:display="displayAssignKey"
            :shortcut-id="assignedShortcut?.id"
            :shortcut-name="assignedShortcut?.getName($t) || ''"
            :initial-key="assignedShortcutInitialKey"
            :other-keys="assignedShortcutRestKeys"
            @confirm="onAssignKeyConfirm"
        ></KeyboardShortcutAssignKeyModal>

        <KeyboardShortcutResetAllModal
            v-if="displayResetAll"
            v-model:display="displayResetAll"
            @confirm="onConfirmResetAll"
        ></KeyboardShortcutResetAllModal>
    </ModalDialogContainer>
</template>

<script setup lang="ts">
import ModalDialogContainer from "@/components/modals/common/ModalDialogContainer.vue";
import { computed, ref, useTemplateRef } from "vue";
import { useI18n } from "@/composables/use-i18n";
import { useModal } from "@/composables/use-modal";
import type { KeyboardShortcutGroupId, KeyboardShortcutInfo, KeyboardShortcutKey } from "@/global-state/keyboard-shortcuts.ts";
import { detectKeyboardShortcutConflict, getKeyboardShortcutsInfo, loadKeyboardShortcuts } from "@/global-state/keyboard-shortcuts.ts";
import { renderKeyboardKey } from "@/utils/keyboard-keys.ts";
import { clone } from "@/utils/objects";
import { clearPreferredKeyboardShortcuts, setPreferredKeyboardShortcut } from "@/local-storage/app-preferences";
import KeyboardShortcutAssignKeyModal from "./KeyboardShortcutAssignKeyModal.vue";
import KeyboardShortcutResetAllModal from "./KeyboardShortcutResetAllModal.vue";

// Max number of allowed keys per shortcut
const MAX_KEYS_PER_SHORTCUT = 10;

// Translation function
const { $t } = useI18n();

// Display model
const display = defineModel<boolean>("display");

// Modal container
const container = useTemplateRef("container");

// Modal composable
const { close } = useModal(display, container);

// Current page
const page = ref<KeyboardShortcutGroupId>("general");

/**
 * Changes the current page
 * @param p The page name
 */
const changePage = (p: KeyboardShortcutGroupId) => {
    page.value = p;
};

// Groups
const groups = ref(getKeyboardShortcutsInfo());

// Re-computes conflicts. Call when a change is made
const reComputeConflicts = () => {
    groups.value.forEach((g) => {
        g.shortcuts.forEach((sc) => {
            sc.conflict = detectKeyboardShortcutConflict(sc.id, sc.keys);
        });
    });
};

// Computed value to check if the configuration has any changes
const hasAnyChanges = computed(() => !!groups.value.find((g) => !!g.shortcuts.find((s) => !s.isDefault)));

// Computed value to check if the configuration has any conflicts
const hasAnyConflicts = computed(() => !!groups.value.find((g) => !!g.shortcuts.find((s) => !!s.conflict)));

// Assigned shortcut to edit
const assignedShortcut = ref<KeyboardShortcutInfo | null>(null);

// Assigned key to edit
const assignedKeyIndex = ref(-1);

// Assigned shortcut initial key (for edit)
const assignedShortcutInitialKey = computed(() => {
    if (!assignedShortcut.value) {
        return null;
    }

    return assignedShortcut.value.keys[assignedKeyIndex.value] || null;
});

// Assigned shortcut other keys
const assignedShortcutRestKeys = computed<KeyboardShortcutKey[]>(() => {
    if (!assignedShortcut.value) {
        return [];
    }

    return assignedShortcut.value.keys.filter((_k, i) => i !== assignedKeyIndex.value);
});

// Display modal to assign key
const displayAssignKey = ref(false);

// Prompts the user to add a key
const addKey = (sc: KeyboardShortcutInfo) => {
    assignedShortcut.value = sc;
    assignedKeyIndex.value = -1;
    displayAssignKey.value = true;
};

// Prompts the user to edit a key
const editKey = (sc: KeyboardShortcutInfo, keyIndex: number) => {
    assignedShortcut.value = sc;
    assignedKeyIndex.value = keyIndex;
    displayAssignKey.value = true;
};

/**
 * Called when the user assigns a key
 * @param key The assigned key
 */
const onAssignKeyConfirm = (key: KeyboardShortcutKey) => {
    if (!assignedShortcut.value) {
        return;
    }

    if (assignedKeyIndex.value >= 0) {
        assignedShortcut.value.keys.splice(assignedKeyIndex.value, 1, clone(key));
    } else {
        assignedShortcut.value.keys.push(clone(key));
    }

    assignedShortcut.value.isDefault = false;

    setPreferredKeyboardShortcut(assignedShortcut.value.id, assignedShortcut.value.keys);

    loadKeyboardShortcuts();

    reComputeConflicts();
};

/**
 * Deletes an assigned key
 * @param sc The shortcut
 * @param keyIndex The assigned key index
 */
const deleteKey = (sc: KeyboardShortcutInfo, keyIndex: number) => {
    sc.keys.splice(keyIndex, 1);
    sc.isDefault = false;

    setPreferredKeyboardShortcut(sc.id, sc.keys);

    loadKeyboardShortcuts();

    reComputeConflicts();
};

/**
 * Resets the configuration of a shortcut
 * @param sc The shortcut
 */
const resetShortcut = (sc: KeyboardShortcutInfo) => {
    sc.keys = clone(sc.defaultKeys);
    sc.isDefault = true;

    setPreferredKeyboardShortcut(sc.id, null);

    loadKeyboardShortcuts();

    reComputeConflicts();
};

// Display reset all confirmation
const displayResetAll = ref(false);

/**
 * Display the reset-all confirmation
 */
const resetAll = () => {
    displayResetAll.value = true;
};

/**
 * The user confirms to reset all shortcuts
 */
const onConfirmResetAll = () => {
    clearPreferredKeyboardShortcuts();
    loadKeyboardShortcuts();

    groups.value = getKeyboardShortcutsInfo();
};
</script>
