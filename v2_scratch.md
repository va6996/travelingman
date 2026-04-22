# V2 Scratch - Blueprint Playground Implementation

## Overview

This document captures the implementation details, decisions, and current state of the Blueprint Playground feature.

## Architecture

### Technology Stack
- **Blockly** (via react-blockly) - Visual programming editor, same library used by Scratch
- **React + TypeScript** - UI framework
- **Chakra UI** - Component library
- **Playwright** - E2E testing

### File Structure

```
ui/src/playground/
├── index.ts                 # Module exports
├── Playground.tsx           # Main page component
├── BlocklyWorkspace.tsx     # Blockly workspace wrapper
├── styles.css               # Custom Blockly styles
└── blocks/
    ├── index.ts             # Block module exports
    ├── definitions.ts       # Custom Blockly block definitions
    ├── toolbox.ts           # Toolbox configuration
    └── generator.ts         # Blueprint JSON generator

ui/e2e/playground.spec.ts    # Playwright tests
```

## Custom Blocks

### Block Types

| Block | Type ID | Color | Description |
|-------|---------|-------|-------------|
| Start | `start_block` | Yellow (45) | Entry point, auto-created, non-deletable |
| Date Range | `date_range_block` | Yellow (45) | Flexible date specification with dropdown |
| Search Flights | `search_flight_block` | Blue (210) | Flight search with origin/dest/date/class |
| Search Hotels | `search_hotel_block` | Purple (270) | Hotel search with location/dates/rating |
| Select | `select_block` | Green (120) | User selection from options |
| Calculate | `calculate_block` | Orange (30) | Date math operations |
| Filter | `filter_block` | Teal (180) | List filtering with dropdowns |
| Return | `return_block` | Gray (160) | End execution |

### Block Definitions (definitions.ts)

```typescript
// Example: Date Range Block
{
  type: 'date_range_block',
  message0: 'Date Range',
  message1: 'Type: %1',
  args1: [{
    type: 'field_dropdown',
    name: 'RANGE_TYPE',
    options: [
      ['Specific Date', 'specific'],
      ['Date Range', 'range'],
      ['Weekend in Month', 'weekend_month'],
      ['Any Weekend', 'any_weekend'],
      ['Flexible (±days)', 'flexible'],
    ],
  }],
  message2: 'Start: %1  End: %2',
  args2: [
    { type: 'field_input', name: 'START_DATE', text: '2026-04-01' },
    { type: 'field_input', name: 'END_DATE', text: '2026-04-30' },
  ],
  colour: 45,
  previousStatement: null,
  nextStatement: null,
}
```

### Filter Block with Dropdowns

```typescript
{
  type: 'filter_block',
  message0: 'Filter List',
  message1: 'List: %1',
  args1: [
    { type: 'field_input', name: 'LIST_REF', text: 'previous.options' },
  ],
  message2: 'Field: %1  Op: %2  Value: %3',
  args2: [
    {
      type: 'field_dropdown',
      name: 'FIELD',
      options: [
        ['Price', 'price'],
        ['Duration', 'duration'],
        ['Rating', 'rating'],
        ['Stops', 'stops'],
      ],
    },
    {
      type: 'field_dropdown',
      name: 'OPERATOR',
      options: [
        ['<', 'lt'],
        ['<=', 'lte'],
        ['>', 'gt'],
        ['>=', 'gte'],
        ['=', 'eq'],
      ],
    },
    { type: 'field_number', name: 'THRESHOLD', value: 500 },
  ],
  colour: 180,
  previousStatement: null,
  nextStatement: null,
}
```

## Toolbox Configuration

Simple single-category toolbox that shows all blocks at once:

```typescript
const toolboxConfig = {
  kind: 'categoryToolbox',
  contents: [
    {
      kind: 'category',
      name: 'Blocks',
      colour: '#4C97FF',
      expanded: true,
      contents: [
        { kind: 'block', type: 'start_block' },
        { kind: 'block', type: 'date_range_block' },
        { kind: 'block', type: 'search_flight_block' },
        { kind: 'block', type: 'search_hotel_block' },
        { kind: 'block', type: 'select_block' },
        { kind: 'block', type: 'calculate_block' },
        { kind: 'block', type: 'filter_block' },
        { kind: 'block', type: 'return_block' },
      ],
    },
  ],
};
```

## Key Implementation Details

### 1. Block Initialization Timing

Blocks must be initialized before the workspace tries to create them. Solution: Initialize on module load:

```typescript
// In BlocklyWorkspace.tsx
import { initializeBlocks } from './blocks';

// Initialize blocks immediately on module load
initializeBlocks();
```

### 2. Workspace Height Fix

The workspace container had height: 0 initially. Fixed with:

```typescript
// In BlocklyWorkspace.tsx
useEffect(() => {
    const container = containerRef.current;
    if (!container) return;

    const resizeObserver = new ResizeObserver(() => {
        if (workspaceRef.current) {
            Blockly.svgResize(workspaceRef.current);
        }
    });

    resizeObserver.observe(container);
    return () => resizeObserver.disconnect();
}, []);
```

And CSS:
```css
.blockly-workspace {
  width: 100% !important;
  height: 100% !important;
  min-height: 400px;
}
```

### 3. Flyout Visibility

Flyout wasn't showing by default. Fixed with:

1. CSS to force display:
```css
.blocklyToolboxFlyout {
  display: block !important;
}
```

2. Auto-click category on load:
```typescript
useEffect(() => {
    const timer = setTimeout(() => {
        const categoryElement = document.querySelector('.blocklyToolboxCategory') as HTMLElement;
        if (categoryElement) {
            categoryElement.click();
        }
    }, 500);

    return () => clearTimeout(timer);
}, []);
```

### 4. Start Block Auto-Creation

Create a non-deletable, non-movable start block on workspace inject:

```typescript
const handleInject = useCallback((workspace: Blockly.WorkspaceSvg) => {
    workspaceRef.current = workspace;
    
    if (!startBlockCreated.current) {
        try {
            const block = workspace.newBlock('start_block');
            block.initSvg();
            block.render();
            const xy = new Blockly.utils.Coordinate(50, 50);
            block.moveTo(xy);
            block.setDeletable(false);
            block.setMovable(false);
            startBlockCreated.current = true;
        } catch (err) {
            console.error('Failed to create start block:', err);
        }
    }
}, []);
```

### 5. Vertical Block Layout

Blocks use multiple `messageN` properties instead of `inputsInline: true`:

```typescript
{
  message0: 'Search Flights',
  message1: 'Origin: %1  Destination: %2',
  args1: [...],
  message2: 'Date: %1',
  args2: [...],
  // No inputsInline: true
}
```

## Blueprint Generator

The generator converts Blockly workspace to Blueprint JSON:

```typescript
export function generateBlueprint(workspace: Blockly.Workspace): GeneratedBlueprint {
  const blocks = workspace.getTopBlocks(true);
  const startBlock = blocks.find((b) => b.type === 'start_block');

  if (!startBlock) {
    return { id: '', name: '', description: '', blocks: [], startBlockId: '' };
  }

  const generatedBlocks: GeneratedBlock[] = [];
  let currentBlock: Blockly.Block | null = startBlock;

  while (currentBlock) {
    const generatedBlock: GeneratedBlock = {
      id: currentBlock.id,
      type: getBlockType(currentBlock.type),
      name: currentBlock.type.replace('_block', ''),
      inputs: extractBlockInputs(currentBlock),
      outputs: getBlockOutputs(currentBlock),
    };

    // Get next block from connection
    const nextConn = currentBlock.nextConnection;
    if (nextConn?.targetConnection) {
      generatedBlock.nextBlockId = nextConn.targetConnection.getSourceBlock().id;
    }

    generatedBlocks.push(generatedBlock);
    currentBlock = nextConn?.targetConnection?.getSourceBlock() || null;
  }

  return {
    id: `blueprint-${Date.now()}`,
    name: 'Generated Blueprint',
    blocks: generatedBlocks,
    startBlockId: startBlock.id,
  };
}
```

## Issues Encountered & Solutions

### Issue 1: Blocks not showing in flyout
- **Cause**: CSS `display: none` on flyout
- **Solution**: Added CSS `display: block !important`

### Issue 2: Workspace height 0
- **Cause**: No explicit height on container
- **Solution**: ResizeObserver + explicit CSS min-height

### Issue 3: Block redefinition warnings
- **Cause**: Blocks initialized multiple times (React strict mode)
- **Solution**: Guard flag in initializeBlocks()

### Issue 4: 404 for delete.mp3
- **Cause**: Blockly trying to load sound files
- **Solution**: Set `sounds: false` in workspace config

### Issue 5: input_value blocks not rendering
- **Cause**: Complex block definitions with value inputs
- **Solution**: Simplified to use field_input instead of input_value for now

## Playwright Tests

```typescript
test('all blocks shown automatically on load', async ({ page }) => {
  await page.goto('http://localhost:5173/playground');
  await page.waitForTimeout(3000);
  
  const flyoutText = await page.locator('.blocklyToolboxFlyout').textContent();
  
  expect(flyoutText).toContain('Start');
  expect(flyoutText).toContain('Date Range');
  expect(flyoutText).toContain('Search Flights');
  // ... etc
});
```

## Route Configuration

