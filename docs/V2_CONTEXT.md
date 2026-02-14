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
| **UI Visualization**| ✅ Timeline | ✅ Timeline | `BlueprintRunner` renders history + active decision |
| **Persistence** | ✅ SQLite | ✅ SQLite | `orm/session_v2.go` + `apis/v2/service.go` |
| **Date Math** | ❌ None | ✅ Full | `CalculateExecutor` in `logic_executors.go` |
| **Filtering** | ❌ None | ✅ Full | `FilterExecutor` in `logic_executors.go` |
| **Tests** | ✅ | ✅ | All V2 tests pass |
| **End-to-End** | ✅ | ✅ | Plan + Resume flow tested via API |
| **Deep Path Resolver** | ❌ | ✅ | Dot-notation property access: `block.selection.cost.value` |
| **Dynamic Parameters** | ❌ | ✅ | Optional inputs with defaults (adults, class, currency, etc.) |
| **Multi-User Support** | ❌ | ✅ | Multiple users per session with attribution tracking |
| **UI Transparency** | ❌ | ✅ | Reference visualization & multi-user indicators in BlueprintRunner |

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

## 5. New Architectural Pillar: Context-Aware Node/Edge Paradigm

### 5.1 Motivation
To support **multi-user itineraries** where users arrive separately, share hotels, or split costs, we need to move beyond isolated block execution. Downstream nodes (e.g., Hotel Search) must be "informed" by upstream selections (e.g., specific flights) via explicit edges.

### 5.2 Node/Edge Paradigm (Data Flow Graph)
- **Nodes**: Represent blocks (`SEARCH_FLIGHT`, `SELECT`, `SEARCH_HOTEL`) and their outputs (the Symbol Table entries).
- **Edges**: Represent `Reference` connections between blocks.
  - Example: `SEARCH_HOTEL.inputs["check_in"] = ref("block_select_flight.selection.arrival_time")`
- **Benefit**: Enables dynamic decisions (e.g., "book a room for 4 people") based on the specific context of arriving edges rather than global state.

### 5.3 Multi-User Collaboration Model
- **Group Coordinator**: The primary user initiates the trip.
- **Participant Invitations**: Other users are invited to the `ExecutionContext` via the `authorized_users` list.
- **Shared State**: All users see the same Symbol Table state from SQLite.
- **Consensus Selection**: Future iterations will require multiple users to "vote" or "acknowledge" selections before the engine resumes.

### 5.4 Generalized Property Propagation (The "Hop" System)
Instead of passing entire objects between blocks, we support **Deep Path References**:
- **Format**: `block_id.output.property.subproperty`
- **Examples**:
  - `block_flight_a.selection.arrival_time` → Hotel check-in
  - `block_flight_a.selection.traveler_count` → Hotel room size
  - `block_hotel.selection.cost.value` → Total trip cost calculation
  - `block_flight_a.selection.origin_location.city` → Follow-up search constraint

**Mechanism**: The `SymbolTable.ResolveReference()` uses reflection-like traversal of the underlying V1 Protobuf objects (`Flight`, `Accommodation`) to extract specific fields.

**Benefit**: Field-agnostic. Works for any property now or in the future without code changes to executors.

### 5.5 Hotel/Booking Context (The "Same Hotel/Larger Room" Pattern)
When the group shares a hotel:
1. **Incoming Edge Reference**: The hotel search block references the specific flight(s) the travelers are arriving on.
2. **Property Extraction**: It extracts `traveler_count` from those flight selections.
3. **Amadeus Query**: The `AmadeusHotelExecutor` uses the total traveler count to search for appropriate room types (suites, connecting rooms, etc.).
4. **Shared Selection**: Once selected, the hotel appears in the Symbol Table as a single node, visible to all users in the group.

## 6. Next Steps for Developer/LLM

### 6.1 Core Engine Enhancement
- [x] **Deep Path Resolver**: Update `symbol_table.go` to support dot-notation property access (e.g., `block.selection.traveler_count`).
- [x] **Reflection Utilities**: Create helper functions to traverse V1 Protobuf objects dynamically.
- [x] **Type Validation**: Ensure extracted properties match expected `VariableType` at input boundaries.

### 6.2 Executor Updates
- [x] **Dynamic Parameter Injection**: Refactor `AmadeusFlightExecutor` and `AmadeusHotelExecutor` to accept all search parameters via `inputs` map (adults, class, amenities, etc.) rather than hardcoded defaults.
- [x] **Optional Input Handling**: Implement graceful fallbacks when optional context (e.g., traveler preferences) is not provided.

