const toolboxConfig = {
  kind: 'flyoutToolbox',
  contents: [
    { kind: 'sep', gap: 20 },
    { kind: 'block', type: 'start_block' },
    { kind: 'block', type: 'return_block' },
    { kind: 'sep', gap: 20 },
    { kind: 'block', type: 'date_range_block' },
    { kind: 'block', type: 'date_math_block' },
    { kind: 'block', type: 'reference_block' },
    { kind: 'sep', gap: 20 },
    { kind: 'block', type: 'search_flight_block' },
    { kind: 'block', type: 'search_hotel_block' },
    { kind: 'sep', gap: 20 },
    { kind: 'block', type: 'filter_block' },
    { kind: 'block', type: 'select_block' },
    { kind: 'block', type: 'calculate_block' },
  ],
};

export { toolboxConfig as toolbox };
