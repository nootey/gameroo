export type Platform = "pc" | "ps";
export type PlaythroughStatus = "completed" | "replayed" | "paused" | "dropped";
export type GameType = "game" | "dlc" | "demo";

// parent_name is set when the game is a DLC.
export interface Playthrough {
    id: number;
    game_id: number;
    name: string;
    parent_name: string | null;
    platform: Platform;
    status: PlaythroughStatus;
    ended_on: string;
    score: number | null;
    label: string | null;
    is_demo: boolean;
    cover_url: string | null;
}

export interface Game {
    id: number;
    name: string;
    parent_id: number | null;
}

export interface GameRequest {
    name: string;
    parent_id: number | null;
}

export interface PlaythroughRequest {
    platform: Platform;
    status: PlaythroughStatus;
    ended_on: string;
    score: number | null;
    label: string;
    is_demo: boolean;
}

export interface GameRef {
    id: number;
    name: string;
}

export interface Rating {
    score: number;
    count: number;
}

// score_change compares the run with the last one that has a score.
export interface Run {
    id: number;
    platform: Platform;
    status: PlaythroughStatus;
    ended_on: string;
    score: number | null;
    label: string | null;
    is_demo: boolean;
    score_change: number | null;
    days_since_last: number | null;
}

// The runs are oldest first. score is from the last run that has one.
export interface GameDetails {
    id: number;
    name: string;
    parent: GameRef | null;
    dlcs: GameRef[];
    url: string | null;
    cover_url: string | null;
    summary: string | null;
    released_on: string | null;
    score: number | null;
    critics: Rating | null;
    players: Rating | null;
    runs: Run[];
}

// scores holds the count for each score from 1 to 10, where 8 is 8.0 to 8.9. The rates are from 0 to 1.
export interface Stats {
    played: number;
    games: number;
    dlcs: number;
    demos: number;
    replays: number;
    unfinished: number;
    average_score: number | null;
    completion_rate: number;
    bail_rate: number;
    scores: number[];
}

export interface YearStats extends Stats {
    year: number;
}

export interface StatsResponse {
    total: Stats;
    years: YearStats[];
}
