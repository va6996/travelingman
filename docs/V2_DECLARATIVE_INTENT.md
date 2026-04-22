# V2 Declarative Intent Architecture (Delta)

## Overview

This document describes the architectural changes from imperative block-based blueprints to declarative intent-based planning in V2.

**Status:** Planning Phase  
**Scope:** Delta from existing V2 compiler architecture  
**Goal:** Simplify LLM generation, reduce errors, improve user experience

## What Changes

### Before (Imperative)
```json
{
  "blocks": [
    {
      "id": "block_search_flight",
      "type": 2,
      "inputs": {
        "origin": {"literal": "NYC"},
        "destination": {"reference": {"ref": "globalInputs.destination"}}
      },
      "outputs": {"options": {"name": "options", "type": 7}}
    },
    {
      "id": "block_select_flight", 
      "type": 5,
      "inputs": {
        "options": {"reference": {"ref": "block_search_flight.options"}}
      },
      "outputs": {"selection": {"name": "selection", "type": 11}}
    }
  ]
}
```

**Problems:**
- LLM must understand block types, references, outputs
- Complex reference paths: `block_search_flight.options`
- Easy to make mistakes with output declarations
- Hard to debug when LLM generates invalid structure

### After (Declarative)
```json
{
  "segments": {
    "outbound_flight": {
      "type": "flight",
      "from": "NYC",
      "to": "SFO",
      "date": "2026-03-15"
    }
  }
}
```

**Benefits:**
- LLM describes what user wants (not how to execute)
- System infers block structure and references
- Named segments are semantic (`outbound_flight` vs `block_1`)
- Simpler validation and error recovery

## Architecture Changes

### 1. New Intent Layer

**Files to Add:**
- `protos/v2/intent.proto` - Intent message definitions
- `agents/v2/intent_generator.go` - LLM generates declarative JSON
- `agents/v2/intent_parser.go` - Parse and validate intent
- `core/v2/compiler/intent_compiler.go` - Compile intent to blueprint

**Key Concept:** Intent Compiler transforms high-level intent into low-level blueprint

```
User Query → LLM → Declarative Intent → Intent Compiler → Blueprint → Execution
```

### 2. Simplified JSON Structure

**Intent Schema:**

```json
{
  "version": "2.0",
  "name": "Weekend in Napa",
  
  "locale": {
    "currency": "USD",
    "timezone": "America/Los_Angeles"
  },
  
  "preferences": {
    "budget": 800,
    "travelers": 2,
    "filters": {
      "flight": {
        "max_layovers": 1,
        "departure_time": "morning"
      },
      "hotel": {
        "min_rating": 3
      }
    }
  },
  
  "segments": {
    "outbound_flight": {
      "type": "flight",
      "from": "SFO",
      "to": "APC",
      "date": "2026-03-15"
    },
    "napa_hotel": {
      "type": "hotel", 
      "location": "Napa",
      "check_in": {"$ref": "outbound_flight.end_time"},
      "nights": 2
    }
  }
}
```

**Key Differences from Blueprint:**

| Aspect | Blueprint (Old) | Intent (New) |
|--------|----------------|--------------|
| Structure | Array of blocks with IDs | Named segments object |
| References | `"ref": "block_id.output"` | `"$ref": "segment_name.field"` |
| Block Types | Numbers: `2`, `5` | Strings: `"flight"`, `"hotel"` |
| Outputs | Explicit declaration | Auto-inferred from type |
| SELECT Blocks | Explicit in array | Auto-inserted after search |

### 3. Segment Types

**Supported Types:**

```protobuf
enum SegmentType {
  SEGMENT_TYPE_FLIGHT = 0;
  SEGMENT_TYPE_HOTEL = 1;
  // Future: ACTIVITY, CAR, TRAIN, etc.
}
```

**Auto-Mapping to Blocks:**

| Intent Type | Generated Blocks |
|-------------|------------------|
| `flight` | SEARCH_FLIGHT → SELECT (auto) |
| `hotel` | SEARCH_HOTEL → SELECT (auto) |

