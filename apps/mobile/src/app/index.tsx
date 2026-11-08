import { useEffect, useState } from 'react';
import { StyleSheet } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { ThemedText } from '@/components/themed-text';
import { ThemedView } from '@/components/themed-view';
import { Spacing } from '@/constants/theme';

const API_URL = process.env.EXPO_PUBLIC_API_URL;

export default function HomeScreen() {
  const [health, setHealth] = useState('checking...');

  useEffect(() => {
    if (!API_URL) {
      setHealth('EXPO_PUBLIC_API_URL is not set');
      return;
    }
    // shortcut: plain fetch, replace with TanStack Query in the next step
    fetch(`${API_URL}/health`)
      .then(async (res) => setHealth(`${res.status} ${await res.text()}`))
      .catch((err) => setHealth(`error: ${err.message}`));
  }, []);

  return (
    <ThemedView style={styles.container}>
      <SafeAreaView style={styles.safeArea}>
        <ThemedText type="title">song-guess</ThemedText>
        <ThemedText type="code">API /health: {health}</ThemedText>
      </SafeAreaView>
    </ThemedView>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1 },
  safeArea: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
    gap: Spacing.three,
    paddingHorizontal: Spacing.four,
  },
});
