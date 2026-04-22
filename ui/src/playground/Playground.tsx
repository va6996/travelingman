import React, { useState, useCallback } from 'react';
import {
    Box,
    Flex,
    Button,
    Heading,
    HStack,
    useToast,
} from '@chakra-ui/react';
import { Link as RouterLink, useNavigate } from 'react-router-dom';
import { MdDelete } from 'react-icons/md';
import { useV2 } from '../v2/context/V2Context';
import { BlocklyWorkspace } from './BlocklyWorkspace';
import type { GeneratedBlueprint } from './blocks';

export const Playground: React.FC = () => {
    const [blueprint, setBlueprint] = useState<GeneratedBlueprint | null>(null);
    const { startExecutionFromBlueprint, isLoading } = useV2();
    const navigate = useNavigate();
    const toast = useToast();

    const handleBlueprintChange = useCallback((newBlueprint: GeneratedBlueprint) => {
        setBlueprint(newBlueprint);
    }, []);

    const handleExecute = async () => {
        if (!blueprint || blueprint.blocks.length === 0) {
            toast({
                title: 'No blueprint to execute',
                description: 'Add some blocks to the workspace first',
                status: 'warning',
                duration: 3000,
            });
            return;
        }

        try {
            const blueprintJson = JSON.stringify(blueprint);
            const success = await startExecutionFromBlueprint(blueprintJson);
            if (success) {
                toast({
                    title: 'Execution started',
                    status: 'success',
                    duration: 3000,
                });
                navigate('/v2/plan/executing');
            }
        } catch (err) {
            const errorMessage = err instanceof Error ? err.message : 'Unknown error';
            toast({
                title: 'Execution failed',
                description: errorMessage,
                status: 'error',
                duration: 5000,
            });
        }
    };

    const handleClear = () => {
        setBlueprint(null);
        toast({
            title: 'Workspace cleared',
            status: 'info',
            duration: 2000,
        });
    };

    return (
        <Flex direction="column" h="calc(100vh - 72px)" bg="gray.100">
            <Flex
                as="header"
                bg="white"
                boxShadow="sm"
                px={4}
                py={3}
                justify="space-between"
                align="center"
                flexShrink={0}
            >
                <HStack spacing={4}>
                    <RouterLink to="/v2">
                        <Button variant="ghost" size="sm" colorScheme="blue">
                            Back to V2
                        </Button>
                    </RouterLink>
                    <Heading size="md" color="blue.600">
                        Blueprint Playground
                    </Heading>
                </HStack>

                <HStack spacing={3}>
                    <Button
                        variant="outline"
                        size="sm"
                        leftIcon={<MdDelete />}
                        onClick={handleClear}
                    >
                        Clear
                    </Button>
                    <Button
                        colorScheme="blue"
                        size="sm"
                        onClick={handleExecute}
                        isLoading={isLoading}
                        loadingText="Executing..."
                    >
                        Execute
                    </Button>
                </HStack>
            </Flex>

            <Box flex={1} position="relative" minH={0}>
                <Box position="absolute" inset={0} m={4} bg="white" borderRadius="md" boxShadow="md" overflow="hidden">
                    <BlocklyWorkspace onBlueprintChange={handleBlueprintChange} />
                </Box>
            </Box>
        </Flex>
    );
};
