import { ScrollView, StyleSheet, Text, View } from 'react-native';
import { api } from '../api';
import { colors, card } from '../theme';
import { OfflineBanner, useLoad } from '../ui';

const MEDALS = ['🥇', '🥈', '🥉'];

export default function WeekScreen() {
  const [{ data, offline }] = useLoad(api.leaderboard);
  const rows = data?.rows ?? [];
  const top = rows[0]?.points || 1;
  return (
    <ScrollView contentContainerStyle={styles.wrap}>
      <OfflineBanner offline={offline} />
      <Text style={styles.h1}>This week</Text>
      <Text style={styles.sub}>Week of {data?.week_start ?? '...'} · 10 points for every limit kept</Text>
      {rows.map((r, i) => (
        <View key={r.member_id} style={[card, styles.row]}>
          <Text style={styles.rank}>{MEDALS[i] ?? `${i + 1}`}</Text>
          <Text style={styles.avatar}>{r.avatar}</Text>
          <View style={{ flex: 1 }}>
            <Text style={styles.name}>{r.name}</Text>
            <View style={styles.barBg}>
              <View style={[styles.bar, { width: `${Math.max(4, (r.points / top) * 100)}%` }]} />
            </View>
          </View>
          <Text style={styles.pts}>{r.points}</Text>
        </View>
      ))}
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  wrap: { padding: 20 },
  h1: { fontSize: 28, fontWeight: '800', color: colors.ink },
  sub: { color: colors.muted, marginBottom: 16, marginTop: 4 },
  row: { flexDirection: 'row', alignItems: 'center' },
  rank: { width: 32, fontSize: 20, textAlign: 'center' },
  avatar: { fontSize: 28, marginRight: 10 },
  name: { fontSize: 16, fontWeight: '700', color: colors.ink, marginBottom: 6 },
  barBg: { height: 8, backgroundColor: colors.accentSoft, borderRadius: 4, overflow: 'hidden', marginRight: 12 },
  bar: { height: 8, backgroundColor: colors.accent, borderRadius: 4 },
  pts: { fontSize: 22, fontWeight: '800', color: colors.accent, minWidth: 44, textAlign: 'right' },
});
