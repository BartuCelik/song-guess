import { keepPreviousData, useMutation, useQuery } from '@tanstack/react-query';
import { setAudioModeAsync, useAudioPlayer, useAudioPlayerStatus } from 'expo-audio';
import { Image } from 'expo-image';
import { Stack, useLocalSearchParams } from 'expo-router';
import { useEffect, useState } from 'react';
import { ActivityIndicator, Pressable, ScrollView, Text, TextInput, View } from 'react-native';

import { guess, searchSongs, startRound, type Song } from '@/lib/api';
import { loadStats, recordResult, type Stats } from '@/lib/stats';

type Round = {
  id: string;
  previewUrl: string;
  clipSec: number;
  attemptsLeft: number;
  misses: string[]; // wrong guesses and skips, in order
  result?: { correct: boolean; song: Song };
};

// Mode 1: hear a clip, guess from the playlist's songs or skip; each miss lengthens the clip.
// The API checks guesses and only reveals the song when the round is over.
export default function PlayScreen() {
  const { slug, name } = useLocalSearchParams<{ slug: string; name?: string }>();
  const [round, setRound] = useState<Round | null>(null);
  const [stats, setStats] = useState<Stats | null>(null);
  const [query, setQuery] = useState('');
  const q = useDebounced(query.trim(), 250);

  useEffect(() => {
    // Without this, iOS plays nothing while the silent switch is on.
    setAudioModeAsync({ playsInSilentMode: true }).catch(() => {});
    loadStats(slug).then(setStats);
  }, [slug]);

  const start = useMutation({
    mutationFn: () => startRound(slug),
    onSuccess: (r) => {
      setQuery('');
      setRound({ id: r.roundId, previewUrl: r.previewUrl, clipSec: r.clipSec, attemptsLeft: r.attemptsLeft, misses: [] });
    },
  });
  const { mutate: nextSong } = start;
  useEffect(() => {
    nextSong();
  }, [nextSong]);

  const submit = useMutation({
    mutationFn: (song: Song | null) => guess(round!.id, song ? { songId: song.id } : { skip: true }),
    onSuccess: (res, song) => {
      setQuery('');
      setRound(
        (r) =>
          r && {
            ...r,
            clipSec: res.clipSec,
            attemptsLeft: res.attemptsLeft,
            misses: res.correct ? r.misses : [...r.misses, song ? `${song.title} – ${song.artist}` : 'Geçildi'],
            result: res.finished && res.song ? { correct: res.correct, song: res.song } : undefined,
          },
      );
      if (res.finished) recordResult(slug, res.correct).then(setStats);
    },
  });

  const finished = !!round?.result;
  const search = useQuery({
    queryKey: ['search', slug, q],
    queryFn: () => searchSongs(q, slug),
    enabled: q.length >= 2 && !finished,
    placeholderData: keepPreviousData,
  });
  const busy = submit.isPending || start.isPending;

  return (
    <View className="flex-1 bg-white dark:bg-black">
      <Stack.Screen options={{ headerShown: true, title: name ?? slug }} />
      {/* iOS: without automatic insets the first rows sit under the native header until you pull down. */}
      <ScrollView
        contentInsetAdjustmentBehavior="automatic"
        contentContainerClassName="gap-5 p-5"
        keyboardShouldPersistTaps="handled">
        {stats && (
          <Text className="text-center text-sm text-gray-600 dark:text-gray-400">
            Seri {stats.streak} · En iyi {stats.bestStreak} · {stats.won}/{stats.played} bildin
          </Text>
        )}

        {start.isError && (
          <Pressable onPress={() => nextSong()} className="rounded-xl bg-red-50 p-4 dark:bg-red-950">
            <Text className="text-red-700 dark:text-red-300">{start.error.message}</Text>
            <Text className="mt-1 font-semibold text-red-700 dark:text-red-300">Tekrar dene</Text>
          </Pressable>
        )}
        {!round && start.isPending && <ActivityIndicator />}

        {round && (
          <>
            <ClipPlayer key={round.id} url={round.previewUrl} clipSec={round.clipSec} />

            {round.result ? (
              <Reveal result={round.result} busy={start.isPending} onNext={() => nextSong()} />
            ) : (
              <View className="gap-2">
                <TextInput
                  value={query}
                  onChangeText={setQuery}
                  placeholder="Şarkı ya da sanatçı ara"
                  placeholderTextColor="#9ca3af"
                  autoCorrect={false}
                  editable={!busy}
                  className="rounded-xl border border-gray-300 px-4 py-3 text-base text-black dark:border-gray-700 dark:text-white"
                />
                {q.length >= 2 &&
                  search.data?.map((s) => (
                    <Pressable
                      key={s.id}
                      disabled={busy}
                      onPress={() => submit.mutate(s)}
                      className="rounded-xl bg-gray-100 px-4 py-3 active:opacity-70 dark:bg-gray-900">
                      <Text className="font-semibold text-black dark:text-white">{s.title}</Text>
                      <Text className="text-sm text-gray-600 dark:text-gray-400">{s.artist}</Text>
                    </Pressable>
                  ))}
                {q.length >= 2 && search.data?.length === 0 && (
                  <Text className="text-gray-500">Bu listede eşleşen şarkı yok.</Text>
                )}
                <Pressable
                  disabled={busy}
                  onPress={() => submit.mutate(null)}
                  className="items-center rounded-xl border border-gray-300 py-3 active:opacity-70 dark:border-gray-700">
                  <Text className="font-semibold text-gray-700 dark:text-gray-300">Geç</Text>
                </Pressable>
              </View>
            )}

            {submit.isError && <Text className="text-red-600">{submit.error.message}</Text>}

            <View className="gap-1">
              {round.misses.map((m, i) => (
                <Text key={i} className="text-gray-600 dark:text-gray-400">
                  ✗ {m}
                </Text>
              ))}
              {!finished && <Text className="text-sm text-gray-500">{round.attemptsLeft} hak kaldı</Text>}
            </View>
          </>
        )}
      </ScrollView>
    </View>
  );
}

