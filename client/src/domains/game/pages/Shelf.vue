<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useGameStore } from "../../../pkg/stores/game_store.ts";
import { useToastStore } from "../../../pkg/stores/toast_store.ts";
import {
    countLabel,
    formatDay,
    formatScore,
    PLATFORM_LABELS,
    PLATFORM_OPTIONS,
    SCORE_OPTIONS,
    STATUS_OPTIONS,
    STATUS_VIEWS,
    toOptions,
} from "../../../pkg/utils/game_view.ts";
import EmptyShelf from "../components/EmptyShelf.vue";
import GameCard from "../components/GameCard.vue";
import GameCover from "../components/GameCover.vue";
import GameForm from "../components/GameForm.vue";
import LoadError from "../components/LoadError.vue";
import PixelSprite from "../../../pkg/components/PixelSprite.vue";
import type { Game, GameType, Platform, Playthrough, PlaythroughStatus } from "../models.ts";

interface Filters {
    search: string;
    year: string | null;
    platform: Platform | null;
    type: GameType | null;
    status: PlaythroughStatus | null;
    score: number | null;
}

const TYPE_OPTIONS = toOptions<GameType>([
    ["game", "Games"],
    ["dlc", "DLCs"],
    ["demo", "Demos"],
]);

const route = useRoute();
const router = useRouter();
const gameStore = useGameStore();
const toastStore = useToastStore();

const playthroughs = ref<Playthrough[]>([]);
const games = ref<Game[]>([]);
const addOpen = ref<boolean>(false);
const loading = ref<boolean>(true);
const failed = ref<boolean>(false);
const first = ref<number>(0);
const filters = ref<Filters>(noFilters());

// The open card is in the address, so the back button closes it.
const openGame = computed<number | null>({
    get: () => Number(route.query.game) || null,
    set: (id) => {
        router.push({ query: id === null ? {} : { game: id } });
    },
});

// The table lists runs, so games with no runs need their own place.
const unplayed = computed<Game[]>(() => {
    const played = new Set(playthroughs.value.map((item) => item.game_id));
    return games.value.filter((game) => !played.has(game.id));
});

const yearOptions = computed<string[]>(() => [...new Set(playthroughs.value.map(yearOf))]);
const hasFilters = computed<boolean>(() =>
    Object.values(filters.value).some((value) => value !== null && value !== ""),
);

const shown = computed<Playthrough[]>(() => {
    const { year, platform, type, status, score } = filters.value;
    const search = filters.value.search.trim().toLowerCase();
    return playthroughs.value.filter(
        (item) =>
            item.name.toLowerCase().includes(search) &&
            (year === null || yearOf(item) === year) &&
            (platform === null || item.platform === platform) &&
            (type === null || typeOf(item) === type) &&
            (status === null || item.status === status) &&
            (score === null || (item.score !== null && Math.floor(item.score) === score)),
    );
});

const total = computed<string>(() => {
    if (!hasFilters.value) return countLabel(playthroughs.value.length, "playthrough");
    return `${shown.value.length} of ${countLabel(playthroughs.value.length, "playthrough")}`;
});

function noFilters(): Filters {
    return { search: "", year: null, platform: null, type: null, status: null, score: null };
}

function yearOf(item: Playthrough): string {
    return item.ended_on.slice(0, 4);
}

function typeOf(item: Playthrough): GameType {
    if (item.is_demo) return "demo";
    return item.parent_name === null ? "game" : "dlc";
}

function detailOf(item: Playthrough): string {
    return [item.is_demo && "Demo", item.parent_name && `DLC of ${item.parent_name}`, item.label]
        .filter(Boolean)
        .join(" · ");
}

