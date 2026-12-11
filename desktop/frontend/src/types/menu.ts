export interface MenuItem {
    label: string;
    action?: () => void;
    disabled?: boolean;
    shortcut?: string;
}

export interface Menu {
    label: string;
    items: MenuItem[];
}