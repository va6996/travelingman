import React, { useCallback, useEffect, useRef } from 'react';
import { Box } from '@chakra-ui/react';
import { BlocklyWorkspace as BlocklyWorkspaceComponent } from 'react-blockly';
import * as Blockly from 'blockly';
import { initializeBlocks, toolbox, generateBlueprint } from './blocks';
import type { GeneratedBlueprint } from './blocks';
import './styles.css';

// Initialize blocks immediately on module load
initializeBlocks();

interface BlocklyWorkspaceProps {
    onBlueprintChange: (blueprint: GeneratedBlueprint) => void;
    initialXml?: string;
    className?: string;
}

export const BlocklyWorkspace: React.FC<BlocklyWorkspaceProps> = ({
    onBlueprintChange,
    initialXml,
    className,
}) => {
    const workspaceRef = useRef<Blockly.WorkspaceSvg | null>(null);
    const containerRef = useRef<HTMLDivElement>(null);
    const startBlockCreated = useRef(false);

    useEffect(() => {
        const container = containerRef.current;
        if (!container) return;

        const resizeObserver = new ResizeObserver(() => {
            if (workspaceRef.current) {
                Blockly.svgResize(workspaceRef.current);
            }
        });

        resizeObserver.observe(container);
        return () => resizeObserver.disconnect();
    }, []);

    const handleInject = useCallback((workspace: Blockly.WorkspaceSvg) => {
        workspaceRef.current = workspace;
        
        // Create start block on workspace inject
        if (!startBlockCreated.current) {
            try {
                const block = workspace.newBlock('start_block');
                block.initSvg();
                block.render();
                const xy = new Blockly.utils.Coordinate(50, 50);
                block.moveTo(xy);
                block.setDeletable(false);
                block.setMovable(false);
                startBlockCreated.current = true;
            } catch (err) {
                console.error('Failed to create start block:', err);
            }
        }
    }, []);

    const handleWorkspaceChange = useCallback((workspace: Blockly.WorkspaceSvg) => {
        workspaceRef.current = workspace;
        const blueprint = generateBlueprint(workspace);
        onBlueprintChange(blueprint);
    }, [onBlueprintChange]);

    const workspaceConfiguration = {
        grid: {
            spacing: 20,
            length: 3,
            colour: '#ccc',
            snap: true,
        },
        zoom: {
            controls: true,
            wheel: true,
            startScale: 1.0,
            maxScale: 3,
            minScale: 0.3,
            scaleSpeed: 1.2,
        },
        trashcan: true,
        sounds: false,
        media: 'https://blockly-demo.appspot.com/static/media/',
        scrollbars: true,
        move: {
            scrollbars: true,
            drag: true,
            wheel: true,
        },
    };

    return (
        <Box
            ref={containerRef}
            className={className}
            position="relative"
            h="100%"
            w="100%"
            minH="400px"
            bg="white"
            borderRadius="md"
            overflow="hidden"
        >
            <BlocklyWorkspaceComponent
                toolboxConfiguration={toolbox}
                workspaceConfiguration={workspaceConfiguration}
                initialXml={initialXml}
                onInject={handleInject}
                onWorkspaceChange={handleWorkspaceChange}
                className="blockly-workspace"
            />
        </Box>
    );
};

export type { GeneratedBlueprint as BlueprintJson };
