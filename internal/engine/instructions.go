package engine

import (
	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/jjmrocha/ai-toolkit/packs"
)

func toolInstructions(toolPacks []packs.ToolPack, mng *mcp.Manager) []mcp.Instruction {
	instructions := mng.Instructions()

	for _, pack := range toolPacks {
		if instruction := pack.Instructions(); instruction != nil {
			instructions = append(instructions, *instruction)
		}
	}

	return instructions
}
