// Keyboard keys utils

"use strict";

import type { KeyboardShortcutKey } from "@/global-state/keyboard-shortcuts";

/**
 * Translates a key
 * @param key The key
 * @param $t The translation function
 * @returns The translated key
 */
function translateKey(key: string, $t: (k: string) => string): string {
    switch (key) {
        case "ArrowDown":
            return $t("Down arrow");
        case "ArrowLeft":
            return $t("Down arrow");
        case "ArrowRight":
            return $t("Down arrow");
        case "ArrowUp":
            return $t("Down arrow");
        case "End":
            return $t("End");
        case "Home":
            return $t("Home");
        case "PageDown":
            return $t("Page Down");
        case "PageUp":
            return $t("Page Up");
        case "Enter":
            return $t("Enter");
        case " ":
            return $t("Space");
        case "Backspace":
            return $t("Backspace");
        case "Escape":
            return $t("Escape");
        case "Insert":
            return $t("Insert");
        case "Delete":
            return $t("Delete");
        case "+":
            return $t("Plus");
        case "-":
            return $t("Minus");
        default:
            if (key.length === 1) {
                return key.toUpperCase();
            } else {
                return key;
            }
    }
}

/**
 * Renders keyboard key
 * @param key The key
 * @param $t The translation function
 * @returns The rendered key
 */
export function renderKeyboardKey(key: KeyboardShortcutKey, $t: (k: string) => string): string {
    let result = "";

    if (key.control) {
        result += `⌘ (${$t("Control")}) + `;
    }

    if (key.alt) {
        result += `${$t("Alt")} + `;
    }

    if (key.shift) {
        result += `${$t("Shift")} + `;
    }

    result += translateKey(key.key, $t);

    return result;
}

/**
 * Detects key from keyboard event
 * @param e The keyboard event
 * @returns The key, or null
 */
export function detectKeyboardShortcutKey(e: KeyboardEvent): KeyboardShortcutKey | null {
    if (["Control", "Alt", "Shift", "Tab"].includes(e.key)) {
        return null; // Reserved key
    }

    return {
        key: e.key,
        control: e.ctrlKey || undefined,
        alt: e.altKey || undefined,
        shift: e.shiftKey || undefined,
    };
}

/**
 * Checks if keys are equal
 * @param k1 Key 1
 * @param k2 Key 2
 * @returns True if equal
 */
export function keysAreEqual(k1: KeyboardShortcutKey, k2: KeyboardShortcutKey): boolean {
    if (k1.key.toUpperCase() !== k2.key.toUpperCase()) {
        return false;
    }

    return !!k1.control === !!k2.control && !!k1.alt === !!k2.alt && !!k1.shift === !!k2.shift;
}