### 6.3 Agent Intelligence
- [x] **Reference-Aware Prompting**: Update `BlueprintPlanner` system prompt to:
  - Generate explicit Reference edges for sequential dependencies
  - Use Deep Path references for specific property extraction
  - Avoid globals for node-to-node communication
- [x] **Example Patterns**: Add blueprint examples showing "Flight A arrives → Hotel check-in uses Flight A arrival time" patterns.

### 6.4 Multi-User Infrastructure
- [x] **Multi-User Session Model**: Update `ExecutionContext` and `orm.SessionV2` to support multiple `authorized_users`.
- [x] **User Attribution**: Track which user made which selection in the Symbol Table metadata.
- [ ] **Consensus Mechanism**: (Future) Extend `SELECT` block to require acknowledgments from N users before resuming.

### 6.5 UI Transparency
- [x] **Reference Visualization**: Update `BlueprintRunner.tsx` to display:
  - Incoming edges for each block (what informs this decision)
  - Extracted properties (what specific data points were used)
  - Trace view showing the "why" behind each recommendation
- [x] **Multi-User Indicators**: Show which users are participating and who needs to make/select decisions.

### 6.6 Itinerary Versioning (Data-Driven Invalidation)
- [ ] **Block History**: Add `map<string, BlockInputs> block_history` to `ExecutionContext` to track inputs used for each block.
- [ ] **Deep Equality Checker**: Implement `compareInputs(old, new)` to compare resolved inputs at each block.
- [ ] **Memoized Execution**: Update engine to skip re-execution when inputs are unchanged (Option B).
- [ ] **Data-Driven Ripple**: Only invalidate downstream nodes when specific fields they depend on have changed.

## 7. New Architectural Pillar: Itinerary Versioning & Rollback

### 7.1 Motivation
Users need the ability to experiment with changes and recover from mistakes. Without versioning, a single "bad" decision (e.g., selecting a poor flight time) forces the user to restart the entire planning process. We need a **Git-like history** where every state change is captured as an immutable snapshot.

### 7.2 Versioning Model (Git-Like History)
Every modification creates a new version that preserves the old state.

- **Version**: An immutable snapshot containing:
  - `VersionID`: Unique identifier (UUID).
  - `ParentVersionID`: Pointer to the previous state (enables linear history and branching).
  - `ContextBlob`: Serialized `ExecutionContext` (Symbol Table + Current Block).
  - `BlueprintBlob`: Serialized `Blueprint` (logic may have changed via LLM).
  - `Metadata`: Human-readable description (e.g., "Selected Flight A", "Modified Hotel Node").
  - `Timestamp`: When the version was created.

- **Branching**: If a user reverts to Version 3 and makes a different choice, Version 5 is created with Version 3 as its parent, creating a logical "branch" in the trip's history.

### 7.3 Checkpoint Creation (Automatic Commits)
The system automatically creates versions at key moments:
1. **Initial Plan**: When `Plan()` completes successfully.
2. **After Each Selection**: When `Resume()` completes (user made a choice).
3. **After Modifications**: When a user edits an existing node (creates a new branch).

### 7.4 Revert Mechanism
To "Go Back" to a previous state:
1. Identify the target `VersionID` from the history.
2. Retrieve the `ContextBlob` and `BlueprintBlob` for that version.
3. Restore the "Active" session state with this historical data.
4. Create a new version from this restored state (preserving the reverted version in history).

### 7.5 Integration with Data-Driven Invalidation
When a user reverts and then modifies a node:
1. The **Memoized Execution Logic** (Section 6.6) compares new inputs against the `block_history` stored *within that specific version's context*.
2. This ensures downstream validity is evaluated relative to the historical state, not the abandoned branch.

### 7.6 Collaborative Versioning
- **Shared History**: All authorized users see the same version history.
- **Branch Visibility**: Users can see what changes other users are exploring in parallel branches.
- **Merge Conflicts**: (Future) Detect when two users modify the same node on different branches.

## 8. New Architectural Pillar: Multi-Scenario Branching (The "Explosion" Pattern)

### 8.1 Motivation
To handle "Cheapest Weekend" or "Alternative Date" queries, the system must explore multiple potential itineraries (Scenarios) in parallel. Instead of making the Blueprint complex with loops, we leverage the deterministic Engine to run the same program against different inputs.

