import {
    Box,
    Container,
    Heading,
    Text,
    Button,
    VStack,
    HStack,
    SimpleGrid,
    Card,
    CardBody,
    Icon,
    Badge,
    useColorModeValue,
} from '@chakra-ui/react';
import { Link as RouterLink } from 'react-router-dom';
import {
    MdAutoAwesome,
    MdShare,
    MdLibraryBooks,
    MdPlayArrow,
    MdTrendingUp,
    MdPeople,
} from 'react-icons/md';
import { useV2 } from './context/V2Context';
import { ConnectionTest } from './ConnectionTest';

export const V2Landing = () => {
    const { aiModeEnabled } = useV2();
    const bgGradient = useColorModeValue(
        'linear(to-br, blue.50, purple.50)',
        'linear(to-br, blue.900, purple.900)'
    );

    const features = [
        {
            icon: MdAutoAwesome,
            title: 'AI-Powered Planning',
            description: 'Describe your dream trip in natural language and let AI build the perfect itinerary step by step.',
        },
        {
            icon: MdShare,
            title: 'Shareable Scripts',
            description: 'Export your successful trips as reusable templates. Share with friends or the community.',
        },
        {
            icon: MdLibraryBooks,
            title: 'Template Gallery',
            description: 'Browse trips created by travelers and influencers. Run them with your own dates and preferences.',
        },
    ];

    const howItWorks = [
        {
            step: '1',
            title: 'Describe Your Trip',
            description: aiModeEnabled 
                ? 'Tell us where you want to go, when, and who with. AI understands natural language.'
                : 'Fill in the details manually: origin, destination, dates, and preferences.',
        },
        {
            step: '2',
            title: 'Interactive Planning',
            description: 'The system searches flights, hotels, and activities. You make choices at each step.',
        },
        {
            step: '3',
            title: 'Export & Share',
            description: 'Happy with your trip? Export it as a template for others to use.',
        },
    ];

    return (
        <Box>
            {/* Hero Section */}
            <Box bgGradient={bgGradient} py={20}>
                <Container maxW="container.lg">
                    <VStack spacing={8} textAlign="center">
                        <Badge colorScheme="purple" fontSize="sm" px={3} py={1} borderRadius="full">
                            V2 Beta
                        </Badge>
                        
                        <Heading size="2xl" lineHeight="shorter">
                            Travel Scripts
                            <Text as="span" color="blue.500"> by AI</Text>
                        </Heading>
                        
                        <Text fontSize="xl" color="gray.600" maxW="2xl">
                            Plan trips interactively with AI guidance. Build reusable travel templates. 
                            Share your perfect itineraries with the world.
                        </Text>
                        
                        <HStack spacing={4} pt={4}>
                            <Button
                                as={RouterLink}
                                to="/v2/plan"
                                size="lg"
                                colorScheme="blue"
                                leftIcon={<Icon as={MdPlayArrow} />}
                            >
                                Start Planning
                            </Button>
                            <Button
                                as={RouterLink}
                                to="/v2/templates"
                                size="lg"
                                variant="outline"
                                leftIcon={<Icon as={MdLibraryBooks} />}
                            >
                                Browse Templates
                            </Button>
                            <Button
                                as={RouterLink}
                                to="/playground"
                                size="lg"
                                variant="ghost"
                                colorScheme="purple"
                                leftIcon={<Icon as={MdAutoAwesome} />}
                            >
                                Playground
                            </Button>
                        </HStack>

                        {/* Mode Indicator */}
                        <HStack spacing={2} pt={2}>
                            <Icon 
                                as={aiModeEnabled ? MdAutoAwesome : MdShare} 
                                color={aiModeEnabled ? 'purple.500' : 'gray.500'}
                            />
                            <Text fontSize="sm" color="gray.500">
                                Currently in {aiModeEnabled ? 'AI Mode' : 'Manual Mode'}
                            </Text>
                        </HStack>
                    </VStack>
                </Container>
            </Box>

            {/* Features Section */}
            <Container maxW="container.lg" py={16}>
                <SimpleGrid columns={{ base: 1, md: 3 }} spacing={8}>
                    {features.map((feature, idx) => (
                        <Card key={idx} variant="elevated" height="100%">
                            <CardBody>
                                <VStack align="start" spacing={4}>
                                    <Box
                                        p={3}
                                        bg="blue.50"
                                        borderRadius="lg"
                                        color="blue.500"
                                    >
                                        <Icon as={feature.icon} boxSize={6} />
                                    </Box>
                                    <Heading size="md">{feature.title}</Heading>
                                    <Text color="gray.600">{feature.description}</Text>
                                </VStack>
                            </CardBody>
                        </Card>
                    ))}
                </SimpleGrid>
            </Container>

            {/* How It Works */}
            <Box bg="gray.50" py={16}>
                <Container maxW="container.lg">
                    <VStack spacing={12}>
                        <Heading size="xl">How It Works</Heading>
                        
                        <SimpleGrid columns={{ base: 1, md: 3 }} spacing={8} width="100%">
                            {howItWorks.map((item, idx) => (
                                <VStack key={idx} align="center" textAlign="center" spacing={4}>
                                    <Box
                                        w={12}
                                        h={12}
                                        borderRadius="full"
                                        bg="blue.500"
                                        color="white"
                                        display="flex"
                                        alignItems="center"
                                        justifyContent="center"
                                        fontSize="xl"
                                        fontWeight="bold"
                                    >
                                        {item.step}
                                    </Box>
                                    <Heading size="md">{item.title}</Heading>
                                    <Text color="gray.600">{item.description}</Text>
                                </VStack>
                            ))}
                        </SimpleGrid>
                    </VStack>
                </Container>
            </Box>

            {/* CTA Section */}
            <Container maxW="container.lg" py={16}>
                <Card bg="blue.500" color="white">
                    <CardBody py={12}>
                        <VStack spacing={6} textAlign="center">
                            <Heading size="lg">Ready to plan your next adventure?</Heading>
                            <Text fontSize="lg" opacity={0.9}>
                                Start with AI assistance or browse templates from the community.
                            </Text>
                            <Button
                                as={RouterLink}
                                to="/v2/plan"
                                size="lg"
                                colorScheme="white"
                                variant="solid"
                                bg="white"
                                color="blue.500"
                                _hover={{ bg: 'gray.100' }}
                            >
                                Get Started
                            </Button>
                        </VStack>
                    </CardBody>
                </Card>
            </Container>

            {/* Connection Test */}
            <Container maxW="container.md" mb={8}>
                <ConnectionTest />
            </Container>

            {/* Footer */}
            <Box borderTopWidth={1} borderColor="gray.200" py={8}>
                <Container maxW="container.lg">
                    <HStack justify="space-between" align="center">
                        <Text color="gray.500" fontSize="sm">
                            Traveling Man V2 - Interactive Trip Planning
                        </Text>
                        <HStack spacing={4}>
                            <Text color="gray.400" fontSize="sm">
                                <Icon as={MdTrendingUp} mr={1} />
                                Powered by AI
                            </Text>
                            <Text color="gray.400" fontSize="sm">
                                <Icon as={MdPeople} mr={1} />
                                Community Driven
                            </Text>
                        </HStack>
                    </HStack>
                </Container>
            </Box>
        </Box>
    );
};
