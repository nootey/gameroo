<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useConfirm } from "primevue/useconfirm";
import { useGameStore } from "../../../pkg/stores/game_store.ts";
import { useToastStore } from "../../../pkg/stores/toast_store.ts";
import { countLabel, formatDay } from "../../../pkg/utils/game_view.ts";
import GameCover from "./GameCover.vue";
import GameForm from "./GameForm.vue";
import PlaythroughForm from "./PlaythroughForm.vue";
import RunTimeline from "./RunTimeline.vue";
import ScoreBar from "./ScoreBar.vue";
import type { ApiMessage } from "../../../pkg/api/api_models.ts";
import type { GameDetails, Rating, Run } from "../models.ts";

const gameId = defineModel<number | null>("gameId", { required: true });
const emit = defineEmits<{ changed: [] }>();

const gameStore = useGameStore();
const toastStore = useToastStore();
const confirm = useConfirm();

const game = ref<GameDetails | null>(null);

// The forms open on top of the card. A null game or run adds a new one.
const gameFormOpen = ref<boolean>(false);
const editedGame = ref<GameDetails | null>(null);
const formParentId = ref<number | null>(null);
const runFormOpen = ref<boolean>(false);
const editedRun = ref<Run | null>(null);
const confirming = ref<boolean>(false);

const visible = computed<boolean>({
    get: () => gameId.value !== null,
    set: (open) => {
        if (!open) gameId.value = null;
    },
});
// Escape goes to all open dialogs, so only the top one may listen.
const isOnTop = computed<boolean>(() => !gameFormOpen.value && !runFormOpen.value && !confirming.value);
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

function openGameForm(edited: GameDetails | null, parentId: number | null): void {
    editedGame.value = edited;
    formParentId.value = parentId;
    gameFormOpen.value = true;
}

function openRunForm(run: Run | null): void {
    editedRun.value = run;
    runFormOpen.value = true;
}

function closeOverlays(): void {
    gameFormOpen.value = false;
    runFormOpen.value = false;
    if (confirming.value) confirm.close();
    confirming.value = false;
}

async function refresh(): Promise<void> {
    closeOverlays();
    emit("changed");
    await getData(gameId.value);
}

function askToDelete(header: string, message: string, onAccept: () => Promise<void>): void {
    const close = (): void => {
        confirming.value = false;
    };
    confirming.value = true;
    confirm.require({
        header,
        message,
        rejectProps: { label: "Cancel" },
        acceptProps: { label: "Delete", severity: "danger" },
        accept: () => {
            close();
            void onAccept();
        },
        reject: close,
        onHide: close,
    });
}

async function send(request: Promise<ApiMessage>): Promise<boolean> {
    try {
        toastStore.successResponseToast(await request);
        return true;
    } catch (error) {
        toastStore.errorResponseToast(error);
        return false;
    }
}

function deleteGame(deleted: GameDetails): void {
    const runs = deleted.runs.length > 0 ? ` and its ${countLabel(deleted.runs.length, "run")}` : "";
    askToDelete("Delete game", `Do you want to delete ${deleted.name}${runs}?`, async () => {
        if (!(await send(gameStore.deleteGame(deleted.id)))) return;
        emit("changed");
        if (gameId.value === deleted.id) gameId.value = null;
        else await getData(gameId.value);
    });
}

function deleteRun(run: Run): void {
    askToDelete("Delete run", `Do you want to delete the run of ${formatDay(run.ended_on)}?`, async () => {
        if (await send(gameStore.deletePlaythrough(run.id))) await refresh();
    });
}

watch(
    gameId,
    (id) => {
        closeOverlays();
        void getData(id);
    },
    { immediate: true },
);
</script>

<template>
    <Dialog
        v-model:visible="visible"
        modal
        dismissable-mask
        :close-on-escape="isOnTop"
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
                <div class="flex flex-wrap items-center justify-between gap-2">
                    <h3 class="font-semibold text-fg">
                        {{ game.runs.length > 0 ? `Your ${countLabel(game.runs.length, "run")}` : "No runs yet" }}
                    </h3>
                    <Button label="Log a run" icon="pi pi-plus" size="small" @click="openRunForm(null)" />
                </div>
                <RunTimeline :runs="game.runs" @edit="openRunForm" />
            </section>

            <section v-if="!game.parent" class="flex flex-col gap-3 border-t border-edge pt-5">
                <div class="flex flex-wrap items-center justify-between gap-2">
                    <h3 class="font-semibold text-fg">{{ game.dlcs.length > 0 ? "DLCs" : "No DLCs yet" }}</h3>
                    <Button
                        label="Add a DLC"
                        icon="pi pi-plus"
                        size="small"
                        severity="secondary"
                        variant="outlined"
                        @click="openGameForm(null, game.id)"
                    />
                </div>
                <div v-if="game.dlcs.length > 0" class="flex flex-wrap gap-2">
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

            <div class="flex justify-end gap-2 border-t border-edge pt-5">
                <Button
                    label="Delete"
                    icon="pi pi-trash"
                    size="small"
                    severity="danger"
                    variant="outlined"
                    @click="deleteGame(game)"
                />
                <Button
                    label="Edit"
                    icon="pi pi-pencil"
                    size="small"
                    severity="secondary"
                    variant="outlined"
                    @click="openGameForm(game, game.parent?.id ?? null)"
                />
            </div>
        </div>
    </Dialog>

    <Dialog
        v-model:visible="gameFormOpen"
        modal
        :draggable="false"
        :header="editedGame ? 'Edit game' : 'Add a DLC'"
        class="mx-4 w-full max-w-md"
    >
        <GameForm :game="editedGame" :parent-id="formParentId" @saved="refresh" />
    </Dialog>

    <Dialog
        v-model:visible="runFormOpen"
        modal
        :close-on-escape="!confirming"
        :draggable="false"
        :header="editedRun ? 'Edit run' : 'Log a run'"
        class="mx-4 w-full max-w-md"
    >
        <PlaythroughForm v-if="game" :game="game" :run="editedRun" @saved="refresh" @delete="deleteRun" />
    </Dialog>
</template>
