# V2 UI Context: Travel Scripts Architecture

## Overview
V2 is an isolated, compiler-based travel planning system where users can create, share, and run "Travel Scripts" (blueprints). This document captures the complete architecture and implementation plan for the V2 UI layer.

## Core Philosophy
- **V2 is completely separate from V1** - Zero entanglement, easy to make default later
- **Robo-Advisor Model**: Users run influencer-created scripts with their own parameters
- **Dual Mode Support**: AI-assisted (natural language) or manual parameter input
- **Exportable**: Any successful execution can become a reusable template

---

## Architecture

### Route Structure
All V2 routes are prefixed with `/v2` for complete isolation:

```
/                         → V1 (unchanged)
/v2                       → V2Landing (entry point)
/v2/plan                  → V2Plan (start new execution)
/v2/plan/:executionId     → V2Execution (active blueprint player)
/v2/templates             → TemplateGallery (browse public templates)
/v2/template/:shortCode   → TemplateDetail (view specific template)
/v2/share/:code           → Short URL resolver
```

### State Management
- **V2Context**: React Context for V2-specific state
- **No overlap with V1 state** - completely separate stores
- Tracks: currentExecution, executionHistory, templates, uiMode (AI/Manual)

---

## Data Models

### Blueprint Template (Database)
```sql
CREATE TABLE blueprint_templates (
    template_id VARCHAR(16) PRIMARY KEY,  -- Short code (e.g., "napa-wknd")
    name VARCHAR(255) NOT NULL,
    description TEXT,
    author_id VARCHAR(255),  -- Anonymous allowed
    is_public BOOLEAN DEFAULT true,
    usage_count INTEGER DEFAULT 0,
    blueprint_blob BLOB NOT NULL,  -- JSON blob
    default_global_inputs TEXT,    -- JSON string of flat KV pairs
    tags TEXT,  -- Comma-separated
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### Template Schema (Flat KV Pairs)
Templates use flat key-value pairs for simplicity:
```json
{
  "origin": "SFO",
  "destination": "APC",
  "dates": "next weekend",
  "travelers": "2",
  "budget": "1000",
  "hotel_preference": "boutique"
}
```

---

## User Flows

### Flow 1: Create and Execute (AI Mode)
1. User visits `/v2/plan`
2. Enters natural language: "Weekend in Napa from SF with my partner"
3. System:
   - Calls `Plan()` → Generates blueprint
   - Starts execution
   - Pauses at first decision point (flight selection)
4. UI shows BlueprintPlayer with:
   - Timeline of completed steps
   - Current step highlighted (SELECT block with flight options)
5. User selects flight
6. System calls `Resume()` with selection
7. Execution continues to next block
8. Repeat until completion
9. User clicks "Export as Template"
10. System saves to `blueprint_templates` table

### Flow 2: Run Existing Template (AI Mode)
1. User visits `/v2/templates` (TemplateGallery)
2. Browses public templates
3. Clicks on "napa-weekend" template
4. Views TemplateDetail with:
   - Blueprint visualization
   - Default parameters
   - Usage stats
5. Clicks "Run This"
6. ParameterInputModal opens (AI tab active by default)
7. User enters: "I want to go next month instead"
8. System calls `ExtractParameters()` → AI extracts {dates: "next month"}
9. Calls `ExecuteTemplate()` with extracted params
10. New execution created → Redirect to `/v2/plan/{executionId}`

### Flow 3: Run Template (Manual Mode)
1. User toggles AI Mode OFF
2. Clicks "Run This" on template
3. ParameterInputModal opens (Manual tab)
4. Form shows fields from `default_global_inputs`
5. User fills: Origin=SFO, Destination=APC, Dates=2026-03-15
6. Calls `ExecuteTemplate()` with direct params
7. Execution proceeds without AI extraction

### Flow 4: Share Template
1. User exports template → Gets short code "napa-wknd"
2. Shares URL: `travelingman.app/v2/s/napa-wknd`
3. Friend clicks link
4. Middleware resolves short code → Redirects to `/v2/template/napa-wknd`
5. Friend sees TemplateDetail and can run it

---

## Component Reference

### Layout Components

#### AppV2.tsx
- Root V2 component
- Wraps all V2 routes
- Provides V2Context provider
- Navigation header with AI/Manual toggle

#### V2Landing.tsx
- Hero section
- Two CTAs: "Plan a Trip" and "Browse Templates"
- Recent templates preview
- Value proposition for "Travel Scripts"

### Execution Components

#### V2Plan.tsx
**Props**: None
**State**: query (string), loading (boolean), mode (AI|Manual)
**Flow**:
- AI Mode: Textarea for natural language
- Manual Mode: Direct blueprint creation form (advanced)
- On submit: Calls `Plan()` → Redirects to `/v2/plan/{executionId}`

#### V2Execution.tsx
**Props**: executionId (from route params)
**State**: context (ExecutionContext), blueprint (Blueprint), loading (boolean)
**Flow**:
- On mount: Fetches execution state
- Renders BlueprintPlayer with current state
- Handles resume callbacks
- Shows export button when complete

#### BlueprintPlayer.tsx
**Props**: 
- blueprint: Blueprint
- context: ExecutionContext
- onResume: (blockId: string, input: VariableValue) => Promise<void>
- loading: boolean

**Renders**:
- **Timeline**: Completed steps with visual indicators
- **Current Step**: Active block with interaction UI
  - SELECT block: Grid of selectable cards (flights/hotels)
  - SEARCH block: Loading spinner
  - CALCULATE block: Computed value display
- **Progress Bar**: Overall completion percentage

### Template Components

#### TemplateGallery.tsx
**Props**: None
**State**: templates (TemplateInfo[]), filters, pagination
**Features**:
- Grid of template cards
- Search by name/tag
- Filter by author
- Sort by popularity/created date
- "Create Template" button (redirects to V2Plan)

#### TemplateDetail.tsx
**Props**: shortCode (from route params)
**State**: template (TemplateInfo), blueprint (Blueprint)
**Renders**:
- Template name, description, author
- Blueprint visualization (read-only flow diagram)
- Default parameters display
- Usage count
- Tags
- "Run This" button
- "Share" button (copies short URL)

#### ParameterInputModal.tsx
**Props**:
- template: TemplateInfo
- isOpen: boolean
- onClose: () => void
- onExecute: (params: Record<string, string>) => void

**Tabs**:
- **AI Mode**: 
  - Textarea: "Describe your trip..."
  - Loading state during extraction
  - Shows extracted params as confirmation
  - "Missing parameters" warning if any
- **Manual Mode**:
  - Form generated from `default_global_inputs`
  - Input validation
  - Pre-filled with template defaults

#### ExportTemplateModal.tsx
**Props**:
- executionId: string
- blueprint: Blueprint
- isOpen: boolean
- onClose: () => void

**Fields**:
- Name (required)
- Description
- Tags (comma-separated)
- Default global inputs (pre-filled from execution, editable)
- Visibility (Public/Private)
- Generated short code preview

### Utility Components

#### BlockCard.tsx
Renders a single block in the timeline:
- Icon based on block type (Flight, Hotel, Select, etc.)
- Block name
- Execution status (pending/running/complete)
- Output summary (if complete)

#### SelectionGrid.tsx
**Props**:
- options: VariableValue[]
- onSelect: (option: VariableValue) => void
- loading: boolean

Renders options as selectable cards:
- Flight cards: Carrier, route, time, price
- Hotel cards: Name, location, rating, price
- Visual hover states
- Loading spinner on selection

#### VariableCard.tsx
**Props**:
- value: VariableValue
- compact?: boolean
- selectable?: boolean

Renders typed values:
- Transport/Flight: Route, carrier, price
- Accommodation: Name, location, dates
- Primitives: Formatted strings

---

## API Integration

### New Service Methods (protos/v2/template.proto)

```protobuf
service TravelTemplateService {
    // Export execution as template
    rpc CreateTemplate(CreateTemplateRequest) returns (CreateTemplateResponse);
    
    // Browse templates
    rpc ListTemplates(ListTemplatesRequest) returns (ListTemplatesResponse);
    
    // Get single template
    rpc GetTemplate(GetTemplateRequest) returns (GetTemplateResponse);
    
    // AI parameter extraction
    rpc ExtractParameters(ExtractParametersRequest) returns (ExtractParametersResponse);
    
    // Execute template with parameters
    rpc ExecuteTemplate(ExecuteTemplateRequest) returns (ExecuteTemplateResponse);
}
```

### Request/Response Types

```protobuf
message CreateTemplateRequest {
    string execution_id = 1;
    string name = 2;
    string description = 3;
    map<string, string> default_global_inputs = 4;
    bool is_public = 5;
    repeated string tags = 6;
}

