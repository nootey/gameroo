<script setup lang="ts">
import type { YearStats } from "../models.ts";

defineProps<{ years: YearStats[] }>();

const PERCENT = new Intl.NumberFormat(undefined, { style: "percent", maximumFractionDigits: 1 });
</script>

<template>
    <DataTable
        :value="years"
        data-key="year"
        sort-field="year"
        :sort-order="-1"
        size="small"
        table-class="tabular-nums whitespace-nowrap"
    >
        <Column field="year" header="Year" sortable />
        <Column field="played" header="Played" sortable />
        <Column field="games" header="Games" sortable />
        <Column field="dlcs" header="DLCs" sortable />
        <Column field="demos" header="Demos" sortable />
        <Column field="replays" header="Replays" sortable />
        <Column field="average_score" header="Average" sortable>
            <template #body="{ data }">{{ (data as YearStats).average_score?.toFixed(2) ?? "–" }}</template>
        </Column>
        <Column field="completion_rate" header="Completion" sortable>
            <template #body="{ data }">{{ PERCENT.format((data as YearStats).completion_rate) }}</template>
        </Column>
        <Column field="bail_rate" header="Bail rate" sortable>
            <template #body="{ data }">{{ PERCENT.format((data as YearStats).bail_rate) }}</template>
        </Column>
    </DataTable>
</template>
