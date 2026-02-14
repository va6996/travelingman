const { chromium } = require('playwright');

(async () => {
    console.log('Starting V2 resume flow test...');

    const browser = await chromium.launch({ headless: true });
    const context = await browser.newContext();
    const page = await context.newPage();

    const errors = [];
    const consoleMessages = [];

    // Capture all console messages
    page.on('console', msg => {
        consoleMessages.push({ type: msg.type(), text: msg.text() });
        if (msg.type() === 'error') {
            errors.push(msg.text());
            console.log('Console Error:', msg.text());
        }
    });

    page.on('pageerror', err => {
        errors.push(err.message);
        console.log('Page Error:', err.message);
    });

    try {
        // Navigate to the V2 plan page directly
        console.log('Navigating to V2 plan page...');
        await page.goto('http://localhost:5175/v2/plan', { waitUntil: 'networkidle' });

        // Wait for the V2 plan page to load
        console.log('Waiting for V2 plan page...');
        await page.waitForSelector('text=Plan Your Trip', { timeout: 10000 });
        console.log('V2 plan page loaded!');

        // Toggle AI mode off
        console.log('Toggling AI mode off...');
        const isAiMode = await page.locator('text=AI Mode').first().isVisible().catch(() => false);
        if (isAiMode) {
            const toggleLabel = await page.locator('.chakra-switch').first();
            await toggleLabel.click();
            await page.waitForTimeout(1000);
        }

        // Find and fill manual inputs
        const allInputs = await page.locator('input[type="text"], input[type="number"], input:not([type="checkbox"])').all();
        console.log('Found', allInputs.length, 'text/number inputs');

        if (allInputs.length >= 3) {
            await allInputs[0].fill('San Francisco');
            await allInputs[1].fill('New York');
            await allInputs[2].fill('March 15-17, 2026');

            // Click the Start Planning button
            console.log('Clicking Start Planning button...');
            await page.locator('button:has-text("Start Planning")').click();

            // Wait for navigation to execution page
            console.log('Waiting for navigation...');
            await page.waitForURL('**/v2/plan/executing', { timeout: 15000 });
            console.log('Navigated to execution page!');
        } else {
            throw new Error('Not enough inputs found');
        }

        // Wait for execution to load
        await page.waitForTimeout(3000);

        // Check if we're on the execution page
        console.log('Checking execution page...');
        const pageContent = await page.content();
        
        // Look for flight selection or block elements
        const hasBlocks = pageContent.includes('block_') || pageContent.includes('Flight');
        const hasSelection = pageContent.includes('Select') || pageContent.includes('selection') || pageContent.includes('flight');
        console.log('Page has blocks:', hasBlocks);
        console.log('Page has selection UI:', hasSelection);

        // Try to find and click a selection option if available
        console.log('Looking for selection options...');
        const selectButtons = await page.locator('button:has-text("Select")').all();
        console.log('Found', selectButtons.length, 'select buttons');

        if (selectButtons.length > 0) {
            console.log('Clicking first select button...');
            await selectButtons[0].click();
            await page.waitForTimeout(2000);

            // Check if resume was triggered
            const resumeLog = consoleMessages.some(msg => msg.text.includes('resumeExecution') || msg.text.includes('API'));
            console.log('Resume API triggered:', resumeLog);
        }

        // Print all console messages
        console.log('\n=== ALL CONSOLE MESSAGES ===');
        consoleMessages.forEach(msg => {
            if (msg.type === 'log' || msg.type === 'error') {
                console.log(`[${msg.type}] ${msg.text}`);
            }
        });

        // Check for errors
        if (errors.length > 0) {
            console.log('\n=== ERRORS FOUND ===');
            errors.forEach(err => console.log('- ' + err));
        } else {
            console.log('\n=== NO ERRORS FOUND ===');
        }

        // Get page title for verification
        const title = await page.title();
        console.log('Page title:', title);

    } catch (err) {
        console.log('Test error:', err.message);
        console.log('\n=== ALL CONSOLE MESSAGES ===');
        consoleMessages.forEach(msg => {
            if (msg.type === 'log' || msg.type === 'error') {
                console.log(`[${msg.type}] ${msg.text}`);
            }
        });
    } finally {
        await browser.close();
    }

    console.log('\nTest completed!');
})();