In `App.tsx`:
```typescript
<Route 
  path="/playground" 
  element={
    <DndProvider backend={HTML5Backend}>
      <Playground />
    </DndProvider>
  } 
/>
```

Note: Playground is outside V2Provider as it manages its own state.

## Future Improvements

1. **Value Connections**: Allow Date Range block to connect to Search blocks' date fields
2. **Variable References**: Better handling of `previous.options` references
3. **Save/Load**: Persist blueprints to localStorage or backend
4. **Execution Integration**: Connect to TravelServiceV2 Plan API
5. **Block Validation**: Ensure required fields are filled before execution

## API Integration

The playground generates a blueprint JSON that should be sent to the Plan API:

```typescript
const handleExecute = async () => {
    const blueprintJson = JSON.stringify(blueprint);
    const response = await client.plan({ query: blueprintJson });
    // Handle response...
};
```

## References

- [Blockly Documentation](https://developers.google.com/blockly)
- [react-blockly](https://github.com/nicktickner/react-blockly)
- [Scratch GUI](https://github.com/scratchfoundation/scratch-gui)
- [Blockly Block Definitions](https://developers.google.com/blockly/guides/create-custom-blocks/define-blocks)

---

## Value Connection Blocks (Updated)

### New Block Types

#### Date Range Block (Output Block)
- **Type**: `date_range_block`
- **Output**: `DateRange` - can be connected to date input fields
- **Fields**: Type dropdown (Specific Date, Date Range, Weekend in Month, etc.), Start/End dates

#### Reference Block (Output Block)
- **Type**: `reference_block`
- **Output**: `Reference` - can be connected to any input expecting a reference
- **Fields**: 
  - Block dropdown: Previous Block, Start Block, Last Flight Search, Last Hotel Search
  - Field dropdown: Arrival Date, Departure Date, Check-in Date, Check-out Date, Options, Selection

### Updated Search Flights Block
```typescript
{
  type: 'search_flight_block',
  message2: 'Date: %1',
  args2: [
    { type: 'input_value', name: 'DATE', check: ['DateRange', 'Reference'] },
  ],
}
```
- Date field now accepts a **Date Range** or **Reference** block connection
- No default text value - must connect a block

### Updated Search Hotels Block
```typescript
{
  type: 'search_hotel_block',
  message2: 'Check-in: %1',
  args2: [
    { type: 'input_value', name: 'CHECK_IN', check: ['DateRange', 'Reference'] },
  ],
  message3: 'Check-out: %1',
  args3: [
    { type: 'input_value', name: 'CHECK_OUT', check: ['DateRange', 'Reference'] },
  ],
}
```
- Check-in and Check-out fields accept Date Range or Reference blocks
- Can reference flight arrival date: `Reference -> Previous Block -> Arrival Date`

### Usage Examples

1. **Specific Date Range for Flight Search**:
   ```
   [Date Range: Type=Date Range, Start=2026-04-01, End=2026-04-30]
           |
           v
   [Search Flights: Origin=NYC, Destination=LAX, Date=<connected>]
   ```

2. **Hotel Check-in Based on Flight Arrival**:
   ```
   [Search Flights] --> [Reference: Previous Block -> Arrival Date]
                                       |
                                       v
                          [Search Hotels: Check-in=<connected>]
   ```

3. **Filter and Select**:
   ```
   [Reference: Last Flight Search -> Options]
                    |
                    v
   [Filter List: List=<connected>, Field=Price, Op=<, Value=500]
                    |
                    v
   [Select from Options: Options=<connected>]
   ```

### Generator Updates

The generator now extracts connected value blocks:

```typescript
function extractConnectedValue(block: Blockly.Block, inputName: string) {
  const input = block.getInput(inputName);
  if (input?.connection?.targetConnection) {
    const connectedBlock = input.connection.targetConnection.getSourceBlock();
    if (connectedBlock.type === 'date_range_block') {
      return {
        dateRange: {
          type: 'literal',
          rangeType: connectedBlock.getFieldValue('RANGE_TYPE'),
          startDate: connectedBlock.getFieldValue('START_DATE'),
          endDate: connectedBlock.getFieldValue('END_DATE'),
        }
      };
    } else if (connectedBlock.type === 'reference_block') {
      return {
        reference: `${blockRef}.${fieldRef}`,
        dateRange: { type: 'reference', reference: `...` }
      };
    }
  }
}
```

### Block Outputs

Blocks now define their outputs so other blocks can reference them:

| Block | Outputs |
|-------|---------|
| Search Flights | `options`, `arrival_date`, `departure_date` |
| Search Hotels | `options`, `check_in`, `check_out` |
| Select | `selection` |
| Calculate | `result` |
| Filter | `filtered` |
| Date Range | `date_range` |
| Reference | `referenced_value` |


---

## Backend: Skip LLM for Manual Blueprints

### Problem
When a blueprint is created manually in the playground, it shouldn't go through the LLM intent generation. The current flow:
```
Playground -> Plan API -> IntentAgent.PlanNewTrip -> GenerateIntent (LLM) -> ExecuteIntent
```

### Solution
Detect if the query is already a Blueprint JSON and skip the LLM step:

```go
func (a *IntentAgent) PlanNewTrip(ctx context.Context, query string) (*pb_v2.ExecutionContext, *pb_v2.Blueprint, error) {
    log.Infof(ctx, "IntentAgent: Planning new trip for: %s", query)

    // Check if query is already a Blueprint JSON
    if strings.HasPrefix(strings.TrimSpace(query), "{") && strings.Contains(query, "\"blocks\"") {
        return a.ExecuteBlueprint(ctx, query)
    }

    // Otherwise, go through LLM intent generation
    intent, err := a.GenerateIntent(ctx, query)
    if err != nil {
        return nil, nil, err
    }

    return a.ExecuteIntent(ctx, intent)
}

func (a *IntentAgent) ExecuteBlueprint(ctx context.Context, blueprintJson string) (*pb_v2.ExecutionContext, *pb_v2.Blueprint, error) {
    log.Infof(ctx, "IntentAgent: Executing manual blueprint")

    // Parse the blueprint JSON
    blueprint := &pb_v2.Blueprint{}
    if err := protojson.Unmarshal([]byte(blueprintJson), blueprint); err != nil {
        return nil, nil, fmt.Errorf("failed to parse blueprint: %w", err)
    }

    // Execute directly
    execCtx, err := a.engine.ExecuteWithScenarios(ctx, blueprint, nil)
    if err != nil {
        return nil, blueprint, fmt.Errorf("execution failed: %w", err)
    }

    return execCtx, blueprint, nil
}
```

### JSON Structure from Playground

The playground generates:
```json
{
  "id": "blueprint-xxx",
  "name": "Generated Blueprint",
  "blocks": [
    {
      "id": "xxx",
      "type": 1,  // BlockType enum
      "name": "start",
      "inputs": {},
      "outputs": {},
      "nextBlockId": "yyy"
    },
    {
      "id": "yyy",
      "type": 2,  // SEARCH_FLIGHT
      "name": "search_flight",
      "inputs": {
        "origin": {"literal": "NYC"},
        "destination": {"literal": "LAX"},
        "DATE": {
          "dateRange": {
            "type": "literal",
            "rangeType": "any_weekend",
            "startDate": "2026-04-01",
            "endDate": "2026-04-30"
          }
        }
      }
    }
  ],
  "startBlockId": "xxx"
}
```

### Input/Output Formats

**Date Range Input:**
```json
{
  "DATE": {
    "dateRange": {
      "type": "literal",
      "rangeType": "any_weekend",
      "startDate": "2026-04-01",
      "endDate": "2026-04-30"
    }
  }
}
```

**Reference Input:**
```json
{
  "CHECK_IN": {
    "reference": "previous.arrival_date",
    "dateRange": {
      "type": "reference",
      "reference": "previous.arrival_date"
    }
  }
}
```

### Required Backend Changes

1. **intent_agent.go** - Add `ExecuteBlueprint` method
2. **Blueprint protobuf** - May need to align with playground JSON format
3. **Date Range handling** - Executors need to handle `dateRange` input type


---

## Recent Updates (2026-02-16)

### 1. Date Math Block
New block for check-out date = check-in + X days:
```
[Reference: Previous Block -> check_in]
          |
          v
[Date Math: Date=<connected>, Days=3, Op=Add]
          |
          v
[Search Hotels: Check-out=<connected>]
```

### 2. Canvas Scroll
Changed workspace configuration to allow horizontal and vertical scrolling:
```typescript
scrollbars: true,
move: {
  scrollbars: true,
  drag: true,
  wheel: true,
},
```

### 3. Flyout Toolbox (No Categories)
Changed from `categoryToolbox` to `flyoutToolbox` that shows all blocks directly:
- FLOW: Start, Return
- VALUES: Date Range, Date Math, Reference
- SEARCH: Search Flights, Search Hotels
- LOGIC: Filter, Select, Calculate

### 4. Backend Skip LLM
When the query is a blueprint JSON, the intent agent skips the LLM:
```go
if strings.HasPrefix(trimmed, "{") && strings.Contains(query, "\"blocks\"") {
    return a.ExecuteBlueprintJSON(ctx, query)
}
```

### Test Results
- Playground loads correctly
- All blocks visible in flyout
- Value blocks (Date Range, Reference, Date Math) can be connected to input fields
- Blueprint JSON is generated and sent to backend
- Backend detects blueprint JSON and skips LLM

