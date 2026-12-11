
import {
    HardwareService
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop";

import type {
    BoardDetails as RawBoardDetails
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop";

import {
    normalizeArray
} from "./normalize";

// Raw generated Wails types.

type RawBoardGeometry =
    RawBoardDetails["geometry"];

type RawBoardHeader =
    NonNullable<RawBoardGeometry["headers"]>[number];

type RawPhysicalTerminal =
    NonNullable<RawBoardHeader["terminals"]>[number];

type RawBoardFeature =
    NonNullable<RawBoardGeometry["features"]>[number];

type RawPinProfile =
    NonNullable<RawBoardDetails["pins"]>[number];

type RawPowerRail =
    NonNullable<RawBoardDetails["powerRails"]>[number];

type RawPeripheral =
    NonNullable<RawBoardDetails["peripherals"]>[number];

// Normalized application types.
//
// Components consume these types rather than
// nullable transport-layer collections.

export type PhysicalTerminal = Omit<
    RawPhysicalTerminal,
    "electricalId"
> & {
    electricalId: string;
};

export type BoardHeader = Omit<
    RawBoardHeader,
    "terminals"
> & {
    terminals: PhysicalTerminal[];
};

export type BoardFeature =
    RawBoardFeature;

export type PinProfile = Omit<
    RawPinProfile,
    "capabilities"
> & {
    capabilities: NonNullable<
        RawPinProfile["capabilities"]
    >;
};

export type PowerRail =
    RawPowerRail;

export type BoardPeripheral =
    RawPeripheral;

export type BoardGeometry = Omit<
    RawBoardGeometry,
    "headers" | "features"
> & {
    headers: BoardHeader[];
    features: BoardFeature[];
};

export type BoardDetails = Omit<
    RawBoardDetails,
    "geometry" |
    "pins" |
    "powerRails" |
    "peripherals"
> & {
    geometry: BoardGeometry;
    pins: PinProfile[];
    powerRails: PowerRail[];
    peripherals: BoardPeripheral[];
};

// Convert raw backend data into a stable
// frontend representation.

export function normalizeBoardDetails(
    board: RawBoardDetails
): BoardDetails {
    return {
        ...board,

        pins: normalizeArray(board.pins).map(
            pin => ({
                ...pin,

                capabilities:
                    normalizeArray(pin.capabilities)
            })
        ),

        powerRails:
            normalizeArray(board.powerRails),

        peripherals:
            normalizeArray(board.peripherals),

        geometry: {
            ...board.geometry,

            headers: normalizeArray(
                board.geometry.headers
            ).map(header => ({
                ...header,

                terminals: normalizeArray(
                    header.terminals
                ).map(terminal => ({
                    ...terminal,

                    electricalId:
                        terminal.electricalId ?? ""
                }))
            })),

            features: normalizeArray(
                board.geometry.features
            )
        }
    };
}

// Board service API.

export async function getBoardDetails(
    id: string
): Promise<BoardDetails> {
    try {
        const result =
            await HardwareService.GetBoardDetails(id);

        return normalizeBoardDetails(result);
    } catch (cause) {
        const detail = cause instanceof Error
            ? cause.message
            : String(cause);

        throw new Error(
            `Unable to load board details: ${detail}`,
            { cause }
        );
    }
}