### 8.2 Implicit Branching Logic
A single Blueprint can describe multiple scenarios via **List-to-Scalar Explosion**:
- **List Trigger**: If a block receives a `List` as input where it expects a `Scalar`, the Engine triggers an **Explosion**.
- **Parallel Traversal**: The Engine forks execution. From that node forward, every block executes $N$ times (once per list item).
- **No Auto-Pruning**: All scenarios are preserved so users can compare and switch between them.

### 8.3 Late-Trip Explosions (Mid-Trip Forking)
Explosions can happen at any point in the version history, not just at the start:
- **Example**: In V3, after fixing Flight and Hotel in V1/V2, user decides to compare 3 car rental durations.
- **Memoization Benefit**: When Engine re-runs for V3:
  1. Flight and Hotel nodes from V1/V2 are **skipped** (unchanged inputs).
  2. New List Node triggers Explosion.
  3. Everything downstream executes $N$ times.
  4. Result: Itinerary is "Static" for first half, "Branched" for second half.

### 8.4 Scenario-Scoped Symbol Table
The `SymbolTable` supports hierarchical scoping:
- **Global Variables**: Shared across all scenarios (e.g., `origin`, `traveler_count`).
- **Scenario Variables**: Unique to specific branch (e.g., `Scenario_A.flight`, `Scenario_B.flight`).
- **Key Format**: `scenario_id.block_id.output_name`.

### 8.5 Recursive Branching & Promotion
**Nested Scenarios**: If Scenario B explodes again (e.g., "Check 2 return airports for this weekend"), system creates `Scenario_B.1` and `Scenario_B.2`.

**The "Collapse" Operation (Promotion)**:
- When user selects Scenario B, it becomes the "Active Scenario."
- Variables from `Scenario_B` are promoted to the `Primary` scope of the new `ItineraryVersion`.
- Other scenarios moved to "Alternative Branches" folder.
- Once promoted, itinerary is "Scalar" again. Future nodes see only Scenario B data.

**Post-Promotion Refinement**:
- User in Scenario B says "Find me a restaurant."
- Planner adds `SEARCH_RESTAURANT` node that only sees Scenario B data.
- System remains linear until next Explosion point.

### 8.6 Scenario Persistence
- All scenarios preserved in `ExecutionContext` even after promotion.
- User can "demote" back to comparison view and pick a different scenario.
- Alternative branches stored in version history for reference.

## 9. New Architectural Pillar: Node Diffing for Multi-User Awareness

### 9.1 Motivation
When User B logs in to view a trip that User A has modified, they need clear visibility into what changed. Without a structured diff mechanism, User B would have to manually compare the current state against their memory of the previous state, which is error-prone and frustrating.

### 9.2 Structural Symbol Table Diff
Since the trip state is captured in the `SymbolTable` (persisted in each `ItineraryVersion`), we compare two versions at a granular level:

**Variable Map Comparison:**
- **Added Nodes**: New blocks or selections that didn't exist before (e.g., new hotel search added).
- **Removed Nodes**: Blocks that were pruned or replaced (e.g., old flight selection deleted).
- **Modified Nodes**: Same `block_id` exists in both, but value changed (e.g., flight reselected).

**Deep Property Diffing:**
Instead of "The flight changed," we identify field-level deltas using strongly-typed Protobufs:
```
block_1.selection.arrival_time: 2026-02-15 10:00 → 2026-02-15 14:00
block_1.selection.cost.value: $450 → $320
block_1.selection.carrier_code: "AA" → "BA"
```

### 9.3 Dependency Highlighting (The "Ripple" Trace)
Using Data-Driven Invalidation logic, we show User B the causality chain:
- **Root Change**: "User A changed the Flight (Block 1)."
- **Downstream Impact**: "This triggered Hotel (Block 2) to re-search because its `check_in` dependency changed."
- **Preserved Nodes**: "Transportation (Block 3) remained unchanged."

This trace answers: *"Why did the hotel change?"* by linking it back to the specific flight modification.

### 9.4 UI Visualization for User B
When User B opens the plan, they see:

**"What's New" Overlay:**
- **Green/Blue Badges**: Nodes modified since User B's last visit.
- **Yellow Indicators**: Nodes that were re-executed but preserved (dependencies changed but selection remained valid).
- **Gray Strikethrough**: Nodes removed in the new version.

**Side-by-Side Comparison Modal:**
Shows "Old Flight" vs "New Flight" with differences highlighted:
- Changed fields: highlighted in red/green
- Unchanged fields: muted text
- Cost delta: prominent display ("Saved $130")

