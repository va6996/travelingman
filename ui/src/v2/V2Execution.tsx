import { useEffect } from 'react';
import {
    Box,
    Container,
    Heading,
    Text,
    Button,
    VStack,
    HStack,
    Spinner,
    useToast,
    Alert,
    AlertIcon,
    Card,
    CardBody,
    Badge,
} from '@chakra-ui/react';
import { useParams, useNavigate } from 'react-router-dom';
import { MdArrowBack, MdRefresh } from 'react-icons/md';
import { useV2 } from './context/V2Context';
import { BlueprintPlayer } from './components/BlueprintPlayer';

export const V2Execution = () => {
    const { executionId } = useParams<{ executionId: string }>();
    const navigate = useNavigate();
    const toast = useToast();
    const { currentExecution, isLoading, error, loadExecution } = useV2();

    // Handle special "executing" route (active execution without ID in URL yet)
    const isNewExecution = executionId === 'executing';

    useEffect(() => {
        // If we have a new execution in context, update the URL
        if (isNewExecution && currentExecution) {
            navigate(`/v2/plan/${currentExecution.executionId}`, { replace: true });
        }
        // If we're on a specific execution ID, load it
        else if (executionId && executionId !== 'executing') {
            loadExecution(executionId);
        }
    }, [executionId, currentExecution, isNewExecution, navigate, loadExecution]);

    // Show loading state while waiting for execution
    if (isNewExecution && !currentExecution) {
        return (
            <Container maxW="container.lg" py={20}>
                <VStack spacing={8} align="center">
                    <Spinner size="xl" color="blue.500" thickness="4px" />
                    <VStack spacing={2} textAlign="center">
                        <Heading size="lg">Creating Your Trip Plan</Heading>
                        <Text color="gray.600">
                            AI is building your personalized itinerary...
                        </Text>
                    </VStack>
                </VStack>
            </Container>
        );
    }

    // Show error state
    if (error && !currentExecution) {
        return (
            <Container maxW="container.lg" py={8}>
                <Alert status="error" borderRadius="md" mb={6}>
                    <AlertIcon />
                    <Box>
                        <Text fontWeight="bold">Failed to load execution</Text>
                        <Text>{error.message}</Text>
                    </Box>
                </Alert>
                <Button
                    leftIcon={<MdArrowBack />}
                    onClick={() => navigate('/v2/plan')}
                >
                    Back to Planning
                </Button>
            </Container>
        );
    }

    // Show loading while fetching existing execution
    if (isLoading && !currentExecution) {
        return (
            <Container maxW="container.lg" py={20}>
                <VStack spacing={8} align="center">
                    <Spinner size="xl" color="blue.500" />
                    <Text>Loading execution...</Text>
                </VStack>
            </Container>
        );
    }

    // No execution found - show helpful message instead of redirecting
    if (!currentExecution) {
        return (
            <Container maxW="container.lg" py={8}>
                <Alert status="info" borderRadius="md" mb={6}>
                    <AlertIcon />
                    <Box>
                        <Text fontWeight="bold">Setting up your trip plan...</Text>
                        <Text fontSize="sm" mt={1}>
                            Execution ID: {executionId}
                        </Text>
                        <Text fontSize="sm" color="gray.600" mt={2}>
                            If this persists, please go back and try again.
                        </Text>
                    </Box>
                </Alert>
                <HStack spacing={3}>
                    <Button
                        leftIcon={<MdArrowBack />}
                        onClick={() => navigate('/v2/plan')}
                    >
                        Back to Planning
                    </Button>
                    <Button
                        variant="ghost"
                        leftIcon={<MdRefresh />}
                        onClick={() => window.location.reload()}
                    >
                        Refresh
                    </Button>
                </HStack>
            </Container>
        );
    }

    const { blueprint, context } = currentExecution;

    return (
        <Container maxW="container.xl" py={8}>
            <VStack spacing={6} align="stretch">
                {/* Header */}
                <HStack justify="space-between" align="flex-start">
                    <Box>
                        <HStack spacing={3} mb={2}>
                            <Heading size="lg">{blueprint.name}</Heading>
                            {context.isPaused && (
                                <Badge colorScheme="yellow" size="sm">
                                    Paused
                                </Badge>
                            )}
                            {!context.isPaused && !context.currentBlockId && (
                                <Badge colorScheme="green" size="sm">
                                    Complete
                                </Badge>
                            )}
                        </HStack>
                        <Text color="gray.600" fontSize="sm">
                            Execution ID: {context.executionId}
                        </Text>
                    </Box>
                    <HStack spacing={2}>
                        <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => navigate('/v2/plan')}
                        >
                            New Plan
                        </Button>
                        {context.isPaused && (
                            <Button
                                variant="ghost"
                                size="sm"
                                leftIcon={<MdRefresh />}
                                onClick={() => window.location.reload()}
                            >
                                Refresh
                            </Button>
                        )}
                    </HStack>
                </HStack>

                {/* Blueprint Player */}
                <BlueprintPlayer
                    blueprint={blueprint}
                    context={context}
                />

                {/* Completion Actions */}
                {!context.isPaused && !context.currentBlockId && (
                    <Card borderLeft="4px solid" borderColor="green.400" bg="green.50">
                        <CardBody>
                            <VStack align="start" spacing={4}>
                                <Heading size="md" color="green.700">
                                    Trip Planning Complete!
                                </Heading>
                                <Text color="green.600">
                                    Your itinerary is ready. You can export this trip as a template 
                                    to share with others.
                                </Text>
                                <HStack spacing={3}>
                                    <Button
                                        colorScheme="green"
                                        onClick={() => {
                                            // TODO: Open export modal
                                            toast({
                                                title: 'Export feature coming soon',
                                                status: 'info',
                                                duration: 3000,
                                            });
                                        }}
                                    >
                                        Export as Template
                                    </Button>
                                    <Button
                                        variant="outline"
                                        onClick={() => navigate('/v2/templates')}
                                    >
                                        Browse More Templates
                                    </Button>
                                </HStack>
                            </VStack>
                        </CardBody>
                    </Card>
                )}
            </VStack>
        </Container>
    );
};
