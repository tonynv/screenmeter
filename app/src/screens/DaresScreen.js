import { useState } from 'react';
import { Alert, Platform, ScrollView, StyleSheet, Text, TextInput, View } from 'react-native';
import { api, getMemberId } from '../api';
import { CATEGORIES, colors, card } from '../theme';
import { Button, OfflineBanner, minutesLabel, useLoad } from '../ui';

const STATUS = {
  proposed: 'Waiting for an answer',
  accepted: 'On now',
  declined: 'Not this week',
  won: 'Won',
  lost: 'Missed',
};

function notify(msg) {
  if (Platform.OS === 'web') window.alert(msg);
  else Alert.alert('Screen Meter', msg);
}

export default function DaresScreen({ family }) {
  const me = getMemberId();
  const [{ data: dares, offline }, reload] = useLoad(api.dares);
  const members = family?.members ?? [];
  const who = (id) => members.find((m) => m.id === id);
  const [form, setForm] = useState({ to: null, title: '', category: 'Social', minutes: 30, days: 3, points: 20 });

  const answer = async (id, accept) => {
    try {
      await api.answerDare(id, accept);
      reload();
    } catch (e) {
      notify(e.message);
    }
  };

  const send = async () => {
    if (!form.to || !form.title.trim()) return notify('Pick someone and give the dare a name.');
    try {
      await api.sendDare({
        to_member: form.to, title: form.title.trim(), category: form.category,
        daily_minutes: form.minutes, days: form.days, points: form.points,
      });
      setForm({ ...form, title: '', to: null });
      reload();
    } catch (e) {
      notify(e.message);
    }
  };

  return (
    <ScrollView contentContainerStyle={styles.wrap}>
      <OfflineBanner offline={offline} />
      <Text style={styles.h1}>Dares</Text>
      <Text style={styles.sub}>Challenge someone to stay under a limit. Win and you earn the points.</Text>
      {(dares ?? []).map((d) => {
        const from = who(d.from_member);
        const to = who(d.to_member);
        const forMe = d.to_member === me && d.status === 'proposed';
        return (
          <View key={d.id} style={card}>
            <Text style={styles.title}>{d.title}</Text>
            <Text style={styles.meta}>
              {from?.avatar} {from?.name} dared {to?.avatar} {to?.name}
            </Text>
            <Text style={styles.meta}>
              {d.category} under {minutesLabel(d.daily_minutes)} a day for {d.days} days from {d.starts_on} · {d.points} points
            </Text>
            <Text style={styles.status}>{STATUS[d.status] ?? d.status}</Text>
            {forMe && (
              <View style={styles.row}>
                <Button small title="Accept" onPress={() => answer(d.id, true)} />
                <Button small kind="secondary" title="Not this week" onPress={() => answer(d.id, false)} />
              </View>
            )}
          </View>
        );
      })}

      <Text style={styles.h2}>Send a dare</Text>
      <View style={card}>
        <View style={styles.row}>
          {members.filter((m) => m.id !== me).map((m) => (
            <Button key={m.id} small kind={form.to === m.id ? 'primary' : 'secondary'} title={`${m.avatar} ${m.name}`} onPress={() => setForm({ ...form, to: m.id })} />
          ))}
        </View>
        <TextInput
          style={styles.input}
          placeholder="Name the dare, like No phone at dinner"
          value={form.title}
          onChangeText={(title) => setForm({ ...form, title })}
        />
        <View style={styles.row}>
          {CATEGORIES.map((c) => (
            <Button key={c} small kind={form.category === c ? 'primary' : 'secondary'} title={c} onPress={() => setForm({ ...form, category: c })} />
          ))}
        </View>
        <Text style={styles.meta}>
          Under {minutesLabel(form.minutes)} a day for {form.days} days, worth {form.points} points
        </Text>
        <View style={styles.row}>
          <Button small kind="secondary" title="− time" onPress={() => setForm({ ...form, minutes: Math.max(15, form.minutes - 15) })} />
          <Button small kind="secondary" title="+ time" onPress={() => setForm({ ...form, minutes: form.minutes + 15 })} />
          <Button small kind="secondary" title="+ day" onPress={() => setForm({ ...form, days: Math.min(7, form.days + 1) })} />
          <Button small kind="secondary" title="+ points" onPress={() => setForm({ ...form, points: Math.min(100, form.points + 5) })} />
        </View>
        <View style={{ marginTop: 12 }}>
          <Button title="Send dare" onPress={send} />
        </View>
      </View>
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  wrap: { padding: 20 },
  h1: { fontSize: 28, fontWeight: '800', color: colors.ink },
  h2: { fontSize: 18, fontWeight: '800', color: colors.ink, marginBottom: 8, marginTop: 8 },
  sub: { color: colors.muted, marginBottom: 16, marginTop: 4 },
  title: { fontSize: 17, fontWeight: '800', color: colors.ink },
  meta: { color: colors.muted, marginTop: 4 },
  status: { color: colors.accent, fontWeight: '700', marginTop: 8 },
  row: { flexDirection: 'row', flexWrap: 'wrap', gap: 8, marginTop: 10 },
  input: { borderWidth: 1, borderColor: colors.line, borderRadius: 12, padding: 12, marginTop: 12, fontSize: 15 },
});
