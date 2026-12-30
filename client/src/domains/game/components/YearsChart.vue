<script setup lang="ts">
import { computed, markRaw, ref, watch } from "vue";
import { baseOptions, hoverGuide, tooltipStyle, useChartColors } from "../../../pkg/utils/use_chart_theme.ts";
import type { Chart, ChartData, ChartOptions, LegendItem, Plugin, ScriptableContext, TooltipItem } from "chart.js";
import type { YearStats } from "../models.ts";

const props = defineProps<{ years: YearStats[] }>();
const year = defineModel<number | null>("year", { required: true });

const colors = useChartColors();
const chartRef = ref<{ refresh: () => void } | null>(null);

const data = computed<ChartData<"bar">>(() => {
    const series = [
        { label: "Games", color: colors.value.games, data: props.years.map((item) => item.games) },
        { label: "DLCs", color: colors.value.dlcs, data: props.years.map((item) => item.dlcs) },
        { label: "Demos", color: colors.value.demos, data: props.years.map((item) => item.demos) },
        { label: "Replays", color: colors.value.replays, data: props.years.map((item) => item.replays) },
    ];
    return markRaw({
        labels: props.years.map((item) => item.year),
        datasets: series.map(({ label, color, data }) => ({
            label,
            data,
            backgroundColor: (ctx: ScriptableContext<"bar">) => (isDimmed(ctx.dataIndex) ? `${color}40` : color),
            hoverBackgroundColor: color,
            // The top border has the panel color, so it is a gap between the parts of a bar.
            borderColor: colors.value.panel,
            borderWidth: { top: 2 },
            borderSkipped: false,
            borderRadius: (ctx: ScriptableContext<"bar">) =>
                isTop(ctx) ? { topLeft: 6, topRight: 6, bottomLeft: 0, bottomRight: 0 } : 0,
            maxBarThickness: 24,
        })),
    });
});

const options = computed<ChartOptions<"bar">>(() =>
    markRaw({
        ...baseOptions(),
        onHover: (event, elements) => {
            const target = event.native?.target as HTMLElement | undefined;
            if (target) target.style.cursor = elements.length > 0 ? "pointer" : "default";
        },
        onClick: (_event, elements) => {
            if (elements.length > 0) toggleYear(props.years[elements[0].index].year);
        },
        plugins: {
            legend: {
                align: "start",
                labels: { generateLabels: legendItems, usePointStyle: true, boxWidth: 8, boxHeight: 8, padding: 16 },
            },
            tooltip: {
                ...tooltipStyle(colors.value),
                callbacks: {
                    footer: (items: TooltipItem<"bar">[]) => `Played: ${props.years[items[0].dataIndex].played}`,
                },
            },
        },
        scales: {
            x: {
                stacked: true,
                grid: { display: false },
                border: { color: colors.value.edge },
                ticks: { color: colors.value.muted, maxRotation: 0 },
            },
            y: {
                stacked: true,
                grid: { color: colors.value.edge },
                border: { display: false },
                ticks: { color: colors.value.muted, precision: 0, maxTicksLimit: 6 },
            },
        },
    }),
);

const plugins = computed<Plugin[]>(() => [hoverGuide(colors.value.edge)]);

// By default the legend takes the color of the first bar, which can be dimmed.
function legendItems(chart: Chart): LegendItem[] {
    return chart.data.datasets.map((dataset, index) => ({
        text: dataset.label ?? "",
        datasetIndex: index,
        fillStyle: dataset.hoverBackgroundColor as string,
        strokeStyle: "transparent",
        fontColor: colors.value.muted,
        hidden: !chart.isDatasetVisible(index),
    }));
}

function isDimmed(index: number): boolean {
    return year.value !== null && props.years[index].year !== year.value;
}

function isTop(ctx: ScriptableContext<"bar">): boolean {
    return ctx.chart.data.datasets.slice(ctx.datasetIndex + 1).every((dataset) => !dataset.data[ctx.dataIndex]);
}

function toggleYear(clicked: number): void {
    year.value = year.value === clicked ? null : clicked;
}

watch(year, () => chartRef.value?.refresh());
</script>

<template>
    <Chart
        ref="chartRef"
        type="bar"
        :data="data"
        :options="options"
        :plugins="plugins"
        :canvas-props="{
            role: 'img',
            'aria-label': 'Games, DLCs, demos and replays per year. The table has the numbers.',
        }"
        class="h-72"
    />
</template>
