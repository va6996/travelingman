package v2

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	agents_v2 "github.com/va6996/travelingman/agents/v2"
	"github.com/va6996/travelingman/core/v2/compiler"
	orm "github.com/va6996/travelingman/orm/v2"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
	"google.golang.org/protobuf/proto"
	"gorm.io/gorm"
)

// TemplateServiceServer implements the TravelTemplateService
type TemplateServiceServer struct {
	db             *gorm.DB
	templateRepo   *orm.BlueprintTemplateRepository
	sessionRepo    *orm.SessionRepository
	agent          agents_v2.TravelAgent
	engine         *compiler.Engine
	parameterAgent *ParameterExtractorAgent
}

// NewTemplateServiceServer creates a new template service
func NewTemplateServiceServer(
	db *gorm.DB,
	agent agents_v2.TravelAgent,
	engine *compiler.Engine,
) *TemplateServiceServer {
	return &TemplateServiceServer{
		db:             db,
		templateRepo:   orm.NewBlueprintTemplateRepository(db),
		sessionRepo:    orm.NewSessionRepository(db),
		agent:          agent,
		engine:         engine,
		parameterAgent: NewParameterExtractorAgent(),
	}
}

// CreateTemplate exports an execution as a reusable template
func (s *TemplateServiceServer) CreateTemplate(ctx context.Context, req *connect.Request[pb_v2.CreateTemplateRequest]) (*connect.Response[pb_v2.CreateTemplateResponse], error) {
	// Get the execution
	session, err := s.sessionRepo.GetByExecutionID(req.Msg.ExecutionId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("execution not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to get execution: %w", err))
	}

	// Generate short template ID (base32 encoded for readability)
	templateID := generateShortID()

	// Serialize default global inputs
	globalInputsJSON, err := json.Marshal(req.Msg.DefaultGlobalInputs)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to marshal global inputs: %w", err))
	}

	// Create template record
	template := &orm.BlueprintTemplate{
		TemplateID:          templateID,
		Name:                req.Msg.Name,
		Description:         req.Msg.Description,
		IsPublic:            req.Msg.IsPublic,
		BlueprintBlob:       session.BlueprintBlob,
		DefaultGlobalInputs: string(globalInputsJSON),
		Tags:                orm.JoinTags(req.Msg.Tags),
	}

	if err := s.templateRepo.Create(template); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to create template: %w", err))
	}

	shortURL := fmt.Sprintf("/v2/template/%s", templateID)

	return connect.NewResponse(&pb_v2.CreateTemplateResponse{
		TemplateId: templateID,
		ShortUrl:   shortURL,
	}), nil
}

// ListTemplates returns a list of available templates
func (s *TemplateServiceServer) ListTemplates(ctx context.Context, req *connect.Request[pb_v2.ListTemplatesRequest]) (*connect.Response[pb_v2.ListTemplatesResponse], error) {
	templates, totalCount, err := s.templateRepo.List(
		req.Msg.AuthorId,
		req.Msg.Tag,
		req.Msg.SearchQuery,
		int(req.Msg.Limit),
		int(req.Msg.Offset),
	)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to list templates: %w", err))
	}

	pbTemplates := make([]*pb_v2.TemplateInfo, len(templates))
	for i, t := range templates {
		pbTemplates[i] = s.toProtoTemplateInfo(t)
	}

	return connect.NewResponse(&pb_v2.ListTemplatesResponse{
		Templates:  pbTemplates,
		TotalCount: int32(totalCount),
	}), nil
}

// GetTemplate returns a specific template with its blueprint
func (s *TemplateServiceServer) GetTemplate(ctx context.Context, req *connect.Request[pb_v2.GetTemplateRequest]) (*connect.Response[pb_v2.GetTemplateResponse], error) {
	template, err := s.templateRepo.GetByID(req.Msg.TemplateId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("template not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to get template: %w", err))
	}

	// Deserialize blueprint
	blueprint := &pb_v2.Blueprint{}
	if err := proto.Unmarshal(template.BlueprintBlob, blueprint); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal blueprint: %w", err))
	}

	return connect.NewResponse(&pb_v2.GetTemplateResponse{
		Template:  s.toProtoTemplateInfo(template),
		Blueprint: blueprint,
	}), nil
}

// ExtractParameters uses AI to extract parameters from natural language
func (s *TemplateServiceServer) ExtractParameters(ctx context.Context, req *connect.Request[pb_v2.ExtractParametersRequest]) (*connect.Response[pb_v2.ExtractParametersResponse], error) {
	// Get template to understand expected parameters
	template, err := s.templateRepo.GetByID(req.Msg.TemplateId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("template not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to get template: %w", err))
	}

	// Parse default inputs
	var defaultInputs map[string]string
	if err := json.Unmarshal([]byte(template.DefaultGlobalInputs), &defaultInputs); err != nil {
		defaultInputs = make(map[string]string)
	}

	// Use parameter extraction agent
	result, err := s.parameterAgent.Extract(ctx, req.Msg.NaturalLanguageQuery, defaultInputs)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("parameter extraction failed: %w", err))
	}

	return connect.NewResponse(&pb_v2.ExtractParametersResponse{
		ExtractedParameters: result.Parameters,
		ConfidenceHigh:      result.ConfidenceHigh,
		MissingParameters:   result.MissingParameters,
		Explanation:         result.Explanation,
	}), nil
}

