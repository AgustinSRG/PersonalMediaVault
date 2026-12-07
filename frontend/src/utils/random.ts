// Random number utils

/**
 * Gets random integer between min (inclusive) and max (inclusive)
 * @param min Min value (inclusive)
 * @param max Max value (inclusive)
 * @returns A random value
 */
export function getRandomInt(min: number, max: number) {
    min = Math.ceil(min);
    max = Math.max(min, Math.floor(max));
    return Math.floor(Math.random() * (max - min + 1)) + min;
}

/**
 * Gets a random list jump
 * @param currentPos The current position [0, listLength - 1]
 * @param listLength The list length
 * @returns The next position
 */
export function getRandomListJump(currentPos: number, listLength: number): number {
    if (listLength < 2) {
        return 0;
    }

    const next = getRandomInt(0, listLength - 1);

    if (next >= currentPos) {
        return next + 1;
    } else {
        return next;
    }
}
