<script setup lang="ts">
const emit = defineEmits<{ retry: [] }>();
</script>

<template>
    <Message severity="error" icon="pi pi-exclamation-triangle">
        <div class="flex flex-wrap items-center gap-3">
            <span>Your games did not load.</span>
            <Button label="Try again" icon="pi pi-refresh" size="small" severity="danger" @click="emit('retry')" />
        </div>
    </Message>
</template>
