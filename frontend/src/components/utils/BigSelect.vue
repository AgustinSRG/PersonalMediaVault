<template>
    <div ref="container" class="big-selector-container" tabindex="0" :class="{ expanded: expanded }" @keydown="onKeyDown">
        <div class="big-selector" :class="{ expanded: expanded, disabled: disabled }" @click="toggleExpand">
            <div class="big-selector-name">{{ selectedName || emptyNameDefault }}</div>
            <div class="big-selector-chevron">
                <div class="chevron"></div>
            </div>
        </div>

        <div
            v-if="expanded"
            class="big-selector-suggestions-container"
            :class="{ top: !expandedBottom, bottom: expandedBottom }"
            :style="{ '--expanded-max-height': expandedMaxHeight }"
        >
            <div class="name-filter-input-container">
                <input
                    ref="nameFilterInput"
                    v-model="filter"
                    type="text"
                    class="form-control form-control-full-width name-filter-input"
                    autocomplete="off"
                    :placeholder="$t('Filter by name') + '...'"
                    @input="onFilterChanged"
                    @keydown="onInputKeyDown"
                />
            </div>
            <div ref="suggestionsContainer" class="big-selector-suggestions" @scroll.passive="onSuggestionsScroll">
                <a
                    v-for="s in suggestions"
                    :key="s.id"
                    target="_blank"
                    rel="noopener noreferrer"
                    :href="getSuggestionUrl(s as S)"
                    class="big-selector-suggestion"
                    tabindex="0"
                    :title="getSuggestionName(s as S) || emptyNameDefault"
                    @click="clickSuggestion(s as S, $event)"
                    @keydown="onSuggestionKeyDown"
                >
                    <span>{{ getSuggestionName(s as S) || emptyNameDefault }}</span>
                </a>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts" generic="S extends BigSelectSuggestion">
