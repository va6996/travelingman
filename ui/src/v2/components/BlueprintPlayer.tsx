import React, { useMemo } from 'react';
import {
    Box,
    VStack,
    HStack,
    Text,
    Badge,
    Card,
    CardBody,
    CardHeader,
    Heading,
    Icon,
    Flex,
    Spinner,
    Alert,
    AlertIcon,
    SimpleGrid,
    useToast,
} from '@chakra-ui/react';
import {
    MdFlight,
    MdHotel,
    MdCheckCircle,
    MdPending,
    MdPlayArrow,
    MdCalculate,
    MdFilterList,
    MdArrowForward,
    MdLocationOn,
    MdCalendarToday,
} from 'react-icons/md';
import { useV2 } from '../context/V2Context';
import {
    Blueprint,
    ExecutionContext,
    Block,
    BlockType,
    VariableValue,
    VariableType,
} from '../../gen/protos/v2/blueprint_pb';
import { Flight, Accommodation, Transport } from '../../gen/protos/itinerary_pb';

interface BlueprintPlayerProps {
    blueprint: Blueprint;
    context: ExecutionContext;
}

export const BlueprintPlayer: React.FC<BlueprintPlayerProps> = ({ blueprint, context }) => {
    const { resumeExecution, isLoading } = useV2();
    const toast = useToast();

    // Sort block history by execution time
    const sortedHistory = useMemo(() => {
        return Object.entries(context.blockHistory)
            .sort(([, a], [, b]) => Number(a.executedAt - b.executedAt))
            .map(([blockId, record]) => ({ blockId, record }));
    }, [context.blockHistory]);

    // Find current block
    const currentBlock = useMemo(() => {
        if (!context.currentBlockId) return null;
        return blueprint.blocks.find(b => b.id === context.currentBlockId);
    }, [blueprint.blocks, context.currentBlockId]);

    // Handle selection
    const handleSelect = async (blockId: string, selection: VariableValue) => {
        try {
            await resumeExecution(blockId, selection);
        } catch (err) {
            toast({
                title: 'Failed to make selection',
                description: err instanceof Error ? err.message : 'Unknown error',
                status: 'error',
                duration: 5000,
                isClosable: true,
            });
        }
    };

    return (
        <VStack spacing={6} align="stretch">
            {/* Execution Timeline */}
            <VStack spacing={4} align="stretch">
                {sortedHistory.map(({ blockId, record }, idx) => {
                    const block = blueprint.blocks.find(b => b.id === blockId);
                    if (!block) return null;
                    
                    const isLast = idx === sortedHistory.length - 1;
                    const isCurrent = blockId === context.currentBlockId;
                    
                    return (
                        <BlockTimelineItem
                            key={blockId}
                            block={block}
                            outputs={record.outputs}
                            isLast={isLast}
                            isCurrent={isCurrent}
                        />
                    );
                })}

                {/* Active/Paused Block */}
                {context.isPaused && currentBlock && (
                    <ActiveBlock
                        block={currentBlock}
                        context={context}
                        onSelect={handleSelect}
                        isLoading={isLoading}
                    />
                )}

                {/* Completed indicator */}
                {!context.isPaused && !context.currentBlockId && sortedHistory.length > 0 && (
                    <Flex justify="center" pt={4}>
                        <HStack spacing={2} color="green.500">
                            <Icon as={MdCheckCircle} boxSize={6} />
                            <Text fontWeight="medium">Execution Complete</Text>
                        </HStack>
                    </Flex>
                )}
            </VStack>
        </VStack>
    );
};

// Timeline Item Component
interface BlockTimelineItemProps {
    block: Block;
    outputs: { [key: string]: VariableValue };
    isLast: boolean;
    isCurrent: boolean;
}

