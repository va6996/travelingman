const { chromium } = require('playwright');

(async () => {
    console.log('Starting V2 AI mode test...');

    const browser = await chromium.launch({ headless: true });
    const context = await browser.newContext();
    const page = await context.newPage();

    const errors = [];
    const consoleMessages = [];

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
        console.log('Navigating to V2 plan page...');
        await page.goto('http://localhost:5175/v2/plan', { waitUntil: 'networkidle' });

        console.log('Waiting for V2 plan page...');
        await page.waitForSelector('text=Plan Your Trip', { timeout: 10000 });
        console.log('V2 plan page loaded!');

        // Check if we're in AI mode
        const isAiMode = await page.locator('text=AI Mode Active').first().isVisible().catch(() => false);
        console.log('Is AI Mode:', isAiMode);

        if (isAiMode) {
            console.log('Using AI mode...');
            const textarea = await page.locator('textarea').first();
            await textarea.fill('Plan a trip from San Francisco to New York');

            console.log('Clicking Start AI Planning button...');
            await page.locator('button:has-text("Start AI Planning")').click();

            console.log('Waiting for navigation...');
            try {
                await page.waitForURL('**/v2/plan/**', { timeout: 30000 });
                console.log('Navigated to execution page!');
            } catch (e) {
                console.log('Navigation timeout, current URL:', page.url());
            }
        }

        await page.waitForTimeout(3000);

        // Print relevant console messages
        console.log('\n=== RELEVANT CONSOLE MESSAGES ===');
        consoleMessages.forEach(msg => {
            if (msg.type === 'log' || msg.type === 'error') {
                console.log(`[${msg.type}] ${msg.text}`);
            }
        });

        if (errors.length > 0) {
            console.log('\n=== ERRORS FOUND ===');
            errors.forEach(err => console.log('- ' + err));
        } else {
            console.log('\n=== NO ERRORS FOUND ===');
        }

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