import { useFocusTrap } from "@/composables/use-focus-trap";
import { useI18n } from "@/composables/use-i18n";
import { useTimeout } from "@/composables/use-timeout";
import { BigListScroller } from "@/utils/big-list-scroller";
import type { PropType } from "vue";
import { nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";

export interface BigSelectSuggestion {
    id: string | number;
}

// Main container of the component
const container = useTemplateRef("container");

// Translation function
const { $t } = useI18n();

// Props
const props = defineProps({
    /**
     * True if the control is disabled
     */
    disabled: Boolean,

    /**
     * Parent container
     */
    parentContainer: Object as PropType<HTMLElement>,

    /**
     * Suggestions
     */
    loadSuggestions: {
        type: Function as PropType<() => S[]>,
        required: true,
    },

    /**
     * Function to get the name of a suggestion
     */
    getSuggestionName: {
        type: Function as PropType<(s: S) => string>,
        required: true,
    },

    /**
     * Text to display when the name is empty
     */
    emptyNameDefault: {
        type: String,
        default: "",
    },

    /**
     * Function to get the URL of a suggestion
     */
    getSuggestionUrl: {
        type: Function as PropType<(s: S) => string>,
        required: true,
    },
});

// Events
const emit = defineEmits<{
    /**
     * Event emitted when the select expands
     */
    (e: "expand"): void;

    /**
     * Event emitted when the select closes
     */
    (e: "close"): void;
}>();

// Selected ID model
const selectedId = defineModel<string | number>("selectedId");

// Selected name model
const selectedName = defineModel<string>("selectedName");

// Filter model
const filter = defineModel<string>("filter");

// Suggestions
const suggestions = ref<S[]>([]);

// Max number of items that will fit in the visible section of the scroller
const LIST_SCROLLER_ITEMS_FIT = 9;

// Scroller for the suggestions
const bigListScroller = new BigListScroller<S>(BigListScroller.GetWindowSize(LIST_SCROLLER_ITEMS_FIT), {
    get: () => {
        return suggestions.value as S[];
    },
    set: (list) => {
        suggestions.value = list;
    },
});

/**
 * Event handler for 'scroll' on the suggestions container
 * @param e The scroll event
 */
const onSuggestionsScroll = (e: Event) => {
    bigListScroller.checkElementScroll(e.target as HTMLElement);
};

// Container element for suggestions
const suggestionsContainer = useTemplateRef("suggestionsContainer");

// Updates suggestions
const updateSuggestions = () => {
    const allSuggestions = props.loadSuggestions();

    bigListScroller.reset();
    bigListScroller.addElements(allSuggestions);

    nextTick(() => {
        if (suggestionsContainer.value) {
            // Reset scroll of the suggestions container
            suggestionsContainer.value.scrollTop = 0;
        }
    });
};

// Timeout to update the suggestions
const filterChangedTimeout = useTimeout();

// Delay to update the album suggestions (milliseconds)
const UPDATE_SUGGESTIONS_DELAY = 200;

/**
 * Call when the filter changes
 */
const onFilterChanged = () => {
    if (filterChangedTimeout.isSet()) {
        return;
    }

    filterChangedTimeout.set(updateSuggestions, UPDATE_SUGGESTIONS_DELAY);
};

// Timeout to blur the element and hide the suggestions
const blurTimeout = useTimeout();

// True if the suggestions are visible
const expanded = ref(false);

// True if the expansion is from the bottom
const expandedBottom = ref(false);

// Max height the suggestions container can have
const HARD_MAX_HEIGHT = 300;

// Max height when expanded
const expandedMaxHeight = ref(HARD_MAX_HEIGHT + "px");

// Re-computes position and height
const reComputePositionAndHeight = () => {
    if (!expanded.value || !container.value) {
        return;
    }

    const rect = container.value.getBoundingClientRect();

    let containerHeight = window.innerHeight;
    let y = rect.top;
    const h = rect.height;

    if (props.parentContainer) {
        const parentRect = props.parentContainer.getBoundingClientRect();

        containerHeight = parentRect.height;
        y = y - parentRect.top;
    }

    expandedBottom.value = y > containerHeight / 2;

    let maxHeight: number;

    if (!expandedBottom.value) {
        maxHeight = containerHeight - y - h - h / 2;
    } else {
        maxHeight = y - h / 2;
    }

    maxHeight = Math.max(1, Math.min(maxHeight, HARD_MAX_HEIGHT));

    expandedMaxHeight.value = maxHeight + "px";
};

watch(expanded, reComputePositionAndHeight);

onMounted(() => {
    window.addEventListener("resize", reComputePositionAndHeight);
});

onBeforeUnmount(() => {
    window.removeEventListener("resize", reComputePositionAndHeight);
});

// Reference to the input element
const nameFilterInput = useTemplateRef("nameFilterInput");

// Expands the select
const expand = () => {
    blurTimeout.clear();

    expanded.value = true;

    updateSuggestions();

    nextTick(() => {
        nameFilterInput.value?.focus();
        nameFilterInput.value?.select();
    });

    emit("expand");
};

/**
 * Closes the suggestions instantly
 */
const closeInstantly = () => {
    blurTimeout.clear();

    expanded.value = false;

    filter.value = "";

    emit("close");
};

// Delay to blur the element
const BLUR_DELAY = 10;

/**
 * Closes the suggestions
 */
const close = () => {
    blurTimeout.set(closeInstantly, BLUR_DELAY);
};

/**
 * Toggles the expanded status
 */
const toggleExpand = () => {
    if (expanded.value) {
        closeInstantly();
        container.value?.focus();
    } else if (!props.disabled) {
        expand();
    }
};

// Focus trap
useFocusTrap(container, expanded, close);

/**
 * Event handler for 'click on a suggestion'
 * @param s The suggestion item
 * @param e The click event
 */
const clickSuggestion = (s: S, e: Event) => {
    e.preventDefault();
    e.stopPropagation();

    selectedId.value = s.id;
    selectedName.value = props.getSuggestionName(s);

    closeInstantly();
    container.value?.focus();
};

/**
 * Handler for 'keydown' on the container
 * @param event The keyboard event
 */
const onKeyDown = (event: KeyboardEvent) => {
    if (event.key === "Enter") {
        event.preventDefault();
        event.stopPropagation();
        toggleExpand();
    }
};

/**
 * Handler for 'keydown' on the input text element
 * @param event The keyboard event
 */
const onInputKeyDown = (event: KeyboardEvent) => {
    if (event.key === "ArrowDown" && suggestions.value.length > 0) {
        event.preventDefault();
        const firstSuggestionElement = container.value?.querySelector(".big-selector-suggestion") as HTMLElement;
        if (firstSuggestionElement) {
            firstSuggestionElement.focus();
        }
    } else if (event.key === "Escape") {
        event.preventDefault();
        closeInstantly();
        container.value?.focus();
    }
    event.stopPropagation();
};

/**
 * Handler for 'keydown' on a suggestion element
 * @param event The keyboard event
 */
const onSuggestionKeyDown = (event: KeyboardEvent) => {
    const target = event.target as HTMLElement;
    if (event.key === "Enter") {
        event.preventDefault();
        event.stopPropagation();
        target.click();
    } else if (event.key === "ArrowUp") {
        event.preventDefault();
        event.stopPropagation();
        const sibling = target.previousElementSibling as HTMLElement;
        if (sibling && sibling.focus) {
            sibling.focus();
        } else {
            nameFilterInput.value?.focus();
        }
    } else if (event.key === "ArrowDown") {
        event.preventDefault();
        event.stopPropagation();
        const sibling = target.nextElementSibling as HTMLElement;
        if (sibling && sibling.focus) {
            sibling.focus();
        }
    } else if (event.key === "Escape") {
        event.preventDefault();
        event.stopPropagation();
        closeInstantly();
        container.value?.focus();
    }
};
</script>
