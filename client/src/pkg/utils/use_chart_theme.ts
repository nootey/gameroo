import { defaults } from "chart.js";
import { computed } from "vue";
import { useThemeStore } from "../stores/theme_store.ts";
import { prefersReducedMotion } from "./motion.ts";
import type { ComputedRef } from "vue";
import type { ChartOptions, Plugin, ScriptableContext } from "chart.js";

export interface ChartColors {
    games: string;
    dlcs: string;
    demos: string;
    replays: string;
    panel: string;
    text: string;
    muted: string;
    edge: string;
}

const STAGGER_MS = 35;
const FONT_FAMILY = "'Figtree Variable', sans-serif";

defaults.font.family = FONT_FAMILY;

// A canvas cannot read CSS variables, so the values are read again when the theme changes.
export function useChartColors(): ComputedRef<ChartColors> {
    const themeStore = useThemeStore();

    return computed<ChartColors>(() => {
        void themeStore.isDark;
        const style = getComputedStyle(document.documentElement);
        const read = (name: string): string => style.getPropertyValue(name).trim();
        return {
            games: read("--chart-games"),
            dlcs: read("--chart-dlcs"),
            demos: read("--chart-demos"),
            replays: read("--chart-replays"),
            panel: read("--surface-panel"),
            text: read("--text-strong"),
            muted: read("--text-muted"),
            edge: read("--edge"),
        };
    });
}

// Marks enter one after the other, from left to right. Later updates move all marks at once.
function enterAnimation(): ChartOptions["animation"] {
    if (prefersReducedMotion()) return false;

    let entered = false;
    return {
        duration: 900,
        easing: "easeOutQuart",
        delay: (ctx: ScriptableContext<"bar" | "line">) =>
            !entered && ctx.type === "data" && ctx.mode === "default" ? ctx.dataIndex * STAGGER_MS : 0,
        onComplete: () => {
            entered = true;
        },
    };
}

// The options that all charts share.
export function baseOptions(): object {
    return {
        responsive: true,
        maintainAspectRatio: false,
        interaction: { mode: "index", intersect: false },
        animation: enterAnimation(),
        // Without this, marks slide in from the left when a hidden chart shows again.
        transitions: { attach: { animation: { duration: 0 } } },
    };
}

export function tooltipStyle(colors: ChartColors): object {
    return {
        backgroundColor: colors.panel,
        borderColor: colors.edge,
        borderWidth: 1,
        padding: 12,
        cornerRadius: 12,
        titleColor: colors.muted,
        bodyColor: colors.text,
        footerColor: colors.muted,
        titleFont: { weight: 600, size: 12 },
        bodyFont: { weight: 600, size: 13 },
        footerFont: { weight: 500, size: 12 },
        usePointStyle: true,
        boxWidth: 8,
        boxHeight: 8,
        boxPadding: 4,
    };
}

// Draws a vertical line at the point under the pointer.
export function hoverGuide(color: string): Plugin {
    return {
        id: "hoverGuide",
        beforeDatasetsDraw(chart) {
            const active = chart.getActiveElements()[0];
            if (!active) return;

            const { ctx, chartArea } = chart;
            ctx.save();
            ctx.strokeStyle = color;
            ctx.lineWidth = 1;
            ctx.beginPath();
            ctx.moveTo(active.element.x, chartArea.top);
            ctx.lineTo(active.element.x, chartArea.bottom);
            ctx.stroke();
            ctx.restore();
        },
    };
}

// Writes the value on top of each bar.
export function barValues(color: string): Plugin {
    return {
        id: "barValues",
        afterDatasetsDraw(chart) {
            const { ctx } = chart;
            ctx.save();
            ctx.fillStyle = color;
            ctx.font = `600 12px ${FONT_FAMILY}`;
            ctx.textAlign = "center";
            ctx.textBaseline = "bottom";
            chart.getDatasetMeta(0).data.forEach((bar, index) => {
                const value = Number(chart.data.datasets[0].data[index]);
                if (value > 0) ctx.fillText(String(value), bar.x, bar.y - 4);
            });
            ctx.restore();
        },
    };
}
