<script setup lang="ts">
import BrandMark from "./BrandMark.vue";
import CoverWall from "./CoverWall.vue";
</script>

<template>
    <div class="flex min-h-screen w-full flex-col bg-page lg:flex-row">
        <CoverWall class="relative min-h-36 flex-1 lg:order-last" />

        <div
            class="relative z-10 -mt-6 flex flex-col justify-center rounded-t-3xl border-t border-edge bg-page px-4 py-8 sm:px-10 lg:w-lg lg:mt-0 lg:-mr-6 lg:rounded-t-none lg:rounded-r-3xl lg:border-t-0 lg:border-r"
        >
            <div class="mx-auto w-full max-w-md">
                <div class="mb-8 flex flex-col gap-3 px-3 sm:px-0">
                    <BrandMark />
                    <p class="text-fg-muted">Every game you ever finished. And the ones you didn't.</p>
                </div>

                <slot />
            </div>
        </div>
    </div>
</template>
