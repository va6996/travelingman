import React, { createContext, useContext, useState, useCallback, ReactNode } from 'react';
import { PromiseClient } from "@connectrpc/connect";
import { TravelServiceV2 } from "../../gen/protos/v2/service_connect";
import {
    Blueprint,
    ExecutionContext,
    VariableValue
} from "../../gen/protos/v2/blueprint_pb";
import { TemplateInfo } from "../../gen/protos/v2/template_pb";
import { ClarificationNeeded } from "../../gen/protos/v2/service_pb";

// Execution history entry
interface ExecutionHistoryEntry {
    executionId: string;
    blueprintName: string;
    createdAt: Date;
    status: 'running' | 'paused' | 'completed';
}

// Template filters
interface TemplateFilters {
    authorId?: string;
    tag?: string;
    limit?: number;
    offset?: number;
}

// Template configuration for export
interface TemplateConfig {
    name: string;
    description: string;
    defaultGlobalInputs: Record<string, string>;
    isPublic: boolean;
    tags: string[];
}

// Clarification state
interface ClarificationState {
    needed: boolean;
    data: ClarificationNeeded | null;
    partialQuery: string;
}

// V2 State interface
interface V2State {
    // Current execution
    currentExecution: {
        executionId: string;
        blueprint: Blueprint;
        context: ExecutionContext;
    } | null;
    
    // Execution history (for current session)
    executionHistory: ExecutionHistoryEntry[];
    
    // Templates
    templates: TemplateInfo[];
    templatesLoading: boolean;
    templatesError: Error | null;
    templatesTotalCount: number;
    
    // UI Mode
    aiModeEnabled: boolean;
    
    // Loading states
    isLoading: boolean;
    error: Error | null;
    
    // Clarification state
    clarification: ClarificationState;
}

// V2 Context interface
interface V2ContextType extends V2State {
    // Actions
    startExecution: (query: string) => Promise<boolean>; // Returns true if execution started, false if clarification needed
    startExecutionFromBlueprint: (blueprintJson: string) => Promise<boolean>; // Start execution from blueprint JSON directly
    submitClarification: (answers: Record<string, string>) => Promise<boolean>; // Returns true if execution started, false if clarification needed
    cancelClarification: () => void;
    resumeExecution: (blockId: string, input: VariableValue) => Promise<void>;
    loadExecution: (executionId: string) => Promise<void>;
    exportAsTemplate: (executionId: string, config: TemplateConfig) => Promise<string>;
    fetchTemplates: (filters?: TemplateFilters) => Promise<void>;
    executeTemplate: (templateId: string, params: Record<string, string>, useAiMode?: boolean, nlQuery?: string) => Promise<void>;
    extractParameters: (templateId: string, query: string) => Promise<{ params: Record<string, string>; missing: string[] }>;
    setAiMode: (enabled: boolean) => void;
    clearError: () => void;
}

// Create context
const V2Context = createContext<V2ContextType | undefined>(undefined);

// Provider props
interface V2ProviderProps {
    children: ReactNode;
    client: PromiseClient<typeof TravelServiceV2>;
}

