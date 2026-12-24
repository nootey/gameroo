<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useGameStore } from "../../../pkg/stores/game_store.ts";
import { useToastStore } from "../../../pkg/stores/toast_store.ts";
import { countLabel, formatDay } from "../../../pkg/utils/game_view.ts";
import GameCover from "./GameCover.vue";
import RunTimeline from "./RunTimeline.vue";
import ScoreBar from "./ScoreBar.vue";
import type { GameDetails, Rating } from "../models.ts";

const gameId = defineModel<number | null>("gameId", { required: true });

const gameStore = useGameStore();
const toastStore = useToastStore();

const game = ref<GameDetails | null>(null);

const visible = computed<boolean>({
    get: () => gameId.value !== null,
    set: (open) => {
        if (!open) gameId.value = null;
    },
});
const loading = computed<boolean>(() => game.value?.id !== gameId.value);
const hasRatings = computed<boolean>(() => Boolean(game.value?.critics || game.value?.players));

const verdict = computed<string | null>(() => {
    if (!game.value) return null;
    const parts = [compare(game.value.critics, "critics"), compare(game.value.players, "players")].filter(Boolean);
    return parts.length > 0 ? `You scored it ${parts.join(" and ")}.` : null;
});

function compare(rating: Rating | null, group: string): string | null {
    const score = game.value?.score ?? null;
    if (rating === null || score === null) return null;

    const difference = Math.round((score - rating.score) * 10) / 10;
    if (difference === 0) return `the same as the ${group}`;
    return `${Math.abs(difference).toFixed(1)} ${difference > 0 ? "higher" : "lower"} than the ${group}`;
}

function ratingDetail(rating: Rating | null, unit: string): string {
    return rating ? countLabel(rating.count, unit) : "No ratings yet";
}

async function getData(id: number | null): Promise<void> {
    if (id === null) return;
    try {
        const details = await gameStore.getGame(id);
        if (id === gameId.value) game.value = details;
    } catch (error) {
        toastStore.errorResponseToast(error);
        if (id === gameId.value) gameId.value = null;
    }
}

watch(gameId, getData, { immediate: true });
</script>

<template>
    <Dialog
        v-model:visible="visible"
        modal
        dismissable-mask
        :draggable="false"
        :header="loading ? 'Loading' : game?.name"
        class="mx-4 w-full max-w-2xl"
    >
        <div v-if="loading || !game" class="flex flex-col gap-5">
            <div class="flex gap-5">
                <Skeleton width="9rem" height="12rem" border-radius="12px" class="shrink-0" />
                <Skeleton height="12rem" border-radius="12px" />
            </div>
            <Skeleton height="8rem" border-radius="12px" />
        </div>

        <div v-else :key="game.id" class="flex animate-rise flex-col gap-6 motion-reduce:animate-none">
            <div class="flex flex-col gap-5 sm:flex-row">
                <GameCover
                    :url="game.cover_url"
                    :game-id="game.id"
                    class="aspect-3/4 w-32 self-center rounded-xl sm:w-40 sm:self-start"
                />
                <div class="flex min-w-0 flex-1 flex-col gap-4">
                    <Button
                        v-if="game.parent"
                        link
                        icon="pi pi-arrow-left"
                        :label="`DLC of ${game.parent.name}`"
                        class="self-start p-0 text-sm"
                        @click="gameId = game.parent.id"
                    />
                    <ScoreBar label="You" detail="" :score="game.score" fill="bg-chart-games" />
                    <template v-if="hasRatings">
                        <ScoreBar
                            label="Critics"
                            :detail="ratingDetail(game.critics, 'review')"
                            :score="game.critics?.score ?? null"
                            fill="bg-chart-dlcs"
                        />
                        <ScoreBar
                            label="Players"
                            :detail="ratingDetail(game.players, 'rating')"
                            :score="game.players?.score ?? null"
                            fill="bg-chart-replays"
                        />
                    </template>
                    <p v-else class="text-sm text-fg-muted">There are no critic or player ratings for this game yet.</p>
                    <p v-if="verdict" class="text-sm text-fg">{{ verdict }}</p>
                </div>
            </div>

            <section class="flex flex-col gap-3 border-t border-edge pt-5">
                <h3 class="font-semibold text-fg">Your {{ countLabel(game.runs.length, "run") }}</h3>
                <RunTimeline :runs="game.runs" />
            </section>

            <section v-if="game.dlcs.length > 0" class="flex flex-col gap-3 border-t border-edge pt-5">
                <h3 class="font-semibold text-fg">DLCs you played</h3>
                <div class="flex flex-wrap gap-2">
                    <Button
                        v-for="dlc in game.dlcs"
                        :key="dlc.id"
                        :label="dlc.name"
                        size="small"
                        severity="secondary"
                        variant="outlined"
                        class="text-left"
                        @click="gameId = dlc.id"
                    />
                </div>
            </section>

            <section v-if="game.summary" class="flex flex-col gap-2 border-t border-edge pt-5">
                <h3 class="font-semibold text-fg">About</h3>
                <p class="text-sm leading-relaxed text-fg-muted">{{ game.summary }}</p>
            </section>

            <div v-if="game.url || game.released_on" class="flex flex-wrap justify-between gap-2 text-xs text-fg-muted">
                <span v-if="game.released_on">Released {{ formatDay(game.released_on) }}</span>
                <a v-if="game.url" :href="game.url" target="_blank" rel="noopener noreferrer" class="text-accent">
                    Data from IGDB
                </a>
            </div>
        </div>
    </Dialog>
</template>
