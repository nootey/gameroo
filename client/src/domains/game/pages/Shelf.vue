<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useGameStore } from "../../../pkg/stores/game_store.ts";
import { useToastStore } from "../../../pkg/stores/toast_store.ts";
import { COVER_SPRITES } from "../../../pkg/utils/pixel_art.ts";
import EmptyShelf from "../components/EmptyShelf.vue";
import PixelSprite from "../../../pkg/components/PixelSprite.vue";
import type { GameType, Platform, Playthrough, PlaythroughStatus } from "../models.ts";
import type { SpriteName } from "../../../pkg/utils/pixel_art.ts";

interface Option<T> {
    label: string;
    value: T;
}

interface StatusView {
    label: string;
    icon: string;
    severity: string;
}

interface Filters {
    search: string;
    year: string | null;
    platform: Platform | null;
    type: GameType | null;
    status: PlaythroughStatus | null;
    score: number | null;
}

const STATUS_VIEWS: Record<PlaythroughStatus, StatusView> = {
    completed: { label: "Completed", icon: "pi pi-check", severity: "success" },
    replayed: { label: "Replayed", icon: "pi pi-replay", severity: "info" },
    paused: { label: "Paused", icon: "pi pi-pause", severity: "warn" },
    dropped: { label: "Dropped", icon: "pi pi-times", severity: "danger" },
};
const PLATFORM_LABELS: Record<Platform, string> = { pc: "PC", ps: "PlayStation" };

const STATUS_OPTIONS = toOptions<PlaythroughStatus>(
    Object.entries(STATUS_VIEWS).map(([value, view]) => [value as PlaythroughStatus, view.label]),
);
const PLATFORM_OPTIONS = toOptions<Platform>(Object.entries(PLATFORM_LABELS) as [Platform, string][]);
const TYPE_OPTIONS = toOptions<GameType>([
    ["game", "Games"],
    ["dlc", "DLCs"],
]);
const SCORE_OPTIONS = [10, 9, 8, 7, 6, 5, 4, 3, 2, 1];
const DATE = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeZone: "UTC" });

const gameStore = useGameStore();
const toastStore = useToastStore();

const playthroughs = ref<Playthrough[]>([]);
const loading = ref<boolean>(true);
const first = ref<number>(0);
const filters = ref<Filters>(noFilters());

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
            (score === null || item.score === score),
    );
});

const countLabel = computed<string>(() => {
    if (!hasFilters.value) return `${playthroughs.value.length} playthroughs`;
    return `${shown.value.length} of ${playthroughs.value.length} playthroughs`;
});

function noFilters(): Filters {
    return { search: "", year: null, platform: null, type: null, status: null, score: null };
}

function toOptions<T>(entries: [T, string][]): Option<T>[] {
    return entries.map(([value, label]) => ({ value, label }));
}

function yearOf(item: Playthrough): string {
    return item.ended_on.slice(0, 4);
}

function typeOf(item: Playthrough): GameType {
    return item.parent_name === null ? "game" : "dlc";
}

function dateOf(item: Playthrough): string {
    return DATE.format(new Date(item.ended_on));
}

function spriteOf(item: Playthrough): SpriteName {
    return COVER_SPRITES[item.game_id % COVER_SPRITES.length];
}

function detailOf(item: Playthrough): string {
    return [item.parent_name && `DLC of ${item.parent_name}`, item.label].filter(Boolean).join(" · ");
}

async function getData(): Promise<void> {
    try {
        playthroughs.value = await gameStore.listPlaythroughs();
    } catch (error) {
        toastStore.errorResponseToast(error);
    } finally {
        loading.value = false;
    }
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
        <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
            <h1 class="font-pixel text-4xl text-fg">Your shelf</h1>
            <span v-if="playthroughs.length > 0" class="text-sm text-fg-muted" aria-live="polite">
                {{ countLabel }}
            </span>
        </div>

        <Skeleton v-if="loading" height="32rem" border-radius="16px" />

        <EmptyShelf v-else-if="playthroughs.length === 0" />

        <template v-else>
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
                                <span
                                    class="grid h-12 w-9 shrink-0 place-items-center rounded-md border border-edge bg-inset text-fg-subtle"
                                >
                                    <PixelSprite :name="spriteOf(data)" class="size-5" />
                                </span>
                                <div class="flex min-w-0 flex-col">
                                    <span class="truncate font-medium text-fg" :title="data.name">{{ data.name }}</span>
                                    <span v-if="detailOf(data)" class="truncate text-xs text-fg-muted">
                                        {{ detailOf(data) }}
                                    </span>
                                    <span class="truncate text-xs text-fg-muted md:hidden">
                                        {{ STATUS_VIEWS[(data as Playthrough).status].label }} · {{ dateOf(data) }}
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
                            <span class="text-sm text-fg-muted tabular-nums">{{ dateOf(data) }}</span>
                        </template>
                    </Column>

                    <Column field="score" header="Score" sortable header-class="w-24 sm:w-28">
                        <template #body="{ data }">
                            <span class="text-lg font-semibold text-fg tabular-nums">{{ data.score ?? "–" }}</span>
                        </template>
                    </Column>
                </DataTable>
            </div>
        </template>
    </div>
</template>
