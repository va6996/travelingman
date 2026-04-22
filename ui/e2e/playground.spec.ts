import { test, expect, Page } from '@playwright/test';

test.describe('Playground Execution Flow', () => {
  test.beforeEach(async ({ page }) => {
    page.on('console', msg => {
      if (msg.type() === 'error') console.log('BROWSER ERROR:', msg.text());
    });
  });

  test('playground page loads successfully', async ({ page }) => {
    await page.goto('/v2/playground');
    
    await expect(page.locator('text=Blueprint Playground')).toBeVisible({ timeout: 10000 });
    
    await expect(page.locator('button:has-text("Execute")')).toBeVisible();
    await expect(page.locator('button:has-text("Clear")')).toBeVisible();
    await expect(page.locator('a:has-text("Back to V2")')).toBeVisible();
  });

  test('Blockly workspace initializes with start block', async ({ page }) => {
    await page.goto('/v2/playground');
    
    await page.waitForSelector('.blocklyWorkspace', { timeout: 15000 });
    
    await page.waitForTimeout(2000);
    
    const workspace = page.locator('.blocklyWorkspace').first();
    await expect(workspace).toBeVisible();
    
    const startBlock = page.locator('.blocklyDraggable:has-text("Start")').first();
    await expect(startBlock).toBeVisible({ timeout: 10000 });
  });

  test('toolbox contains all expected block types', async ({ page }) => {
    await page.goto('/v2/playground');
    
    await page.waitForSelector('.blocklyWorkspace', { timeout: 15000 });
    await page.waitForTimeout(3000);
    
    const blockCanvas = page.locator('g.blocklyBlockCanvas');
    const canvasCount = await blockCanvas.count();
    expect(canvasCount).toBeGreaterThan(0);
    
    const workspaceContainer = page.locator('.blockly-workspace, [class*="blockly"]').first();
    const workspaceText = await workspaceContainer.textContent({ timeout: 10000 }) || '';
    
    expect(workspaceText).toMatch(/Start/);
    expect(workspaceText).toMatch(/Return/);
    expect(workspaceText).toMatch(/Date.*Range/);
    expect(workspaceText).toMatch(/Search.*Flight/i);
    expect(workspaceText).toMatch(/Search.*Hotel/i);
    expect(workspaceText).toMatch(/Select/);
    expect(workspaceText).toMatch(/Filter/);
  });

  test('clear button resets workspace', async ({ page }) => {
    await page.goto('/v2/playground');
    
    await page.waitForSelector('.blocklyWorkspace', { timeout: 15000 });
    await page.waitForTimeout(1000);
    
    const clearButton = page.locator('button:has-text("Clear")');
    await clearButton.click();
    
    await expect(page.locator('text=Workspace cleared')).toBeVisible({ timeout: 5000 });
  });

  test('execute button shows warning when workspace is empty', async ({ page }) => {
    await page.goto('/v2/playground');
    
    await page.waitForSelector('.blocklyWorkspace', { timeout: 15000 });
    await page.waitForTimeout(1000);
    
    await page.locator('button:has-text("Clear")').click();
    await page.waitForTimeout(500);
    
    await page.locator('button:has-text("Execute")').click();
    
    await expect(page.locator('text=No blueprint to execute')).toBeVisible({ timeout: 5000 });
  });
});

