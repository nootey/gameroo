<script setup lang="ts">
import { useCountUp } from "../../../pkg/utils/use_count_up.ts";

const props = defineProps<{ label: string; detail: string; score: number | null; fill: string }>();

const shown = useCountUp(() => props.score ?? 0);
</script>

<template>
    <div class="grid grid-cols-[1fr_auto] items-baseline gap-x-3 gap-y-1.5">
        <span class="text-sm font-medium text-fg">
            {{ label }}
            <span class="font-normal text-fg-muted">{{ detail }}</span>
        </span>
        <span class="text-lg font-semibold text-fg tabular-nums">{{ score === null ? "–" : shown.toFixed(1) }}</span>
        <ProgressBar
            :value="shown * 10"
            :show-value="false"
            :aria-label="`${label}: ${score === null ? 'no score' : score.toFixed(1)} out of 10`"
            class="col-span-full h-2 rounded-full bg-inset"
            :pt="{ value: { class: ['rounded-full transition-none', fill] } }"
        />
    </div>
</template>
