package wat

import (
	"github.com/multteog/cupbokki/internal/suggestion"
	"github.com/multteog/cupbokki/internal/wasm"
)

func (encoder *bodyEncoder) unknownInstruction(position int) {
	word := string(encoder.text.bytesAt(position))
	help := ""
	nearest := suggestInstruction(word)
	if nearest != "" {
		help = "did you mean \"" + nearest + "\"?"
	}
	encoder.failWithHelp(CodeUnknownInstruction, position, "unknown instruction \""+word+"\"", help)
}

func renamedInstruction(word string) string {
	switch word {
	case "get_local":
		return "local.get"
	case "set_local":
		return "local.set"
	case "tee_local":
		return "local.tee"
	case "get_global":
		return "global.get"
	case "set_global":
		return "global.set"
	case "current_memory":
		return "memory.size"
	case "grow_memory":
		return "memory.grow"
	}
	return ""
}

const farthestSuggestion = 2

// suggestInstruction returns the instruction name closest to word, or "" when none is close.
func suggestInstruction(word string) string {
	renamed := renamedInstruction(word)
	if renamed != "" {
		return renamed
	}
	best := ""
	bestDistance := farthestSuggestion + 1
	instructions := wasm.Instructions()
	for position := range instructions {
		name := instructions[position].Name
		lengthDifference := len(name) - len(word)
		if lengthDifference > farthestSuggestion || lengthDifference < -farthestSuggestion {
			continue
		}
		distance := suggestion.EditDistance(word, name)
		closer := distance < bestDistance || (distance == bestDistance && name < best)
		if closer {
			best = name
			bestDistance = distance
		}
	}
	if bestDistance > farthestSuggestion {
		return ""
	}
	return best
}
