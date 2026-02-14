const { chromium } = require('playwright');

(async () => {
    console.log('Starting V2 AI mode test (long timeout)...');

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

        // Use AI mode (default)
        console.log('Using AI mode...');
        const textarea = await page.locator('textarea').first();
        await textarea.fill('Plan a trip from SFO to JFK next month');

        console.log('Clicking Start AI Planning button...');
        await page.locator('button:has-text("Start AI Planning")').click();

        console.log('Waiting for navigation (60s timeout due to LLM)...');
        try {
            await page.waitForURL('**/v2/plan/**', { timeout: 60000 });
            console.log('Navigated to execution page!');
        } catch (e) {
            console.log('Navigation timeout after 60s');
            console.log('Current URL:', page.url());
        }

        // Wait a bit more for content to render
        await page.waitForTimeout(3000);

        // Check page content
        const pageContent = await page.content();
        console.log('Page has blocks:', pageContent.includes('block_'));
        console.log('Page has flight:', pageContent.includes('Flight') || pageContent.includes('flight'));
        console.log('Page has select:', pageContent.includes('Select'));

        // Print relevant console messages
        console.log('\n=== RELEVANT CONSOLE MESSAGES ===');
        consoleMessages.forEach(msg => {
            if (msg.type === 'log' && (msg.text.includes('execution') || msg.text.includes('blueprint') || msg.text.includes('V2Context'))) {
                console.log(`[${msg.type}] ${msg.text}`);
            }
        });

        if (errors.length > 0) {
            console.log('\n=== ERRORS FOUND ===');
            errors.forEach(err => console.log('- ' + err));
        } else {
            console.log('\n=== NO CONSOLE ERRORS ===');
        }

        const title = await page.title();
        console.log('Page title:', title);

    } catch (err) {
        console.log('Test error:', err.message);
    } finally {
        await browser.close();
    }

    console.log('\nTest completed!');
})();
