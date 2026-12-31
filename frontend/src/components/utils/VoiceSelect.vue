<template>
    <BigSelect
        v-model:selected-id="voice"
        v-model:selected-name="voiceName"
        v-model:filter="filter"
        :parent-container="parentContainer"
        :load-suggestions="loadVoices"
        :get-suggestion-name="(s) => (s.id ? s.name || s.id : $t('Default voice'))"
        :empty-name-default="$t('Default voice')"
        :get-suggestion-url="(s) => '#voice=' + encodeURIComponent(s.id || 'default')"
    ></BigSelect>
</template>

<script setup lang="ts">
import { useI18n } from "@/composables/use-i18n";
import { filterToWords, matchSearchFilter, normalizeString } from "@/utils/normalize";
import { isSpeechSynthesisAvailable } from "@/utils/voice-synthesis";
import type { PropType } from "vue";
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import BigSelect from "./BigSelect.vue";

// Speech synthesis available?
const speechSynthesisAvailable = isSpeechSynthesisAvailable();

// Translation function
const { $t } = useI18n();

/**
 * Filtered voice item
 */
interface VoiceItemFiltered {
    // ID
    id: string;

    // Name
    name: string;

    // Name (lowercase)
    nameLowerCase: string;

    // True if starts
    starts: boolean;

    // True if contains
    contains: boolean;
}

// Props
defineProps({
    /**
     * True if the control is disabled
     */
    disabled: Boolean,

    /**
     * Parent container
     */
    parentContainer: Object as PropType<HTMLElement>,
});

// Voice ID model
const voice = defineModel<string>("voice", {
    default: "",
});

// Album name
const voiceName = ref(voice.value);

// Map of voices to voice names
const voicesMap = new Map<string, string>();

/**
 * Updates voices
 */
const updateVoices = () => {
    const voices = speechSynthesis.getVoices();

    voicesMap.clear();

    for (const voice of voices) {
        voicesMap.set(voice.voiceURI, voice.name + " (" + voice.lang + ")");
    }

    const chosenVoice = voicesMap.get(voice.value);
    voiceName.value = chosenVoice || voice.value;
};

if (speechSynthesisAvailable) {
    onMounted(updateVoices);

    speechSynthesis.addEventListener("voiceschanged", updateVoices);

    onBeforeUnmount(() => {
        speechSynthesis.removeEventListener("voiceschanged", updateVoices);
    });
}

watch(voice, () => {
    const chosenVoice = voicesMap.get(voice.value);
    voiceName.value = chosenVoice || voice.value;
});

// Voice name filter
const filter = ref("");

/**
 * Loads the list of voices
 */
const loadVoices = (): VoiceItemFiltered[] => {
    const voiceFilter = normalizeString(filter.value).trim().toLowerCase();
    const voiceFilterWords = filterToWords(voiceFilter);

    const suggestions: VoiceItemFiltered[] = Array.from(voicesMap.entries())
        .map(([id, name]) => {
            const i = voiceFilter ? matchSearchFilter(name, voiceFilter, voiceFilterWords) : 0;
            return {
                id: id,
                name: name,
                nameLowerCase: name.toLowerCase(),
                starts: i === 0,
                contains: i >= 0,
            };
        })
        .filter((a) => {
            return a.starts || a.contains;
        })
        .sort((a, b) => {
            if (a.starts && !b.starts) {
                return -1;
            } else if (b.starts && !a.starts) {
                return 1;
            } else if (a.nameLowerCase < b.nameLowerCase) {
                return -1;
            } else {
                return 1;
            }
        });

    if (!filter.value) {
        suggestions.unshift({
            id: "",
            name: "--",
            nameLowerCase: "--",
            contains: true,
            starts: true,
        });
    }

    return suggestions;
};
</script>
