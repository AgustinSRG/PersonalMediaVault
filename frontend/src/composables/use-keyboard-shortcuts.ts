// Keyboard shortcuts composable

"use strict";

import type { KeyboardShortcutHandler, KeyboardShortcutId } from "@/global-state/keyboard-shortcuts";
import { addKeyboardShortcutHandler, removeKeyboardShortcutHandler } from "@/global-state/keyboard-shortcuts";
import { onBeforeUnmount } from "vue";

/**
 * Combines handler with pre-condition function
 * @param handler The handler function
 * @param precondition The pre-condition function
 * @returns Combined function
 */
function makePreConditionFunction(handler: KeyboardShortcutHandler, precondition?: () => boolean): () => boolean {
    return function (): boolean {
        if (precondition && !precondition()) {
            return false;
        }

        return handler();
    };
}

/**
 * Keyboard shortcuts composable
 * Automatically registers the handlers
 * Automatically clears the handlers once the component unmounts
 * @param handlers Record of handlers for each supported shortcut
 * @param precondition Function that must return true in order for any shortcut to be activated
 */
export function useKeyboardShortcuts(handlers: Partial<Record<KeyboardShortcutId, KeyboardShortcutHandler>>, precondition?: () => boolean) {
    const handlerEntries = Object.entries(handlers).map(
        ([id, handler]) => [id, makePreConditionFunction(handler, precondition)] as [KeyboardShortcutId, KeyboardShortcutHandler],
    );

    for (const [id, handler] of handlerEntries) {
        addKeyboardShortcutHandler(id, handler);
    }

    onBeforeUnmount(() => {
        for (const [id, handler] of handlerEntries) {
            removeKeyboardShortcutHandler(id, handler);
        }
    });
}
