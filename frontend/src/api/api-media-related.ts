// Media API

"use strict";

import type { RequestParams } from "@asanrom/request-browser";
import { RequestErrorHandler } from "@asanrom/request-browser";
import type { MediaListItem } from "./models";
import type { MediaApiErrorHandler } from "./api-media";
import { API_PREFIX, getApiURL } from "@/utils/api";

const API_GROUP_PREFIX = "/media";

/**
 * Related media response
 */
export type RelatedMediaResponse = {
    /**
     * Self basic metadata
     */
    self: MediaListItem;

    /**
     * List of related media
     */
    related?: MediaListItem[];
};

/**
 * Gets related media
 * @param id The media ID
 * @returns The request parameters
 */
export function apiGetRelatedMedia(id: number): RequestParams<RelatedMediaResponse, MediaApiErrorHandler> {
    return {
        method: "GET",
        url: getApiURL(`${API_PREFIX}${API_GROUP_PREFIX}/${encodeURIComponent(id + "")}/related`),
        handleError: (err, handler) => {
            new RequestErrorHandler()
                .add(401, "*", handler.unauthorized)
                .add(404, "*", handler.notFound)
                .add(500, "*", "serverError" in handler ? handler.serverError : handler.temporalError)
                .add("*", "*", "networkError" in handler ? handler.networkError : handler.temporalError)
                .handle(err);
        },
    };
}

/**
 * Error handler for adding related media
 */
export type AddRelatedMediaErrorHandler = MediaApiErrorHandler & {
    /**
     * Error: Max size reached
     */
    maxSizeReached: () => void;

    /**
     * Error: Bad request
     */
    badRequest: () => void;

    /**
     * Error: Access denied
     */
    accessDenied: () => void;
};

/**
 * Adds media to related media
 * @param mediaId Media ID
 * @param relatedMediaId Related media ID
 * @returns The request parameters
 */
export function apiRelatedMediaAdd(mediaId: number, relatedMediaId: number): RequestParams<void, AddRelatedMediaErrorHandler> {
    return {
        method: "POST",
        url: getApiURL(`${API_PREFIX}${API_GROUP_PREFIX}/${encodeURIComponent(mediaId + "")}/related/add`),
        json: {
            media_id: relatedMediaId,
        },
        handleError: (err, handler) => {
            new RequestErrorHandler()
                .add(401, "*", handler.unauthorized)
                .add(400, "MAX_SIZE_REACHED", handler.maxSizeReached)
                .add(400, "*", handler.badRequest)
                .add(403, "*", handler.accessDenied)
                .add(404, "*", handler.notFound)
                .add(500, "*", "serverError" in handler ? handler.serverError : handler.temporalError)
                .add("*", "*", "networkError" in handler ? handler.networkError : handler.temporalError)
                .handle(err);
        },
    };
}

/**
 * Error handler for removing related media
 */
export type RemoveRelatedMediaErrorHandler = MediaApiErrorHandler & {
    /**
     * Error: Access denied
     */
    accessDenied: () => void;
};

/**
 * Removes media from related media list
 * @param mediaId Media ID
 * @param relatedMediaId Media ID
 * @returns The request parameters
 */
export function apiRelatedMediaRemove(mediaId: number, relatedMediaId: number): RequestParams<void, RemoveRelatedMediaErrorHandler> {
    return {
        method: "POST",
        url: getApiURL(`${API_PREFIX}${API_GROUP_PREFIX}/${encodeURIComponent(mediaId + "")}/related/remove`),
        json: {
            media_id: relatedMediaId,
        },
        handleError: (err, handler) => {
            new RequestErrorHandler()
                .add(401, "*", handler.unauthorized)
                .add(403, "*", handler.accessDenied)
                .add(404, "*", handler.notFound)
                .add(500, "*", "serverError" in handler ? handler.serverError : handler.temporalError)
                .add("*", "*", "networkError" in handler ? handler.networkError : handler.temporalError)
                .handle(err);
        },
    };
}

/**
 * Moves media in related media list to another position
 * @param mediaId Media ID
 * @param relatedMediaId Related media ID
 * @param position New position for the media (index, start at 0)
 * @returns The request parameters
 */
export function apiRelatedMediaMove(
    mediaId: number,
    relatedMediaId: number,
    position: number,
): RequestParams<void, AddRelatedMediaErrorHandler> {
    return {
        method: "POST",
        url: getApiURL(`${API_PREFIX}${API_GROUP_PREFIX}/${encodeURIComponent(mediaId + "")}/related/move`),
        json: {
            media_id: relatedMediaId,
            position: position,
        },
        handleError: (err, handler) => {
            new RequestErrorHandler()
                .add(401, "*", handler.unauthorized)
                .add(400, "MAX_SIZE_REACHED", handler.maxSizeReached)
                .add(400, "*", handler.badRequest)
                .add(403, "*", handler.accessDenied)
                .add(404, "*", handler.notFound)
                .add(500, "*", "serverError" in handler ? handler.serverError : handler.temporalError)
                .add("*", "*", "networkError" in handler ? handler.networkError : handler.temporalError)
                .handle(err);
        },
    };
}
