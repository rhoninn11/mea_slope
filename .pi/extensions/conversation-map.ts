/**
 * Conversation Map — a mini-map of the conversation in the bottom bar.
 *
 *   T|T|C₃|U|A|T|C₃◐
 *
 *   T   thinking block
 *   C   tool-call block; a subscript number appears when several calls ran
 *       back-to-back (the letter turns red when any of them failed)
 *   U   user query
 *   A   agent text reply
 *   ◐   spinner while a tool is currently executing
 *
 * Cells are joined by a "|" divider on the terminal's default background.
 *
 * Placement (switch with /map-place):
 *   "widget" (default) — the map sits between the editor and the footer,
 *                        i.e. under the prompt window and above the model /
 *                        token line. The built-in footer stays untouched.
 *   "footer"           — the map becomes a second line of the footer, right
 *                        under the model/usage line. Since setFooter()
 *                        replaces the built-in footer entirely, this extension
 *                        draws a compact replacement line itself.
 *
 * Cells are rebuilt from the session branch, so tree navigation, compaction
 * and session switches all stay consistent. When the map is wider than the
 * terminal, only the visible tail is drawn.
 *
 * Commands: /map toggles the map, /map-place switches footer <-> widget.
 */

import type { AssistantMessage, Message } from "@earendil-works/pi-ai";
import type {
	ExtensionAPI,
	ExtensionContext,
	ReadonlyFooterDataProvider,
	ThemeColor,
} from "@earendil-works/pi-coding-agent";
import type { TUI } from "@earendil-works/pi-tui";
import { truncateToWidth, visibleWidth } from "@earendil-works/pi-tui";

const WIDGET_KEY = "conversation-map";
/** Theme background token painted behind each map cell. */
const STRIP_BG = "selectedBg";
const SPINNER_FRAMES = ["◐", "◓", "◑", "◒"];
const SPINNER_INTERVAL_MS = 120;
const SUBSCRIPTS = ["₀", "₁", "₂", "₃", "₄", "₅", "₆", "₇", "₈", "₉"];

/** Assistant-stream events worth a map rebuild: block boundaries only, not token deltas. */
const BOUNDARY_EVENTS = new Set([
	"start",
	"thinking_start",
	"thinking_end",
	"text_start",
	"text_end",
	"toolcall_start",
	"toolcall_end",
]);

type Cell =
	| { kind: "thinking" }
	| { kind: "user" }
	| { kind: "text" }
	| { kind: "tools"; count: number; failed: boolean; toolCallIds: string[] };

type Placement = "footer" | "widget";

const formatTokens = (n: number): string => (n < 1000 ? String(n) : `${(n / 1000).toFixed(1)}k`);

