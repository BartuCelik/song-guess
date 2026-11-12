import { useQuery } from '@tanstack/react-query';
import { Image } from 'expo-image';
import { Link } from 'expo-router';
import { FlatList, Pressable, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { getPlaylists } from '@/lib/api';

export default function HomeScreen() {
  const playlists = useQuery({ queryKey: ['playlists'], queryFn: getPlaylists });

  return (
    <View className="flex-1 bg-white dark:bg-black">
      <SafeAreaView style={{ flex: 1 }}>
        <FlatList
          data={playlists.data ?? []}
          keyExtractor={(p) => p.slug}
          contentContainerClassName="gap-3 px-5 pb-8"
          refreshing={playlists.isRefetching}
          onRefresh={() => playlists.refetch()}
          ListHeaderComponent={
            <View className="gap-2 pb-3 pt-6">
              <Text className="text-4xl font-bold text-black dark:text-white">song-guess</Text>
              <Text className="text-base text-gray-600 dark:text-gray-400">Bir liste seç, şarkıyı ilk saniyeden bil.</Text>
              {playlists.isPending && <Text className="text-gray-500">Listeler yükleniyor…</Text>}
              {playlists.isError && (
                <Pressable onPress={() => playlists.refetch()} className="rounded-xl bg-red-50 p-4 dark:bg-red-950">
                  <Text className="text-red-700 dark:text-red-300">{`API'ye ulaşılamadı: ${playlists.error.message}`}</Text>
                  <Text className="mt-1 font-semibold text-red-700 dark:text-red-300">Tekrar dene</Text>
                </Pressable>
              )}
            </View>
          }
          renderItem={({ item }) => (
            <Link href={{ pathname: '/play/[slug]', params: { slug: item.slug, name: item.name } }} asChild>
              <Pressable className="flex-row items-center gap-4 rounded-2xl bg-gray-100 p-3 active:opacity-70 dark:bg-gray-900">
                <Image source={item.coverUrl} style={{ width: 64, height: 64, borderRadius: 12 }} />
                <View className="flex-1">
                  <Text className="text-lg font-semibold text-black dark:text-white">{item.name}</Text>
                  <Text className="text-sm text-gray-600 dark:text-gray-400">{item.songCount} şarkı</Text>
                </View>
              </Pressable>
            </Link>
          )}
        />
      </SafeAreaView>
    </View>
  );
}
