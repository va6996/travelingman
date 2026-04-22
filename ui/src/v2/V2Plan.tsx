import { useState } from 'react';
import {
    Box,
    Container,
    Heading,
    Text,
    Textarea,
    Button,
    VStack,
    HStack,
    Card,
    CardBody,
    Icon,
    useToast,
    FormControl,
    FormLabel,
    Input,
    SimpleGrid,
    Badge,
    Alert,
    AlertIcon,
} from '@chakra-ui/react';
import { useNavigate } from 'react-router-dom';
import { MdSend, MdAutoAwesome, MdEdit, MdLightbulb } from 'react-icons/md';
import { useV2 } from './context/V2Context';
import { ClarificationForm } from './components/ClarificationForm';

export const V2Plan = () => {
    const [query, setQuery] = useState('');
    const [manualInputs, setManualInputs] = useState({
        origin: '',
        destination: '',
        dates: '',
        travelers: '1',
    });
    const { 
        aiModeEnabled, 
        startExecution, 
        submitClarification,
        cancelClarification,
        isLoading, 
        clarification 
    } = useV2();
    const navigate = useNavigate();
    const toast = useToast();

    const handleSubmit = async () => {
        if (aiModeEnabled && !query.trim()) {
            toast({
                title: 'Please describe your trip',
                status: 'warning',
                duration: 3000,
            });
            return;
        }

        if (!aiModeEnabled && (!manualInputs.origin || !manualInputs.destination)) {
            toast({
                title: 'Please fill in required fields',
                status: 'warning',
                duration: 3000,
            });
            return;
        }

        const planQuery = aiModeEnabled
            ? query
            : `Trip from ${manualInputs.origin} to ${manualInputs.destination} for ${manualInputs.travelers} traveler(s) on ${manualInputs.dates}`;

        try {
            const success = await startExecution(planQuery);
            // Only navigate if execution actually started (not if clarification needed)
            if (success) {
                navigate('/v2/plan/executing');
            }
        } catch (err) {
            console.error('V2Plan: Error in handleSubmit:', err);
            // Error is handled by context and shown in toast via AppV2
        }
    };

    const handleClarificationSubmit = async (answers: Record<string, string>) => {
        try {
            const success = await submitClarification(answers);
            // Only navigate if execution actually started (not if clarification still needed)
            if (success) {
                navigate('/v2/plan/executing');
            }
        } catch (err) {
            // Error is handled by context
        }
    };

    const handleClarificationCancel = () => {
        cancelClarification();
        // Reset the query so user can try again
        setQuery('');
    };

    const exampleQueries = [
        'Weekend getaway to Napa Valley from San Francisco',
        '3-day business trip to New York with direct flights',
        'Family vacation to Orlando for 4 people next month',
        'Romantic Paris trip for 2 with boutique hotels',
    ];

    return (
        <Container maxW="container.lg" py={8}>
            <VStack spacing={8} align="stretch">
                {/* Header */}
                <Box textAlign="center">
                    <Heading size="xl" mb={2}>
                        Plan Your Trip
                    </Heading>
                    <Text color="gray.600">
                        {aiModeEnabled 
                            ? 'Describe your ideal trip and let AI do the planning'
                            : 'Fill in the details to start planning manually'
                        }
                    </Text>
                </Box>

                {/* Mode Indicator */}
                <Alert status={aiModeEnabled ? 'info' : 'warning'} borderRadius="md">
                    <AlertIcon />
                    <Box>
                        <Text fontWeight="bold">
                            {aiModeEnabled ? 'AI Mode Active' : 'Manual Mode Active'}
                        </Text>
                        <Text fontSize="sm">
                            {aiModeEnabled 
                                ? 'You can use natural language to describe your trip'
                                : 'Provide structured inputs for precise control'
                            }
                        </Text>
                    </Box>
                </Alert>

                {/* Debug: Show clarification state */}
                {clarification.needed && (
                    <div style={{ padding: '10px', background: '#ffeb3b', margin: '10px 0' }}>
                        <strong>Debug:</strong> Clarification needed: {clarification.needed ? 'YES' : 'NO'}<br/>
                        Data: {clarification.data ? 'PRESENT' : 'NULL'}<br/>
                        Questions: {clarification.data?.questions?.length || 0}<br/>
                        Message: {clarification.data?.message?.substring(0, 100)}...
                    </div>
                )}

                {/* Clarification Form */}
                {clarification.needed && clarification.data && (
                    <ClarificationForm
                        clarification={clarification.data}
                        onSubmit={handleClarificationSubmit}
                        onCancel={handleClarificationCancel}
                        isLoading={isLoading}
                    />
                )}

                {/* Input Section */}
                {!clarification.needed && (
                <Card variant="outline" borderWidth={2} borderColor="blue.200">
                    <CardBody p={8}>
                        <VStack spacing={6} align="stretch">
                            {aiModeEnabled ? (
                                // AI Mode: Natural Language Input
                                <>
                                    <FormControl>
                                        <FormLabel fontSize="lg" fontWeight="medium">
                                            <HStack>
                                                <Icon as={MdAutoAwesome} color="purple.500" />
                                                <Text>Describe your trip</Text>
                                            </HStack>
                                        </FormLabel>
                                        <Textarea
                                            value={query}
                                            onChange={(e) => setQuery(e.target.value)}
                                            placeholder="e.g., Weekend in Napa Valley from San Francisco with my partner, leaving Friday afternoon..."
                                            size="lg"
                                            minH="150px"
                                            focusBorderColor="blue.400"
                                        />
                                    </FormControl>

                                    {/* Example Queries */}
                                    <Box>
                                        <Text fontSize="sm" fontWeight="medium" color="gray.500" mb={3}>
                                            <Icon as={MdLightbulb} mr={1} />
                                            Try these examples:
                                        </Text>
                                        <SimpleGrid columns={{ base: 1, md: 2 }} spacing={2}>
                                            {exampleQueries.map((example, idx) => (
                                                <Button
                                                    key={idx}
                                                    size="sm"
                                                    variant="ghost"
                                                    justifyContent="flex-start"
                                                    onClick={() => setQuery(example)}
                                                    leftIcon={<Icon as={MdLightbulb} color="yellow.500" />}
                                                >
                                                    <Text noOfLines={1} fontSize="xs">
                                                        {example}
                                                    </Text>
                                                </Button>
                                            ))}
                                        </SimpleGrid>
                                    </Box>
                                </>
                            ) : (
                                // Manual Mode: Structured Input
                                <>
                                    <FormControl isRequired>
                                        <FormLabel>
                                            <HStack>
                                                <Icon as={MdEdit} color="blue.500" />
                                                <Text>Origin</Text>
                                            </HStack>
                                        </FormLabel>
                                        <Input
                                            value={manualInputs.origin}
                                            onChange={(e) => setManualInputs(prev => ({ ...prev, origin: e.target.value }))}
                                            placeholder="e.g., San Francisco (SFO)"
                                        />
                                    </FormControl>

                                    <FormControl isRequired>
                                        <FormLabel>Destination</FormLabel>
                                        <Input
                                            value={manualInputs.destination}
                                            onChange={(e) => setManualInputs(prev => ({ ...prev, destination: e.target.value }))}
                                            placeholder="e.g., New York (JFK)"
                                        />
                                    </FormControl>

                                    <FormControl>
                                        <FormLabel>Dates</FormLabel>
                                        <Input
                                            value={manualInputs.dates}
                                            onChange={(e) => setManualInputs(prev => ({ ...prev, dates: e.target.value }))}
                                            placeholder="e.g., March 15-17, 2026"
                                        />
                                    </FormControl>

                                    <FormControl>
                                        <FormLabel>Number of Travelers</FormLabel>
                                        <Input
                                            type="number"
                                            min={1}
                                            value={manualInputs.travelers}
                                            onChange={(e) => setManualInputs(prev => ({ ...prev, travelers: e.target.value }))}
                                        />
                                    </FormControl>
                                </>
                            )}

                            {/* Submit Button */}
                            <Button
                                size="lg"
                                colorScheme="blue"
                                onClick={handleSubmit}
                                isLoading={isLoading}
                                loadingText="Planning..."
                                leftIcon={isLoading ? undefined : <Icon as={MdSend} />}
                                mt={4}
                            >
                                {aiModeEnabled ? 'Start AI Planning' : 'Start Planning'}
                            </Button>
                        </VStack>
                    </CardBody>
                </Card>
                )}

                {/* Tips Section */}
                <SimpleGrid columns={{ base: 1, md: 2 }} spacing={6}>
                    <Card variant="subtle">
                        <CardBody>
                            <VStack align="start" spacing={2}>
                                <Badge colorScheme="green">Tip</Badge>
                                <Text fontSize="sm" fontWeight="medium">Be Specific</Text>
                                <Text fontSize="sm" color="gray.600">
                                    Include dates, number of travelers, budget, and any preferences 
                                    (direct flights, boutique hotels, etc.)
                                </Text>
                            </VStack>
                        </CardBody>
                    </Card>

                    <Card variant="subtle">
                        <CardBody>
                            <VStack align="start" spacing={2}>
                                <Badge colorScheme="blue">Interactive</Badge>
                                <Text fontSize="sm" fontWeight="medium">Make Choices</Text>
                                <Text fontSize="sm" color="gray.600">
                                    The AI will present options at each step. You choose flights, 
                                    hotels, and activities that match your style.
                                </Text>
                            </VStack>
                        </CardBody>
                    </Card>
                </SimpleGrid>
            </VStack>
        </Container>
    );
};