export default function (pi: ExtensionAPI) {
	let enabled = true;
	let placement: Placement = "widget";
	let cells: Cell[] = [];
	/** Latest streaming assistant message, not yet finalized in the transcript. */
	let live: AssistantMessage | undefined;
	let running = 0;
	let spinnerFrame = 0;
	let spinner: ReturnType<typeof setInterval> | undefined;
	/** Latest TUI handle, captured from component factories, used to repaint the spinner. */
	let tuiRef: TUI | undefined;

	const subscript = (n: number): string =>
		[...String(n)].map((d) => SUBSCRIPTS[Number(d)] ?? d).join("");

	/** Rebuild the cell list from the session branch plus any live partial message. */
	function rebuild(ctx: ExtensionContext): void {
		const errors = new Map<string, boolean>();
		const messages: Message[] = [];
		for (const entry of ctx.sessionManager.getBranch()) {
			if (entry.type !== "message") continue;
			const message = entry.message;
			if (message.role === "toolResult") {
				if (message.isError) errors.set(message.toolCallId, true);
				continue;
			}
			if (message.role === "assistant" && message.timestamp === live?.timestamp) continue;
			messages.push(message);
		}
		if (live) messages.push(live);

		cells = [];
		for (const message of messages) {
			if (message.role === "user") {
				cells.push({ kind: "user" });
				continue;
			}
			if (message.role !== "assistant") continue;
			for (const part of message.content) {
				if (part.type === "thinking") {
					cells.push({ kind: "thinking" });
				} else if (part.type === "text") {
					if (part.text.trim().length > 0) cells.push({ kind: "text" });
				} else if (part.type === "toolCall") {
					const last = cells[cells.length - 1];
					if (last?.kind === "tools") {
						last.count++;
						last.toolCallIds.push(part.id);
					} else {
						cells.push({ kind: "tools", count: 1, failed: false, toolCallIds: [part.id] });
					}
				}
			}
		}
		for (const cell of cells) {
			if (cell.kind === "tools") cell.failed = cell.toolCallIds.some((id) => errors.get(id) === true);
		}
	}

	/**
	 * Render the map as a single styled line, keeping the tail when truncated.
	 * Each cell carries its own STRIP_BG background; cells are joined by a "|"
	 * divider on the terminal's default background, so the strip background is
	 * managed per cell instead of across the whole row.
	 */
	function renderMap(ctx: ExtensionContext, width: number): string {
		const theme = ctx.ui.theme;
		const separator = { text: theme.fg("dim", "|"), width: 1 };
		const parts: { text: string; width: number }[] = [];
		const letters: Record<"thinking" | "user" | "text", { char: string; color: ThemeColor }> = {
			thinking: { char: "T", color: "thinkingText" },
			user: { char: "U", color: "userMessageText" },
			text: { char: "A", color: "text" },
		};

		cells.forEach((cell, index) => {
			if (index > 0) parts.push(separator);
			if (cell.kind === "tools") {
				const glyph = theme.fg(cell.failed ? "error" : "accent", "C");
				const count = cell.count > 1 ? theme.fg("muted", subscript(cell.count)) : "";
				const countWidth = cell.count > 1 ? [...String(cell.count)].length : 0;
				parts.push({ text: theme.style(glyph + count, { bg: STRIP_BG }), width: 1 + countWidth });
			} else {
				const letter = letters[cell.kind];
				parts.push({ text: theme.style(theme.fg(letter.color, letter.char), { bg: STRIP_BG }), width: 1 });
			}
		});
		if (running > 0) {
			parts.push({ text: theme.fg("accent", SPINNER_FRAMES[spinnerFrame % SPINNER_FRAMES.length]), width: 1 });
		}

		// Greedily keep as many trailing items as fit, reserving 2 columns
		// for the "… " marker when something had to be dropped.
		const kept: { text: string; width: number }[] = [];
		let used = 2;
		for (let i = parts.length - 1; i >= 0; i--) {
			if (used + parts[i].width > width) break;
			kept.unshift(parts[i]);
			used += parts[i].width;
		}
		const map = kept.map((part) => part.text).join("");
		return kept.length < parts.length ? `${theme.fg("muted", "…")} ${map}` : map;
	}

	/** Compact replacement for the built-in footer line: dir (branch) ... model • usage • context. */
	function renderFooterInfo(ctx: ExtensionContext, footerData: ReadonlyFooterDataProvider, width: number): string {
		const theme = ctx.ui.theme;
		const dir = ctx.cwd.split("/").pop() || ctx.cwd;
		const branch = footerData.getGitBranch();
		const left = theme.fg("dim", branch ? `${dir} (${branch})` : dir);

		let input = 0;
		let output = 0;
		let cost = 0;
		for (const entry of ctx.sessionManager.getBranch()) {
			if (entry.type !== "message") continue;
			const message = entry.message;
			if (message.role === "assistant") {
				input += message.usage.input;
				output += message.usage.output;
				cost += message.usage.cost.total;
			}
		}
		const usage = theme.fg("dim", `↑${formatTokens(input)} ↓${formatTokens(output)} $${cost.toFixed(3)}`);
		const context = ctx.getContextUsage();
		const contextPart = context?.percent != null ? theme.fg("dim", `${Math.round(context.percent)}%`) : "";
		const model = theme.fg("dim", ctx.model?.id ?? "no-model");
		const thinking = ctx.thinkingLevel ? theme.fg("dim", ` • ${ctx.thinkingLevel}`) : "";
		const right = [model + thinking, usage, contextPart].filter((part) => part.length > 0).join(theme.fg("dim", " • "));

		const gap = " ".repeat(Math.max(1, width - visibleWidth(left) - visibleWidth(right)));
		return truncateToWidth(left + gap + right, width);
	}

	/** Component rendering the map as its own line (widget placement). */
	function mapComponent(ctx: ExtensionContext) {
		return {
			dispose() {},
			invalidate() {},
			render: (width: number) => [truncateToWidth(enabled && hasContent() ? renderMap(ctx, width) : "", width)],
		};
	}

	/** Component rendering the replacement footer: info line + map line. */
	function footerComponent(ctx: ExtensionContext, tui: TUI, footerData: ReadonlyFooterDataProvider) {
		const unsubscribe = footerData.onBranchChange(() => tui.requestRender());
		return {
			dispose: unsubscribe,
			invalidate() {},
			render: (width: number) => {
				const lines = [truncateToWidth(renderFooterInfo(ctx, footerData, width), width)];
				if (enabled && hasContent()) lines.push(truncateToWidth(renderMap(ctx, width), width));
				return lines;
			},
		};
	}

	const hasContent = (): boolean => cells.length > 0 || running > 0;

	/** Re-register the UI for the current placement, clearing the other slot. */
	function mount(ctx: ExtensionContext): void {
		if (!ctx.hasUI || ctx.mode !== "tui") return;
		if (placement === "footer") {
			ctx.ui.setWidget(WIDGET_KEY, undefined);
			ctx.ui.setFooter((tui, _theme, footerData) => {
				tuiRef = tui;
				return footerComponent(ctx, tui, footerData);
			});
		} else {
			ctx.ui.setFooter(undefined);
			ctx.ui.setWidget(
				WIDGET_KEY,
				(tui) => {
					tuiRef = tui;
					return mapComponent(ctx);
				},
				{ placement: "belowEditor" },
			);
		}
	}

	function stopSpinner(): void {
		if (spinner) clearInterval(spinner);
		spinner = undefined;
	}

	function setRunning(delta: number, tui: TUI | undefined): void {
		running = Math.max(0, running + delta);
		if (running > 0 && !spinner) {
			spinner = setInterval(() => {
				spinnerFrame++;
				tui?.requestRender();
			}, SPINNER_INTERVAL_MS);
		} else if (running === 0) {
			spinnerFrame = 0;
			stopSpinner();
		}
	}

	pi.on("session_start", (_event, ctx) => {
		stopSpinner();
		running = 0;
		live = undefined;
		rebuild(ctx);
		mount(ctx);
	});

	pi.on("session_shutdown", (_event, ctx) => {
		stopSpinner();
		if (ctx.hasUI && ctx.mode === "tui" && placement === "footer") ctx.ui.setFooter(undefined);
	});

	const refresh = (_event: unknown, ctx: ExtensionContext): void => {
		rebuild(ctx);
	};

	pi.on("session_tree", refresh);
	pi.on("message_end", (_event, ctx) => {
		live = undefined;
		refresh(_event, ctx);
	});
	pi.on("message_update", (event, ctx) => {
		const streamEvent = event.assistantMessageEvent;
		if (!BOUNDARY_EVENTS.has(streamEvent.type) || !("partial" in streamEvent)) return;
		live = streamEvent.partial;
		refresh(event, ctx);
	});
	pi.on("tool_execution_start", (event) => {
		if (event.parentToolCallId) return; // nested calls belong to the calling tool
		setRunning(+1, tuiRef);
	});
	pi.on("tool_execution_end", (event) => {
		if (event.parentToolCallId) return;
		setRunning(-1, tuiRef);
	});

	pi.registerCommand("map", {
		description: "Toggle the conversation map",
		handler: async (_args, ctx) => {
			enabled = !enabled;
			ctx.ui.notify(`Conversation map ${enabled ? "on" : "off"}`, "info");
		},
	});

	pi.registerCommand("map-place", {
		description: "Switch the conversation map between footer and widget placement",
		handler: async (_args, ctx) => {
			placement = placement === "footer" ? "widget" : "footer";
			rebuild(ctx);
			mount(ctx);
			ctx.ui.notify(`Conversation map placed in the ${placement}`, "info");
		},
	});
}