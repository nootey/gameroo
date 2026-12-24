<script setup lang="ts">
import PixelSprite from "../../pkg/components/PixelSprite.vue";

const EMPTY_SLOTS = 12;
</script>

<template>
    <div class="flex flex-col gap-8">
        <h1 class="font-pixel text-4xl text-fg">Your shelf</h1>

        <div class="relative">
            <div
                class="grid grid-cols-3 gap-3 mask-b-from-20% sm:grid-cols-4 sm:gap-4 xl:grid-cols-6"
                aria-hidden="true"
            >
                <div
                    v-for="slot in EMPTY_SLOTS"
                    :key="slot"
                    class="aspect-3/4 rounded-xl border-2 border-dashed border-edge"
                />
            </div>

            <div class="absolute inset-0 grid place-items-center">
                <div class="flex flex-col items-center gap-3 rounded-xl bg-page px-8 py-6 text-center">
                    <PixelSprite name="joystick" class="size-16 text-accent" />
                    <p class="font-pixel text-2xl text-fg">No games yet</p>
                    <p class="text-fg-muted">Your games and stats will show here.</p>
                </div>
            </div>
        </div>
    </div>
</template>
