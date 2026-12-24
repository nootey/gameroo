<script setup lang="ts">
import { computed, markRaw, ref, watch } from "vue";
import { baseOptions, hoverGuide, tooltipStyle, useChartColors } from "../../../pkg/utils/use_chart_theme.ts";
import type { ChartData, ChartOptions, Plugin, ScriptableContext, TooltipItem } from "chart.js";
import type { YearStats } from "../models.ts";

const props = defineProps<{ years: YearStats[]; year: number | null }>();

const colors = useChartColors();
const chartRef = ref<{ refresh: () => void } | null>(null);

const data = computed<ChartData<"line">>(() =>
    markRaw({
        labels: props.years.map((item) => item.year),
        datasets: [
            {
                label: "Average score",
                data: props.years.map((item) => item.average_score),
                borderColor: colors.value.games,
                borderWidth: 2,
                cubicInterpolationMode: "monotone",
                spanGaps: true,
                fill: "start",
                backgroundColor: areaFill,
                pointBackgroundColor: colors.value.games,
                pointBorderColor: colors.value.panel,
                pointBorderWidth: 2,
                pointRadius: (ctx: ScriptableContext<"line">) => (isSelected(ctx.dataIndex) ? 8 : 4),
                pointHoverRadius: 7,
            },
        ],
    }),
);

const options = computed<ChartOptions<"line">>(() =>
    markRaw({
        ...baseOptions(),
        plugins: {
            legend: { display: false },
            tooltip: {
                ...tooltipStyle(colors.value),
                callbacks: { label: (item: TooltipItem<"line">) => ` ${(item.parsed.y ?? 0).toFixed(2)}` },
            },
        },
        scales: {
            x: {
                grid: { display: false },
                border: { color: colors.value.edge },
                ticks: { color: colors.value.muted, maxRotation: 0 },
            },
            y: {
                suggestedMin: 6,
                suggestedMax: 10,
                grid: { color: colors.value.edge },
                border: { display: false },
                ticks: { color: colors.value.muted, stepSize: 1 },
            },
        },
    }),
);

const plugins = computed<Plugin[]>(() => [hoverGuide(colors.value.edge)]);

function areaFill(ctx: ScriptableContext<"line">): CanvasGradient | string {
    const { ctx: canvas, chartArea } = ctx.chart;
    if (!chartArea) return "transparent";
    const gradient = canvas.createLinearGradient(0, chartArea.top, 0, chartArea.bottom);
    gradient.addColorStop(0, `${colors.value.games}40`);
    gradient.addColorStop(1, `${colors.value.games}00`);
    return gradient;
}

function isSelected(index: number): boolean {
    return props.year !== null && props.years[index]?.year === props.year;
}

watch(
    () => props.year,
    () => chartRef.value?.refresh(),
);
</script>

<template>
    <Chart
        ref="chartRef"
        type="line"
        :data="data"
        :options="options"
        :plugins="plugins"
        :canvas-props="{ role: 'img', 'aria-label': 'Average score per year. The table has the numbers.' }"
        class="h-64"
    />
</template>
