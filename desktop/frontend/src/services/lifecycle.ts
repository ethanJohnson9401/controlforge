import { Events } from "@wailsio/runtime";

import {
    LifecycleService
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop";

export async function requestExit(): Promise<void> {
    await LifecycleService.RequestExit();
}

export function onExitRequested(
    callback: () => void
): () => void {
    return Events.On(
        "controlforge:exit-requested",
        () => callback()
    );
}