async function getData(): Promise<void> {
    try {
        [playthroughs.value, games.value] = await Promise.all([gameStore.listPlaythroughs(), gameStore.listGames()]);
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

async function onAdded(id: number): Promise<void> {
    addOpen.value = false;
    openGame.value = id;
    await getData();
}

watch(
    filters,
    () => {
        first.value = 0;
    },
    { deep: true },
);

onMounted(getData);
</script>

<template>
    <div class="mx-auto flex w-full max-w-6xl flex-col gap-6">
        <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
            <div class="flex flex-wrap items-baseline gap-x-4 gap-y-1">
                <h1 class="font-pixel text-4xl text-fg">Your shelf</h1>
                <span v-if="playthroughs.length > 0" class="text-sm text-fg-muted" aria-live="polite">
                    {{ total }}
                </span>
            </div>
            <Button label="Add a game" icon="pi pi-plus" @click="addOpen = true" />
        </div>

        <Skeleton v-if="loading" height="32rem" border-radius="16px" />

        <LoadError v-else-if="failed && games.length === 0" @retry="retry" />

        <EmptyShelf v-else-if="games.length === 0" />

        <section v-if="unplayed.length > 0" class="flex flex-col gap-3">
            <h2 class="font-semibold text-fg">No runs yet</h2>
            <div class="flex flex-wrap gap-2">
                <Button
                    v-for="game in unplayed"
                    :key="game.id"
                    :label="game.name"
                    size="small"
                    severity="secondary"
                    variant="outlined"
                    class="text-left"
                    @click="openGame = game.id"
                />
            </div>
        </section>

        <template v-if="playthroughs.length > 0">
            <div class="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-[2fr_repeat(5,1fr)_auto]">
                <IconField class="col-span-full lg:col-span-1">
                    <InputIcon class="pi pi-search" />
                    <InputText v-model="filters.search" placeholder="Search games" aria-label="Search games" fluid />
                </IconField>
                <Select
                    v-model="filters.year"
                    :options="yearOptions"
                    show-clear
                    placeholder="Year"
                    aria-label="Year"
                    class="min-w-0"
                />
                <Select
                    v-model="filters.platform"
                    :options="PLATFORM_OPTIONS"
                    option-label="label"
                    option-value="value"
                    show-clear
                    placeholder="Platform"
                    aria-label="Platform"
                    class="min-w-0"
                />
                <Select
                    v-model="filters.type"
                    :options="TYPE_OPTIONS"
                    option-label="label"
                    option-value="value"
                    show-clear
                    placeholder="Type"
                    aria-label="Type"
                    class="min-w-0"
                />
                <Select
                    v-model="filters.status"
                    :options="STATUS_OPTIONS"
                    option-label="label"
                    option-value="value"
                    show-clear
                    placeholder="Status"
                    aria-label="Status"
                    class="min-w-0"
                />
                <Select
                    v-model="filters.score"
                    :options="SCORE_OPTIONS"
                    show-clear
                    placeholder="Score"
                    aria-label="Score"
                    class="min-w-0"
                />
                <Button
                    label="Clear"
                    severity="secondary"
                    variant="outlined"
                    :disabled="!hasFilters"
                    @click="filters = noFilters()"
                />
            </div>

            <div
                class="animate-rise overflow-hidden rounded-2xl border border-edge bg-panel motion-reduce:animate-none"
            >
                <DataTable
                    v-model:first="first"
                    :value="shown"
                    data-key="id"
                    paginator
                    :rows="25"
                    :always-show-paginator="false"
                    removable-sort
                    paginator-template="PrevPageLink CurrentPageReport NextPageLink"
                    current-page-report-template="{first}–{last} of {totalRecords}"
                    table-class="table-fixed"
                    row-hover
                    :row-class="() => 'cursor-pointer'"
                    @row-click="openGame = $event.data.game_id"
                >
                    <template #empty>
                        <div class="flex flex-col items-center gap-3 py-10 text-center">
                            <PixelSprite name="skull" class="size-12 text-fg-subtle" />
                            <span class="font-medium text-fg">No playthrough matches these filters</span>
                        </div>
                    </template>

                    <Column field="name" header="Game" sortable>
                        <template #body="{ data }">
                            <div class="flex min-w-0 items-center gap-3">
                                <GameCover :url="data.cover_url" :game-id="data.game_id" class="h-12 w-9 rounded-md" />
                                <div class="flex min-w-0 flex-col">
                                    <button
                                        type="button"
                                        class="cursor-pointer truncate text-left font-medium text-fg hover:text-accent"
                                        :title="data.name"
                                        @click="openGame = data.game_id"
                                    >
                                        {{ data.name }}
                                    </button>
                                    <span v-if="detailOf(data)" class="truncate text-xs text-fg-muted">
                                        {{ detailOf(data) }}
                                    </span>
                                    <span class="truncate text-xs text-fg-muted md:hidden">
                                        {{ STATUS_VIEWS[(data as Playthrough).status].label }} ·
                                        {{ formatDay(data.ended_on) }}
                                    </span>
                                </div>
                            </div>
                        </template>
                    </Column>

                    <Column
                        field="platform"
                        header="Platform"
                        sortable
                        header-class="hidden w-36 lg:table-cell"
                        body-class="hidden lg:table-cell"
                    >
                        <template #body="{ data }">
                            <span class="text-sm text-fg-muted">
                                {{ PLATFORM_LABELS[(data as Playthrough).platform] }}
                            </span>
                        </template>
                    </Column>

                    <Column
                        field="status"
                        header="Status"
                        sortable
                        header-class="hidden w-40 md:table-cell"
                        body-class="hidden md:table-cell"
                    >
                        <template #body="{ data }">
                            <Tag
                                :value="STATUS_VIEWS[(data as Playthrough).status].label"
                                :icon="STATUS_VIEWS[(data as Playthrough).status].icon"
                                :severity="STATUS_VIEWS[(data as Playthrough).status].severity"
                            />
                        </template>
                    </Column>

                    <Column
                        field="ended_on"
                        header="Date"
                        sortable
                        header-class="hidden w-40 md:table-cell"
                        body-class="hidden md:table-cell"
                    >
                        <template #body="{ data }">
                            <span class="text-sm text-fg-muted tabular-nums">{{ formatDay(data.ended_on) }}</span>
                        </template>
                    </Column>

                    <Column field="score" header="Score" sortable header-class="w-24 sm:w-28">
                        <template #body="{ data }">
                            <span class="text-lg font-semibold text-fg tabular-nums">
                                {{ formatScore(data.score) }}
                            </span>
                        </template>
                    </Column>
                </DataTable>
            </div>
        </template>

        <GameCard v-model:game-id="openGame" @changed="getData" />

        <Dialog v-model:visible="addOpen" modal :draggable="false" header="Add a game" class="mx-4 w-full max-w-md">
            <GameForm :game="null" :parent-id="null" @saved="onAdded" />
        </Dialog>
    </div>
</template>
