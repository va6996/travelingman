# V2 Architecture Context: Intelligent Itinerary Compiler

## 1. Core Concept
We have transitioned from a "Static Generator" (V1) to a "Compiler-Based" architecture (V2).
- **V1**: LLM generates a static JSON `Itinerary` object. Hard to edit, hallucination-prone, no real dependencies.
- **V2**: LLM generates a `Blueprint` (Program). A deterministic `Compiler Engine` executes this program.
  - **Blocks**: Logical units (`SEARCH_FLIGHT`, `SEARCH_HOTEL`, `SELECT`).
  - **Variables**: Strongly typed data flow (`Flight.Arrival` -> `Hotel.CheckIn`).
  - **Interactivity**: The Engine pauses at `SELECT` blocks, allowing the UI to resume with user input.

## 2. Directory Structure & Key Files

### Protocol Buffers (`protos/v2/`)
- `blueprint.proto`: Defines the AST (`Block`, `VariableValue`, `Expression`).
  - **Key Types**: `VariableValue` wraps V1 types (`Flight`, `Accommodation`) for backward compatibility.
- `service.proto`: Defines `Plan(query)` and `Resume(execution_id, inputs)`.

### Compiler Engine (`core/v2/compiler/`)
- `engine.go`: The runtime loop. Handles `Pause`/`Resume` logic.
- `symbol_table.go`: Manages variable state and resolves references (e.g., `block_1.options`).
- `executors/`:
  - `amadeus_executors.go`: Real implementation of Amadeus Flight/Hotel Search.
  - `select_executor.go`: Handles user interaction (checks for existing selection in Symbol Table).
  - `flight_executor.go`: (Mock/Legacy) - Should be replaced or removed in favor of Amadeus.

### Agents (`agents/v2/`)
- `blueprint_planner.go`: LLM Agent prompted to generate *Blueprints* (code) instead of Itineraries.
- `travel_agent.go`: Orchestrator that calls the Planner and then starts the Engine.
- `prompts.go`: Container for system prompts.

### API Layer (`apis/v2/`)
- `service.go`: gRPC Connect implementation. Maintains in-memory state of `ExecutionContext` (TODO: Persist this).

### Frontend (`ui/src/v2/`)
- `BlueprintRunner.tsx`: A "Player" component.
  - Renders the current state of execution.
  - When `context.isPaused`, renders the options from the paused block.
  - Calls `client.resume()` with the user's selection.

## 3. Current Status & Parity
| Feature | V1 Status | V2 Status | Notes |
| :--- | :--- | :--- | :--- |
| **Flight Search** | ✅ Amadeus | ✅ Amadeus | Implemented in `AmadeusFlightExecutor` |
| **Hotel Search** | ✅ Amadeus | ✅ Amadeus | Implemented in `AmadeusHotelExecutor` |
| **Interactivity** | ❌ None | ✅ Full | Supported via `SELECT` block & Resume API |
| **Data Models** | ✅ Protobuf | ✅ Wrapped | V2 wraps V1 protos (`Flight`, `Accommodation`) |
| **UI Visualization**| ✅ Timeline | ⚠️ Partial | `BlueprintRunner` handles selection, needs Timeline view |
| **Persistence** | ⚠️ SQLite | ❌ Memory | V2 Contexts are currently in-memory maps |

## 4. Execution Flow
1. **User**: "Trip to Paris"
2. **Agent**: Generates `Blueprint` (Search Flight -> Select -> Search Hotel).
3. **Engine**: Executes `Search Flight` (Call Amadeus).
4. **Engine**: Encounters `Select`. Pauses. Returns `ExecutionContext` to UI.
5. **UI**: Sees `isPaused`. Renders Flight Options.
6. **User**: Selects Flight A.
7. **UI**: Calls `Resume(Flight A)`.
8. **Engine**: Resumes. Symbol Table has `Flight A`.
9. **Engine**: Executes `Search Hotel` (Input: `Flight A.Arrival`).
10. **Engine**: Completes. Returns final Context.

## 5. Next Steps for Developer/LLM
1. **Frontend Polish**:
   - Update `BlueprintRunner` to render the *history* of executed blocks as a Timeline (like V1).
   - Currently, it only shows the *active* decision.
2. **Persistence**:
   - Store `ExecutionContext` and `Blueprint` in SQLite/Redis to support page reloads.
3. **Logic Expansion**:
   - Add `CALCULATE` executor for date math (e.g., "Stay for 3 days").
   - Add `FILTER` executor (e.g., "Cheaper than $500").
4. **Prompt Tuning**:
   - Ensure `BlueprintPlanner` correctly maps natural language to the `Block` dependencies.