// V2 Provider component
export const V2Provider: React.FC<V2ProviderProps> = ({ children, client }) => {
    const [state, setState] = useState<V2State>({
        currentExecution: null,
        executionHistory: [],
        templates: [],
        templatesLoading: false,
        templatesError: null,
        templatesTotalCount: 0,
        aiModeEnabled: true,
        isLoading: false,
        error: null,
        clarification: {
            needed: false,
            data: null,
            partialQuery: '',
        },
    });

    // Start new execution from natural language query
    const startExecution = useCallback(async (query: string) => {
        setState(prev => ({ 
            ...prev, 
            isLoading: true, 
            error: null,
            clarification: { needed: false, data: null, partialQuery: '' },
        }));
        
        try {
            const response = await client.generateIntent({ query });
            console.log('GenerateIntent response:', response);
            console.log('Response result case:', response.result.case);
            console.log('Response result value:', response.result.value);
            
            // Check if clarification is needed
            if (response.result.case === 'clarificationNeeded' && response.result.value) {
                const clarificationData = response.result.value as ClarificationNeeded;
                console.log('Clarification data:', clarificationData);
                console.log('Questions:', clarificationData.questions);
                setState(prev => ({
                    ...prev,
                    isLoading: false,
                    clarification: {
                        needed: true,
                        data: clarificationData,
                        partialQuery: query,
                    },
                }));
                return false; // Clarification needed
            }
            
            // We have an intent, now execute it
            if (response.result.case === 'intent' && response.result.value) {
                console.log('Calling client.plan with query:', query);
                const planResponse = await client.plan({ query });
                console.log('Plan response:', planResponse);
                
                if (planResponse.context && planResponse.blueprint) {
                    const newExecution = {
                        executionId: planResponse.context.executionId,
                        blueprint: planResponse.blueprint,
                        context: planResponse.context,
                    };
                    
                    setState(prev => ({
                        ...prev,
                        currentExecution: newExecution,
                        executionHistory: [
                            {
                                executionId: planResponse.context!.executionId,
                                blueprintName: planResponse.blueprint!.name,
                                createdAt: new Date(),
                                status: planResponse.context!.isPaused ? 'paused' : 'running',
                            },
                            ...prev.executionHistory,
                        ],
                        isLoading: false,
                    }));
                    console.log('Execution set in context, returning true');
                    return true; // Execution started successfully
                } else {
                    console.error('Plan response missing context or blueprint:', planResponse);
                    setState(prev => ({
                        ...prev,
                        isLoading: false,
                        error: new Error('Invalid plan response from server'),
                    }));
                    return false;
                }
            }
            console.log('No intent in response, returning false');
            return false;
        } catch (err) {
            setState(prev => ({
                ...prev,
                isLoading: false,
                error: err instanceof Error ? err : new Error('Failed to start execution'),
            }));
            throw err;
        }
    }, [client]);

    // Start execution from blueprint JSON directly (skipping generateIntent)
    const startExecutionFromBlueprint = useCallback(async (blueprintJson: string) => {
        setState(prev => ({ 
            ...prev, 
            isLoading: true, 
            error: null,
        }));
        
        try {
            const planResponse = await client.plan({ query: blueprintJson });
            
            if (planResponse.context && planResponse.blueprint) {
                const newExecution = {
                    executionId: planResponse.context.executionId,
                    blueprint: planResponse.blueprint,
                    context: planResponse.context,
                };
                
                setState(prev => ({
                    ...prev,
                    currentExecution: newExecution,
                    executionHistory: [
                        {
                            executionId: planResponse.context!.executionId,
                            blueprintName: planResponse.blueprint!.name,
                            createdAt: new Date(),
                            status: planResponse.context!.isPaused ? 'paused' : 'running',
                        },
                        ...prev.executionHistory,
                    ],
                    isLoading: false,
                }));
                return true;
            }
            return false;
        } catch (err) {
            setState(prev => ({
                ...prev,
                isLoading: false,
                error: err instanceof Error ? err : new Error('Failed to start execution'),
            }));
            throw err;
        }
    }, [client]);

    // Submit enhanced query and retry
    const submitClarification = useCallback(async (answers: Record<string, string>) => {
        const enhancedQuery = answers.enhanced_query || answers.query;
        if (!enhancedQuery) return false;
        
        setState(prev => ({ 
            ...prev, 
            isLoading: true, 
            error: null,
            clarification: { needed: false, data: null, partialQuery: '' },
        }));
        
        try {
            // Simply reprocess the enhanced query as a fresh request
            const response = await client.generateIntent({ query: enhancedQuery });
            
            // Check if still needs clarification
            if (response.result.case === 'clarificationNeeded' && response.result.value) {
                setState(prev => ({
                    ...prev,
                    isLoading: false,
                    clarification: {
                        needed: true,
                        data: response.result.value as ClarificationNeeded,
                        partialQuery: enhancedQuery,
                    },
                }));
                return false; // Clarification still needed
            }

            // We have an intent, now execute it
            if (response.result.case === 'intent' && response.result.value) {
                const planResponse = await client.plan({ query: enhancedQuery });

                if (planResponse.context && planResponse.blueprint) {
                    const newExecution = {
                        executionId: planResponse.context.executionId,
                        blueprint: planResponse.blueprint,
                        context: planResponse.context,
                    };

                    setState(prev => ({
                        ...prev,
                        currentExecution: newExecution,
                        clarification: { needed: false, data: null, partialQuery: '' },
                        executionHistory: [
                            {
                                executionId: planResponse.context!.executionId,
                                blueprintName: planResponse.blueprint!.name,
                                createdAt: new Date(),
                                status: planResponse.context!.isPaused ? 'paused' : 'running',
                            },
                            ...prev.executionHistory,
                        ],
                        isLoading: false,
                    }));
                    return true; // Execution started successfully
                }
            }
            return false;
        } catch (err) {
            setState(prev => ({
                ...prev,
                isLoading: false,
                error: err instanceof Error ? err : new Error('Failed to submit clarification'),
            }));
            throw err;
        }
    }, [client, state.clarification]);

    // Cancel clarification
    const cancelClarification = useCallback(() => {
        setState(prev => ({
            ...prev,
            clarification: { needed: false, data: null, partialQuery: '' },
        }));
    }, []);

    // Resume paused execution
    const resumeExecution = useCallback(async (blockId: string, input: VariableValue) => {
        if (!state.currentExecution) {
            throw new Error('No active execution');
        }

        console.log('V2Context.resumeExecution: blockId:', blockId);
        console.log('V2Context.resumeExecution: input type:', input?.value?.case);
        console.log('V2Context.resumeExecution: executionId:', state.currentExecution.executionId);

        setState(prev => ({ ...prev, isLoading: true, error: null }));
        
        try {
            console.log('V2Context.resumeExecution: calling API...');
            const response = await client.resume({
                executionId: state.currentExecution.executionId,
                blockId,
                input,
            });
            
            console.log('V2Context.resumeExecution: API response received');
            
            if (response.context && response.blueprint) {
                setState(prev => ({
                    ...prev,
                    currentExecution: {
                        executionId: response.context!.executionId,
                        blueprint: response.blueprint!,
                        context: response.context!,
                    },
                    isLoading: false,
                    executionHistory: prev.executionHistory.map(h =>
                        h.executionId === response.context!.executionId
                            ? {
                                ...h,
                                status: response.context!.isPaused ? 'paused' : 
                                       (!response.context!.currentBlockId ? 'completed' : 'running'),
                            }
                            : h
                    ),
                }));
            }
        } catch (err) {
            console.error('V2Context.resumeExecution: ERROR:', err);
            setState(prev => ({
                ...prev,
                isLoading: false,
                error: err instanceof Error ? err : new Error('Failed to resume execution'),
            }));
            throw err;
        }
    }, [client, state.currentExecution]);

    // Load existing execution
    const loadExecution = useCallback(async (executionId: string) => {
        // This would require a GetExecution endpoint
        // For now, we'll just note it in history if not present
        setState(prev => {
            const exists = prev.executionHistory.some(h => h.executionId === executionId);
            if (!exists) {
                return {
                    ...prev,
                    executionHistory: [
                        {
                            executionId,
                            blueprintName: 'Loaded Execution',
                            createdAt: new Date(),
                            status: 'paused',
                        },
                        ...prev.executionHistory,
                    ],
                };
            }
            return prev;
        });
    }, []);

    // Export execution as template
    const exportAsTemplate = useCallback(async (executionId: string, config: TemplateConfig): Promise<string> => {
        // This will be implemented when we add the template service
        // For now, return a mock template ID
        console.log('Exporting template:', { executionId, config });
        return `template-${Date.now()}`;
    }, []);

    // Fetch templates
    const fetchTemplates = useCallback(async (_filters?: TemplateFilters) => {
        setState(prev => ({ ...prev, templatesLoading: true, templatesError: null }));
        
        try {
            // This will be implemented when we add the template service
            // For now, return empty array
            setState(prev => ({
                ...prev,
                templates: [],
                templatesLoading: false,
                templatesTotalCount: 0,
            }));
        } catch (err) {
            setState(prev => ({
                ...prev,
                templatesLoading: false,
                templatesError: err instanceof Error ? err : new Error('Failed to fetch templates'),
            }));
            throw err;
        }
    }, []);

    // Execute template with parameters
    const executeTemplate = useCallback(async (
        _templateId: string, 
        _params: Record<string, string>,
        _useAiMode?: boolean,
        _nlQuery?: string
    ) => {
        setState(prev => ({ ...prev, isLoading: true, error: null }));
        
        try {
            // This will be implemented when we add the template service
            // For now, throw an error
            throw new Error('Template service not yet implemented');
        } catch (err) {
            setState(prev => ({
                ...prev,
                isLoading: false,
                error: err instanceof Error ? err : new Error('Failed to execute template'),
            }));
            throw err;
        }
    }, []);

    // Extract parameters using AI
    const extractParameters = useCallback(async (_templateId: string, _query: string): Promise<{ params: Record<string, string>; missing: string[] }> => {
        // This will be implemented when we add the template service
        // For now, return empty result
        return { params: {}, missing: [] };
    }, []);

    // Toggle AI mode
    const setAiMode = useCallback((enabled: boolean) => {
        setState(prev => ({ ...prev, aiModeEnabled: enabled }));
    }, []);

    // Clear error
    const clearError = useCallback(() => {
        setState(prev => ({ ...prev, error: null, templatesError: null }));
    }, []);

    const contextValue: V2ContextType = {
        ...state,
        startExecution,
        startExecutionFromBlueprint,
        submitClarification,
        cancelClarification,
        resumeExecution,
        loadExecution,
        exportAsTemplate,
        fetchTemplates,
        executeTemplate,
        extractParameters,
        setAiMode,
        clearError,
    };

    return (
        <V2Context.Provider value={contextValue}>
            {children}
        </V2Context.Provider>
    );
};

// Hook to use V2 context
export const useV2 = (): V2ContextType => {
    const context = useContext(V2Context);
    if (context === undefined) {
        throw new Error('useV2 must be used within a V2Provider');
    }
    return context;
};

// Hook to check if we're in V2 context
export const useV2Safe = (): V2ContextType | null => {
    return useContext(V2Context) || null;
};

export type { ExecutionHistoryEntry, TemplateFilters, TemplateConfig, ClarificationState };
