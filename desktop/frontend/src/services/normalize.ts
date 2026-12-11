/**
 * Converts nullable arrays received from Go into
 * ordinary TypeScript arrays.
 *
 * Go nil slices may arrive as null through Wails.
 */
export function normalizeArray<T>(
    values: readonly T[] | null | undefined
): NonNullable<T>[] {
    return (values ?? []).filter(
        (value): value is NonNullable<T> =>
            value !== null && value !== undefined
    );
}