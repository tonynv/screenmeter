import { useState } from 'react';
import { Alert, Platform, ScrollView, StyleSheet, Text, View } from 'react-native';
import { api, getMemberId } from '../api';
import { screenTime } from '../screenTime';
import { CATEGORIES, colors, card } from '../theme';
import { Button, OfflineBanner, minutesLabel, useLoad } from '../ui';

function notify(msg) {
  if (Platform.OS === 'web') window.alert(msg);
  else Alert.alert('Screen Meter', msg);
}

export default function TodayScreen({ family }) {
  const me = getMemberId();
  const [{ data: limits, offline }, reloadLimits] = useLoad(api.limits);
  const [{ data: usage }, reloadUsage] = useLoad(api.usage);
  const [target, setTarget] = useState(null);
  const members = family?.members ?? [];
  const nameOf = (id) => members.find((m) => m.id === id)?.name ?? `#${id}`;
  const used = (mid, cat) => usage?.find((u) => u.member_id === mid && u.category === cat)?.minutes ?? 0;
  const mine = (limits ?? []).filter((l) => l.applies_to === me);
  const others = members.filter((m) => m.id !== me);

  const setLimit = async (mid, category, minutes) => {
    try {
      await api.setLimit(mid, category, minutes);
      await screenTime.syncLimit(category, minutes);
      reloadLimits();
      setTarget(null);
    } catch (e) {
      notify(e.message);
    }
  };

  // [TEST] Stands in for the DeviceActivityMonitor extension, which reports a
  // usage step each time a 15-minute threshold is crossed on the phone.
  const addStep = async (category) => {
    try {
      await api.reportUsage(category, used(me, category) + 15);
      reloadUsage();
    } catch (e) {
      notify(e.message);
    }
  };

  return (
    <ScrollView contentContainerStyle={styles.wrap}>
      <OfflineBanner offline={offline} />
      <Text style={styles.h1}>Today</Text>
      <Text style={styles.sub}>Your limits, set by your family</Text>
      {mine.length === 0 && <Text style={styles.empty}>Nobody has set a limit for you yet.</Text>}
      {mine.map((l) => {
        const u = used(me, l.category);
        const pct = Math.min(1, u / l.daily_minutes);
        const over = u > l.daily_minutes;
        return (
          <View key={l.id} style={card}>
            <View style={styles.between}>
              <Text style={styles.cat}>{l.category}</Text>
              <Text style={[styles.badge, over ? styles.badgeOver : styles.badgeOk]}>{over ? 'Over' : 'On track'}</Text>
            </View>
            <Text style={styles.meta}>
              {minutesLabel(u)} of {minutesLabel(l.daily_minutes)} · set by {nameOf(l.set_by)}
            </Text>
            <View style={styles.barBg}>
              <View style={[styles.bar, { width: `${pct * 100}%`, backgroundColor: over ? colors.warn : colors.good }]} />
            </View>
            <View style={{ alignItems: 'flex-start', marginTop: 10 }}>
              <Button small kind="secondary" title="[TEST] Add 15 min" onPress={() => addStep(l.category)} />
            </View>
          </View>
        );
      })}

      <Text style={[styles.h2, { marginTop: 12 }]}>Set a limit for someone</Text>
      <View style={styles.wrapRow}>
        {others.map((m) => (
          <Button key={m.id} small kind={target === m.id ? 'primary' : 'secondary'} title={`${m.avatar} ${m.name}`} onPress={() => setTarget(m.id)} />
        ))}
      </View>
      {target && (
        <View style={card}>
          <Text style={styles.meta}>Pick a category and a daily limit for {nameOf(target)}</Text>
          {CATEGORIES.map((c) => (
            <View key={c} style={[styles.between, { marginTop: 10 }]}>
              <Text style={styles.cat}>{c}</Text>
              <View style={styles.wrapRow}>
                {[30, 60, 90].map((min) => (
                  <Button key={min} small kind="secondary" title={`${min}m`} onPress={() => setLimit(target, c, min)} />
                ))}
              </View>
            </View>
          ))}
        </View>
      )}
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  wrap: { padding: 20 },
  h1: { fontSize: 28, fontWeight: '800', color: colors.ink },
  h2: { fontSize: 18, fontWeight: '800', color: colors.ink, marginBottom: 8 },
  sub: { color: colors.muted, marginBottom: 16, marginTop: 4 },
  empty: { color: colors.muted, marginBottom: 12 },
  between: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' },
  cat: { fontSize: 16, fontWeight: '700', color: colors.ink },
  meta: { color: colors.muted, marginTop: 4 },
  badge: { fontSize: 12, fontWeight: '700', paddingHorizontal: 10, paddingVertical: 4, borderRadius: 10, overflow: 'hidden' },
  badgeOk: { backgroundColor: colors.goodSoft, color: colors.good },
  badgeOver: { backgroundColor: colors.warnSoft, color: colors.warn },
  barBg: { height: 10, backgroundColor: colors.line, borderRadius: 5, overflow: 'hidden', marginTop: 10 },
  bar: { height: 10, borderRadius: 5 },
  wrapRow: { flexDirection: 'row', flexWrap: 'wrap', gap: 8 },
});