message CreateTemplateResponse {
    string template_id = 1;
    string short_url = 2;
}

message ListTemplatesRequest {
    string author_id = 1;
    string tag = 2;
    int32 limit = 3;
    int32 offset = 4;
}

message ListTemplatesResponse {
    repeated TemplateInfo templates = 1;
    int32 total_count = 2;
}

message TemplateInfo {
    string template_id = 1;
    string name = 2;
    string description = 3;
    string author_id = 4;
    int32 usage_count = 5;
    map<string, string> default_global_inputs = 6;
    repeated string tags = 7;
    string created_at = 8;
}

message ExtractParametersRequest {
    string template_id = 1;
    string natural_language_query = 2;
}

message ExtractParametersResponse {
    map<string, string> extracted_parameters = 1;
    bool confidence_high = 2;
    repeated string missing_parameters = 3;
}

message ExecuteTemplateRequest {
    string template_id = 1;
    map<string, string> global_inputs = 2;
    string user_id = 3;
    bool use_ai_mode = 4;
    string natural_language_query = 5;
}

message ExecuteTemplateResponse {
    string execution_id = 1;
    Blueprint blueprint = 2;
    ExecutionContext context = 3;
}
```

---

## State Management (V2Context)

```typescript
interface V2State {
    // Current execution
    currentExecution: {
        executionId: string;
        blueprint: Blueprint;
        context: ExecutionContext;
    } | null;
    
