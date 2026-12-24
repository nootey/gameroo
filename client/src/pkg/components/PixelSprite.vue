<script setup lang="ts">
import { computed } from "vue";
import { SPRITES } from "../utils/pixel_art.ts";
import type { SpriteName } from "../utils/pixel_art.ts";

const props = defineProps<{ name: SpriteName }>();

const viewBox = computed<string>(() => `0 0 ${SPRITES[props.name][0].length} ${SPRITES[props.name].length}`);

const path = computed<string>(() =>
    SPRITES[props.name]
        .flatMap((row, y) => [...row].map((pixel, x) => (pixel === "#" ? `M${x} ${y}h1v1h-1z` : "")))
        .join(""),
);
</script>

<template>
    <svg :viewBox="viewBox" fill="currentColor" shape-rendering="crispEdges" aria-hidden="true">
        <path :d="path" />
    </svg>
</template>
