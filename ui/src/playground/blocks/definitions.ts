import * as Blockly from 'blockly/core';

export const BLOCK_DEFINITIONS = [
  {
    type: 'start_block',
    message0: 'Start',
    colour: 45,
    nextStatement: null,
    tooltip: 'Entry point for the blueprint',
    helpUrl: '',
  },
  {
    // Date Range block outputs a value that can be connected to other blocks
    type: 'date_range_block',
    message0: 'Date Range',
    message1: 'Type: %1',
    args1: [{
      type: 'field_dropdown',
      name: 'RANGE_TYPE',
      options: [
        ['Specific Date', 'specific'],
        ['Date Range', 'range'],
        ['Weekend in Month', 'weekend_month'],
        ['Any Weekend', 'any_weekend'],
      ],
    }],
    message2: 'Date: %1',
    args2: [
      { type: 'field_input', name: 'START_DATE', text: '2026-04-01' },
    ],
    message3: 'End (for range): %1',
    args3: [
      { type: 'field_input', name: 'END_DATE', text: '2026-04-30' },
    ],
    output: 'DateRange',
    colour: 45,
    tooltip: 'Date specification. "End" only used for Date Range type.',
    helpUrl: '',
  },
  {
    // Reference block to refer to previous block outputs
    type: 'reference_block',
    message0: 'Reference',
    message1: 'Block: %1',
    args1: [{
      type: 'field_dropdown',
      name: 'BLOCK_REF',
      options: [
        ['Previous Block', 'previous'],
        ['Start Block', 'start_block'],
        ['Last Flight Search', 'last_flight'],
        ['Last Hotel Search', 'last_hotel'],
      ],
    }],
    message2: 'Field: %1',
    args2: [{
      type: 'field_dropdown',
      name: 'FIELD_REF',
      options: [
        ['Arrival Date', 'arrival_date'],
        ['Departure Date', 'departure_date'],
        ['Check-in Date', 'check_in'],
        ['Check-out Date', 'check_out'],
        ['Options', 'options'],
        ['Selection', 'selection'],
      ],
    }],
    output: 'Reference',
    colour: 120,
    tooltip: 'Reference a field from a previous block',
    helpUrl: '',
  },
  {
    type: 'date_math_block',
    message0: 'Date Math',
    message1: 'Date: %1',
    args1: [
      { type: 'input_value', name: 'BASE_DATE', check: ['DateRange', 'Reference'] },
    ],
    message2: 'Days: %1  Op: %2',
    args2: [
      { type: 'field_number', name: 'DAYS', value: 3 },
      {
        type: 'field_dropdown',
        name: 'OPERATION',
        options: [
          ['Add', 'add'],
          ['Subtract', 'subtract'],
        ],
      },
    ],
    output: 'DateRange',
    colour: 45,
    tooltip: 'Calculate date from base date +/- days',
    helpUrl: '',
  },
  {
    type: 'search_flight_block',
    message0: 'Search Flights',
    message1: 'Origin: %1  Destination: %2',
    args1: [
      { type: 'field_input', name: 'ORIGIN', text: 'NYC' },
      { type: 'field_input', name: 'DESTINATION', text: 'LAX' },
    ],
    message2: 'Date: %1',
    args2: [
      { type: 'input_value', name: 'DATE', check: ['DateRange', 'Reference'] },
    ],
    message3: 'Adults: %1  Class: %2',
    args3: [
      { type: 'field_number', name: 'ADULTS', value: 1 },
      {
        type: 'field_dropdown',
        name: 'CLASS',
        options: [
          ['Economy', 'economy'],
          ['Business', 'business'],
          ['First', 'first'],
        ],
      },
    ],
    colour: 210,
    previousStatement: null,
    nextStatement: null,
    tooltip: 'Search for flights. Connect a Date Range or Reference block.',
    helpUrl: '',
  },
  {
    type: 'search_hotel_block',
    message0: 'Search Hotels',
    message1: 'Location: %1',
    args1: [
      { type: 'field_input', name: 'LOCATION', text: 'Los Angeles' },
    ],
    message2: 'Check-in: %1',
    args2: [
      { type: 'input_value', name: 'CHECK_IN', check: ['DateRange', 'Reference'] },
    ],
    message3: 'Check-out: %1',
    args3: [
      { type: 'input_value', name: 'CHECK_OUT', check: ['DateRange', 'Reference'] },
    ],
    message4: 'Adults: %1  Rating: %2',
    args4: [
      { type: 'field_number', name: 'ADULTS', value: 1 },
      {
        type: 'field_dropdown',
        name: 'MIN_RATING',
        options: [
          ['Any', '0'],
          ['3★', '3'],
          ['4★', '4'],
          ['5★', '5'],
        ],
      },
    ],
    colour: 270,
    previousStatement: null,
    nextStatement: null,
    tooltip: 'Search for hotels. Connect Date Range or Reference blocks for dates.',
    helpUrl: '',
  },
  {
    type: 'select_block',
    message0: 'Select from Options',
    message1: 'Options: %1',
    args1: [
      { type: 'input_value', name: 'OPTIONS', check: 'Reference' },
    ],
    colour: 120,
    previousStatement: null,
    nextStatement: null,
    tooltip: 'User selection from options. Connect a Reference to previous.options',
    helpUrl: '',
  },
  {
    type: 'calculate_block',
    message0: 'Calculate Date',
    message1: 'Base Date: %1',
    args1: [
      { type: 'input_value', name: 'BASE_DATE', check: ['DateRange', 'Reference'] },
    ],
    message2: 'Days: %1  Op: %2',
    args2: [
      { type: 'field_number', name: 'DAYS', value: 1 },
      {
        type: 'field_dropdown',
        name: 'OPERATION',
        options: [
          ['Add', 'add'],
          ['Subtract', 'subtract'],
        ],
      },
    ],
    output: 'DateRange',
    colour: 30,
    tooltip: 'Calculate a date from a base date',
    helpUrl: '',
  },
  {
    type: 'filter_block',
    message0: 'Filter List',
    message1: 'List: %1',
    args1: [
      { type: 'input_value', name: 'LIST', check: 'Reference' },
    ],
    message2: 'Field: %1  Op: %2  Value: %3',
    args2: [
      {
        type: 'field_dropdown',
        name: 'FIELD',
        options: [
          ['Price', 'price'],
          ['Duration', 'duration'],
          ['Rating', 'rating'],
          ['Stops', 'stops'],
        ],
      },
      {
        type: 'field_dropdown',
        name: 'OPERATOR',
        options: [
          ['<', 'lt'],
          ['<=', 'lte'],
          ['>', 'gt'],
          ['>=', 'gte'],
          ['=', 'eq'],
        ],
      },
      { type: 'field_number', name: 'THRESHOLD', value: 500 },
    ],
    output: 'List',
    colour: 180,
    tooltip: 'Filter a list by condition',
    helpUrl: '',
  },
  {
    type: 'return_block',
    message0: 'Return',
    colour: 160,
    previousStatement: null,
    tooltip: 'End of blueprint execution',
    helpUrl: '',
  },
];

let blocksInitialized = false;

export function initializeBlocks(): void {
  if (blocksInitialized) return;
  blocksInitialized = true;
  Blockly.common.defineBlocksWithJsonArray(BLOCK_DEFINITIONS);
}

export { BLOCK_DEFINITIONS as blockDefinitions };
