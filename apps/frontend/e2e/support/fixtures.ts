import { randomBytes, randomUUID } from 'node:crypto';
import { setTimeout as wait } from 'node:timers/promises';
import { type Browser, type BrowserType, type Page, test as base } from '@playwright/test';

export { expect } from '@playwright/test';
export { uz as texts } from '../../src/i18n/uz.ts';

function createClientHeaders() {
  return { 'X-Forwarded-For': `10.${[...randomBytes(3)].join('.')}` };
}

const LAUNCH_ATTEMPTS = 3;
const LAUNCH_TIMEOUT_MS = 6_000;

// On macOS, Chrome now and then locks up inside the system's App Nap call while it starts, before any page is
// open. Such a browser is replaced; the tests themselves are never repeated.
async function launchBrowser(browserType: BrowserType, channel: string | undefined) {
  for (let attempt = 1; attempt <= LAUNCH_ATTEMPTS; attempt += 1) {
    const browser = await browserType
      .launch({ channel, timeout: LAUNCH_TIMEOUT_MS })
      .catch(() => null);
    const context = await Promise.race([browser?.newContext(), wait(LAUNCH_TIMEOUT_MS, null)]);

    if (browser && context) {
      await context.close();

      return browser;
    }

    console.warn(`Chrome did not start, attempt ${attempt} of ${LAUNCH_ATTEMPTS}`);
    // A locked browser may never answer, so nobody waits for it.
    browser?.close().catch(() => undefined);
  }

  throw new Error('Chrome does not start');
}

// Attempts are limited by address, so every test comes from its own one.
export const test = base.extend({
  browser: [
    async ({ playwright, channel }, use) => {
      const browser = await launchBrowser(playwright.chromium, channel);
      await use(browser);
      await browser.close();
    },
    { scope: 'worker' },
  ],
  // Playwright requires the braces of an empty pattern.
  // eslint-disable-next-line no-empty-pattern
  extraHTTPHeaders: async ({}, use) => {
    await use(createClientHeaders());
  },
});

export type PersonType = { fullName: string; email: string; password: string };

export function createPerson(): PersonType {
  const id = randomUUID().slice(0, 12);

  return { fullName: `Aziza ${id}`, email: `${id}@qa.example`, password: `koʻprik ${id}` };
}

// Another phone or computer: nothing is shared with the page of the test.
export async function openOtherDevice(browser: Browser): Promise<Page> {
  const context = await browser.newContext({ extraHTTPHeaders: createClientHeaders() });

  return context.newPage();
}
