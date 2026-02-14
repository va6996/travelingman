import {
    Box,
    Container,
    Heading,
    Text,
    Button,
    HStack,
    VStack,
    Icon,
    Card,
    CardBody,
    Badge,
    SimpleGrid,
    useToast,
} from '@chakra-ui/react';
import { useParams, useNavigate, Link as RouterLink } from 'react-router-dom';
import {
    MdArrowBack,
    MdTrendingUp,
    MdPlayArrow,
    MdShare,
    MdPerson,
    MdCalendarToday,
    MdLocationOn,
    MdGroup,
} from 'react-icons/md';
import { useV2 } from './context/V2Context';

// Mock template data
const MOCK_TEMPLATE_DETAIL = {
    templateId: 'napa-weekend',
    name: 'Napa Valley Weekend',
    description: 'Perfect 2-day wine country getaway from San Francisco. Includes scenic drives through the valley, visits to boutique wineries, and reservations at farm-to-table restaurants. This template is designed for couples looking for a romantic escape.',
    authorId: 'traveler_123',
    usageCount: 342,
    defaultGlobalInputs: {
        origin: 'SFO',
        destination: 'APC',
        dates: 'next weekend',
        travelers: '2',
        budget: 'moderate',
    },
    tags: ['weekend', 'wine', 'romantic', 'california', 'couples'],
    createdAt: '2026-01-15T10:30:00Z',
};

export const TemplateDetail = () => {
    const { shortCode: _shortCode } = useParams<{ shortCode: string }>();
    const navigate = useNavigate();
    const toast = useToast();
    const { executeTemplate, aiModeEnabled, isLoading } = useV2();

    const template = MOCK_TEMPLATE_DETAIL;

    const handleRunTemplate = async () => {
        try {
            await executeTemplate(template.templateId, {});
            navigate('/v2/plan/executing');
        } catch (err) {
            toast({
                title: 'Failed to run template',
                description: err instanceof Error ? err.message : 'Unknown error',
                status: 'error',
                duration: 5000,
            });
        }
    };

    const handleShare = () => {
        const url = `${window.location.origin}/v2/template/${template.templateId}`;
        navigator.clipboard.writeText(url);
        toast({
            title: 'Link copied!',
            description: 'Template URL copied to clipboard',
            status: 'success',
            duration: 3000,
        });
    };

    return (
        <Container maxW="container.lg" py={8}>
            <VStack spacing={8} align="stretch">
                {/* Back Button */}
                <Button
                    as={RouterLink}
                    to="/v2/templates"
                    variant="ghost"
                    leftIcon={<Icon as={MdArrowBack} />}
                    alignSelf="flex-start"
                >
                    Back to Gallery
                </Button>

                {/* Header */}
                <Box>
                    <HStack spacing={3} mb={3}>
                        <Heading size="2xl">{template.name}</Heading>
                        <Badge colorScheme="green" fontSize="md" px={2} py={1}>
                            <Icon as={MdTrendingUp} mr={1} />
                            {template.usageCount} uses
                        </Badge>
                    </HStack>
                    <Text color="gray.600" fontSize="lg">{template.description}</Text>
                </Box>

                {/* Tags */}
                <HStack spacing={2} flexWrap="wrap">
                    {template.tags.map(tag => (
                        <Badge key={tag} colorScheme="blue" variant="subtle" fontSize="sm">
                            {tag}
                        </Badge>
                    ))}
                </HStack>

                {/* Default Parameters */}
                <Card variant="outline">
                    <CardBody>
                        <VStack align="start" spacing={4}>
                            <Heading size="md">Default Parameters</Heading>
                            <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4} width="100%">
                                <HStack>
                                    <Icon as={MdLocationOn} color="gray.500" />
                                    <Text><strong>From:</strong> {template.defaultGlobalInputs.origin}</Text>
                                </HStack>
                                <HStack>
                                    <Icon as={MdLocationOn} color="gray.500" />
                                    <Text><strong>To:</strong> {template.defaultGlobalInputs.destination}</Text>
                                </HStack>
                                <HStack>
                                    <Icon as={MdCalendarToday} color="gray.500" />
                                    <Text><strong>When:</strong> {template.defaultGlobalInputs.dates}</Text>
                                </HStack>
                                <HStack>
                                    <Icon as={MdGroup} color="gray.500" />
                                    <Text><strong>Travelers:</strong> {template.defaultGlobalInputs.travelers}</Text>
                                </HStack>
                            </SimpleGrid>
                            <Text fontSize="sm" color="gray.500" mt={2}>
                                These defaults will be used unless you specify otherwise when running the template.
                            </Text>
                        </VStack>
                    </CardBody>
                </Card>

                {/* Author Info */}
                <Card variant="subtle">
                    <CardBody>
                        <HStack spacing={4}>
                            <Box
                                w={12}
                                h={12}
                                borderRadius="full"
                                bg="blue.100"
                                display="flex"
                                alignItems="center"
                                justifyContent="center"
                            >
                                <Icon as={MdPerson} boxSize={6} color="blue.500" />
                            </Box>
                            <Box>
                                <Text fontWeight="medium">Created by</Text>
                                <Text color="gray.600">{template.authorId}</Text>
                                <Text fontSize="sm" color="gray.500">
                                    {new Date(template.createdAt).toLocaleDateString()}
                                </Text>
                            </Box>
                        </HStack>
                    </CardBody>
                </Card>

                {/* Actions */}
                <HStack spacing={4} pt={4}>
                    <Button
                        size="lg"
                        colorScheme="blue"
                        leftIcon={<Icon as={MdPlayArrow} />}
                        onClick={handleRunTemplate}
                        isLoading={isLoading}
                    >
                        Run This Template
                    </Button>
                    <Button
                        size="lg"
                        variant="outline"
                        leftIcon={<Icon as={MdShare} />}
                        onClick={handleShare}
                    >
                        Share
                    </Button>
                </HStack>

                {/* AI Mode Notice */}
                {aiModeEnabled && (
                    <Card bg="purple.50" borderLeft="4px solid" borderColor="purple.400">
                        <CardBody>
                            <VStack align="start" spacing={2}>
                                <Text fontWeight="bold" color="purple.700">
                                    AI Mode Active
                                </Text>
                                <Text fontSize="sm" color="purple.600">
                                    You can customize this template using natural language. 
                                    Try: &quot;Run this but depart from Los Angeles instead&quot;
                                </Text>
                            </VStack>
                        </CardBody>
                    </Card>
                )}
            </VStack>
        </Container>
    );
};
