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
                <div v-for="group in groups" :key="group.id" class="keyboard-shortcut-group">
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
                                                    <button type="button" class="ks-table-btn" :title="$t('Change key')">
                                                        <i class="fas fa-pencil-alt"></i>
                                                    </button>
                                                </div>
                                                <div class="key-shortcut-btn-container">
                                                    <button type="button" class="ks-table-btn" :title="$t('Delete key')">
                                                        <i class="fas fa-trash-alt"></i>
                                                    </button>
                                                </div>
                                            </div>
                                            <div v-if="sc.keys.length < MAX_KEYS_PER_SHORTCUT" class="shortcut-key-list-element">
                                                <button type="button" class="ks-table-btn">
                                                    <i class="fas fa-plus"></i>
                                                    {{ $t("Add key") }}
                                                </button>
                                                <button v-if="!sc.isDefault" type="button" class="ks-table-btn">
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

                <hr v-if="hasAnyChanges" />

                <div v-if="hasAnyChanges">
                    <button type="button" class="brn btn-danger btn-sm">
                        <i class="fas fa-trash-alt"></i>
                        {{ $t("Reset all keyboard shortcuts") }}
                    </button>
                </div>
            </div>
        </div>
    </ModalDialogContainer>
</template>

<script setup lang="ts">
import ModalDialogContainer from "./common/ModalDialogContainer.vue";
import { computed, ref, useTemplateRef } from "vue";
import { useI18n } from "@/composables/use-i18n";
import { useModal } from "@/composables/use-modal";
import { getKeyboardShortcutsInfo } from "@/global-state/keyboard-shortcuts.ts";
import { renderKeyboardKey } from "@/utils/keyboard-keys.ts";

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

// Groups
const groups = ref(getKeyboardShortcutsInfo());

// Computed value to check if the configuration has any changes
const hasAnyChanges = computed(() => !!groups.value.find((g) => !!g.shortcuts.find((s) => !s.isDefault)));
</script>

<style>
@import url("@/style/content/keyboard-shortcuts-modal.css");
</style>
