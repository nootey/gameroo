import { defineStore } from "pinia";
import apiClient from "../api/api_client.ts";
import type { ApiMessage } from "../api/api_models.ts";
import type {
    Game,
    GameDetails,
    GameRequest,
    Playthrough,
    PlaythroughRequest,
    StatsResponse,
} from "../../domains/game/models.ts";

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

        async getGame(id: number): Promise<GameDetails> {
            const response = await apiClient.get<GameDetails>(`${this.apiPrefix}/${id}`);
            return response.data;
        },

        async listGames(): Promise<Game[]> {
            const response = await apiClient.get<Game[]>(this.apiPrefix);
            return response.data;
        },

        async createGame(game: GameRequest): Promise<ApiMessage & { id: number }> {
            const response = await apiClient.post<ApiMessage & { id: number }>(this.apiPrefix, game);
            return response.data;
        },

        async updateGame(id: number, game: GameRequest): Promise<ApiMessage> {
            const response = await apiClient.put<ApiMessage>(`${this.apiPrefix}/${id}`, game);
            return response.data;
        },

        async deleteGame(id: number): Promise<ApiMessage> {
            const response = await apiClient.delete<ApiMessage>(`${this.apiPrefix}/${id}`);
            return response.data;
        },

        async createPlaythrough(gameId: number, run: PlaythroughRequest): Promise<ApiMessage> {
            const response = await apiClient.post<ApiMessage>(`${this.apiPrefix}/${gameId}/playthroughs`, run);
            return response.data;
        },

        async updatePlaythrough(id: number, run: PlaythroughRequest): Promise<ApiMessage> {
            const response = await apiClient.put<ApiMessage>(`${this.apiPrefix}/playthroughs/${id}`, run);
            return response.data;
        },

        async deletePlaythrough(id: number): Promise<ApiMessage> {
            const response = await apiClient.delete<ApiMessage>(`${this.apiPrefix}/playthroughs/${id}`);
            return response.data;
        },
    },
});