**Standard Fields per Type:**

**Flight:**
- `from` - Origin location (IATA code or city name)
- `to` - Destination location
- `date` - Departure date (YYYY-MM-DD)
- `travelers` - Number of passengers (default: 1)
- `preferences.class` - "economy", "business", "first"

**Hotel:**
- `location` - City or area
- `check_in` - Date or `$ref` to flight arrival
- `nights` - Number of nights (auto-calculates check_out)
- `preferences.min_rating` - Minimum star rating

### 4. Reference System

**Simplified References:**

Old: `"ref": "block_search_flight.options"`  
New: `"$ref": "outbound_flight"` (entire segment result)

**Accessing Fields:**

```json
{
  "check_in": {"$ref": "outbound_flight.end_time"},
  "total": {"$sum": [
    {"$ref": "outbound_flight.cost"},
    {"$ref": "napa_hotel.cost"}
  ]}
}
```

**Auto-Generated Fields (per segment):**
- `segment_name.start_time` - Departure/check-in time
- `segment_name.end_time` - Arrival/check-out time
- `segment_name.cost` - Total cost
- `segment_name.location` / `from` / `to` - Location info

### 5. Scoring & Auto-Selection

**Scoring Formula (Internal):**

```go
score := 0.0

// Filter match (50% weight)
if matchesFilters(option, preferences.Filters) {
    score += 0.5
}

// Price component (30% weight)
if option.Cost <= preferences.Budget {
    score += 0.3 * (1.0 - option.Cost/preferences.Budget)
}

// Duration component (20% weight)
score += 0.2 * (1.0 - option.Duration.Hours()/MaxDuration)
```

**User-Controllable Filters:**
- Price range
- Departure time window
- Max layovers
- Direct flights only
- Hotel star rating
- Hotel amenities

**Auto-Select Strategy:**
1. Score all options
2. Pick highest score
3. Show user what was selected
4. Allow manual override

### 6. Layover Detection

**Auto-Insert Hotel When:**
- Layover is overnight (arrival and departure on different dates)
- Duration > 12 hours

**Behavior:**
1. Execute flight search
2. Detect layovers in selected flight
3. If meets criteria → pause execution
4. Ask user: "Your flight has an overnight 14-hour layover in Denver. Add hotel?"
5. If approved → insert hotel segment dynamically
6. If declined → continue with flight only

### 7. Execution Flow Changes

**New Flow:**

```
1. User submits query
   ↓
2. LLM generates Declarative Intent JSON
   ↓
3. Intent Compiler generates Blueprint
   - Map segments to blocks
   - Auto-insert SELECT blocks
   - Wire up references
   ↓
4. Show Preview to User
   - Display plan with estimated costs
   - Show auto-selected options
   - Allow filter adjustments
   ↓
5. Step-by-Step Execution
   - Execute each segment sequentially
   - Auto-select best option
   - Pause only on issues (no results, budget exceeded, long layover)
   ↓
6. Chat-Based Updates (if needed)
   - User: "make it cheaper"
   - System updates intent, re-compiles, re-executes
   ↓
7. Return Final Plan
```

**Pause Conditions:**
- No search results
- Budget exceeded (show min cost warning)
- Long layover detected (ask about hotel)
- API error

**No Pause For:**
- Successful auto-selection
- Normal execution

### 8. Chat-Based Updates

**Natural Language Updates:**

User says → System does:
- `"make it cheaper"` → Reduce filters, re-execute
- `"morning flight"` → Add departure_time filter
- `"skip the hotel"` → Remove hotel segment
- `"increase budget to $1000"` → Update budget, re-execute
- `"4-star hotel only"` → Add min_rating filter

**Implementation:**
- Parse chat message with LLM
- Extract structured update
- Apply to intent
- Re-compile and re-execute

### 9. User Confirmation UI

**Preview Screen Shows:**

