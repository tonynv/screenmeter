// Talks to the Screen Meter Go API. If the API can't be reached, reads fall
// back to [MOCK] data so the screens still work, and writes report the error.
import Constants from 'expo-constants';
import * as M from './mockData';

const extra = Constants.expoConfig?.extra ?? {};
// The published iPhone build bakes in EXPO_PUBLIC_API_URL (the Mac's HTTPS address).
export const API_URL = process.env.EXPO_PUBLIC_API_URL || extra.apiUrl || 'http://localhost:8090';
const FAMILY_ID = 1;

// [TEST] Who the app acts as. Sign in with Apple replaces this before release.
let memberId = extra.testMemberId ?? 3;
export const setMemberId = (id) => { memberId = id; };
export const getMemberId = () => memberId;

async function call(method, path, body) {
  const res = await fetch(`${API_URL}/api/families/${FAMILY_ID}${path}`, {
    method,
    headers: { 'Content-Type': 'application/json', 'X-Member-ID': String(memberId) },
    body: body ? JSON.stringify(body) : undefined,
  });
  if (res.status === 204) return null;
  const data = await res.json().catch(() => null);
  if (!res.ok) throw new Error(data?.error ?? `HTTP ${res.status}`);
  return data;
}

// read returns { data, offline } and never throws.
async function read(path, fallback) {
  try {
    return { data: await call('GET', path), offline: false };
  } catch {
    return { data: fallback, offline: true };
  }
}

export const today = () => new Date().toISOString().slice(0, 10);

export const api = {
  family: () => read('', M.MOCK_FAMILY),
  leaderboard: () => read('/leaderboard', M.MOCK_LEADERBOARD),
  limits: () => read('/limits', M.MOCK_LIMITS),
  usage: (day = today()) => read(`/usage/${day}`, M.MOCK_USAGE),
  dares: () => read('/dares', M.MOCK_DARES),
  rewards: () => read('/rewards', M.MOCK_REWARDS),
  redemptions: () => read('/redemptions', M.MOCK_REDEMPTIONS),
  balance: (mid) => read(`/balance/${mid}`, { balance: 30 }),

  setLimit: (appliesTo, category, dailyMinutes) =>
    call('POST', '/limits', { applies_to: appliesTo, category, daily_minutes: dailyMinutes }),
  reportUsage: (category, minutes, day = today()) =>
    call('POST', '/usage', { day, category, minutes }),
  sendDare: (dare) => call('POST', '/dares', dare),
  answerDare: (id, accept) => call('POST', `/dares/${id}/${accept ? 'accept' : 'decline'}`),
  addReward: (title, cost) => call('POST', '/rewards', { title, cost }),
  redeem: (rewardId) => call('POST', `/rewards/${rewardId}/redeem`),
  decide: (redemptionId, approve) => call('POST', `/redemptions/${redemptionId}/${approve ? 'approve' : 'deny'}`),
};
