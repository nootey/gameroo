<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useGameStore } from "../../../pkg/stores/game_store.ts";
import { useToastStore } from "../../../pkg/stores/toast_store.ts";
import EmptyShelf from "../components/EmptyShelf.vue";
import LoadError from "../components/LoadError.vue";
import ScoreMixChart from "../components/ScoreMixChart.vue";
import ScoreTrendChart from "../components/ScoreTrendChart.vue";
import StatTile from "../components/StatTile.vue";
import YearsChart from "../components/YearsChart.vue";
import YearsTable from "../components/YearsTable.vue";
import type { Stats, StatsResponse } from "../models.ts";

const COUNT = new Intl.NumberFormat(undefined, { maximumFractionDigits: 0 });
const SCORE = new Intl.NumberFormat(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 });
const PERCENT = new Intl.NumberFormat(undefined, { style: "percent", maximumFractionDigits: 1 });

const gameStore = useGameStore();
const toastStore = useToastStore();

const stats = ref<StatsResponse | null>(null);
const loading = ref<boolean>(true);
const failed = ref<boolean>(false);
const year = ref<number | null>(null);

const yearOptions = computed<number[]>(() => (stats.value?.years ?? []).map((item) => item.year).reverse());
const shown = computed<Stats | null>(
    () => stats.value?.years.find((item) => item.year === year.value) ?? stats.value?.total ?? null,
);
const period = computed<string>(() => (year.value === null ? "All time" : String(year.value)));

async function getData(): Promise<void> {
    try {
        stats.value = await gameStore.getStats();
        failed.value = false;
    } catch (error) {
        failed.value = true;
        toastStore.errorResponseToast(error);
    } finally {
        loading.value = false;
    }
}

async function retry(): Promise<void> {
    loading.value = true;
    await getData();
}

onMounted(getData);
</script>

<template>
    <div class="mx-auto flex w-full max-w-6xl flex-col gap-6">
        <div class="flex flex-wrap items-center justify-between gap-4">
            <h1 class="font-pixel text-4xl text-fg">Dashboard</h1>
            <Select
                v-if="yearOptions.length > 0"
                v-model="year"
                :options="yearOptions"
                show-clear
                placeholder="All time"
                aria-label="Year"
                class="w-36"
            />
        </div>

        <div v-if="loading" class="grid grid-cols-2 gap-4 lg:grid-cols-4">
            <Skeleton v-for="tile in 4" :key="tile" height="7.5rem" border-radius="16px" />
            <Skeleton height="22rem" border-radius="16px" class="col-span-full" />
        </div>

        <LoadError v-else-if="failed" @retry="retry" />

        <EmptyShelf v-else-if="!stats || !shown || stats.years.length === 0" />

        <template v-else>
            <div class="grid animate-rise grid-cols-2 gap-3 motion-reduce:animate-none sm:gap-4 lg:grid-cols-4">
                <StatTile
                    label="Played"
                    :value="shown.played"
                    :detail="`${shown.games} games, ${shown.dlcs} DLCs, ${shown.demos} demos, ${shown.replays} replays`"
                    sprite="joystick"
                    :format="COUNT"
                />
                <StatTile
                    label="Average score"
                    :value="shown.average_score"
                    detail="Out of 10"
                    sprite="heart"
                    :format="SCORE"
                />
                <StatTile
                    label="Completion"
                    :value="shown.completion_rate"
                    :detail="`${shown.played} of ${shown.played + shown.unfinished} finished`"
                    sprite="trophy"
                    :format="PERCENT"
                />
                <StatTile
                    label="Bail rate"
                    :value="shown.bail_rate"
                    :detail="`${shown.unfinished} paused or dropped`"
                    sprite="skull"
                    :format="PERCENT"
                />
            </div>

            <Panel header="Played per year" class="animate-rise [animation-delay:80ms] motion-reduce:animate-none">
                <YearsChart v-model:year="year" :years="stats.years" />
            </Panel>

            <div class="grid gap-6 lg:grid-cols-2">
                <Panel
                    header="Average score per year"
                    class="animate-rise [animation-delay:160ms] motion-reduce:animate-none"
                >
                    <ScoreTrendChart :years="stats.years" :year="year" />
                </Panel>
                <Panel
                    :header="`Score mix · ${period}`"
                    class="animate-rise [animation-delay:240ms] motion-reduce:animate-none"
                >
                    <ScoreMixChart :scores="shown.scores" />
                </Panel>
            </div>

            <Panel header="Year by year" class="animate-rise [animation-delay:320ms] motion-reduce:animate-none">
                <YearsTable :years="stats.years" />
            </Panel>
        </template>
    </div>
</template>
