import { useState } from 'react';
import {
    VStack,
    HStack,
    Text,
    Button,
    Textarea,
    Card,
    CardBody,
    CardHeader,
    Divider,
    Icon,
} from '@chakra-ui/react';
import { MdQuestionAnswer, MdSend, MdCancel } from 'react-icons/md';
import { ClarificationNeeded } from '../../gen/protos/v2/service_pb';

interface ClarificationFormProps {
    clarification: ClarificationNeeded;
    onSubmit: (answers: Record<string, string>) => void;
    onCancel: () => void;
    isLoading?: boolean;
}

export const ClarificationForm: React.FC<ClarificationFormProps> = ({
    clarification,
    onSubmit,
    onCancel,
    isLoading = false,
}) => {
    const [enhancedQuery, setEnhancedQuery] = useState('');

    const handleSubmit = () => {
        if (!enhancedQuery.trim()) return;
        onSubmit({ enhanced_query: enhancedQuery });
    };

    return (
        <Card variant="outline" borderWidth={2} borderColor="orange.300" size="lg">
            <CardHeader pb={0}>
                <VStack align="start" spacing={2}>
                    <HStack>
                        <Icon as={MdQuestionAnswer} color="orange.500" boxSize={6} />
                        <Text fontSize="xl" fontWeight="bold">
                            More Details Needed
                        </Text>
                    </HStack>
                    <Text color="gray.600" fontSize="sm">
                        {clarification.message}
                    </Text>
                </VStack>
            </CardHeader>

            <CardBody>
                <VStack spacing={6} align="stretch">
                    <Divider />

                    <VStack spacing={3} align="stretch">
                        <Text fontWeight="medium">
                            Enter a more detailed query:
                        </Text>
                        <Textarea
                            value={enhancedQuery}
                            onChange={(e) => setEnhancedQuery(e.target.value)}
                            placeholder="e.g., Flight from New York to Orlando on March 15 for 2 people"
                            size="lg"
                            minH="120px"
                            focusBorderColor="orange.400"
                        />
                        <Text fontSize="xs" color="gray.500">
                            Include: origin, destination, and dates
                        </Text>
                    </VStack>

                    <Divider />

                    <HStack spacing={4} justify="flex-end">
                        <Button
                            variant="ghost"
                            onClick={onCancel}
                            leftIcon={<Icon as={MdCancel} />}
                            isDisabled={isLoading}
                        >
                            Cancel
                        </Button>
                        <Button
                            colorScheme="orange"
                            onClick={handleSubmit}
                            isLoading={isLoading}
                            loadingText="Processing..."
                            leftIcon={<Icon as={MdSend} />}
                            isDisabled={!enhancedQuery.trim()}
                        >
                            Try Again
                        </Button>
                    </HStack>
                </VStack>
            </CardBody>
        </Card>
    );
};
