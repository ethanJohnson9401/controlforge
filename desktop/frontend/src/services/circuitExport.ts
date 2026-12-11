
import {
    HardwareService
} from "../../bindings/github.com/ethanJohnson9401/controlforge/desktop";

import {
    hasCompleteCircuit
} from "./circuit";

import type {
    CircuitResult,
    CircuitPolicy
} from "./circuit";

export type ExportFormat =
    "physical-svg" |
    "schematic-svg" |
    "netlist-json" |
    "bom-csv" |
    "connections-txt";

export interface ExportDocument {
    filename: string;
    content: string;
}

export interface ExportContext {
    projectName: string;
    result: CircuitResult;
    policy: CircuitPolicy;
}

const notice =
    "Illustrative circuit proposal. " +
    "Electrical assumptions and physical connections " +
    "require independent verification.";

export const exportFormats: {
    id: ExportFormat;
    label: string;
    description: string;
}[] = [
    {
        id: "physical-svg",
        label: "Physical wiring (SVG)",
        description: "Scalable physical assembly diagram"
    },
    {
        id: "schematic-svg",
        label: "Electrical schematic (SVG)",
        description: "Electrical symbols and named nets"
    },
    {
        id: "netlist-json",
        label: "Netlist (JSON)",
        description: "Machine-readable circuit connectivity"
    },
    {
        id: "bom-csv",
        label: "Bill of materials (CSV)",
        description: "External components and quantities"
    },
    {
        id: "connections-txt",
        label: "Connection report (TXT)",
        description: "Physical terminal-to-terminal instructions"
    }
];

function requireComplete(
    context: ExportContext
) {
    if (!hasCompleteCircuit(context.result)) {
        throw new Error(
            "A complete generated circuit is required."
        );
    }
}

function filenameBase(
    name: string
): string {
    return name
        .replace(/[^a-zA-Z0-9_-]+/g, "-")
        .replace(/^-+|-+$/g, "")
        .slice(0, 80) || "controlforge";
}

function metadata(
    context: ExportContext
) {
    return {
        application: "ControlForge",
        schemaVersion: 1,

        project: context.projectName,

        board: context.result.netlist?.boardId,

        policy: context.policy,

        notice,

        warnings: context.result.warnings
    };
}

export function createNetlistExport(
    context: ExportContext
): ExportDocument {
    requireComplete(context);

    return {
        filename:
            `${filenameBase(context.projectName)}-netlist.json`,

        content: JSON.stringify({
            ...metadata(context),

            netlist: context.result.netlist
        }, null, 2) + "\n"
    };
}

// Escape every CSV field and prevent text from
// being interpreted as spreadsheet formulas.
function csvCell(
    value: string | number | boolean
): string {
    let text = String(value);

    if (
        typeof value === "string" &&
        /^[\s]*[=+\-@]/.test(text)
    ) {
        text = "'" + text;
    }

    return `"${text.replaceAll('"', '""')}"`;
}

function csvRow(
    values: (string | number | boolean)[]
): string {
    return values.map(csvCell).join(",");
}

interface BOMItem {
    references: string[];

    definitionId: string;

    name: string;

    value: string;

    quantity: number;

    generated: boolean;

    parameters: string;
}