**Example Scenario:**
1. User A changes flight to a cheaper option arriving 4 hours later.
2. User B logs in. System detects User B's "last seen version" was Version 4.
3. UI highlights Flight node (changed) and Hotel node (updated).
4. Diff view shows: *"Flight changed (arriving 4h later, saved $130). Hotel preserved (same location/room type), but check-in time updated to match new arrival."*

## 10. Next Steps for Multi-Scenario Implementation

### 10.1 Core Engine & Symbol Table
- [x] **Scenario-Aware Symbol Table**: Update `symbol_table.go` to support `map[scenario_id]map[variable_name]Value`.
- [x] **Explosion Logic**: Update `engine.go` to detect list-valued inputs and fork the execution loop.
- [x] **Scenario Path Tracking**: Implement `ScenarioPath` stack to track nested branches (e.g., "Scenario_B.1").
- [x] **Scenario Context Persistence**: Ensure `ExecutionContext` can serialize multiple parallel variable states.
- [x] **Scenario Promotion**: Implement `PromoteScenario(id)` to flatten a specific branch into the primary state.

### 10.2 Agent & Planner
- [x] **Multi-Date Prompting**: Update `BlueprintPlanner` to output a `List` of dates in the `START` block when user's query is open-ended (e.g., "any weekend in March").
- [x] **Explosion Point Detection**: Teach Agent to insert Generator nodes mid-blueprint for mid-trip comparisons.
- [x] **Comparison Metadata**: Instruct Agent to add `CALCULATE` block that sums total scenario costs for easier ranking.

### 10.3 API Layer
- [x] **Scenario Endpoints**: 
  - `GetScenarios(execution_id)` → Returns list of active scenarios with costs.
  - `PromoteScenario(execution_id, scenario_id)` → Promotes scenario to primary and creates new version.
  - `CompareScenarios(execution_id, scenario_ids[])` → Side-by-side comparison of selected scenarios.
- [x] **Multi-Scenario Resume**: Support resuming execution across all scenarios in parallel.

### 10.4 UI/UX Layer
- [ ] **Comparison Grid**: Update `BlueprintRunner.tsx` to render parallel scenarios as side-by-side columns.
- [ ] **Scenario Synchronizer**: Ensure UI stays synchronized as user scrolls through parallel history cards.
- [ ] **Branch Navigator**: Visual tree showing scenario hierarchy (e.g., Scenario B → Scenario B.1, B.2).
- [ ] **Promotion Action**: "Choose this Scenario" button to finalize the trip path.
- [ ] **Demotion Action**: "Back to Comparison" button to return to multi-scenario view.
- [ ] **Cost Summary**: Aggregated cost display across all scenarios for easy comparison.

## 11. Next Steps for Versioning Implementation

### 11.1 Data Layer
- [x] **ORM Model**: Create `ItineraryVersion` table with fields: `version_id`, `execution_id`, `parent_version_id`, `context_blob`, `blueprint_blob`, `metadata`, `created_at`.
- [x] **Indexes**: Index on `execution_id` for fast history retrieval, `parent_version_id` for graph traversal.
- [x] **Migration**: Add versioning tables to the database schema.

### 11.2 API Layer
- [x] **GetHistory**: `GetVersionHistory(execution_id)` → Returns list of versions with metadata.
- [x] **Revert**: `RevertToVersion(execution_id, version_id)` → Restores state and creates new version from that point.
- [x] **Compare**: `CompareVersions(version_id_a, version_id_b)` → Shows differences between two versions.
- [x] **Branch**: `CreateBranch(execution_id, version_id, metadata)` → Explicitly creates a branch from a historical version (Implied by Revert).

### 11.3 Service Layer
- [x] **Auto-Commit**: Update `Plan` and `Resume` to automatically create `ItineraryVersion` records on success.
- [x] **Context Hydration**: Implement logic to deserialize historical context into the active Symbol Table.
- [x] **Branch Detection**: Track when a modification creates a divergent history (new parent ≠ latest version).

### 11.4 UI/UX Layer
- [x] **Timeline View**: Visual timeline showing versions as nodes in a graph (Basic list implemented).
- [x] **Version Cards**: Display metadata (who, what, when) for each version.
- [x] **Restore Button**: "Revert to this version" action on each history item.
- [ ] **Branch Visualization**: Show parallel branches when users explore different options.
- [x] **Compare View**: Side-by-side comparison of two versions showing what changed (Basic JSON diff).

## 12. Next Steps for Node Diffing Implementation

