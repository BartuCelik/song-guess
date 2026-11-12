const API_URL = process.env.EXPO_PUBLIC_API_URL;

export type Playlist = {
  id: number;
  slug: string;
  name: string;
  description?: string;
  coverUrl?: string;
  songCount: number;
};

export type Song = {
  id: number;
  title: string;
  artist: string;
  album?: string;
  coverUrl?: string;
  durationSec?: number;
};

export type Round = { roundId: string; previewUrl: string; clipSec: number; attemptsLeft: number };

export type GuessResult = {
  correct: boolean;
  finished: boolean;
  clipSec: number;
  attemptsLeft: number;
  song?: Song; // only once the round is finished
};

// request GETs, or POSTs when a body is given, and throws the API's {"error": "..."} message on non-2xx.
async function request<T>(path: string, body?: unknown): Promise<T> {
  if (!API_URL) {
    throw new Error('EXPO_PUBLIC_API_URL is not set');
  }
  const init =
    body === undefined
      ? undefined
      : { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) };
  const res = await fetch(`${API_URL}${path}`, init);
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error ?? `HTTP ${res.status}`);
  }
  return data as T;
}

export const getPlaylists = () => request<{ playlists: Playlist[] }>('/playlists').then((r) => r.playlists);

export const searchSongs = (q: string, playlist: string) =>
  request<{ songs: Song[] }>(
    `/songs/search?q=${encodeURIComponent(q)}&playlist=${encodeURIComponent(playlist)}`,
  ).then((r) => r.songs);

export const startRound = (playlist: string) => request<Round>('/rounds', { playlist });

export const guess = (roundId: string, g: { songId: number } | { skip: true }) =>
  request<GuessResult>(`/rounds/${roundId}/guess`, g);
