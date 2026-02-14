import { Box, Flex, Button, Heading, HStack, Switch, Text, Icon, useToast } from '@chakra-ui/react';
import { Outlet, Link as RouterLink, useLocation } from 'react-router-dom';
import { MdAutoAwesome, MdEdit, MdExplore, MdAddCircle } from 'react-icons/md';
import { useV2 } from './context/V2Context';

export const AppV2 = () => {
    const { aiModeEnabled, setAiMode, error, clearError } = useV2();
    const location = useLocation();
    const toast = useToast();

    // Show error toast when error occurs
    React.useEffect(() => {
        if (error) {
            toast({
                title: 'Error',
                description: error.message,
                status: 'error',
                duration: 5000,
                isClosable: true,
            });
            clearError();
        }
    }, [error, toast, clearError]);

    const isActive = (path: string) => location.pathname.startsWith(path);

    return (
        <Box minH="100vh" bg="gray.50">
            {/* Navigation Header */}
            <Flex
                as="header"
                position="fixed"
                top={0}
                left={0}
                right={0}
                zIndex={1000}
                bg="white"
                boxShadow="sm"
                px={6}
                py={4}
                justify="space-between"
                align="center"
            >
                <HStack spacing={8}>
                    {/* Logo */}
                    <RouterLink to="/v2">
                        <Heading size="md" color="blue.600">
                            Traveling Man
                            <Text as="span" fontSize="sm" color="gray.500" ml={2}>
                                V2
                            </Text>
                        </Heading>
                    </RouterLink>

                    {/* Nav Links */}
                    <HStack spacing={4}>
                        <Button
                            as={RouterLink}
                            to="/v2/plan"
                            variant={isActive('/v2/plan') ? 'solid' : 'ghost'}
                            colorScheme="blue"
                            size="sm"
                            leftIcon={<Icon as={MdAddCircle} />}
                        >
                            Plan Trip
                        </Button>
                        <Button
                            as={RouterLink}
                            to="/v2/templates"
                            variant={isActive('/v2/templates') ? 'solid' : 'ghost'}
                            colorScheme="blue"
                            size="sm"
                            leftIcon={<Icon as={MdExplore} />}
                        >
                            Templates
                        </Button>
                    </HStack>
                </HStack>

                {/* AI Mode Toggle */}
                <HStack spacing={3}>
                    <Icon 
                        as={aiModeEnabled ? MdAutoAwesome : MdEdit} 
                        color={aiModeEnabled ? 'purple.500' : 'gray.500'}
                    />
                    <Text fontSize="sm" fontWeight="medium">
                        {aiModeEnabled ? 'AI Mode' : 'Manual Mode'}
                    </Text>
                    <Switch
                        isChecked={aiModeEnabled}
                        onChange={(e) => setAiMode(e.target.checked)}
                        colorScheme="purple"
                    />
                </HStack>
            </Flex>

            {/* Main Content */}
            <Box pt="72px" pb={8}>
                <Outlet />
            </Box>
        </Box>
    );
};

// Add React import
import React from 'react';
