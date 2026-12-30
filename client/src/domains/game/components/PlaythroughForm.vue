<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRegle } from "@regle/core";
import { maxLength, regex, required, withMessage, withParams } from "@regle/rules";
import { useGameStore } from "../../../pkg/stores/game_store.ts";
import { useToastStore } from "../../../pkg/stores/toast_store.ts";
import {
    DEMO_STATUS_OPTIONS,
    parseDay,
    PLATFORM_OPTIONS,
    STATUS_OPTIONS,
    toDay,
} from "../../../pkg/utils/game_view.ts";
import ValidationError from "../../../pkg/components/ValidationError.vue";
import type { GameDetails, Platform, PlaythroughRequest, PlaythroughStatus, Run } from "../models.ts";

// 1 to 10 with at most one decimal. A number input drops the decimal sign of other languages, so this takes both.
const SCORE_FORMAT = /^\s*(10([.,]0)?|[1-9]([.,]\d)?)\s*$/;

interface RunForm {
    platform: Platform;
    status: PlaythroughStatus;
    ended_on: Date | null;
    score: string;
    label: string;
    is_demo: boolean;
}

const props = defineProps<{ game: GameDetails; run: Run | null }>();
const emit = defineEmits<{ saved: []; delete: [run: Run] }>();

const gameStore = useGameStore();
const toastStore = useToastStore();

const today = new Date();
const loading = ref<boolean>(false);
// The picker sends no update for text that it cannot use, and keeps the old date.
const typedDateValid = ref<boolean>(true);
const calendarOpen = ref<boolean>(false);
const form = ref<RunForm>(props.run ? toForm(props.run) : newForm());

const statusOptions = computed(() => (form.value.is_demo ? DEMO_STATUS_OPTIONS : STATUS_OPTIONS));

const { r$ } = useRegle(form, {
    platform: { required },
    status: { required },
    ended_on: {
        format: withMessage(
            withParams((_value: unknown, valid: boolean) => valid, [typedDateValid]),
            "Today or earlier, like 2024-03-15",
        ),
        required,
    },
    score: { format: withMessage(regex(SCORE_FORMAT), "1 to 10, like 8.5") },
    label: { maxLength: maxLength(100) },
});

function toForm(run: Run): RunForm {
    return {
        platform: run.platform,
        status: run.status,
        ended_on: parseDay(run.ended_on),
        score: run.score?.toFixed(1) ?? "",
        label: run.label ?? "",
        is_demo: run.is_demo,
    };
}

// A game that was finished before is most likely a replay, on the same platform.
function newForm(): RunForm {
    const finished = props.game.runs.some(
        (run) => !run.is_demo && (run.status === "completed" || run.status === "replayed"),
    );
    return {
        platform: props.game.runs.at(-1)?.platform ?? "pc",
        status: finished ? "replayed" : "completed",
        ended_on: today,
        score: "",
        label: "",
        is_demo: false,
    };
}

// The picker puts the old date back, so clear it to match the error. An open calendar would jump, so wait for it.
function clearBadDate(): void {
    if (!typedDateValid.value && !calendarOpen.value) form.value.ended_on = null;
}

function onCalendarHide(): void {
    calendarOpen.value = false;
    clearBadDate();
}

watch(statusOptions, (options) => {
    if (!options.some((option) => option.value === form.value.status)) form.value.status = "completed";
});

async function save(): Promise<void> {
    await r$.$validate();
    if (r$.$invalid || loading.value || form.value.ended_on === null) return;

    const request: PlaythroughRequest = {
        ...form.value,
        ended_on: toDay(form.value.ended_on),
        score: form.value.score.trim() === "" ? null : Number(form.value.score.replace(",", ".")),
    };
    loading.value = true;
    try {
        const response = props.run
            ? await gameStore.updatePlaythrough(props.run.id, request)
            : await gameStore.createPlaythrough(props.game.id, request);
        toastStore.successResponseToast(response);
        emit("saved");
    } catch (error) {
        toastStore.errorResponseToast(error);
    } finally {
        loading.value = false;
    }
}
</script>

<template>
    <form class="flex flex-col gap-4" @submit.prevent="save">
        <div class="grid gap-4 sm:grid-cols-2">
            <div class="flex min-w-0 flex-col gap-1">
                <ValidationError :is-required="true" :message="r$.platform.$errors[0]">
                    <label for="run-platform">Platform</label>
                </ValidationError>
                <Select
                    v-model="form.platform"
                    input-id="run-platform"
                    :options="PLATFORM_OPTIONS"
                    option-label="label"
                    option-value="value"
                    :disabled="loading"
                    fluid
                />
            </div>
            <div class="flex min-w-0 flex-col gap-1">
                <ValidationError :is-required="true" :message="r$.status.$errors[0]">
                    <label for="run-status">Status</label>
                </ValidationError>
                <Select
                    v-model="form.status"
                    input-id="run-status"
                    :options="statusOptions"
                    option-label="label"
                    option-value="value"
                    :disabled="loading"
                    fluid
                />
            </div>
            <div class="flex min-w-0 flex-col gap-1" @input.capture="typedDateValid = false">
                <ValidationError :is-required="true" :message="r$.ended_on.$errors[0]">
                    <label for="run-date">Date</label>
                </ValidationError>
                <DatePicker
                    v-model="form.ended_on"
                    input-id="run-date"
                    date-format="yy-mm-dd"
                    :max-date="today"
                    show-icon
                    :disabled="loading"
                    fluid
                    @update:model-value="typedDateValid = true"
                    @show="calendarOpen = true"
                    @hide="onCalendarHide"
                    @blur="clearBadDate"
                />
            </div>
            <div class="flex min-w-0 flex-col gap-1">
                <ValidationError :message="r$.score.$errors[0]">
                    <label for="run-score">Score</label>
                </ValidationError>
                <InputText
                    id="run-score"
                    v-model="form.score"
                    inputmode="decimal"
                    placeholder="No score"
                    :disabled="loading"
                    fluid
                />
            </div>
        </div>

        <div class="flex flex-col gap-1">
            <ValidationError :message="r$.label.$errors[0]">
                <label for="run-label">Note</label>
            </ValidationError>
            <InputText id="run-label" v-model="form.label" :disabled="loading" fluid />
        </div>

        <div v-if="!game.parent" class="flex items-center justify-between gap-3">
            <label for="run-demo" class="flex flex-col">
                Demo
                <small class="text-fg-muted">You played the demo, not the full game.</small>
            </label>
            <ToggleSwitch v-model="form.is_demo" input-id="run-demo" :disabled="loading" />
        </div>

        <div class="flex justify-end gap-2">
            <Button
                v-if="run"
                label="Delete"
                icon="pi pi-trash"
                severity="danger"
                variant="outlined"
                :disabled="loading"
                class="mr-auto"
                @click="emit('delete', run)"
            />
            <Button type="submit" label="Save" :loading="loading" />
        </div>
    </form>
</template>
