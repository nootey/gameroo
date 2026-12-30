<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRegle } from "@regle/core";
import { maxLength, required } from "@regle/rules";
import { useGameStore } from "../../../pkg/stores/game_store.ts";
import { useToastStore } from "../../../pkg/stores/toast_store.ts";
import ValidationError from "../../../pkg/components/ValidationError.vue";
import type { Game, GameDetails, GameRequest } from "../models.ts";

const props = defineProps<{ game: GameDetails | null; parentId: number | null }>();
const emit = defineEmits<{ saved: [id: number] }>();

const gameStore = useGameStore();
const toastStore = useToastStore();

const games = ref<Game[]>([]);
const loading = ref<boolean>(false);
const form = ref<GameRequest>({
    name: props.game?.name ?? "",
    parent_id: props.parentId,
});

const baseGames = computed<Game[]>(() =>
    games.value.filter((game) => game.parent_id === null && game.id !== props.game?.id),
);
const hasDLCs = computed<boolean>(() => Boolean(props.game?.dlcs.length));
const hasDemos = computed<boolean>(() => Boolean(props.game?.runs.some((run) => run.is_demo)));

const { r$ } = useRegle(form, {
    name: { required, maxLength: maxLength(255) },
});

async function getGames(): Promise<void> {
    try {
        games.value = await gameStore.listGames();
    } catch (error) {
        toastStore.errorResponseToast(error);
    }
}

async function save(): Promise<void> {
    await r$.$validate();
    if (r$.$invalid || loading.value) return;

    loading.value = true;
    try {
        if (props.game) {
            toastStore.successResponseToast(await gameStore.updateGame(props.game.id, form.value));
            emit("saved", props.game.id);
        } else {
            const response = await gameStore.createGame(form.value);
            toastStore.successResponseToast(response);
            emit("saved", response.id);
        }
    } catch (error) {
        toastStore.errorResponseToast(error);
    } finally {
        loading.value = false;
    }
}

onMounted(getGames);
</script>

<template>
    <form class="flex flex-col gap-4" @submit.prevent="save">
        <div class="flex flex-col gap-1">
            <ValidationError :is-required="true" :message="r$.name.$errors[0]">
                <label for="game-name">Name</label>
            </ValidationError>
            <InputText id="game-name" v-model="form.name" :disabled="loading" autofocus fluid />
        </div>

        <div class="flex flex-col gap-1">
            <label for="game-parent">DLC of</label>
            <Select
                v-model="form.parent_id"
                input-id="game-parent"
                :options="baseGames"
                option-label="name"
                option-value="id"
                filter
                show-clear
                placeholder="Not a DLC"
                :disabled="loading || hasDLCs || hasDemos"
                fluid
            />
            <small v-if="hasDLCs" class="text-fg-muted">This game has DLCs, so it cannot be a DLC.</small>
            <small v-else-if="hasDemos" class="text-fg-muted">This game has demo runs, so it cannot be a DLC.</small>
        </div>

        <Button type="submit" label="Save" :loading="loading" class="self-end" />
    </form>
</template>
