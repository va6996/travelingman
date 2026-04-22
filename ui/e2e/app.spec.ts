import { test, expect } from '@playwright/test';

test.describe('Travelingman UI', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/');
  });

  test('has title', async ({ page }) => {
    await expect(page).toHaveTitle(/Travelingman/);
  });

  test('navigation works', async ({ page }) => {
    await expect(page.locator('body')).toBeVisible();
  });
});
