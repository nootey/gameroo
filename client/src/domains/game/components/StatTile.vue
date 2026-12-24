<script setup lang="ts">
import { computed } from "vue";
import { useCountUp } from "../../../pkg/utils/use_count_up.ts";
import PixelSprite from "../../../pkg/components/PixelSprite.vue";
import type { SpriteName } from "../../../pkg/utils/pixel_art.ts";

const props = defineProps<{
    label: string;
    value: number | null;
    detail: string;
    sprite: SpriteName;
    format: Intl.NumberFormat;
}>();

const shown = useCountUp(() => props.value ?? 0);
const text = computed<string>(() => (props.value === null ? "–" : props.format.format(shown.value)));
</script>

<template>
    <div class="flex flex-col gap-1 rounded-2xl border border-edge bg-panel p-4 sm:p-5">
        <div class="flex items-center justify-between gap-2">
            <span class="text-sm text-fg-muted">{{ label }}</span>
            <PixelSprite :name="sprite" class="size-5 text-accent" />
        </div>
        <span class="text-3xl font-semibold tracking-tight text-fg sm:text-4xl">{{ text }}</span>
        <span class="text-xs text-fg-muted">{{ detail }}</span>
    </div>
</template>