    // Execution history (for current session)
    executionHistory: Array<{
        executionId: string;
        blueprintName: string;
        createdAt: Date;
        status: 'running' | 'paused' | 'completed';
    }>;
    
    // Templates
    templates: TemplateInfo[];
    templatesLoading: boolean;
    templatesError: Error | null;
    
    // UI Mode
    aiModeEnabled: boolean;
    
    // Actions
    startExecution: (query: string) => Promise<void>;
    resumeExecution: (blockId: string, input: VariableValue) => Promise<void>;
    exportAsTemplate: (executionId: string, config: TemplateConfig) => Promise<string>;
    fetchTemplates: (filters?: TemplateFilters) => Promise<void>;
    executeTemplate: (templateId: string, params: Record<string, string>) => Promise<void>;
    setAiMode: (enabled: boolean) => void;
}
```

---

## Design Decisions

### 1. Flat KV Pairs for Parameters
**Decision**: Use flat key-value pairs (strings only)
**Rationale**: 
- Simple for MVP
- Easy to generate forms from
- Works with both AI extraction and manual input
- Complex data can be JSON-stringified if absolutely needed

### 2. JSON Blob Storage
**Decision**: Store blueprints as JSON blobs in database
**Rationale**:
- Flexible schema evolution
- Easy to debug (human-readable)
- Versioned via `schema_version` field in JSON
- Can add indexes on specific JSON paths if needed later

### 3. Anonymous Template Creation
**Decision**: Allow anyone to create templates, no auth required
**Rationale**:
- Lowers barrier to entry
- Viral growth potential
- Can add auth/reputation later
- Public/private visibility control is sufficient for now

### 4. AI Mode as Default
**Decision**: AI-assisted input is the default, manual is opt-in
**Rationale**:
- Matches "robo-advisor" positioning
- Better UX for casual users
- Manual mode available for power users
- Toggle is prominent and persistent

### 5. Short URL Sharing
**Decision**: Use short codes (base32 of template_id)
**Rationale**:
- Easy to share on social media
- No user accounts needed
- Resolves to canonical URL
- Future: Analytics on short URL clicks

---

## Implementation Phases

### Phase 1: Foundation (Days 1-2)
- [ ] Add react-router-dom dependency
- [ ] Create V2 route structure in App.tsx
- [ ] Create V2Context and provider
- [ ] Create AppV2.tsx with navigation
- [ ] Create V2Landing.tsx

### Phase 2: Execution UI (Days 3-4)
- [ ] Create V2Plan.tsx (query input)
- [ ] Create V2Execution.tsx (execution container)
- [ ] Create BlueprintPlayer.tsx
- [ ] Create BlockCard.tsx
- [ ] Create SelectionGrid.tsx
- [ ] Create VariableCard.tsx
- [ ] Wire up Plan/Resume API calls

### Phase 3: Template UI (Days 5-6)
- [ ] Create TemplateGallery.tsx
- [ ] Create TemplateDetail.tsx
- [ ] Create ParameterInputModal.tsx
- [ ] Create ExportTemplateModal.tsx
- [ ] Implement AI/Manual toggle

### Phase 4: Backend Extensions (Days 7-8)
- [ ] Create template.proto service definitions
- [ ] Create blueprint_templates table migration
- [ ] Create template_repository.go
- [ ] Create template_service.go
- [ ] Create parameter_extractor.go (AI agent)
- [ ] Register new service in main.go

### Phase 5: Integration & Polish (Days 9-10)
- [ ] Short URL middleware
- [ ] Template sharing flow
- [ ] Export functionality
- [ ] Error handling and loading states
- [ ] Responsive design pass

### Phase 6: Testing (Day 11)
- [ ] End-to-end: Create → Execute → Export → Run template
- [ ] AI mode parameter extraction
- [ ] Manual mode form generation
- [ ] Template sharing and resolution
- [ ] Mobile responsiveness

---

## Key Files Reference

### Frontend
```
ui/src/v2/
├── AppV2.tsx                 # Root V2 component
├── V2Landing.tsx             # Landing page
├── V2Plan.tsx                # New execution
├── V2Execution.tsx           # Active execution
├── BlueprintPlayer.tsx       # Execution visualizer
├── TemplateGallery.tsx       # Browse templates
├── TemplateDetail.tsx        # View template
├── components/
│   ├── BlockCard.tsx         # Timeline block
│   ├── SelectionGrid.tsx     # Option selector
│   ├── VariableCard.tsx      # Value renderer
│   ├── ParameterInputModal.tsx
│   └── ExportTemplateModal.tsx
├── context/
│   └── V2Context.tsx         # State management
└── hooks/
    ├── useExecution.ts       # Execution lifecycle
    ├── useTemplates.ts       # Template CRUD
    └── useParameterExtraction.ts
