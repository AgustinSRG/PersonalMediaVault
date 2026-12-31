<template>
    <BigSelect
        v-model:selected-id="album"
        v-model:selected-name="albumName"
        v-model:filter="filter"
        :parent-container="parentContainer"
        :load-suggestions="loadAlbumSuggestions"
        :get-suggestion-name="(s) => s.name"
        :get-suggestion-url="getSuggestionURL"
        @expand="refreshAlbumsList"
    ></BigSelect>
</template>

<script setup lang="ts">
import { onApplicationEvent } from "@/composables/on-app-event";
import { getAlbumName, getAlbumsListExt, refreshAlbumsList } from "@/global-state/albums";
import { EVENT_NAME_ALBUMS_LIST_UPDATE } from "@/global-state/app-events";
import { getFrontendUrl } from "@/utils/api";
import { filterToWords, matchSearchFilter, normalizeString } from "@/utils/normalize";
import type { PropType } from "vue";
import { ref, watch } from "vue";
import BigSelect from "./BigSelect.vue";

/**
 * Filtered album item
 */
interface AlbumItemFiltered {
    // ID
    id: number;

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

// Album ID model
const album = defineModel<number>("album", {
    default: -1,
});

// Album name
const albumName = ref(getAlbumName(album.value));

watch(album, () => {
    albumName.value = getAlbumName(album.value);
});

// Full list of albums
let albums = getAlbumsListExt();

// When the albums list changes, update everything
onApplicationEvent(EVENT_NAME_ALBUMS_LIST_UPDATE, () => {
    albums = getAlbumsListExt();

    albumName.value = getAlbumName(album.value);

    loadAlbumSuggestions();
});

// Album title filter
const filter = ref("");

/**
 * Loads the album suggestions based on the filter
 * typed by the user
 */
const loadAlbumSuggestions = (): AlbumItemFiltered[] => {
    const albumFilter = normalizeString(filter.value).trim().toLowerCase();
    const albumFilterWords = filterToWords(albumFilter);

    const suggestions: AlbumItemFiltered[] = albums
        .map((a) => {
            const i = albumFilter ? matchSearchFilter(a.name, albumFilter, albumFilterWords) : 0;
            return {
                id: a.id,
                name: a.name,
                nameLowerCase: a.nameLowerCase,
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
            id: -1,
            name: "--",
            nameLowerCase: "--",
            contains: true,
            starts: true,
        });
    }

    return suggestions;
};

/**
 * Gets the URL of a suggestion
 * @param s The suggestion item
 * @returns The URL
 */
const getSuggestionURL = (s: AlbumItemFiltered): string => {
    return getFrontendUrl({
        album: s.id,
    });
};
</script>