const BlockTimelineItem: React.FC<BlockTimelineItemProps> = ({ 
    block, 
    outputs, 
    isLast,
    isCurrent
}) => {
    const summary = useMemo(() => {
        switch (block.type) {
            case BlockType.SEARCH_FLIGHT:
            case BlockType.SEARCH_HOTEL:
                const optionsCount = outputs['options'] ? getListLength(outputs['options']) : 0;
                return `${optionsCount} options found`;
            
            case BlockType.SELECT:
                const selection = outputs['selection'];
                if (selection) {
                    return <VariableSummary value={selection} />;
                }
                return 'Waiting for selection...';
            
            case BlockType.CALCULATE:
                const result = outputs['result'] || outputs['total_cost'];
                if (result) return `Result: ${formatValue(result)}`;
                return 'Calculated';
            
            case BlockType.FILTER:
                const filtered = outputs['filtered'];
                const filteredCount = filtered ? getListLength(filtered) : 0;
                return `${filteredCount} items after filter`;
            
            default:
                return 'Completed';
        }
    }, [block.type, outputs]);

    return (
        <Flex position="relative">
            {/* Timeline Line */}
            {!isLast && (
                <Box
                    position="absolute"
                    left="24px"
                    top="48px"
                    bottom="-24px"
                    width="2px"
                    bg="gray.200"
                    zIndex={0}
                />
            )}

            {/* Icon */}
            <Box zIndex={1} mr={4}>
                <Flex
                    align="center"
                    justify="center"
                    w="48px"
                    h="48px"
                    borderRadius="full"
                    bg={isCurrent ? 'blue.500' : 'green.100'}
                    color={isCurrent ? 'white' : 'green.600'}
                    boxShadow="sm"
                >
                    <BlockIcon type={block.type} />
                </Flex>
            </Box>

            {/* Content */}
            <Box flex={1} pt={2}>
                <Card 
                    variant={isCurrent ? 'elevated' : 'outline'} 
                    size="sm"
                    borderColor={isCurrent ? 'blue.300' : undefined}
                >
                    <CardHeader pb={2}>
                        <HStack justify="space-between">
                            <Text fontWeight="bold" fontSize="md">
                                {block.name}
                            </Text>
                            <Badge colorScheme={isCurrent ? 'blue' : 'green'} size="sm">
                                {isCurrent ? 'Current' : 'Complete'}
                            </Badge>
                        </HStack>
                    </CardHeader>
                    <CardBody pt={0}>
                        <Box 
                            mt={2} 
                            p={2} 
                            bg="gray.50" 
                            borderRadius="md"
                            fontSize="sm"
                            color="gray.600"
                        >
                            {summary}
                        </Box>
                    </CardBody>
                </Card>
            </Box>
        </Flex>
    );
};

// Active Block Component
interface ActiveBlockProps {
    block: Block;
    context: ExecutionContext;
    onSelect: (blockId: string, input: VariableValue) => void;
    isLoading: boolean;
}

const ActiveBlock: React.FC<ActiveBlockProps> = ({ block, context, onSelect, isLoading }) => {
    const options = useMemo(() => {
        if (block.type !== BlockType.SELECT) return null;
        
        // Resolve options from the "options" input reference
        const optionsArg = block.inputs['options'];
        if (optionsArg?.value.case === 'reference') {
            const refName = optionsArg.value.value.ref;
            return context.variables[refName];
        }
        return null;
    }, [block, context.variables]);

    return (
        <Flex position="relative">
            {/* Timeline Line */}
            <Box
                position="absolute"
                left="24px"
                top="48px"
                bottom="0"
                width="2px"
                bg="blue.300"
                zIndex={0}
            />

            {/* Pulsing Icon */}
            <Box zIndex={1} mr={4}>
                <Flex
                    align="center"
                    justify="center"
                    w="48px"
                    h="48px"
                    borderRadius="full"
                    bg="blue.500"
                    color="white"
                    boxShadow="0 0 0 4px rgba(66, 153, 225, 0.3)"
                    animation="pulse 2s infinite"
                >
                    {isLoading ? (
                        <Spinner size="sm" color="white" />
                    ) : (
                        <BlockIcon type={block.type} />
                    )}
                </Flex>
            </Box>

            {/* Content */}
            <Box flex={1} pt={2}>
                <Card 
                    border="2px solid" 
                    borderColor="blue.400"
                    boxShadow="lg"
                    bg="white"
                >
                    <CardHeader bg="blue.50" borderBottomWidth="1px">
                        <HStack>
                            <Spinner size="sm" color="blue.500" />
                            <Heading size="md" color="blue.700">
                                {block.name}
                            </Heading>
                        </HStack>
                        <Text fontSize="sm" color="blue.600" mt={1}>
                            {context.pauseReason || 'Waiting for your selection...'}
                        </Text>
                    </CardHeader>
                    <CardBody>
                        {block.type === BlockType.SELECT && options ? (
                            <SelectionGrid
                                options={options}
                                onSelect={(val) => onSelect(block.id, val)}
                                isLoading={isLoading}
                            />
                        ) : (
                            <Text>Unknown interaction type or missing options.</Text>
                        )}
                    </CardBody>
                </Card>
            </Box>

            {/* Pulse Animation */}
            <style>{`
                @keyframes pulse {
                    0%, 100% { box-shadow: 0 0 0 4px rgba(66, 153, 225, 0.3); }
                    50% { box-shadow: 0 0 0 8px rgba(66, 153, 225, 0.1); }
                }
            `}</style>
        </Flex>
    );
};