### 12.1 Core Diff Engine
- [x] **SymbolTableDiff**: Implement `DiffSymbolTables(version_a, version_b)` → Returns structured diff with added/removed/modified nodes.
- [x] **VariableValueComparator**: Deep equality check for Protobuf values, field-by-field comparison.
- [x] **DiffClassification**: Categorize changes (Added, Removed, Modified, Re-executed but Preserved).

### 12.2 Dependency Trace
- [x] **RippleAnalyzer**: Analyze dependency graph to determine which downstream nodes were affected by a root change.
- [x] **ChangeAttribution**: Track which user made which change via `CreatedBy` field in `ItineraryVersion`.
- [x] **ImpactSummary**: Generate human-readable summary: "User A changed Flight X, causing Hotel Y to update."

### 12.3 API Layer
- [x] **GetDiff**: `GetVersionDiff(version_id_a, version_id_b, user_id)` → Returns diff tailored to what the requesting user hasn't seen yet.
- [x] **LastSeenTracking**: Track `last_seen_version_id` per user per execution for personalized "What's New" indicators.
- [x] **MarkAsSeen**: API endpoint for users to mark versions as seen.

### 12.4 UI/UX Layer
- [x] **Diff Badges**: Color-coded indicators (green=new, red=removed, yellow=updated, blue=preserved).
- [x] **Change Cards**: Expandable cards showing before/after for each modified node (Implemented as Modal).
- [ ] **Ripple Visualization**: Arrows or lines connecting root changes to their downstream effects.
- [ ] **"Mark as Seen"**: Button for User B to acknowledge changes and reset their "last seen" pointer.

## 13. New Architectural Pillar: Session Sharing via URLs

### 13.1 Motivation
To enable true multi-user collaboration, users must be able to share their planning session with others via a simple, shareable URL (e.g., `https://travelingman.app/plan/abc-123-xyz`). Anyone with the link can join the session and collaborate in real-time.

### 13.2 Shareable URL Design
- **URL Format**: `/plan/{execution_id}`
  - `execution_id` acts as the session identifier
  - Short, readable IDs for easy sharing (e.g., `abc-123-xyz` instead of UUID)
- **Access Modes**:
  - **Public**: Anyone with URL can view and edit
  - **View-Only**: URL allows viewing, but editing requires explicit invitation
  - **Invite-Only**: URL requires authentication + authorization

### 13.3 Session Join Flow
1. **User B clicks shared URL**: `/plan/abc-123-xyz`
2. **Frontend extracts** `execution_id` from URL
3. **Backend validates**:
   - Does session exist?
   - Is User B authorized? (if not, prompt for auth or show view-only mode)
4. **User B added** to `authorized_users` list
5. **Real-time sync**: User B receives current state and sees live updates

### 13.4 Real-Time Collaboration
- **WebSocket Connection**: Maintain persistent connection for live updates
- **Optimistic Updates**: Show User B's changes immediately, sync to server
- **Conflict Resolution**: Last-write-wins or merge strategy for concurrent edits
- **Presence Indicators**: Show who is currently viewing/editing the plan

### 13.5 Security Considerations
- **Rate Limiting**: Prevent URL scraping/abuse
- **Expiration**: Optional URL expiration (e.g., "link expires in 7 days")
- **Revocation**: Owner can revoke access or regenerate URL
- **Audit Trail**: Track who joined when and what they changed

## 14. Next Steps for Session Sharing Implementation

### 14.1 URL & Routing
- [ ] **URL Structure**: Implement `/plan/{execution_id}` route in frontend router
- [ ] **Short IDs**: Generate human-readable session IDs (base32 or similar)
- [ ] **Deep Linking**: Support linking to specific versions or scenarios

### 14.2 Access Control
- [ ] **Permission Model**: Define access levels (owner, editor, viewer)
- [ ] **Auth Middleware**: Validate user access on session join
- [ ] **Join Flow**: Handle anonymous users vs. authenticated users

### 14.3 Real-Time Infrastructure
- [ ] **WebSocket Server**: Implement WebSocket handler for live updates
- [ ] **Broadcasting**: Broadcast state changes to all connected clients
- [ ] **Reconnection Logic**: Handle dropped connections gracefully

### 14.4 UI/UX
- [ ] **Share Button**: "Copy Link" button in BlueprintRunner
- [ ] **Access Settings**: Modal to configure URL access (public/view-only/invite-only)
- [ ] **Collaborator List**: Show avatars/names of current collaborators
- [ ] **Live Cursors**: (Future) Show where other users are clicking/typing
