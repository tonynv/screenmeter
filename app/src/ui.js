import { useCallback, useEffect, useState } from 'react';
import { Modal, Pressable, StyleSheet, Text, TextInput, View } from 'react-native';
import { colors } from './theme';

// useLoad runs a read from api.js and reloads when `reload()` is called.
export function useLoad(fn, deps = []) {
  const [state, setState] = useState({ data: null, offline: false, loading: true });
  const reload = useCallback(async () => {
    setState((s) => ({ ...s, loading: true }));
    const r = await fn();
    setState({ ...r, loading: false });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, deps);
  useEffect(() => { reload(); }, [reload]);
  return [state, reload];
}

export function Button({ title, onPress, kind = 'primary', small }) {
  const s = kind === 'primary' ? styles.primary : styles.secondary;
  const t = kind === 'primary' ? styles.primaryText : styles.secondaryText;
  return (
    <Pressable onPress={onPress} style={({ pressed }) => [styles.btn, s, small && styles.small, pressed && { opacity: 0.7 }]}>
      <Text style={[styles.btnText, t]}>{title}</Text>
    </Pressable>
  );
}

export function OfflineBanner({ offline }) {
  if (!offline) return null;
  return (
    <View style={styles.banner}>
      <Text style={styles.bannerText}>[MOCK] Server not reachable, showing sample data</Text>
    </View>
  );
}

// ParentalGate asks a question a young child is unlikely to answer, as the
// App Store Kids Category requires before parent-only actions.
export function ParentalGate({ visible, onPass, onCancel }) {
  const [q] = useState(() => {
    const a = 6 + Math.floor(Math.random() * 7);
    const b = 3 + Math.floor(Math.random() * 7);
    return { a, b };
  });
  const [answer, setAnswer] = useState('');
  const [wrong, setWrong] = useState(false);
  const check = () => {
    if (Number(answer) === q.a * q.b) {
      setAnswer('');
      setWrong(false);
      onPass();
    } else {
      setWrong(true);
    }
  };
  return (
    <Modal visible={visible} transparent animationType="fade" onRequestClose={onCancel}>
      <View style={styles.backdrop}>
        <View style={styles.gate}>
          <Text style={styles.gateTitle}>Grown-ups only</Text>
          <Text style={styles.gateBody}>What is {q.a} times {q.b}?</Text>
          <TextInput
            value={answer}
            onChangeText={setAnswer}
            keyboardType="number-pad"
            style={styles.input}
            placeholder="Answer"
            accessibilityLabel="Parental gate answer"
          />
          {wrong && <Text style={styles.wrong}>That's not it. Try again.</Text>}
          <View style={styles.row}>
            <Button title="Cancel" kind="secondary" onPress={onCancel} small />
            <View style={{ width: 8 }} />
            <Button title="Continue" onPress={check} small />
          </View>
        </View>
      </View>
    </Modal>
  );
}

export function minutesLabel(m) {
  if (m < 60) return `${m} min`;
  const h = Math.floor(m / 60);
  const r = m % 60;
  return r ? `${h} h ${r} min` : `${h} h`;
}

const styles = StyleSheet.create({
  btn: { paddingVertical: 12, paddingHorizontal: 18, borderRadius: 14, alignItems: 'center' },
  small: { paddingVertical: 8, paddingHorizontal: 14 },
  primary: { backgroundColor: colors.accent },
  secondary: { backgroundColor: colors.accentSoft },
  btnText: { fontWeight: '700', fontSize: 15 },
  primaryText: { color: '#fff' },
  secondaryText: { color: colors.accent },
  banner: { backgroundColor: colors.warnSoft, padding: 8, borderRadius: 10, marginBottom: 12 },
  bannerText: { color: colors.warn, fontSize: 12, textAlign: 'center', fontWeight: '600' },
  backdrop: { flex: 1, backgroundColor: 'rgba(0,0,0,0.35)', justifyContent: 'center', padding: 32 },
  gate: { backgroundColor: '#fff', borderRadius: 20, padding: 20 },
  gateTitle: { fontSize: 20, fontWeight: '800', color: colors.ink },
  gateBody: { fontSize: 16, color: colors.ink, marginTop: 8 },
  input: { borderWidth: 1, borderColor: colors.line, borderRadius: 12, padding: 12, marginTop: 12, fontSize: 18 },
  wrong: { color: colors.warn, marginTop: 6 },
  row: { flexDirection: 'row', justifyContent: 'flex-end', marginTop: 16 },
});