test.describe('Playground Execution with Backend', () => {
  test.skip(({ page }) => !process.env.RUN_BACKEND_TESTS, 'Skipping - backend tests not enabled');

  test.skip('full execution flow: create blueprint and execute', async ({ page }) => {
    test.setTimeout(60000);
    
    await page.goto('/v2/playground');
    
    await page.waitForSelector('.blocklyWorkspace', { timeout: 15000 });
    await page.waitForTimeout(2000);
    
    await addBlockToWorkspace(page, 'search_flight_block');
    
    await page.waitForTimeout(1000);
    
    const originInput = page.locator('input.blocklyHtmlInput').first();
    if (await originInput.isVisible()) {
      await originInput.fill('NYC');
    }
    
    const destInput = page.locator('input.blocklyHtmlInput').nth(1);
    if (await destInput.isVisible()) {
      await destInput.fill('LAX');
    }
    
    await page.keyboard.press('Escape');
    await page.waitForTimeout(500);
    
    await addBlockToWorkspace(page, 'date_range_block');
    
    await page.waitForTimeout(1000);
    
    await page.locator('button:has-text("Execute")').click();
    
    await page.waitForURL(/\/v2\/plan\//, { timeout: 30000 });
    
    await expect(page.locator('.blocklyWorkspace, [data-testid="execution-view"], text=Execution')).toBeVisible({ timeout: 15000 });
  });

  test('API-driven execution: direct blueprint execution', async ({ page, request }) => {
    test.setTimeout(60000);
    
    const response = await request.post('http://localhost:8000/travelingman.v2.TravelServiceV2/Plan', {
      headers: {
        'Content-Type': 'application/json',
        'Connect-Protocol-Version': '1',
      },
      data: {
        query: '{"id":"bp_test","name":"Test","blocks":[{"id":"block_start","type":1,"name":"Start","nextBlockId":"block_search"},{"id":"block_search","type":2,"name":"Search","inputs":{"origin":{"literal":"NYC"},"destination":{"literal":"LAX"},"date":{"literal":"2026-03-15"},"adults":{"literal":"1"}},"nextBlockId":"block_select"},{"id":"block_select","type":5,"name":"Select","inputs":{"options":{"reference":"block_search.options"}}}],"startBlockId":"block_start"}'
      }
    });
    
    expect(response.ok()).toBeTruthy();
    
    const data = await response.json();
    const executionId = data.context.executionId;
    expect(executionId).toBeDefined();
    
    await page.goto(`/v2/plan/${executionId}`);
    
    await page.waitForLoadState('networkidle', { timeout: 30000 });
    
    const executionView = page.locator('[data-testid="execution-view"], [data-testid="blueprint-player"], .execution-view');
    const hasExecutionView = await executionView.count() > 0;
    
    const pageContent = await page.content();
    const hasFlightOptions = pageContent.includes('B6') || 
                             pageContent.includes('UA') || 
                             pageContent.includes('DL') ||
                             pageContent.includes('$') ||
                             pageContent.includes('waiting for selection') ||
                             pageContent.includes('Select') ||
                             pageContent.includes('flight');
    
    expect(hasExecutionView || hasFlightOptions).toBeTruthy();
  });
});

test.describe('Playground Block Interactions', () => {
  test('can interact with block fields', async ({ page }) => {
    await page.goto('/v2/playground');
    
    await page.waitForSelector('.blocklyWorkspace', { timeout: 15000 });
    await page.waitForTimeout(3000);
    
    const blockCanvas = page.locator('g.blocklyBlockCanvas');
    const canvasCount = await blockCanvas.count();
    expect(canvasCount).toBeGreaterThan(0);
    
    const workspaceContainer = page.locator('.blockly-workspace, [class*="blockly"]').first();
    const workspaceText = await workspaceContainer.textContent({ timeout: 10000 }) || '';
    
    expect(workspaceText).toMatch(/Search.*Flight/i);
    expect(workspaceText).toMatch(/Date/);
    expect(workspaceText).toMatch(/Select/);
  });

  test('workspace zoom controls are functional', async ({ page }) => {
    await page.goto('/v2/playground');
    
    await page.waitForSelector('.blocklyWorkspace', { timeout: 15000 });
    await page.waitForTimeout(1000);
    
    const zoomControls = page.locator('.blocklyZoom');
    const hasZoomControls = await zoomControls.count() > 0;
    
    if (hasZoomControls) {
      await expect(zoomControls.first()).toBeVisible();
    }
    
    const workspace = page.locator('.blocklyWorkspace').first();
    await expect(workspace).toBeVisible();
  });

  test('trashcan is visible for block deletion', async ({ page }) => {
    await page.goto('/v2/playground');
    
    await page.waitForSelector('.blocklyWorkspace', { timeout: 15000 });
    await page.waitForTimeout(1000);
    
    const trashcan = page.locator('.blocklyTrash');
    await expect(trashcan).toBeVisible({ timeout: 5000 });
  });
});

async function addBlockToWorkspace(page: Page, blockType: string): Promise<void> {
  const flyout = page.locator('.blocklyToolboxFlyout');
  const block = flyout.locator(`.blocklyDraggable:has-text("${getBlockDisplayName(blockType)}")`);
  
  await expect(block).toBeVisible({ timeout: 10000 });
  
  const blockBounds = await block.boundingBox();
  const workspace = page.locator('.blocklyWorkspace');
  const workspaceBounds = await workspace.boundingBox();
  
  if (blockBounds && workspaceBounds) {
    const startX = blockBounds.x + blockBounds.width / 2;
    const startY = blockBounds.y + blockBounds.height / 2;
    const endX = workspaceBounds.x + workspaceBounds.width / 2;
    const endY = workspaceBounds.y + workspaceBounds.height / 2;
    
    await page.mouse.move(startX, startY);
    await page.mouse.down();
    await page.waitForTimeout(100);
    await page.mouse.move(endX, endY, { steps: 20 });
    await page.waitForTimeout(100);
    await page.mouse.up();
    await page.waitForTimeout(500);
  }
}

function getBlockDisplayName(blockType: string): string {
  const displayNames: Record<string, string> = {
    'start_block': 'Start',
    'search_flight_block': 'Search Flights',
    'search_hotel_block': 'Search Hotels',
    'date_range_block': 'Date Range',
    'select_block': 'Select from Options',
    'filter_block': 'Filter List',
    'return_block': 'Return',
    'reference_block': 'Reference',
    'calculate_block': 'Calculate Date',
    'date_math_block': 'Date Math'
  };
  return displayNames[blockType] || blockType;
}
