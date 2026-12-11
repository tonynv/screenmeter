import { useState } from 'react';
import { Alert, Platform, ScrollView, StyleSheet, Text, TextInput, View } from 'react-native';
import { api, getMemberId } from '../api';
import { colors, card } from '../theme';
import { Button, OfflineBanner, ParentalGate, useLoad } from '../ui';

function notify(msg) {
  if (Platform.OS === 'web') window.alert(msg);
  else Alert.alert('Screen Meter', msg);
}

export default function RewardsScreen({ family }) {
  const me = getMemberId();
  const meMember = family?.members?.find((m) => m.id === me);
  const isParent = meMember?.role === 'parent';
  const [{ data: rewards, offline }, reloadRewards] = useLoad(api.rewards);
  const [{ data: reds }, reloadReds] = useLoad(api.redemptions);
  const [{ data: bal }, reloadBal] = useLoad(() => api.balance(me), [me]);
  const [gate, setGate] = useState(null); // the parent action waiting on the gate
  const [newReward, setNewReward] = useState({ title: '', cost: '50' });
  const nameOf = (id) => family?.members?.find((m) => m.id === id)?.name ?? `#${id}`;

  const refresh = () => { reloadRewards(); reloadReds(); reloadBal(); };
  const run = async (fn) => {
    try { await fn(); refresh(); } catch (e) { notify(e.message); }
  };
  const behindGate = (fn) => setGate(() => fn);

  return (
    <ScrollView contentContainerStyle={styles.wrap}>
      <OfflineBanner offline={offline} />
      <Text style={styles.h1}>Rewards</Text>
      <Text style={styles.sub}>You have {bal?.balance ?? 0} points to spend</Text>

      {(rewards ?? []).map((r) => (
        <View key={r.id} style={[card, styles.between]}>
          <View style={{ flex: 1 }}>
            <Text style={styles.title}>{r.title}</Text>
            <Text style={styles.meta}>{r.cost} points</Text>
          </View>
          {!isParent && <Button small title="Ask to redeem" onPress={() => run(() => api.redeem(r.id))} />}
        </View>
      ))}

      <Text style={styles.h2}>Requests</Text>
      {(reds ?? []).length === 0 && <Text style={styles.meta}>No requests yet.</Text>}
      {(reds ?? []).map((x) => (
        <View key={x.id} style={card}>
          <Text style={styles.title}>{x.title}</Text>
          <Text style={styles.meta}>{nameOf(x.member_id)} · {x.cost} points · {x.status}</Text>
          {isParent && x.status === 'requested' && (
            <View style={styles.row}>
              <Button small title="Approve" onPress={() => behindGate(() => api.decide(x.id, true))} />
              <Button small kind="secondary" title="Deny" onPress={() => behindGate(() => api.decide(x.id, false))} />
            </View>
          )}
        </View>
      ))}

      {isParent && (
        <View style={card}>
          <Text style={styles.title}>Add a reward</Text>
          <TextInput style={styles.input} placeholder="Ice cream trip" value={newReward.title} onChangeText={(title) => setNewReward({ ...newReward, title })} />
          <TextInput style={styles.input} placeholder="Points" keyboardType="number-pad" value={newReward.cost} onChangeText={(cost) => setNewReward({ ...newReward, cost })} />
          <View style={{ marginTop: 10 }}>
            <Button title="Add reward" onPress={() => behindGate(() => api.addReward(newReward.title, Number(newReward.cost)))} />
          </View>
          <Text style={styles.note}>
            Money rewards, like ice cream money, go through Apple Cash in your Wallet app. Screen Meter only tracks
            the points and your yes.
          </Text>
        </View>
      )}

      <ParentalGate
        visible={!!gate}
        onCancel={() => setGate(null)}
        onPass={() => { const fn = gate; setGate(null); run(fn); }}
      />
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  wrap: { padding: 20 },
  h1: { fontSize: 28, fontWeight: '800', color: colors.ink },
  h2: { fontSize: 18, fontWeight: '800', color: colors.ink, marginBottom: 8, marginTop: 8 },
  sub: { color: colors.muted, marginBottom: 16, marginTop: 4 },
  between: { flexDirection: 'row', alignItems: 'center' },
  title: { fontSize: 16, fontWeight: '800', color: colors.ink },
  meta: { color: colors.muted, marginTop: 4 },
  row: { flexDirection: 'row', gap: 8, marginTop: 10 },
  input: { borderWidth: 1, borderColor: colors.line, borderRadius: 12, padding: 12, marginTop: 10, fontSize: 15 },
  note: { color: colors.muted, fontSize: 12, marginTop: 12 },
});
