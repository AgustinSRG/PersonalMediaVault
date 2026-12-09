// Random number utils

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

    const next = Math.floor(Math.random() * (listLength - 1));
    return next >= currentPos ? next + 1 : next;
}
