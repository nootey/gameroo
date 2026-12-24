<script setup lang="ts">
import PixelSprite from "./PixelSprite.vue";
import type { SpriteName } from "../utils/pixel_art.ts";

interface Cover {
    sprite: SpriteName;
    lit: boolean;
}

const COLUMNS = 9;
const ROWS = 8;
const COVER_SPRITES: SpriteName[] = ["heart", "dpad", "potion", "skull", "key", "trophy", "bolt", "joystick"];

const columns: Cover[][] = Array.from({ length: COLUMNS }, (_, column) =>
    Array.from({ length: ROWS }, (_, row) => ({
        sprite: COVER_SPRITES[(column * 2 + row * 3) % COVER_SPRITES.length],
        lit: (column * 3 + row * 5) % 11 === 0,
    })),
);
</script>

<template>
    <div class="overflow-hidden bg-inset" aria-hidden="true">
        <div
            class="absolute top-1/2 left-1/2 flex -translate-x-1/2 -translate-y-1/2 -rotate-12 scale-70 gap-4 lg:scale-100"
        >
            <div
                v-for="(covers, column) in columns"
                :key="column"
                class="flex animate-drift flex-col gap-4 even:[animation-direction:alternate-reverse] motion-reduce:animate-none"
            >
                <div
                    v-for="(cover, row) in covers"
                    :key="row"
                    class="grid h-48 w-36 place-items-center rounded-xl border"
                    :class="
                        cover.lit
                            ? 'border-primary bg-primary text-primary-contrast'
                            : 'border-edge bg-panel text-fg-subtle/40'
                    "
                >
                    <PixelSprite :name="cover.sprite" class="size-14" />
                </div>
            </div>
        </div>
    </div>
</template>
