import { useState } from 'react'
import { VStack, Box, Text, Spinner, Heading } from '@chakra-ui/react'
import { useClient } from '../useClient'
import { TravelServiceV2 } from '../gen/protos/v2/service_connect'
import { Blueprint, ExecutionContext, BlockType, VariableValue, VariableType } from '../gen/protos/v2/blueprint_pb'

interface BlueprintRunnerProps {
    initialBlueprint: Blueprint
    initialContext: ExecutionContext
}

export const BlueprintRunner = ({ initialBlueprint, initialContext }: BlueprintRunnerProps) => {
    const [blueprint, setBlueprint] = useState<Blueprint>(initialBlueprint)
    const [context, setContext] = useState<ExecutionContext>(initialContext)
    const [loading, setLoading] = useState(false)
    const client = useClient(TravelServiceV2)

    // Current paused block
    const currentBlockId = context.currentBlockId
    const currentBlock = blueprint.blocks.find(b => b.id === currentBlockId)

    const handleResume = async (selection: VariableValue) => {
        setLoading(true)
        try {
            const resp = await client.resume({
                executionId: context.executionId,
                blockId: currentBlockId,
                input: selection
            })
            setContext(resp.context!)
            if (resp.blueprint) setBlueprint(resp.blueprint)
        } catch (err) {
            console.error("Resume failed", err)
            alert("Resume failed: " + err)
        } finally {
            setLoading(false)
        }
    }

    if (!context.isPaused) {
        return (
            <Box p={5} textAlign="center">
                <Heading size="lg" color="green.500">Trip Planning Complete!</Heading>
                <Text mt={2}>Your itinerary has been generated.</Text>
            </Box>
        )
    }

    if (loading) {
         return (
             <Box p={10} textAlign="center">
                 <Spinner size="xl" color="blue.500" />
                 <Text mt={4}>Processing...</Text>
             </Box>
         )
    }

    if (!currentBlock) return <Text color="red.500">Error: Unknown Block {currentBlockId}</Text>

    if (currentBlock.type === BlockType.BLOCK_TYPE_SELECT) {
        // Resolve Options
        const optionsArg = currentBlock.inputs["options"]
        let refKey = ""
        
        if (optionsArg?.value.case === "reference") {
            refKey = optionsArg.value.value.ref
        }

        const optionsVar = context.variables[refKey]
        
        if (!optionsVar) return <Text color="red.500">Error: Options variable '{refKey}' not found in context</Text>

        // Render List based on Type
        if (optionsVar.value.case === "transportListVal") {
             const list = optionsVar.value.value.values
             return (
                 <VStack spacing={4} align="stretch" w="full" maxW="800px" mx="auto">
                     <Heading size="md" mb={4}>Select a Flight</Heading>
                     {list.map((transport, idx) => (
                         <Box 
                            key={idx} 
                            p={4} 
                            borderWidth="1px" 
                            borderRadius="lg" 
                            cursor="pointer"
                            _hover={{ bg: "gray.50" }}
                            onClick={() => {
                                 const val = new VariableValue({
                                     type: VariableType.VAR_TYPE_LIST, 
                                     value: {
                                         case: "transportVal",
                                         value: transport
                                     }
                                 })
                                 handleResume(val)
                            }}
                         >
                            <Text fontWeight="bold">
                                {transport.details.case === "flight" ? 
                                    `${transport.details.value.carrierCode} ${transport.details.value.flightNumber}` : 
                                    "Transport"}
                            </Text>
                            <Text>Price: {transport.cost?.value} {transport.cost?.currency}</Text>
                         </Box>
                     ))}
                 </VStack>
             )
        } else if (optionsVar.value.case === "accommodationListVal") {
             const list = optionsVar.value.value.values
             return (
                 <VStack spacing={4} align="stretch" w="full" maxW="800px" mx="auto">
                     <Heading size="md" mb={4}>Select a Hotel</Heading>
                     {list.map((acc, idx) => (
                         <Box 
                            key={idx} 
                            p={4} 
                            borderWidth="1px" 
                            borderRadius="lg" 
                            cursor="pointer"
                            _hover={{ bg: "gray.50" }}
                            onClick={() => {
                                 const val = new VariableValue({
                                     type: VariableType.VAR_TYPE_ACCOMMODATION,
                                     value: {
                                         case: "accommodationVal",
                                         value: acc
                                     }
                                 })
                                 handleResume(val)
                            }}
                         >
                            <Text fontWeight="bold">{acc.name}</Text>
                            <Text>{acc.location?.city}</Text>
                            <Text fontWeight="bold" color="green.600">
                                {acc.cost?.value} {acc.cost?.currency}
                            </Text>
                         </Box>
                     ))}
                 </VStack>
             )
        } else {
             return <Text>Unknown options type: {optionsVar.value.case}</Text>
        }
    }

    return <Text>Paused at block {currentBlock.name} (Type: {currentBlock.type})</Text>
}
