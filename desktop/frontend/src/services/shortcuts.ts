
export interface Shortcut {
    key: string;
    mod?: boolean;
    shift?: boolean;
    alt?: boolean;
    action: () => void;
}

export function handleShortcut(
    event: KeyboardEvent,
    shortcuts: Shortcut[]
): boolean {
    if (
        event.defaultPrevented ||
        event.repeat ||
        event.isComposing
    ) {
        return false;
    }

    const mod = event.ctrlKey || event.metaKey;

    const shortcut = shortcuts.find(item =>
        item.key.toLowerCase() === event.key.toLowerCase() &&
        Boolean(item.mod) === mod &&
        Boolean(item.shift) === event.shiftKey &&
        Boolean(item.alt) === event.altKey
    );

    if (!shortcut) {
        return false;
    }

    event.preventDefault();

    shortcut.action();

    return true;
}