const BAR_SEC = 16; // longest clip; the bar's scale while guessing

const pct = (part: number, whole: number) => `${Math.min(100, (part / whole) * 100)}%` as const;

// Plays the preview from the start and stops at clipSec. After the round, clipSec is the full preview.
function ClipPlayer({ url, clipSec }: { url: string; clipSec: number }) {
  const player = useAudioPlayer(url, { updateInterval: 100 });
  const status = useAudioPlayerStatus(player);
  const scale = Math.max(clipSec, BAR_SEC);

  useEffect(() => {
    if (status.playing && status.currentTime >= clipSec) player.pause();
  }, [status.playing, status.currentTime, clipSec, player]);

  const toggle = () => {
    if (status.playing) {
      player.pause();
      return;
    }
    player.seekTo(0).then(() => player.play());
  };

  return (
    <View className="gap-3">
      <View className="h-3 overflow-hidden rounded-full bg-gray-200 dark:bg-gray-800">
        <View className="absolute h-full bg-blue-200 dark:bg-blue-900" style={{ width: pct(clipSec, scale) }} />
        <View
          className="absolute h-full bg-blue-600"
          style={{ width: pct(Math.min(status.currentTime, clipSec), scale) }}
        />
      </View>
      <Pressable
        onPress={toggle}
        disabled={!status.isLoaded}
        className={`items-center rounded-full bg-blue-600 py-4 active:bg-blue-700 ${status.isLoaded ? '' : 'opacity-50'}`}>
        <Text className="text-lg font-semibold text-white">
          {!status.isLoaded ? 'Yükleniyor…' : status.playing ? 'Durdur' : `Çal (${clipSec} sn)`}
        </Text>
      </Pressable>
    </View>
  );
}

function Reveal({
  result,
  busy,
  onNext,
}: {
  result: NonNullable<Round['result']>;
  busy: boolean;
  onNext: () => void;
}) {
  const { song, correct } = result;
  return (
    <View className="items-center gap-3 rounded-2xl bg-gray-100 p-5 dark:bg-gray-900">
      <Text className={`text-lg font-bold ${correct ? 'text-green-600' : 'text-red-600'}`}>
        {correct ? 'Bildin!' : 'Bilemedin'}
      </Text>
      {song.coverUrl ? <Image source={song.coverUrl} style={{ width: 160, height: 160, borderRadius: 16 }} /> : null}
      <Text className="text-center text-xl font-bold text-black dark:text-white">{song.title}</Text>
      <Text className="text-gray-600 dark:text-gray-400">{song.artist}</Text>
      <Pressable onPress={onNext} disabled={busy} className="mt-2 rounded-full bg-blue-600 px-6 py-3 active:bg-blue-700">
        <Text className="font-semibold text-white">{busy ? 'Yükleniyor…' : 'Sıradaki şarkı'}</Text>
      </Pressable>
    </View>
  );
}

function useDebounced<T>(value: T, ms: number): T {
  const [v, setV] = useState(value);
  useEffect(() => {
    const t = setTimeout(() => setV(value), ms);
    return () => clearTimeout(t);
  }, [value, ms]);
  return v;
}