export function createBOMExport(
    context: ExportContext
): ExportDocument {
    requireComplete(context);

    const result = context.result;

    const items = new Map<string, BOMItem>();

    for (const component of result.physical!.components) {
        const instance = component.instance;

        const symbol =
            result.schematic!.symbols.find(
                item => item.id === component.id
            );

        const parameters = JSON.stringify(
            Object.entries(
                instance.parameters ?? {}
            ).sort(
                ([a], [b]) => a.localeCompare(b)
            )
        );

        const key = JSON.stringify([
            instance.definitionId,
            component.generated,
            parameters
        ]);

        const existing = items.get(key);

        const reference =
            symbol?.reference ?? component.id;

        if (existing) {
            existing.quantity++;

            existing.references.push(
                reference
            );

            continue;
        }

        items.set(key, {
            references: [reference],

            definitionId: instance.definitionId,

            name: symbol?.name ??
                instance.definitionId,

            value: symbol?.value ?? "",

            quantity: 1,

            generated: component.generated,

            parameters
        });
    }

    const rows = [
        csvRow([
            "Project",
            "Board",
            "References",
            "Component type",
            "Name",
            "Value",
            "Quantity",
            "Generated",
            "Parameters",
            "Design policy",
            "Engineering notice",
            "Warnings"
        ])
    ];

    for (const item of items.values()) {
        rows.push(csvRow([
            context.projectName,

            result.netlist!.boardId,

            item.references.sort().join(", "),

            item.definitionId,

            item.name,

            item.value,

            item.quantity,

            item.generated,

            item.parameters,

            JSON.stringify(context.policy),

            notice,

            result.warnings.join("; ")
        ]));
    }

    // Keep external distribution requirements
    // explicit without inventing a hardware part.
    const junctions =
        result.allocation!.nodes.filter(
            node => node.kind === "junction"
        );

    for (const junction of junctions) {
        const connections =
            result.allocation!.connections.filter(
                connection =>
                    connection.fromNodeId === junction.id ||
                    connection.toNodeId === junction.id
            ).length;

        rows.push(csvRow([
            context.projectName,

            result.netlist!.boardId,

            junction.id,

            "distribution-junction",

            "External distribution connection",

            `${connections} connections; hardware TBD`,

            1,

            true,

            JSON.stringify({
                netId: junction.netId,
                connections
            }),

            JSON.stringify(context.policy),

            notice,

            result.warnings.join("; ")
        ]));
    }

    // A built-in LED circuit has no external BOM.
    // Retain its export provenance in a zero-quantity
    // informational record.
    if (rows.length === 1) {
        rows.push(csvRow([
            context.projectName,
            result.netlist!.boardId,
            "",
            "information",
            "No external components required",
            "",
            0,
            false,
            "{}",
            JSON.stringify(context.policy),
            notice,
            result.warnings.join("; ")
        ]));
    }

    return {
        filename:
            `${filenameBase(context.projectName)}-bom.csv`,

        // UTF-8 BOM improves compatibility with
        // spreadsheet software.
        content: "\uFEFF" + rows.join("\r\n") + "\r\n"
    };
}

