import { StatusBar } from 'expo-status-bar';
import { useEffect, useState } from 'react';
import { Pressable, SafeAreaView, StyleSheet, Text, View } from 'react-native';
import { api, getMemberId, setMemberId } from './src/api';
import { screenTime } from './src/screenTime';
import { colors } from './src/theme';
import WeekScreen from './src/screens/WeekScreen';
import TodayScreen from './src/screens/TodayScreen';
import DaresScreen from './src/screens/DaresScreen';
import RewardsScreen from './src/screens/RewardsScreen';

const TABS = [
  { key: 'week', label: 'Week', icon: '🏆', Screen: WeekScreen },
  { key: 'today', label: 'Today', icon: '⏱️', Screen: TodayScreen },
  { key: 'dares', label: 'Dares', icon: '🎯', Screen: DaresScreen },
  { key: 'rewards', label: 'Rewards', icon: '🍦', Screen: RewardsScreen },
];

export default function App() {
  const [tab, setTab] = useState('week');
  const [me, setMe] = useState(getMemberId());
  const [family, setFamily] = useState(null);

  useEffect(() => {
    api.family().then((r) => setFamily(r.data));
  }, []);

  // Send any usage the Screen Time monitor saved since the app last opened.
  useEffect(() => {
    (async () => {
      const steps = await screenTime.drainUsage();
      for (const s of steps) {
        try { await api.reportUsage(s.category, s.minutes, s.day); } catch { /* retried next launch */ }
      }
    })();
  }, [me]);

  const pick = (id) => { setMemberId(id); setMe(id); };
  const { Screen } = TABS.find((t) => t.key === tab);

  return (
    <SafeAreaView style={styles.safe}>
      <StatusBar style="dark" />
      <View style={styles.header}>
        <Text style={styles.brand}>Screen Meter</Text>
        <Text style={styles.family}>{family?.name ?? ''}</Text>
      </View>
      {/* [TEST] Member switcher. Sign in with Apple replaces it before release. */}
      <View style={styles.picker}>
        <Text style={styles.pickerLabel}>[TEST] Acting as</Text>
        {(family?.members ?? []).map((m) => (
          <Pressable key={m.id} onPress={() => pick(m.id)} style={[styles.chip, m.id === me && styles.chipOn]}>
            <Text style={styles.chipText}>{m.avatar}</Text>
          </Pressable>
        ))}
      </View>
      <View style={{ flex: 1 }} key={`${tab}-${me}`}>
        <Screen family={family} />
      </View>
      <View style={styles.tabs}>
        {TABS.map((t) => (
          <Pressable key={t.key} onPress={() => setTab(t.key)} style={styles.tab} accessibilityRole="tab" accessibilityState={{ selected: tab === t.key }}>
            <Text style={styles.tabIcon}>{t.icon}</Text>
            <Text style={[styles.tabLabel, tab === t.key && styles.tabOn]}>{t.label}</Text>
          </Pressable>
        ))}
      </View>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: colors.bg },
  header: { paddingHorizontal: 20, paddingTop: 12, flexDirection: 'row', alignItems: 'baseline', justifyContent: 'space-between' },
  brand: { fontSize: 22, fontWeight: '900', color: colors.accent },
  family: { color: colors.muted, fontSize: 12 },
  picker: { flexDirection: 'row', alignItems: 'center', gap: 6, paddingHorizontal: 20, paddingTop: 8 },
  pickerLabel: { color: colors.muted, fontSize: 12, marginRight: 4 },
  chip: { width: 34, height: 34, borderRadius: 17, alignItems: 'center', justifyContent: 'center', backgroundColor: colors.card, borderWidth: 1, borderColor: colors.line },
  chipOn: { borderColor: colors.accent, borderWidth: 2 },
  chipText: { fontSize: 18 },
  tabs: { flexDirection: 'row', borderTopWidth: 1, borderTopColor: colors.line, backgroundColor: colors.card, paddingBottom: 6 },
  tab: { flex: 1, alignItems: 'center', paddingVertical: 8 },
  tabIcon: { fontSize: 22 },
  tabLabel: { fontSize: 12, color: colors.muted, marginTop: 2 },
  tabOn: { color: colors.accent, fontWeight: '800' },
});
