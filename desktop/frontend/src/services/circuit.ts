import {
    HardwareService
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop";

import { normalizeArray } from "./normalize";

// Infer the generated transport models.

export type CircuitRequest = Parameters<
    typeof HardwareService.GenerateCircuit
>[0];

export type CircuitPolicy = CircuitRequest["policy"];

type RawCircuitResult = Awaited<
    ReturnType<typeof HardwareService.GenerateCircuit>
>;

type RawPhysicalScene = NonNullable<
    RawCircuitResult["physical"]
>;

type RawSchematicScene = NonNullable<
    RawCircuitResult["schematic"]
>;

type RawNetlist = NonNullable<
    RawCircuitResult["netlist"]
>;

type RawAllocation = NonNullable<
    RawCircuitResult["allocation"]
>;

type Item<T> = NonNullable<
    NonNullable<T> extends readonly (infer U)[]
        ? U
        : never
>;

export type ScenePoint = Item<
    Item<RawPhysicalScene["wires"]>["points"]
>;

export type SceneBounds =
    RawPhysicalScene["board"]["bounds"];

export type PositionedNode = Item<
    RawPhysicalScene["nodes"]
>;

type RawWire = Item<RawPhysicalScene["wires"]>;

type RawComponent = Item<
    RawPhysicalScene["components"]
>;

type RawSymbol = Item<
    RawSchematicScene["symbols"]
>;

type RawTerminal = Item<
    RawSymbol["terminals"]
>;

type RawNet = Item<
    RawNetlist["nets"]
>;

export type NetEndpoint = Item<
    RawNet["endpoints"]
>;

export type ElectricalNet = Omit<
    RawNet,
    "endpoints"
> & {
    endpoints: NetEndpoint[];
};

export type RoutedWire = Omit<
    RawWire,
    "points"
> & {
    points: ScenePoint[];
};

export type PositionedComponent = Omit<
    RawComponent,
    "geometry"
> & {
    geometry: Omit<
        RawComponent["geometry"],
        "terminals"
    > & {
        terminals: Item<
            RawComponent["geometry"]["terminals"]
        >[];
    };
};

type RawBoard = RawPhysicalScene["board"];

type RawBoardGeometry = RawBoard["geometry"];

type RawHeader = Item<
    RawBoardGeometry["headers"]
>;

export type PositionedBoard = Omit<
    RawBoard,
    "geometry"
> & {
    geometry: Omit<
        RawBoardGeometry,
        "headers" | "features"
    > & {
        headers: (
            Omit<RawHeader, "terminals"> & {
            terminals: Item<
                RawHeader["terminals"]
            >[];
        }
            )[];

        features: Item<
            RawBoardGeometry["features"]
        >[];
    };
};

export type WiringScene = Omit<
    RawPhysicalScene,
    "board" |
    "components" |
    "nodes" |
    "wires" |
    "warnings"
> & {
    board: PositionedBoard;
    components: PositionedComponent[];
    nodes: PositionedNode[];
    wires: RoutedWire[];
    warnings: string[];
};

export type SchematicTerminal = Omit<
    RawTerminal,
    "stub"
> & {
    stub: ScenePoint[];
};

export type SchematicSymbol = Omit<
    RawSymbol,
    "terminals"
> & {
    terminals: SchematicTerminal[];
};

export type SchematicScene = Omit<
    RawSchematicScene,
    "symbols" |
    "onboardComponents" |
    "nets" |
    "warnings"
> & {
    symbols: SchematicSymbol[];

    onboardComponents: Item<
        RawSchematicScene["onboardComponents"]
    >[];

    nets: ElectricalNet[];
    warnings: string[];
};

export type CircuitNetlist = Omit<
    RawNetlist,
    "components" | "nets"
> & {
    components: Item<
        RawNetlist["components"]
    >[];

    nets: ElectricalNet[];
};

export type PhysicalAllocation = Omit<
    RawAllocation,
    "nodes" | "connections" | "warnings"
> & {
    nodes: Item<RawAllocation["nodes"]>[];
    connections: Item<RawAllocation["connections"]>[];
    warnings: string[];
};

export type CircuitResult = Omit<
    RawCircuitResult,
    "physical" |
    "schematic" |
    "netlist" |
    "allocation" |
    "errors" |
    "warnings"
> & {
    physical: WiringScene | null;
    schematic: SchematicScene | null;
    netlist: CircuitNetlist | null;
    allocation: PhysicalAllocation | null;
    errors: string[];
    warnings: string[];
};

function normalizeNet(
    net: RawNet
): ElectricalNet {
    return {
        ...net,

        endpoints: normalizeArray(
            net.endpoints
        )
    };
}

function normalizePhysical(
    scene: RawPhysicalScene
): WiringScene {
    return {
        ...scene,

        board: {
            ...scene.board,

            geometry: {
                ...scene.board.geometry,

                headers: normalizeArray(
                    scene.board.geometry.headers
                ).map(header => ({
                    ...header,

                    terminals: normalizeArray(
                        header.terminals
                    )
                })),

                features: normalizeArray(
                    scene.board.geometry.features
                )
            }
        },

        components: normalizeArray(
            scene.components
        ).map(component => ({
            ...component,

            geometry: {
                ...component.geometry,

                terminals: normalizeArray(
                    component.geometry.terminals
                )
            }
        })),

        nodes: normalizeArray(scene.nodes),

        wires: normalizeArray(
            scene.wires
        ).map(wire => ({
            ...wire,

            points: normalizeArray(wire.points)
        })),

        warnings: normalizeArray(scene.warnings)
    };
}

function normalizeSchematic(
    scene: RawSchematicScene
): SchematicScene {
    return {
        ...scene,

        symbols: normalizeArray(
            scene.symbols
        ).map(symbol => ({
            ...symbol,

            terminals: normalizeArray(
                symbol.terminals
            ).map(terminal => ({
                ...terminal,

                stub: normalizeArray(
                    terminal.stub
                )
            }))
        })),

        onboardComponents: normalizeArray(
            scene.onboardComponents
        ),

        nets: normalizeArray(
            scene.nets
        ).map(normalizeNet),

        warnings: normalizeArray(
            scene.warnings
        )
    };
}

export function normalizeCircuitResult(
    result: RawCircuitResult
): CircuitResult {
    return {
        ...result,

        physical: result.physical
            ? normalizePhysical(result.physical)
            : null,

        schematic: result.schematic
            ? normalizeSchematic(result.schematic)
            : null,

        netlist: result.netlist
            ? {
                ...result.netlist,

                components: normalizeArray(
                    result.netlist.components
                ),

                nets: normalizeArray(
                    result.netlist.nets
                ).map(normalizeNet)
            }
            : null,

        allocation: result.allocation
            ? {
                ...result.allocation,

                nodes: normalizeArray(
                    result.allocation.nodes
                ),

                connections: normalizeArray(
                    result.allocation.connections
                ),

                warnings: normalizeArray(
                    result.allocation.warnings
                )
            }
            : null,

        errors: normalizeArray(result.errors),

        warnings: normalizeArray(result.warnings)
    };
}

export class CircuitServiceError extends Error {
    constructor(
        message: string,
        cause?: unknown
    ) {
        super(message, { cause });

        this.name = "CircuitServiceError";
    }
}

export async function generateCircuit(
    source: string,
    hardwareYaml: string,
    policy: CircuitPolicy
): Promise<CircuitResult> {
    try {
        const result =
            await HardwareService.GenerateCircuit({
                source,
                hardwareYaml,
                policy
            });

        return normalizeCircuitResult(result);
    } catch (cause) {
        const detail = cause instanceof Error
            ? cause.message
            : String(cause);

        throw new CircuitServiceError(
            `Unable to generate circuit: ${detail}`,
            cause
        );
    }
}

export function hasCompleteCircuit(
    result: CircuitResult
): boolean {
    return result.success &&
        result.errors.length === 0 &&
        result.netlist !== null &&
        result.allocation !== null &&
        result.physical !== null &&
        result.schematic !== null;
}

export function svgPoints(
    points: readonly ScenePoint[]
): string {
    return points.map(
        point => `${point.x},${point.y}`
    ).join(" ");
}