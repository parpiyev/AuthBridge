import { expect, request } from '@playwright/test';

const MAILPIT_URL = 'http://localhost:8025';

type SearchResultType = { messages: { ID: string }[] };
type LetterType = { Subject: string; Text: string };

// Mailpit is shared with development, so letters are looked up by their recipient and never deleted.
async function fetchLetters(email: string): Promise<LetterType[]> {
  const api = await request.newContext({ baseURL: MAILPIT_URL });
  const found = await api.get('/api/v1/search', { params: { query: `to:"${email}"` } });
  const { messages } = (await found.json()) as SearchResultType;
  const letters = await Promise.all(
    messages.map(async ({ ID }) => (await api.get(`/api/v1/message/${ID}`)).json()),
  );
  await api.dispose();

  return letters as LetterType[];
}

// The newest letter to this address, once there are as many as expected.
export async function waitForLetter(email: string, expectedCount = 1): Promise<LetterType> {
  await expect
    .poll(async () => (await fetchLetters(email)).length, { message: `letters to ${email}` })
    .toBe(expectedCount);

  return (await fetchLetters(email))[0];
}

export async function readCode(email: string, expectedCount?: number): Promise<string> {
  const { Text } = await waitForLetter(email, expectedCount);

  return /^\d{6}$/m.exec(Text)![0];
}

export async function readResetLink(email: string, expectedCount?: number): Promise<string> {
  const { Text } = await waitForLetter(email, expectedCount);

  return /\S+\/reset-password#token=\S+/.exec(Text)![0];
}
