// [MOCK] data the app shows when the Screen Meter API can't be reached.
// Same shapes the Go API returns.

export const MOCK_FAMILY = {
  id: 1,
  name: '[MOCK] The Rivera Family',
  members: [
    { id: 1, family_id: 1, name: '[MOCK] Mom', role: 'parent', avatar: '🦊' },
    { id: 2, family_id: 1, name: '[MOCK] Dad', role: 'parent', avatar: '🐻' },
    { id: 3, family_id: 1, name: '[MOCK] Maya', role: 'kid', avatar: '🐬' },
    { id: 4, family_id: 1, name: '[MOCK] Leo', role: 'kid', avatar: '🦖' },
  ],
};

export const MOCK_LEADERBOARD = {
  week_start: '2026-12-07',
  rows: [
    { member_id: 4, name: '[MOCK] Leo', role: 'kid', avatar: '🦖', points: 40 },
    { member_id: 3, name: '[MOCK] Maya', role: 'kid', avatar: '🐬', points: 30 },
    { member_id: 1, name: '[MOCK] Mom', role: 'parent', avatar: '🦊', points: 30 },
    { member_id: 2, name: '[MOCK] Dad', role: 'parent', avatar: '🐻', points: 20 },
  ],
};

export const MOCK_LIMITS = [
  { id: 1, family_id: 1, set_by: 1, applies_to: 3, category: 'Social', daily_minutes: 60 },
  { id: 2, family_id: 1, set_by: 2, applies_to: 4, category: 'Games', daily_minutes: 45 },
  { id: 3, family_id: 1, set_by: 3, applies_to: 2, category: 'Social', daily_minutes: 45 },
  { id: 4, family_id: 1, set_by: 4, applies_to: 1, category: 'Social', daily_minutes: 30 },
];

export const MOCK_USAGE = [
  { member_id: 1, category: 'Social', minutes: 15 },
  { member_id: 2, category: 'Social', minutes: 45 },
  { member_id: 3, category: 'Social', minutes: 30 },
  { member_id: 4, category: 'Games', minutes: 45 },
];

export const MOCK_DARES = [
  {
    id: 1, family_id: 1, from_member: 3, to_member: 2, title: '[MOCK] No phone at dinner',
    category: 'Social', daily_minutes: 30, days: 3, points: 25, status: 'proposed', starts_on: '2026-12-11',
  },
];

export const MOCK_REWARDS = [
  { id: 2, family_id: 1, title: '[MOCK] Pick the movie', cost: 30, created_by: 1 },
  { id: 1, family_id: 1, title: '[MOCK] Ice cream trip', cost: 50, created_by: 1 },
  { id: 3, family_id: 1, title: '[MOCK] Stay up 30 min late', cost: 80, created_by: 1 },
];

export const MOCK_REDEMPTIONS = [];