```

### Backend
```
protos/v2/
├── template.proto            # New service definitions

apis/v2/
├── template_service.go       # Template endpoints

orm/v2/
├── template.go               # Template models

core/v2/
├── compiler/
│   └── parameter_extractor.go # AI parameter extraction
```

---

## Open Questions

1. **Template Discovery**: How do users find templates?
   - Option A: Curated featured list
   - Option B: Full-text search
   - Option C: Tag-based browsing
   - **Decision**: Start with curated featured + tag browse, add search later

2. **Parameter Validation**: How strict should validation be?
   - Option A: Lenient (ignore unknown params, use defaults for missing)
   - Option B: Strict (fail on unknown, require all)
   - **Decision**: Lenient with warnings displayed to user

3. **Execution Persistence**: How long do we keep execution state?
   - Option A: Forever
   - Option B: 30 days
   - Option C: Until user deletes
   - **Decision**: 90 days default, allow "save permanently" for exports

---

## Success Metrics

- **Template Creation**: X templates created per day
- **Template Reuse**: Y% of executions come from templates (not fresh queries)
- **AI vs Manual**: Z% of users prefer AI mode
- **Share Rate**: W% of templates are shared via short URL
- **Completion Rate**: Completion % for blueprint executions vs V1 static queries

---

## Future Enhancements

1. **Forking**: Allow users to fork and modify existing templates
2. **Ratings/Reviews**: Star ratings on templates
3. **Categories**: Beyond tags (e.g., "Weekend Getaways", "Business Travel")
4. **Collaborative Editing**: Multiple authors on a template
5. **Conditional Logic**: If/else blocks in blueprints based on parameters
6. **Custom Blocks**: User-defined reusable block types
7. **Mobile App**: Native apps with push notifications for paused executions

---

*Last Updated: 2026-02-12*
*Status: Planning Complete, Ready for Implementation*
