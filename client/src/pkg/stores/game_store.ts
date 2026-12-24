import { defineStore } from "pinia";
import apiClient from "../api/api_client.ts";
import type { Playthrough, StatsResponse } from "../../domains/game/models.ts";

export const useGameStore = defineStore("game", {
    state: () => ({
        apiPrefix: "games",
    }),
    actions: {
        async listPlaythroughs(): Promise<Playthrough[]> {
            const response = await apiClient.get<Playthrough[]>(`${this.apiPrefix}/playthroughs`);
            return response.data;
        },

        async getStats(): Promise<StatsResponse> {
            const response = await apiClient.get<StatsResponse>(`${this.apiPrefix}/stats`);
            return response.data;
        },
    },
});
