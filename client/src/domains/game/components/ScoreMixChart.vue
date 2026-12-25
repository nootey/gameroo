<script setup lang="ts">
import { computed, markRaw, watch } from "vue";
import { barValues, baseOptions, tooltipStyle, useChartColors } from "../../../pkg/utils/use_chart_theme.ts";
import type { Chart, ChartData, ChartOptions, Plugin, TooltipItem } from "chart.js";

const props = defineProps<{ scores: number[] }>();

const colors = useChartColors();

// New scores go straight to the chart, so the bars move to them. A new data object would start the chart again.
let chart: Chart<"bar"> | null = null;
let shownScores = props.scores;

const data = computed<ChartData<"bar">>(() =>
    markRaw({
        labels: shownScores.map((_, index) => index + 1),
        datasets: [
            {
                label: "Playthroughs",
                data: [...shownScores],
                backgroundColor: colors.value.games,
                borderRadius: { topLeft: 4, topRight: 4 },
                maxBarThickness: 24,
            },
        ],
    }),
);

const options = computed<ChartOptions<"bar">>(() =>
    markRaw({
        ...baseOptions(),
        layout: { padding: { top: 20 } },
        plugins: {
            legend: { display: false },
            tooltip: {
                ...tooltipStyle(colors.value),
                callbacks: { title: (items: TooltipItem<"bar">[]) => `Score ${rangeOf(items[0].dataIndex + 1)}` },
            },
        },
        scales: {
            x: {
                grid: { display: false },
                border: { color: colors.value.edge },
                ticks: { color: colors.value.muted },
            },
            y: { display: false, beginAtZero: true },
        },
    }),
);

const plugins = computed<Plugin[]>(() => [barValues(colors.value.text)]);

function rangeOf(score: number): string {
    return score === 10 ? "10.0" : `${score}.0 to ${score}.9`;
}

function onLoaded(loaded: Chart<"bar">): void {
    chart = loaded;
}

watch(
    () => props.scores,
    (scores) => {
        shownScores = scores;
        if (!chart) return;
        chart.data.datasets[0].data = [...scores];
        chart.update();
    },
);
</script>

<template>
    <Chart
        type="bar"
        :data="data"
        :options="options"
        :plugins="plugins"
        :canvas-props="{ role: 'img', 'aria-label': `Playthroughs for each score from 1 to 10: ${scores.join(', ')}` }"
        class="h-64"
        @loaded="onLoaded"
    />
</template>