```
Trip: Weekend in Napa
Budget: $800

Segment 1: Flight SFO → APC
- Date: March 15, 2026
- Selected: American Airlines (Score: 85%)
- Cost: $340
- Duration: 5h 30m (direct)

Segment 2: Hotel in Napa  
- Check-in: March 15 (after flight arrival)
- Nights: 2
- Selected: Napa Valley Lodge (Score: 78%)
- Cost: $420
- Rating: 4 stars

Total Cost: $760 ✓ (within budget)

[Confirm & Search] [Adjust Filters] [Modify via Chat]
```

**Interactive Elements:**
- Expand segment to see other options
- Adjust filters per segment
- Click to manually pick different option
- Chat box for natural language updates

## Files Modified

### New Files (Core):
1. `protos/v2/intent.proto` - Intent schema
2. `agents/v2/intent_generator.go` - LLM generates intent
3. `agents/v2/intent_parser.go` - Parse/validate intent
4. `core/v2/compiler/intent_compiler.go` - Intent → Blueprint
5. `core/v2/compiler/layover_detector.go` - Detect long layovers

### Modified Files:
1. `agents/v2/blueprint_planner.go` - Switch to intent generation
2. `apis/v2/service.go` - Handle intent-based endpoints
3. `core/v2/compiler/engine.go` - Support auto-selection

### Future UI Files:
1. `ui/src/v2/IntentPreview.tsx` - Show compiled intent
2. `ui/src/v2/SegmentCard.tsx` - Display segment details
3. `ui/src/v2/ChatInterface.tsx` - Natural language updates

## API Changes

### New Endpoints:

```protobuf
// Generate intent from natural language
rpc GenerateIntent(GenerateIntentRequest) returns (GenerateIntentResponse);

// Preview compiled intent (no execution)
rpc PreviewPlan(PreviewPlanRequest) returns (PreviewPlanResponse);

// Execute intent step-by-step
rpc ExecuteIntent(ExecuteIntentRequest) returns (ExecuteIntentResponse);

// Continue execution after pause
rpc ContinueExecution(ContinueRequest) returns (ContinueResponse);

// Update intent via chat
rpc UpdateIntentViaChat(ChatUpdateRequest) returns (ChatUpdateResponse);
```

### Request/Response Examples:

**GenerateIntent:**
```json
// Request
{"query": "Weekend in Napa from SF, budget $800"}

// Response
{
  "intent": {
    "name": "Weekend in Napa",
    "preferences": {"budget": 800},
    "segments": {
      "flight": {"type": "flight", "from": "SFO", "to": "APC"},
      "hotel": {"type": "hotel", "location": "Napa", "nights": 2}
    }
  }
}
```

## Migration Strategy

**Phase 1: Intent Generation** (Week 1-2)
- Add intent.proto
- Create intent_generator.go
- Test LLM generates valid intent

**Phase 2: Intent Compilation** (Week 3-4)
- Create intent_compiler.go
- Map segments to blocks
- Auto-insert SELECT blocks
- Wire up references

**Phase 3: Execution Flow** (Week 5-6)
- Step-by-step execution
- Auto-selection logic
- Pause/resume handling
- Chat-based updates

**Phase 4: UI Integration** (Week 7-8)
- Preview screen
- Segment cards
- Filter adjustments
- Chat interface

## Open Questions

1. **Scoring Weights:** Keep internal or expose to user?
2. **Multi-City:** How to represent NYC→SF→LA→NYC?
3. **Currency Conversion:** Auto-detect and convert?
4. **Error Recovery:** Retry with relaxed constraints automatically?
5. **Session Persistence:** Save partial intents if user leaves?

## Benefits Summary

| Metric | Before | After |
|--------|--------|-------|
| LLM Complexity | High (blocks, refs, outputs) | Low (segments, fields) |
| Error Rate | High (invalid refs) | Low (simpler structure) |
| User Control | Low (complex blocks) | High (natural language + UI) |
| Debuggability | Hard | Easy (intent is readable) |
| Extension | Hard (add block types) | Easy (add segment types) |

## References

- [V2 Context](./V2_CONTEXT.md) - Base V2 architecture
- `protos/v2/blueprint.proto` - Existing blueprint schema
- `protos/v2/service.proto` - Current API definitions
