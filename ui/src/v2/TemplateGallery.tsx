import { useEffect, useMemo, useState } from 'react';
import {
    Box,
    Container,
    Heading,
    Text,
    SimpleGrid,
    Card,
    CardBody,
    Button,
    HStack,
    VStack,
    Icon,
    Input,
    InputGroup,
    InputLeftElement,
    Select,
    Tag,
} from '@chakra-ui/react';
import { Link as RouterLink } from 'react-router-dom';
import {
    MdSearch,
    MdTrendingUp,
    MdAddCircle,
    MdArrowForward,
} from 'react-icons/md';
import { useV2 } from './context/V2Context';

// Mock templates for development
const MOCK_TEMPLATES = [
    {
        templateId: 'napa-weekend',
        name: 'Napa Valley Weekend',
        description: 'Perfect 2-day wine country getaway from San Francisco.',
        usageCount: 342,
        tags: ['weekend', 'wine', 'romantic'],
    },
    {
        templateId: 'nyc-business',
        name: 'NYC Business Trip',
        description: 'Efficient 3-day business trip to Manhattan.',
        usageCount: 891,
        tags: ['business', 'efficient', 'manhattan'],
    },
    {
        templateId: 'orlando-family',
        name: 'Orlando Family Adventure',
        description: 'Magical 5-day family vacation to Disney World.',
        usageCount: 567,
        tags: ['family', 'kids', 'disney'],
    },
];

export const TemplateGallery = () => {
    const [searchQuery, setSearchQuery] = useState('');
    const [selectedTag, setSelectedTag] = useState('');
    const { fetchTemplates } = useV2();

    const allTags = useMemo(() => {
        const tagSet = new Set<string>();
        MOCK_TEMPLATES.forEach(t => t.tags.forEach(tag => tagSet.add(tag)));
        return Array.from(tagSet).sort();
    }, []);

    const filteredTemplates = useMemo(() => {
        let filtered = MOCK_TEMPLATES;
        if (searchQuery) {
            const query = searchQuery.toLowerCase();
            filtered = filtered.filter(t =>
                t.name.toLowerCase().includes(query) ||
                t.description.toLowerCase().includes(query)
            );
        }
        if (selectedTag) {
            filtered = filtered.filter(t => t.tags.includes(selectedTag));
        }
        return filtered.sort((a, b) => b.usageCount - a.usageCount);
    }, [searchQuery, selectedTag]);

    useEffect(() => {
        fetchTemplates();
    }, [fetchTemplates]);

    return (
        <Container maxW="container.xl" py={8}>
            <VStack spacing={8} align="stretch">
                <Box textAlign="center">
                    <Heading size="xl" mb={2}>Template Gallery</Heading>
                    <Text color="gray.600">Browse and run trips created by the community</Text>
                </Box>

                <Card variant="outline">
                    <CardBody>
                        <VStack spacing={4}>
                            <InputGroup>
                                <InputLeftElement pointerEvents="none">
                                    <Icon as={MdSearch} color="gray.400" />
                                </InputLeftElement>
                                <Input
                                    placeholder="Search templates..."
                                    value={searchQuery}
                                    onChange={(e) => setSearchQuery(e.target.value)}
                                />
                            </InputGroup>

                            <HStack spacing={4} width="100%">
                                <Select
                                    placeholder="Filter by tag"
                                    value={selectedTag}
                                    onChange={(e) => setSelectedTag(e.target.value)}
                                    flex={1}
                                >
                                    {allTags.map(tag => (
                                        <option key={tag} value={tag}>{tag}</option>
                                    ))}
                                </Select>
                                
                                <Button
                                    as={RouterLink}
                                    to="/v2/plan"
                                    colorScheme="blue"
                                    leftIcon={<Icon as={MdAddCircle} />}
                                >
                                    Create New
                                </Button>
                            </HStack>
                        </VStack>
                    </CardBody>
                </Card>

                <SimpleGrid columns={{ base: 1, md: 2, lg: 3 }} spacing={6}>
                    {filteredTemplates.map((template) => (
                        <Card key={template.templateId} variant="outline" _hover={{ shadow: 'md' }}>
                            <CardBody>
                                <VStack align="start" spacing={3}>
                                    <Heading size="md">{template.name}</Heading>
                                    <Text fontSize="sm" color="gray.600" noOfLines={2}>
                                        {template.description}
                                    </Text>
                                    <HStack spacing={2}>
                                        {template.tags.map(tag => (
                                            <Tag key={tag} size="sm" colorScheme="blue">{tag}</Tag>
                                        ))}
                                    </HStack>
                                    <HStack justify="space-between" width="100%" pt={2}>
                                        <Text fontSize="sm" color="gray.500">
                                            <Icon as={MdTrendingUp} mr={1} />
                                            {template.usageCount} uses
                                        </Text>
                                        <Button
                                            as={RouterLink}
                                            to={`/v2/template/${template.templateId}`}
                                            size="sm"
                                            colorScheme="blue"
                                            rightIcon={<Icon as={MdArrowForward} />}
                                        >
                                            View
                                        </Button>
                                    </HStack>
                                </VStack>
                            </CardBody>
                        </Card>
                    ))}
                </SimpleGrid>
            </VStack>
        </Container>
    );
};
