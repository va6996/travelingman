import { test, expect } from '@playwright/test';

test.describe('Playground Page', () => {
  test.beforeEach(async ({ page }) => {
    // Listen for console errors
    page.on('console', msg => {
      if (msg.type() === 'error') {
        console.log('BROWSER ERROR:', msg.text());
      }
    });
    // Listen for page errors
    page.on('pageerror', error => {
      console.log('PAGE ERROR:', error.message);
    });
  });

  test('should load playground page', async ({ page }) => {
    await page.goto('http://localhost:5174/playground');
    
    // Wait for page to load
    await page.waitForTimeout(2000);
    
    // Take screenshot
    await page.screenshot({ path: 'test-results/playground-load.png', fullPage: true });
    
    // Check for header
    const header = page.locator('text=Blueprint Playground');
    await expect(header).toBeVisible({ timeout: 5000 });
  });

  test('should show blockly workspace', async ({ page }) => {
    await page.goto('http://localhost:5174/playground');
    await page.waitForTimeout(2000);
    
    // Check for blockly workspace
    const blockly = page.locator('.blockly-workspace');
    await expect(blockly).toBeVisible({ timeout: 5000 });
    
    await page.screenshot({ path: 'test-results/playground-blockly.png', fullPage: true });
  });

  test('should have toolbox categories', async ({ page }) => {
    await page.goto('http://localhost:5174/playground');
    await page.waitForTimeout(2000);
    
    // Check for toolbox
    const toolbox = page.locator('.blocklyToolboxDiv');
    await expect(toolbox).toBeVisible({ timeout: 5000 });
    
    await page.screenshot({ path: 'test-results/playground-toolbox.png', fullPage: true });
  });
});
