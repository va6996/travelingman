import * as Blockly from 'blockly/core';
import { BlockType } from '../../gen/protos/v2/blueprint_pb';

export interface GeneratedBlock {
  id: string;
  type: BlockType;
  name: string;
  inputs: Record<string, { literal?: string; reference?: string; dateRange?: DateRangeInput }>;
  outputs: Record<string, { name: string; type: string; description: string }>;
  nextBlockId?: string;
}

export interface DateRangeInput {
  type: 'literal' | 'reference';
  rangeType?: string;
  startDate?: string;
  endDate?: string;
  reference?: string;  // e.g., "previous.arrival_date"
}

export interface GeneratedBlueprint {
  id: string;
  name: string;
  description: string;
  blocks: GeneratedBlock[];
  startBlockId: string;
}

function getBlockType(type: string): BlockType {
  const typeMap: Record<string, BlockType> = {
    start_block: BlockType.START,
    search_flight_block: BlockType.SEARCH_FLIGHT,
    search_hotel_block: BlockType.SEARCH_HOTEL,
    select_block: BlockType.SELECT,
    calculate_block: BlockType.CALCULATE,
    filter_block: BlockType.FILTER,
    return_block: BlockType.RETURN,
    date_range_block: BlockType.CALCULATE,
    reference_block: BlockType.CALCULATE,
    date_math_block: BlockType.CALCULATE,
  };
  return typeMap[type] ?? BlockType.UNSPECIFIED;
}

// Extract value from connected input block (Date Range or Reference)
function extractConnectedValue(block: Blockly.Block, inputName: string): Record<string, { literal?: string; reference?: string; dateRange?: DateRangeInput }> {
  const input = block.getInput(inputName);
  if (!input || !input.connection || !input.connection.targetConnection) {
    return {};
  }

  const connectedBlock = input.connection.targetConnection.getSourceBlock();
  const result: Record<string, { literal?: string; reference?: string; dateRange?: DateRangeInput }> = {};

  if (connectedBlock.type === 'date_range_block') {
    // Extract date range values
    result[inputName] = {
      dateRange: {
        type: 'literal',
        rangeType: connectedBlock.getFieldValue('RANGE_TYPE'),
        startDate: connectedBlock.getFieldValue('START_DATE'),
        endDate: connectedBlock.getFieldValue('END_DATE'),
      }
    };
  } else if (connectedBlock.type === 'reference_block') {
    // Extract reference values
    const blockRef = connectedBlock.getFieldValue('BLOCK_REF');
    const fieldRef = connectedBlock.getFieldValue('FIELD_REF');
    result[inputName] = {
      reference: `${blockRef}.${fieldRef}`,
      dateRange: {
        type: 'reference',
        reference: `${blockRef}.${fieldRef}`,
      }
    };
  } else if (connectedBlock.type === 'calculate_block') {
    result[inputName] = {
      reference: `${connectedBlock.id}.result`,
      dateRange: {
        type: 'reference',
        reference: `${connectedBlock.id}.result`,
      }
    };
  } else if (connectedBlock.type === 'date_math_block') {
    result[inputName] = {
      reference: `${connectedBlock.id}.result`,
      dateRange: {
        type: 'reference',
        reference: `${connectedBlock.id}.result`,
      }
    };
  } else if (connectedBlock.type === 'filter_block') {
    // Filter block outputs a list
    result[inputName] = {
      reference: `${connectedBlock.id}.filtered`,
    };
  }

  return result;
}

function extractBlockInputs(block: Blockly.Block): Record<string, { literal?: string; reference?: string; dateRange?: DateRangeInput }> {
  const inputs: Record<string, { literal?: string; reference?: string; dateRange?: DateRangeInput }> = {};

  switch (block.type) {
    case 'search_flight_block':
      inputs['origin'] = { literal: block.getFieldValue('ORIGIN') };
      inputs['destination'] = { literal: block.getFieldValue('DESTINATION') };
      // Extract DATE input (could be DateRange or Reference)
      Object.assign(inputs, extractConnectedValue(block, 'DATE'));
      inputs['adults'] = { literal: String(block.getFieldValue('ADULTS')) };
      inputs['class'] = { literal: block.getFieldValue('CLASS') };
      break;

    case 'search_hotel_block':
      inputs['location'] = { literal: block.getFieldValue('LOCATION') };
      // Extract CHECK_IN and CHECK_OUT inputs
      Object.assign(inputs, extractConnectedValue(block, 'CHECK_IN'));
      Object.assign(inputs, extractConnectedValue(block, 'CHECK_OUT'));
      inputs['adults'] = { literal: String(block.getFieldValue('ADULTS')) };
      inputs['min_rating'] = { literal: block.getFieldValue('MIN_RATING') };
      break;

    case 'select_block':
      // Extract OPTIONS input (should be a Reference)
      Object.assign(inputs, extractConnectedValue(block, 'OPTIONS'));
      break;

    case 'calculate_block':
      Object.assign(inputs, extractConnectedValue(block, 'BASE_DATE'));
      inputs['days'] = { literal: String(block.getFieldValue('DAYS')) };
      inputs['operation'] = { literal: block.getFieldValue('OPERATION') };
      break;

    case 'date_math_block':
      Object.assign(inputs, extractConnectedValue(block, 'BASE_DATE'));
      inputs['days'] = { literal: String(block.getFieldValue('DAYS')) };
      inputs['operation'] = { literal: block.getFieldValue('OPERATION') };
      break;

    case 'filter_block':
      // Extract LIST input
      Object.assign(inputs, extractConnectedValue(block, 'LIST'));
      inputs['field'] = { literal: block.getFieldValue('FIELD') };
      inputs['operator'] = { literal: block.getFieldValue('OPERATOR') };
      inputs['threshold'] = { literal: String(block.getFieldValue('THRESHOLD')) };
      break;

    case 'date_range_block':
      inputs['range_type'] = { literal: block.getFieldValue('RANGE_TYPE') };
      inputs['start_date'] = { literal: block.getFieldValue('START_DATE') };
      inputs['end_date'] = { literal: block.getFieldValue('END_DATE') };
      break;

    case 'reference_block':
      inputs['block_ref'] = { literal: block.getFieldValue('BLOCK_REF') };
      inputs['field_ref'] = { literal: block.getFieldValue('FIELD_REF') };
      break;
  }

  return inputs;
}