// ExecuteTemplate runs a template with the provided parameters
func (s *TemplateServiceServer) ExecuteTemplate(ctx context.Context, req *connect.Request[pb_v2.ExecuteTemplateRequest]) (*connect.Response[pb_v2.ExecuteTemplateResponse], error) {
	// Get template
	template, err := s.templateRepo.GetByID(req.Msg.TemplateId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("template not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to get template: %w", err))
	}

	// Deserialize blueprint
	blueprint := &pb_v2.Blueprint{}
	if err := proto.Unmarshal(template.BlueprintBlob, blueprint); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to unmarshal blueprint: %w", err))
	}

	// If AI mode, extract parameters first
	params := req.Msg.GlobalInputs
	if req.Msg.UseAiMode && req.Msg.NaturalLanguageQuery != "" {
		var defaultInputs map[string]string
		if err := json.Unmarshal([]byte(template.DefaultGlobalInputs), &defaultInputs); err != nil {
			defaultInputs = make(map[string]string)
		}

		result, err := s.parameterAgent.Extract(ctx, req.Msg.NaturalLanguageQuery, defaultInputs)
		if err != nil {
			return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("parameter extraction failed: %w", err))
		}

		// Merge extracted params with user-provided params (user takes precedence)
		params = make(map[string]string)
		for k, v := range result.Parameters {
			params[k] = v
		}
		for k, v := range req.Msg.GlobalInputs {
			params[k] = v
		}
	}

	// Convert params to VariableValue map
	globalInputs := make(map[string]*pb_v2.VariableValue)
	for k, v := range params {
		globalInputs[k] = &pb_v2.VariableValue{
			Type:  pb_v2.VariableType_VAR_TYPE_STRING,
			Value: &pb_v2.VariableValue_StringVal{StringVal: v},
		}
	}

	// Execute the blueprint
	execCtx, err := s.engine.Execute(ctx, blueprint, globalInputs)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("execution failed: %w", err))
	}

	// Increment usage count (async)
	go s.templateRepo.IncrementUsageCount(req.Msg.TemplateId)

	return connect.NewResponse(&pb_v2.ExecuteTemplateResponse{
		ExecutionId: execCtx.ExecutionId,
		Blueprint:   blueprint,
		Context:     execCtx,
	}), nil
}

// ShareTemplate generates a shareable link for a template
func (s *TemplateServiceServer) ShareTemplate(ctx context.Context, req *connect.Request[pb_v2.ShareTemplateRequest]) (*connect.Response[pb_v2.ShareTemplateResponse], error) {
	// Verify template exists
	_, err := s.templateRepo.GetByID(req.Msg.TemplateId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("template not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to get template: %w", err))
	}

	shortCode := req.Msg.TemplateId
	fullURL := fmt.Sprintf("%s/v2/template/%s", getBaseURL(), shortCode)

	return connect.NewResponse(&pb_v2.ShareTemplateResponse{
		ShortCode: shortCode,
		FullUrl:   fullURL,
	}), nil
}

// Helper method to convert ORM template to protobuf
func (s *TemplateServiceServer) toProtoTemplateInfo(t *orm.BlueprintTemplate) *pb_v2.TemplateInfo {
	// Parse default inputs
	defaultInputs := make(map[string]string)
	if t.DefaultGlobalInputs != "" {
		json.Unmarshal([]byte(t.DefaultGlobalInputs), &defaultInputs)
	}

	return &pb_v2.TemplateInfo{
		TemplateId:          t.TemplateID,
		Name:                t.Name,
		Description:         t.Description,
		AuthorId:            t.AuthorID,
		UsageCount:          t.UsageCount,
		DefaultGlobalInputs: defaultInputs,
		Tags:                t.GetTags(),
		CreatedAt:           t.CreatedAt.Format(time.RFC3339),
		UpdatedAt:           t.UpdatedAt.Format(time.RFC3339),
		IsPublic:            t.IsPublic,
	}
}

// Helper function to generate short ID
func generateShortID() string {
	// Use first 8 characters of UUID for short, readable IDs
	return uuid.New().String()[:8]
}

// Helper function to get base URL
func getBaseURL() string {
	// In production, this should come from config
	return "https://travelingman.app"
}

// ParameterExtractionResult holds the result of parameter extraction
type ParameterExtractionResult struct {
	Parameters        map[string]string
	ConfidenceHigh    bool
	MissingParameters []string
	Explanation       string
}

// ParameterExtractorAgent extracts parameters from natural language
type ParameterExtractorAgent struct {
	// In real implementation, this would have LLM client
}

// NewParameterExtractorAgent creates a new extractor
func NewParameterExtractorAgent() *ParameterExtractorAgent {
	return &ParameterExtractorAgent{}
}

// Extract extracts parameters from natural language query
func (a *ParameterExtractorAgent) Extract(ctx context.Context, query string, defaults map[string]string) (*ParameterExtractionResult, error) {
	// This is a placeholder implementation
	// In real implementation, this would call an LLM to extract parameters

	result := &ParameterExtractionResult{
		Parameters:        make(map[string]string),
		ConfidenceHigh:    false,
		MissingParameters: []string{},
		Explanation:       "AI extraction not fully implemented yet",
	}

	// Simple keyword matching as fallback
	// In production, replace with actual LLM call
	for key, defaultVal := range defaults {
		// Check if query mentions this parameter
		// This is very naive - real implementation uses LLM
		result.Parameters[key] = defaultVal
		result.MissingParameters = append(result.MissingParameters, key)
	}

	return result, nil
}
