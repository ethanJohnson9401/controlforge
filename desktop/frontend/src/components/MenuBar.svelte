<script lang="ts">
    import { tick } from "svelte";
    import type { Menu } from "../types/menu";

    interface Props {
        menus: Menu[];
    }

    let { menus }: Props = $props();

    let activeMenu = $state<number | null>(null);
    let menuBar: HTMLElement;

    function getTriggers(): HTMLButtonElement[] {
        return Array.from(
            menuBar.querySelectorAll<HTMLButtonElement>(
                ".menu-trigger"
            )
        );
    }

    function getEnabledItems(): HTMLButtonElement[] {
        return Array.from(
            menuBar.querySelectorAll<HTMLButtonElement>(
                ".dropdown .menu-item:not(:disabled)"
            )
        );
    }

    async function toggleMenu(index: number) {
        if (activeMenu === index) {
            closeMenu(true);
            return;
        }

        await focusMenu(index);
    }

    function closeMenu(restoreFocus = false) {
        const previousMenu = activeMenu;

        activeMenu = null;

        if (restoreFocus && previousMenu !== null) {
            getTriggers()[previousMenu]?.focus();
        }
    }

    async function focusMenu(index: number) {
        // Keep focus inside the menu bar while switching.
        getTriggers()[index]?.focus();

        activeMenu = index;

        await tick();

        if (activeMenu !== index) return;

        const items = getEnabledItems();

        if (items.length > 0) {
            items[0].focus();
        } else {
            getTriggers()[index]?.focus();
        }
    }

    function handleKey(event: KeyboardEvent) {
        if (activeMenu === null) return;

        if (event.key === "Escape") {
            event.preventDefault();
            closeMenu(true);
            return;
        }

        const target = event.target;

        if (
            !(target instanceof Node) ||
            !menuBar.contains(target)
        ) {
            return;
        }

        if (
            event.key === "ArrowDown" ||
            event.key === "ArrowUp"
        ) {
            event.preventDefault();

            const items = getEnabledItems();

            if (items.length === 0) return;

            const current = items.findIndex(
                item => item === document.activeElement
            );

            const direction =
                event.key === "ArrowDown" ? 1 : -1;

            const next = current === -1
                ? (direction === 1 ? 0 : items.length - 1)
                : (current + direction + items.length)
                % items.length;

            items[next].focus();
        }

        if (
            event.key === "ArrowLeft" ||
            event.key === "ArrowRight"
        ) {
            event.preventDefault();

            const direction =
                event.key === "ArrowRight" ? 1 : -1;

            const next =
                (activeMenu + direction + menus.length)
                % menus.length;

            void focusMenu(next);
        }
    }

    function handleOutsideClick(event: MouseEvent) {
        const target = event.target;

        if (
            target instanceof Node &&
            !menuBar.contains(target)
        ) {
            closeMenu();
        }
    }

    function handleFocusOut(event: FocusEvent) {
        const next = event.relatedTarget;

        if (
            !(next instanceof Node) ||
            !menuBar.contains(next)
        ) {
            closeMenu();
        }
    }
</script>


<svelte:window
        onkeydown={handleKey}
        onclick={handleOutsideClick}
/>

<nav
        class="menu-bar"
        aria-label="Application menus"
        bind:this={menuBar}
        onfocusout={handleFocusOut}
>
    {#each menus as menu, index}
        <div class="menu">
            <button
                    class="menu-trigger"
                    class:active={activeMenu === index}
                    aria-expanded={activeMenu === index}
                    onclick={() => toggleMenu(index)}
            >
                {menu.label}
            </button>

            {#if activeMenu === index}
                <div class="dropdown">
                    {#each menu.items as item}
                        <button
                                class="menu-item"
                                disabled={item.disabled || !item.action}
                                onclick={() => {
                                closeMenu(true);
                                item.action?.();
                            }}
                        >
                            <span>{item.label}</span>

                            {#if item.shortcut}
                                <span class="shortcut">
                                    {item.shortcut}
                                </span>
                            {/if}
                        </button>
                    {/each}
                </div>
            {/if}
        </div>
    {/each}
</nav>


<style>
    .menu-bar {
        display: flex;
        flex-shrink: 0;
        background: var(--bg-toolbar);
        border-bottom: 1px solid var(--border-color);
        padding: 0 var(--space-xs);
        position: relative;
        z-index: 100;
    }

    .menu {
        position: relative;
    }

    .menu-trigger {
        padding: 5px 12px;
        border: none;
        border-radius: 0;
        background: transparent;
        font-size: 13px;
    }

    .menu-trigger:hover,
    .menu-trigger.active {
        background: var(--bg-hover);
    }

    .dropdown {
        position: absolute;
        top: 100%;
        left: 0;
        z-index: 100;
        min-width: 220px;
        padding: var(--space-xs);
        background: var(--bg-toolbar);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        box-shadow: 0 6px 18px #0005;
    }

    .menu-item {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-xl);
        width: 100%;
        padding: 7px 12px;
        text-align: left;
        border: none;
        background: transparent;
        border-radius: var(--radius-sm);
        font-size: 13px;
        white-space: nowrap;
    }

    .menu-item:hover:not(:disabled) {
        background: var(--bg-hover);
    }

    .menu-item:disabled {
        opacity: 0.45;
        cursor: default;
    }

    .menu-trigger:focus-visible,
    .menu-item:focus {
        outline: 1px solid var(--accent);
        outline-offset: -1px;
        background: var(--bg-selection);
    }

    .shortcut {
        color: var(--text-muted);
        font-size: 12px;
        margin-left: auto;
    }
</style>
