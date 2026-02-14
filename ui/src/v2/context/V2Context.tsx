import React, { createContext, useContext, useState, useCallback, ReactNode } from 'react';
import { PromiseClient } from "@connectrpc/connect";
import { TravelServiceV2 } from "../../gen/protos/v2/service_connect";
import {
    Blueprint,
    ExecutionContext,
    VariableValue
} from "../../gen/protos/v2/blueprint_pb";
import { TemplateInfo } from "../../gen/protos/v2/template_pb";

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
}

// V2 Context interface
interface V2ContextType extends V2State {
    // Actions
    startExecution: (query: string) => Promise<void>;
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
    });

    // Start new execution from natural language query
    const startExecution = useCallback(async (query: string) => {
        setState(prev => ({ ...prev, isLoading: true, error: null }));
        
        try {
            let response;
            if (state.aiModeEnabled) {
                response = await client.plan({ query });
            } else {
                console.log('V2Context: Using mock Plan endpoint (AI mode disabled)');
                response = await client.planMock({ query });
            }
            
            if (response.context && response.blueprint) {
                const newExecution = {
                    executionId: response.context.executionId,
                    blueprint: response.blueprint,
                    context: response.context,
                };
                
                setState(prev => ({
                    ...prev,
                    currentExecution: newExecution,
                    executionHistory: [
                        {
                            executionId: response.context!.executionId,
                            blueprintName: response.blueprint!.name,
                            createdAt: new Date(),
                            status: response.context!.isPaused ? 'paused' : 'running',
                        },
                        ...prev.executionHistory,
                    ],
                    isLoading: false,
                }));
            }
        } catch (err) {
            setState(prev => ({
                ...prev,
                isLoading: false,
                error: err instanceof Error ? err : new Error('Failed to start execution'),
            }));
            throw err;
        }
    }, [client, state.aiModeEnabled]);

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

export type { ExecutionHistoryEntry, TemplateFilters, TemplateConfig };
