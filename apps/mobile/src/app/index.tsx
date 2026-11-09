import { useQuery } from '@tanstack/react-query';
import { Pressable, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { getHealth } from '@/lib/api';

export default function HomeScreen() {
  const health = useQuery({ queryKey: ['health'], queryFn: getHealth });

  let message = 'checking...';
  if (health.isError) message = `error: ${health.error.message}`;
  if (health.data) message = `${health.data.httpStatus} status=${health.data.status} db=${health.data.db}`;

  return (
    <View className="flex-1 bg-white dark:bg-black">
      <SafeAreaView style={{ flex: 1 }}>
        <View className="flex-1 items-center justify-center gap-6 px-8">
          <Text className="text-4xl font-bold text-black dark:text-white">song-guess</Text>
          <View className="items-center gap-3">
            <Text className="font-mono text-sm text-gray-600 dark:text-gray-400">API /health: {message}</Text>
            <Pressable
              onPress={() => health.refetch()}
              className="rounded-full bg-blue-600 px-5 py-2 active:bg-blue-700">
              <Text className="font-semibold text-white">{health.isFetching ? 'Checking...' : 'Check again'}</Text>
            </Pressable>
          </View>
        </View>
      </SafeAreaView>
    </View>
  );
}
