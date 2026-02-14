const { chromium } = require('playwright');

(async () => {
    console.log('Starting V2 flow test...');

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

        // Check if we're in AI mode or Manual mode
        const isAiMode = await page.locator('text=AI Mode').first().isVisible().catch(() => false);
        console.log('Is AI Mode:', isAiMode);

        // If AI mode, toggle it off by clicking the label
        if (isAiMode) {
            console.log('Toggling AI mode off...');
            const toggleLabel = await page.locator('.chakra-switch').first();
            const toggleVisible = await toggleLabel.isVisible();
            console.log('Toggle visible:', toggleVisible);
            
            if (toggleVisible) {
                await toggleLabel.click();
                await page.waitForTimeout(1000);
            }
        }

        // Check mode again
        const isManualMode = await page.locator('text=Manual Mode').first().isVisible().catch(() => false);
        console.log('Is Manual Mode:', isManualMode);

        // Try to find all input fields (excluding checkboxes)
        console.log('Looking for input fields...');
        const allInputs = await page.locator('input[type="text"], input[type="number"], input:not([type="checkbox"])').all();
        console.log('Found', allInputs.length, 'text/number inputs');

        // Print all input placeholders
        for (let i = 0; i < allInputs.length; i++) {
            const placeholder = await allInputs[i].getAttribute('placeholder');
            console.log(`  Input ${i}: placeholder="${placeholder}"`);
        }

        // Enter manual inputs if in manual mode and we have enough inputs
        if (isManualMode && allInputs.length >= 3) {
            console.log('Entering manual inputs...');
            await allInputs[0].fill('San Francisco');
            await allInputs[1].fill('New York');
            await allInputs[2].fill('March 15-17, 2026');

            // Click the Start Planning button
            console.log('Clicking Start Planning button...');
            await page.locator('button:has-text("Start Planning")').click();

            // Wait for navigation to execution page
            console.log('Waiting for navigation...');
            try {
                await page.waitForURL('**/v2/plan/executing', { timeout: 15000 });
                console.log('Navigated to execution page!');
            } catch (e) {
                console.log('Navigation timeout, checking current URL...');
                console.log('Current URL:', page.url());
            }
        } else {
            // Use AI mode instead
            console.log('Using AI mode...');
            const textarea = await page.locator('textarea').first();
            const textareaVisible = await textarea.isVisible();
            console.log('Textarea visible:', textareaVisible);
            
            if (textareaVisible) {
                await textarea.fill('Plan a trip from San Francisco to New York');

                // Click the Start AI Planning button
                console.log('Clicking Start AI Planning button...');
                const button = page.locator('button:has-text("Start AI Planning")');
                const buttonVisible = await button.isVisible();
                console.log('Button visible:', buttonVisible);
                
                if (buttonVisible) {
                    await button.click();
                    console.log('Button clicked');

                    // Wait for navigation
                    console.log('Waiting for navigation...');
                    try {
                        await page.waitForURL('**/v2/plan/executing', { timeout: 15000 });
                        console.log('Navigated to execution page!');
                    } catch (e) {
                        console.log('Navigation timeout, checking current URL...');
                        console.log('Current URL:', page.url());
                        
                        // Check if there's an error toast
                        const toast = await page.locator('[class*="toast"]').first().isVisible().catch(() => false);
                        console.log('Toast visible:', toast);
                    }
                }
            }
        }

        // Wait for execution to load
        await page.waitForTimeout(3000);

        // Print all console messages
        console.log('\n=== ALL CONSOLE MESSAGES ===');
        consoleMessages.forEach(msg => {
            console.log(`[${msg.type}] ${msg.text}`);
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
            console.log(`[${msg.type}] ${msg.text}`);
        });
    } finally {
        await browser.close();
    }

    console.log('\nTest completed!');
})();
