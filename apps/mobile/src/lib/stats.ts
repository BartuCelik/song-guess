import AsyncStorage from '@react-native-async-storage/async-storage';

// Per-playlist Mode 1 stats, kept on the device (no accounts).
export type Stats = { played: number; won: number; streak: number; bestStreak: number };

const empty: Stats = { played: 0, won: 0, streak: 0, bestStreak: 0 };
const key = (slug: string) => `stats:${slug}`;

export async function loadStats(slug: string): Promise<Stats> {
  try {
    const raw = await AsyncStorage.getItem(key(slug));
    return raw ? { ...empty, ...JSON.parse(raw) } : empty;
  } catch {
    return empty;
  }
}

export async function recordResult(slug: string, won: boolean): Promise<Stats> {
  const s = await loadStats(slug);
  const streak = won ? s.streak + 1 : 0;
  const next: Stats = {
    played: s.played + 1,
    won: s.won + (won ? 1 : 0),
    streak,
    bestStreak: Math.max(s.bestStreak, streak),
  };
  await AsyncStorage.setItem(key(slug), JSON.stringify(next)).catch(() => {});
  return next;
}