// Selection Grid Component
interface SelectionGridProps {
    options: VariableValue;
    onSelect: (option: VariableValue) => void;
    isLoading: boolean;
}

const SelectionGrid: React.FC<SelectionGridProps> = ({ options, onSelect, isLoading }) => {
    const list = extractList(options);

    if (!list || list.length === 0) {
        return (
            <Alert status="warning" borderRadius="md">
                <AlertIcon />
                No options available
            </Alert>
        );
    }

    console.log('SelectionGrid: options type:', options?.value?.case);
    console.log('SelectionGrid: list length:', list?.length);
    console.log('SelectionGrid: first item:', list?.[0]);

    return (
        <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4}>
            {list.map((item, idx) => {
                console.log(`SelectionGrid: item[${idx}] type:`, item?.value?.case);
                return (
                    <Box
                        key={idx}
                        as="button"
                        onClick={() => {
                            console.log('SelectionGrid: selected item:', item);
                            onSelect(item);
                        }}
                        disabled={isLoading}
                        textAlign="left"
                        transition="all 0.2s"
                        _hover={{ transform: 'translateY(-2px)', shadow: 'md' }}
                        _disabled={{ opacity: 0.5, cursor: 'not-allowed' }}
                    >
                        <OptionCard value={item} />
                    </Box>
                );
            })}
        </SimpleGrid>
    );
};

// Option Card Component
interface OptionCardProps {
    value: VariableValue;
}

const OptionCard: React.FC<OptionCardProps> = ({ value }) => {
    // Render based on type
    if (value.value.case === 'transportVal') {
        return <TransportOptionCard transport={value.value.value} />;
    }
    
    if (value.value.case === 'accommodationVal') {
        return <AccommodationOptionCard accommodation={value.value.value} />;
    }

    if (value.value.case === 'flightVal') {
        return <FlightOptionCard flight={value.value.value} />;
    }

    // Fallback for other types
    return (
        <Card variant="outline" size="sm" h="100%">
            <CardBody>
                <Text>{formatValue(value)}</Text>
            </CardBody>
        </Card>
    );
};

// Transport Option Card
const TransportOptionCard: React.FC<{ transport: Transport }> = ({ transport }) => {
    const price = transport.cost 
        ? `${transport.cost.currency} ${transport.cost.value.toFixed(2)}`
        : 'Price unavailable';

    // Handle flight details
    if (transport.details.case === 'flight') {
        const flight = transport.details.value;
        return (
            <Card variant="outline" size="sm" h="100%" _hover={{ borderColor: 'blue.300' }}>
                <CardBody>
                    <VStack align="start" spacing={2}>
                        <HStack justify="space-between" width="100%">
                            <Badge colorScheme="blue">Flight</Badge>
                            <Text fontWeight="bold" color="green.600">{price}</Text>
                        </HStack>
                        
                        <Text fontWeight="bold" fontSize="md">
                            {flight.carrierCode} {flight.flightNumber}
                        </Text>
                        
                        <HStack fontSize="sm" color="gray.600">
                            <Text>{transport.originLocation?.iataCodes?.[0] || '?'}</Text>
                            <Icon as={MdArrowForward} />
                            <Text>{transport.destinationLocation?.iataCodes?.[0] || '?'}</Text>
                        </HStack>
                        
                        {flight.departureTime && (
                            <HStack fontSize="sm" color="gray.500">
                                <Icon as={MdCalendarToday} boxSize={3} />
                                <Text>{flight.departureTime.toDate().toLocaleString()}</Text>
                            </HStack>
                        )}
                    </VStack>
                </CardBody>
            </Card>
        );
    }

    // Generic transport
    return (
        <Card variant="outline" size="sm" h="100%">
            <CardBody>
                <VStack align="start" spacing={2}>
                    <HStack justify="space-between" width="100%">
                        <Badge colorScheme="gray">Transport</Badge>
                        <Text fontWeight="bold" color="green.600">{price}</Text>
                    </HStack>
                    <Text>Transport Option</Text>
                </VStack>
            </CardBody>
        </Card>
    );
};

// Flight Option Card (direct flight value)
const FlightOptionCard: React.FC<{ flight: Flight }> = ({ flight }) => {
    return (
        <Card variant="outline" size="sm" h="100%">
            <CardBody>
                <VStack align="start" spacing={2}>
                    <Badge colorScheme="blue">Flight</Badge>
                    <Text fontWeight="bold">
                        {flight.carrierCode} {flight.flightNumber}
                    </Text>
                    {flight.departureTime && (
                        <Text fontSize="sm" color="gray.600">
                            {flight.departureTime.toDate().toLocaleString()}
                        </Text>
                    )}
                </VStack>
            </CardBody>
        </Card>
    );
};

