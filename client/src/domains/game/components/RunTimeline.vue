<script setup lang="ts">
import { computed } from "vue";
import { formatDay, formatGap, formatScore, PLATFORM_LABELS, STATUS_VIEWS } from "../../../pkg/utils/game_view.ts";
import type { Run } from "../models.ts";

interface ChangeView {
    text: string;
    icon: string;
    severity: string;
}

const props = defineProps<{ runs: Run[] }>();
const emit = defineEmits<{ edit: [run: Run] }>();

const newestFirst = computed<Run[]>(() => [...props.runs].reverse());

const summary = computed<string | null>(() => {
    const scores = props.runs.flatMap((run) => run.score ?? []);
    if (scores.length < 2) return null;

    const first = scores[0];
    const last = scores[scores.length - 1];
    if (first === last) return `Your score is still ${formatScore(last)}, the same as the first time.`;
    return `Your score went ${last > first ? "up" : "down"} from ${formatScore(first)} to ${formatScore(last)}.`;
});

function changeView(change: number): ChangeView {
    if (change > 0) return { text: `+${formatScore(change)}`, icon: "pi pi-arrow-up", severity: "success" };
    if (change < 0) return { text: formatScore(change), icon: "pi pi-arrow-down", severity: "danger" };
    return { text: "Same score", icon: "pi pi-equals", severity: "secondary" };
}

function detailOf(run: Run): string {
    const gap = run.days_since_last === null ? null : `${formatGap(run.days_since_last)} after the last run`;
    return [run.is_demo && "Demo", PLATFORM_LABELS[run.platform], run.label, gap].filter(Boolean).join(" · ");
}
</script>

<template>
    <div class="flex flex-col gap-3">
        <p v-if="summary" class="text-sm text-fg">{{ summary }}</p>
        <ol class="flex flex-col">
            <li v-for="run in newestFirst" :key="run.id" class="group flex gap-3">
                <div class="flex flex-col items-center">
                    <span class="grid size-7 shrink-0 place-items-center rounded-full bg-accent-soft text-accent">
                        <i class="text-xs" :class="STATUS_VIEWS[run.status].icon" />
                    </span>
                    <span class="w-px flex-1 bg-edge group-last:hidden" />
                </div>
                <div class="flex min-w-0 flex-1 items-start justify-between gap-3 pb-5 group-last:pb-0">
                    <div class="flex min-w-0 flex-col">
                        <span class="text-sm font-medium text-fg">
                            {{ STATUS_VIEWS[run.status].label }}, {{ formatDay(run.ended_on) }}
                        </span>
                        <span class="text-xs text-fg-muted">{{ detailOf(run) }}</span>
                    </div>
                    <div class="flex shrink-0 items-center gap-2">
                        <Tag
                            v-if="run.score_change !== null"
                            :value="changeView(run.score_change).text"
                            :icon="changeView(run.score_change).icon"
                            :severity="changeView(run.score_change).severity"
                        />
                        <span class="w-9 text-right text-lg leading-7 font-semibold text-fg tabular-nums">
                            {{ formatScore(run.score) }}
                        </span>
                        <Button
                            icon="pi pi-pencil"
                            text
                            rounded
                            size="small"
                            severity="secondary"
                            class="size-7"
                            :aria-label="`Edit the run of ${formatDay(run.ended_on)}`"
                            @click="emit('edit', run)"
                        />
                    </div>
                </div>
            </li>
        </ol>
    </div>
</template>
