---
name: playwright-ui-testing
description: Use Playwright MCP to automate UI testing. The AI agent controls a browser to test the Travelingman UI.
---

# Playwright MCP UI Testing

This skill enables the AI agent to control a browser via Playwright MCP to automate UI testing for the Travelingman application.

## Prerequisites

1. Playwright MCP server configured in `.cursor/mcp.json`
2. Dev server running at `http://localhost:5173`
3. Backend server running at `http://localhost:8081`

## Available MCP Tools

When Playwright MCP is connected, these tools are available:

- `playwright_navigate` - Navigate to a URL
- `playwright_click` - Click on an element
- `playwright_type` - Type text into an input
- `playwright_snapshot` - Get accessibility snapshot of current page
- `playwright_screenshot` - Take a screenshot
- `playwright_evaluate` - Execute JavaScript in the browser
- `playwright_wait` - Wait for an element or condition

## Testing Workflow

### 1. Start the Application

```bash
# Terminal 1: Start backend
cd /Users/vinayak/travelingman && ./server

# Terminal 2: Start frontend
cd /Users/vinayak/travelingman/ui && npm run dev
```

### 2. Use MCP Tools to Test

When asked to test UI, use these steps:

1. **Navigate to the app**
   ```
   Use playwright_navigate to go to http://localhost:5173
   ```

2. **Take a snapshot to understand the page**
   ```
   Use playwright_snapshot to get the accessibility tree
   ```

3. **Interact with elements**
   ```
   Use playwright_click and playwright_type to interact
   ```

4. **Verify results**
   ```
   Use playwright_snapshot or playwright_screenshot to verify
   ```

## Example Test Scenarios

### Test: Homepage Loads
```
1. Navigate to http://localhost:5173
2. Take snapshot
3. Verify main elements are present
```

### Test: Search Flow
```
1. Navigate to http://localhost:5173
2. Click on search input
3. Type "New York"
4. Click search button
5. Wait for results
6. Verify results are displayed
```

### Test: Create Itinerary
```
1. Navigate to http://localhost:5173
2. Click "New Itinerary" button
3. Fill in destination field
4. Select dates
5. Click "Create"
6. Verify itinerary was created
```

## Best Practices

1. **Use accessibility snapshots over screenshots** - They're more reliable and LLM-friendly
2. **Wait for elements** - Use playwright_wait before interacting
3. **Handle dynamic content** - Take multiple snapshots to verify state changes
4. **Test user flows** - Focus on real user journeys, not individual components

## Generating Playwright Tests

After testing interactively, you can generate permanent E2E tests:

1. Test the flow using MCP tools
2. Document the steps taken
3. Create a `.spec.ts` file in `ui/e2e/`
4. Write the test using Playwright's API

## Troubleshooting

- **MCP not connected**: Restart Cursor/IDE and verify `.cursor/mcp.json` exists
- **Browser not launching**: Run `npx playwright install` to install browsers
- **Timeout errors**: Increase wait times or check if server is running
- **Element not found**: Take a snapshot to see current page state