export function createConnectionExport(
    context: ExportContext
): ExportDocument {
    requireComplete(context);

    const result = context.result;

    const allocation = result.allocation!;

    const lines: string[] = [
        "CONTROLFORGE — CONNECTION REPORT",
        "================================",
        "",
        `Project: ${context.projectName}`,
        `Board: ${result.physical!.board.name}`,
        `Board ID: ${result.netlist!.boardId}`,
        "",
        notice,
        "",
        "ELECTRICAL DESIGN POLICY",
        "------------------------"
    ];

    for (const [key, value] of Object.entries(
        context.policy
    )) {
        lines.push(`${key}: ${value}`);
    }

    lines.push(
        "",
        "EXTERNAL COMPONENTS",
        "-------------------"
    );

    for (const component of result.physical!.components) {
        const symbol =
            result.schematic!.symbols.find(
                item => item.id === component.id
            );

        lines.push(
            `${symbol?.reference ?? component.id}: ` +
            `${symbol?.name ?? component.instance.definitionId}`
        );

        lines.push(
            `  Variable: ${component.variable}`
        );

        if (symbol?.value) {
            lines.push(
                `  Value: ${symbol.value}`
            );
        }

        lines.push(
            `  Generated: ${component.generated ? "Yes" : "No"}`
        );
    }

    if (result.physical!.components.length === 0) {
        lines.push("No external components.");
    }

    lines.push(
        "",
        "PHYSICAL CONNECTIONS",
        "--------------------"
    );

    const nodes = new Map(
        allocation.nodes.map(
            node => [node.id, node]
        )
    );

    function describeNode(id: string): string {
        const node = nodes.get(id);

        if (!node) {
            throw new Error(
                `Unknown physical node ${id}`
            );
        }

        if (node.kind === "board") {
            return `BOARD.${node.terminalId}`;
        }

        if (node.kind === "junction") {
            return `JUNCTION[${node.netId}]`;
        }

        const symbol =
            result.schematic!.symbols.find(
                item => item.id === node.ownerId
            );

        return (
            `${symbol?.reference ?? node.ownerId}.` +
            `${node.terminalId}`
        );
    }

    for (const connection of allocation.connections) {
        lines.push(
            `${connection.id} [${connection.netId}]`
        );

        lines.push(
            `  ${describeNode(connection.fromNodeId)}`
        );

        lines.push(
            `  -> ${describeNode(connection.toNodeId)}`
        );
    }

    if (allocation.connections.length === 0) {
        lines.push("No external wires required.");
    }

    lines.push(
        "",
        "ONBOARD COMPONENTS",
        "------------------"
    );

    for (
        const component of
        result.schematic!.onboardComponents
        ) {
        lines.push(
            `${component.name}: ` +
            `${component.variable}, ` +
            `${component.boardPinId}`
        );
    }

    if (result.schematic!.onboardComponents.length === 0) {
        lines.push("None assigned.");
    }

    lines.push(
        "",
        "ENGINEERING WARNINGS",
        "--------------------"
    );

    for (const warning of result.warnings) {
        lines.push(`- ${warning}`);
    }

    return {
        filename:
            `${filenameBase(context.projectName)}-connections.txt`,

        content: lines.join("\n") + "\n"
    };
}

export function createSVGExport(
    context: ExportContext,
    format: "physical-svg" | "schematic-svg",
    source: SVGSVGElement
): ExportDocument {
    requireComplete(context);

    const scene = format === "physical-svg"
        ? context.result.physical!
        : context.result.schematic!;

    const clone =
        source.cloneNode(true) as SVGSVGElement;

    clone.setAttribute(
        "xmlns",
        "http://www.w3.org/2000/svg"
    );

    clone.setAttribute(
        "width",
        String(scene.width)
    );

    clone.setAttribute(
        "height",
        String(scene.height)
    );

    clone.setAttribute(
        "viewBox",
        `0 0 ${scene.width} ${scene.height}`
    );

    // Remove interactive accessibility attributes
    // and invisible click-target geometry.
    for (const element of [
        clone,
        ...Array.from(clone.querySelectorAll("*"))
    ]) {
        for (const attribute of Array.from(
            element.attributes
        )) {
            if (
                attribute.name.startsWith("on") ||
                attribute.name.startsWith("aria-") ||
                attribute.name.startsWith("data-") ||
                attribute.name === "tabindex" ||
                attribute.name === "role"
            ) {
                element.removeAttribute(
                    attribute.name
                );
            }
        }
    }

    clone.querySelectorAll(
        '[stroke="transparent"], rect[fill="transparent"]'
    ).forEach(element => element.remove());

    const namespace =
        "http://www.w3.org/2000/svg";

    const title = document.createElementNS(
        namespace,
        "title"
    );

    title.textContent =
        `${context.projectName} — ${format}`;

    const description = document.createElementNS(
        namespace,
        "desc"
    );

    description.textContent =
        JSON.stringify(metadata(context));

    clone.prepend(description);
    clone.prepend(title);

    const suffix = format === "physical-svg"
        ? "wiring"
        : "schematic";

    return {
        filename:
            `${filenameBase(context.projectName)}-${suffix}.svg`,

        content:
            '<?xml version="1.0" encoding="UTF-8"?>\n' +
            new XMLSerializer().serializeToString(clone)
    };
}

export async function saveExport(
    document: ExportDocument
) {
    return HardwareService.SaveCircuitExport(
        document.filename,
        document.content
    );
}
