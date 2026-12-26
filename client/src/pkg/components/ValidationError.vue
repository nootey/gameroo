<script setup lang="ts">
import { computed, type Ref, unref } from "vue";

const props = defineProps<{
    message?: string | Ref<string>;
    isRequired?: boolean;
}>();

const isDisplayed = computed(() => Boolean(unref(props.message)));

const displayMessage = computed(() => {
    const msg = unref(props.message);
    return msg?.replace("Value", ": field") ?? "";
});
</script>

<template>
    <div class="flex flex-row gap-1" :class="{ 'text-[#dd0025]': isDisplayed }">
        <div class="flex">
            <slot />
        </div>
        <small v-show="!isDisplayed && props.isRequired" class="text-[0.8rem] text-[#dd0025] italic">*</small>
        <Transition
            enter-active-class="transition-[opacity,translate] duration-400 ease-[ease]"
            enter-from-class="translate-x-5 opacity-0"
            leave-active-class="transition-[opacity,translate] duration-400 ease-[ease]"
            leave-to-class="translate-x-5 opacity-0"
        >
            <span v-if="isDisplayed" class="text-xs">
                {{ displayMessage }}
            </span>
        </Transition>
    </div>
</template>