function getBlockOutputs(block: Blockly.Block): Record<string, { name: string; type: string; description: string }> {
  switch (block.type) {
    case 'search_flight_block':
      return {
        options: { name: 'options', type: 'VAR_TYPE_LIST', description: 'List of flight options' },
        arrival_date: { name: 'arrival_date', type: 'VAR_TYPE_DATE', description: 'Arrival date of selected flight' },
        departure_date: { name: 'departure_date', type: 'VAR_TYPE_DATE', description: 'Departure date' },
      };
    case 'search_hotel_block':
      return {
        options: { name: 'options', type: 'VAR_TYPE_LIST', description: 'List of hotel options' },
        check_in: { name: 'check_in', type: 'VAR_TYPE_DATE', description: 'Check-in date' },
        check_out: { name: 'check_out', type: 'VAR_TYPE_DATE', description: 'Check-out date' },
      };
    case 'select_block':
      return {
        selection: { name: 'selection', type: 'VAR_TYPE_OBJECT', description: 'Selected item' },
      };
    case 'calculate_block':
      return {
        result: { name: 'result', type: 'VAR_TYPE_DATE', description: 'Calculated date' },
      };
    case 'date_math_block':
      return {
        result: { name: 'result', type: 'VAR_TYPE_DATE', description: 'Calculated date' },
      };
    case 'filter_block':
      return {
        filtered: { name: 'filtered', type: 'VAR_TYPE_LIST', description: 'Filtered list' },
      };
    case 'date_range_block':
      return {
        date_range: { name: 'date_range', type: 'VAR_TYPE_DATE_RANGE', description: 'Date range value' },
      };
    case 'reference_block':
      return {
        referenced_value: { name: 'referenced_value', type: 'VAR_TYPE_ANY', description: 'Referenced value' },
      };
    default:
      return {};
  }
}

// Collect all blocks including value blocks connected to inputs
function collectAllBlocks(workspace: Blockly.Workspace): Blockly.Block[] {
  const topBlocks = workspace.getTopBlocks(true);
  const allBlocks: Blockly.Block[] = [];
  const visited = new Set<string>();

  function collectBlock(block: Blockly.Block) {
    if (visited.has(block.id)) return;
    visited.add(block.id);
    allBlocks.push(block);

    // Collect connected value blocks
    block.inputList.forEach(input => {
      if (input.connection && input.connection.targetConnection) {
        const connectedBlock = input.connection.targetConnection.getSourceBlock();
        collectBlock(connectedBlock);
      }
    });
  }

  topBlocks.forEach(collectBlock);
  return allBlocks;
}

export function generateBlueprint(workspace: Blockly.Workspace): GeneratedBlueprint {
  const allBlocks = collectAllBlocks(workspace);
  const startBlock = allBlocks.find((b) => b.type === 'start_block');

  if (!startBlock) {
    return {
      id: `blueprint-${Date.now()}`,
      name: 'Untitled Blueprint',
      description: 'Generated from Blockly workspace',
      blocks: [],
      startBlockId: '',
    };
  }

  const generatedBlocks: GeneratedBlock[] = [];
  let currentBlock: Blockly.Block | null = startBlock;

  // Walk the statement chain (nextStatement connections)
  while (currentBlock) {
    const generatedBlock: GeneratedBlock = {
      id: currentBlock.id,
      type: getBlockType(currentBlock.type),
      name: currentBlock.type.replace('_block', ''),
      inputs: extractBlockInputs(currentBlock),
      outputs: getBlockOutputs(currentBlock),
    };

    const nextConn: Blockly.Connection | null = currentBlock.nextConnection;
    if (nextConn !== null && nextConn.targetConnection !== null) {
      generatedBlock.nextBlockId = nextConn.targetConnection.getSourceBlock().id;
    }

    generatedBlocks.push(generatedBlock);

    if (nextConn !== null && nextConn.targetConnection !== null) {
      currentBlock = nextConn.targetConnection.getSourceBlock();
    } else {
      currentBlock = null;
    }
  }

  // Also add value blocks that are connected but not in the statement chain
  allBlocks.forEach(block => {
    if (!generatedBlocks.find(b => b.id === block.id) && block.type !== 'start_block') {
      generatedBlocks.push({
        id: block.id,
        type: getBlockType(block.type),
        name: block.type.replace('_block', ''),
        inputs: extractBlockInputs(block),
        outputs: getBlockOutputs(block),
      });
    }
  });

  return {
    id: `blueprint-${Date.now()}`,
    name: 'Generated Blueprint',
    description: 'Blueprint created from Blockly workspace',
    blocks: generatedBlocks,
    startBlockId: startBlock.id,
  };
}

export function generateBlueprintJson(workspace: Blockly.Workspace): string {
  const blueprint = generateBlueprint(workspace);
  return JSON.stringify(blueprint, null, 2);
}
