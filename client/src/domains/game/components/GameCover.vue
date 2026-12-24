<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { COVER_SPRITES } from "../../../pkg/utils/pixel_art.ts";
import PixelSprite from "../../../pkg/components/PixelSprite.vue";
import type { SpriteName } from "../../../pkg/utils/pixel_art.ts";

const props = defineProps<{ url: string | null; gameId: number }>();

const failed = ref<boolean>(false);
const sprite = computed<SpriteName>(() => COVER_SPRITES[props.gameId % COVER_SPRITES.length]);

watch(
    () => props.url,
    () => {
        failed.value = false;
    },
);
</script>

<template>
    <span
        class="grid shrink-0 place-items-center overflow-hidden border border-edge bg-inset text-fg-subtle"
        aria-hidden="true"
    >
        <img
            v-if="url && !failed"
            :src="url"
            alt=""
            loading="lazy"
            class="size-full object-cover"
            @error="failed = true"
        />
        <PixelSprite v-else :name="sprite" class="w-1/2" />
    </span>
</template>