// Accommodation Option Card
const AccommodationOptionCard: React.FC<{ accommodation: Accommodation }> = ({ accommodation }) => {
    const price = accommodation.cost
        ? `${accommodation.cost.currency} ${accommodation.cost.value.toFixed(2)}`
        : 'Price unavailable';

    return (
        <Card variant="outline" size="sm" h="100%" _hover={{ borderColor: 'purple.300' }}>
            <CardBody>
                <VStack align="start" spacing={2}>
                    <HStack justify="space-between" width="100%">
                        <Badge colorScheme="purple">Hotel</Badge>
                        <Text fontWeight="bold" color="green.600">{price}</Text>
                    </HStack>
                    
                    <Text fontWeight="bold" fontSize="md">
                        {accommodation.name}
                    </Text>
                    
                    <HStack fontSize="sm" color="gray.600">
                        <Icon as={MdLocationOn} boxSize={3} />
                        <Text>{accommodation.location?.city}</Text>
                    </HStack>
                    
                    {accommodation.checkIn && (
                        <HStack fontSize="sm" color="gray.500">
                            <Icon as={MdCalendarToday} boxSize={3} />
                            <Text>Check-in: {accommodation.checkIn.toDate().toLocaleDateString()}</Text>
                        </HStack>
                    )}
                </VStack>
            </CardBody>
        </Card>
    );
};

// Helper Components

const BlockIcon: React.FC<{ type: BlockType }> = ({ type }) => {
    switch (type) {
        case BlockType.START:
            return <Icon as={MdPlayArrow} boxSize={5} />;
        case BlockType.SEARCH_FLIGHT:
            return <Icon as={MdFlight} boxSize={5} />;
        case BlockType.SEARCH_HOTEL:
            return <Icon as={MdHotel} boxSize={5} />;
        case BlockType.SELECT:
            return <Icon as={MdCheckCircle} boxSize={5} />;
        case BlockType.CALCULATE:
            return <Icon as={MdCalculate} boxSize={5} />;
        case BlockType.FILTER:
            return <Icon as={MdFilterList} boxSize={5} />;
        case BlockType.RETURN:
            return <Icon as={MdCheckCircle} boxSize={5} />;
        default:
            return <Icon as={MdPending} boxSize={5} />;
    }
};

const VariableSummary: React.FC<{ value: VariableValue }> = ({ value }) => {
    if (value.value.case === 'transportVal') {
        const t = value.value.value;
        if (t.details.case === 'flight') {
            return (
                <Text>
                    Selected: {t.details.value.carrierCode} {t.details.value.flightNumber}
                </Text>
            );
        }
    }
    
    if (value.value.case === 'accommodationVal') {
        return <Text>Selected: {value.value.value.name}</Text>;
    }
    
    return <Text>Selected: {formatValue(value)}</Text>;
};

// Utility Functions

const extractList = (val: VariableValue): VariableValue[] | null => {
    if (val.value.case === 'listVal') {
        // Convert generic ListValue - this is tricky as it's unchecked
        // In practice, V2 uses typed wrappers
        return null;
    }
    if (val.value.case === 'flightListVal') {
        return val.value.value.values.map(f => new VariableValue({
            type: VariableType.VAR_TYPE_FLIGHT,
            value: { case: 'flightVal', value: f }
        }));
    }
    if (val.value.case === 'transportListVal') {
        return val.value.value.values.map(t => new VariableValue({
            type: VariableType.VAR_TYPE_TRANSPORT,
            value: { case: 'transportVal', value: t }
        }));
    }
    if (val.value.case === 'accommodationListVal') {
        return val.value.value.values.map(a => new VariableValue({
            type: VariableType.VAR_TYPE_ACCOMMODATION,
            value: { case: 'accommodationVal', value: a }
        }));
    }
    return null;
};

const getListLength = (val: VariableValue): number => {
    const list = extractList(val);
    return list?.length || 0;
};

const formatValue = (val: VariableValue): string => {
    switch (val.value.case) {
        case 'stringVal':
            return val.value.value;
        case 'intVal':
            return val.value.value.toString();
        case 'boolVal':
            return val.value.value ? 'Yes' : 'No';
        case 'dateVal':
            return val.value.value;
        case 'datetimeVal':
            return val.value.value.toDate().toLocaleString();
        default:
            return 'Complex value';
    }
};
