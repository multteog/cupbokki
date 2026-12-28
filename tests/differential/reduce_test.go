package differential

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// reducer makes a failing program smaller while it keeps failing in the same way.
type reducer struct {
	test      testing.TB
	nodePath  string
	name      string
	signature string
	trials    int
	limit     int
}

// signatureOf names the way a candidate fails; the empty string for one that does not.
func signatureOf(item *candidate) string {
	if item.kind == "" || len(item.problems) == 0 {
		return item.kind
	}
	first := item.problems[0]
	switch item.kind {
	case "compile":
		codes := regexp.MustCompile(`\[[A-Z][0-9]{4}\]`).FindAllString(first, -1)
		slices.Sort(codes)
		return "compile " + strings.Join(slices.Compact(codes), "")
	case "model":
		if len(first) > 60 {
			first = first[:60]
		}
		return "model " + first
	}
	return item.kind
}

func (reducer *reducer) check(item *program) *candidate {
	found := prepare(reducer.name, item)
	if found.kind == "" {
		runCandidates(reducer.test, reducer.nodePath, []*candidate{found})
	}
	return found
}

func (reducer *reducer) stillFails(item *program) bool {
	reducer.trials++
	return signatureOf(reducer.check(item)) == reducer.signature
}

func (reducer *reducer) hasBudget() bool {
	return reducer.trials < reducer.limit
}

// reduce shrinks the program in place and returns the final candidate.
func (reducer *reducer) reduce(item *program) *candidate {
	reducer.flatten(item)
	for hasProgress := true; hasProgress && reducer.hasBudget(); {
		hasProgress = false
		hasProgress = reducer.removeUnused(item) || hasProgress
		hasProgress = reducer.reduceStatements(item) || hasProgress
		hasProgress = reducer.removeUnused(item) || hasProgress
		hasProgress = reducer.reduceExpressions(item) || hasProgress
	}
	reducer.removeUnused(item)
	reducer.flatten(item)
	return reducer.check(item)
}

// flatten moves every declaration into the entry module.
func (reducer *reducer) flatten(item *program) {
	if item.moduleCount == 1 {
		return
	}
	var restore []func()
	for _, found := range item.structures {
		previous := found.module
		restore = append(restore, func() { found.module = previous })
		found.module = 0
	}
	for _, list := range [][]*variable{item.constants, item.globals} {
		for _, found := range list {
			previous := found.module
			restore = append(restore, func() { found.module = previous })
			found.module = 0
		}
	}
	for _, found := range item.functions {
		previous := found.module
		restore = append(restore, func() { found.module = previous })
		found.module = 0
	}
	count := item.moduleCount
	item.moduleCount = 1
	if reducer.stillFails(item) {
		return
	}
	item.moduleCount = count
	for _, undo := range restore {
		undo()
	}
}

func countWord(text string, word string) int {
	return len(regexp.MustCompile(`\b`+regexp.QuoteMeta(word)+`\b`).FindAllStringIndex(text, -1))
}

// removeUnused takes out the declarations nothing names any more. It needs no trial: a
// declaration that is not named cannot matter, but the result is checked once at the end.
func (reducer *reducer) removeUnused(item *program) bool {
	hasProgress := false
	for hasChanged := true; hasChanged; {
		hasChanged = false
		var text strings.Builder
		for _, file := range printBokki(item) {
			text.WriteString(file)
		}
		all := text.String()
		savedFunctions := item.functions
		savedGlobals := item.globals
		savedConstants := item.constants
		savedStructures := item.structures
		var functions []*function
		for _, found := range item.functions {
			if found == item.run || countWord(all, found.name) > 1 {
				functions = append(functions, found)
			}
		}
		var globals []*variable
		for _, found := range item.globals {
			needed := 1
			if found.inMemory {
				needed = 2
			}
			if countWord(all, found.name) > needed {
				globals = append(globals, found)
			}
		}
		var constants []*variable
		for _, found := range item.constants {
			if countWord(all, found.name) > 1 {
				constants = append(constants, found)
			}
		}
		var structures []*structure
		for _, found := range item.structures {
			if countWord(all, found.name) > 1 {
				structures = append(structures, found)
			}
		}
		if len(functions) == len(item.functions) && len(globals) == len(item.globals) && len(constants) == len(item.constants) && len(structures) == len(item.structures) {
			break
		}
		item.functions, item.globals, item.constants, item.structures = functions, globals, constants, structures
		if !reducer.stillFails(item) {
			item.functions, item.globals, item.constants, item.structures = savedFunctions, savedGlobals, savedConstants, savedStructures
			break
		}
		hasChanged = true
		hasProgress = true
	}
	return hasProgress
}

// statementLists collects every list of statements of the program, outermost first.
func statementLists(item *program) []*[]*statement {
	var lists []*[]*statement
	var visit func(list *[]*statement)
	visit = func(list *[]*statement) {
		lists = append(lists, list)
		for _, found := range *list {
			if found.body != nil {
				visit(&found.body)
			}
			if found.otherwise != nil {
				visit(&found.otherwise)
			}
		}
	}
	for _, found := range item.functions {
		if !found.isFixed {
			visit(&found.body)
		}
	}
	return lists
}

func (reducer *reducer) reduceStatements(item *program) bool {
	hasProgress := false
	for hasChanged := true; hasChanged && reducer.hasBudget(); {
		hasChanged = false
		for _, list := range statementLists(item) {
			// Whole halves first, then single statements from the end.
			if count := len(*list); count >= 4 {
				saved := *list
				*list = append([]*statement(nil), saved[count/2:]...)
				if reducer.stillFails(item) {
					hasChanged = true
					continue
				}
				*list = append([]*statement(nil), saved[:count/2]...)
				if reducer.stillFails(item) {
					hasChanged = true
					continue
				}
				*list = saved
			}
			for index := len(*list) - 1; index >= 0 && reducer.hasBudget(); index-- {
				saved := *list
				found := saved[index]
				replacements := [][]*statement{nil}
				switch found.kind {
				case statementIf:
					replacements = append(replacements, found.body)
					if found.hasElse {
						replacements = append(replacements, found.otherwise)
					}
				case statementWhile, statementBlock:
					replacements = append(replacements, found.body)
				}
				for _, replacement := range replacements {
					changed := append([]*statement(nil), saved[:index]...)
					changed = append(changed, replacement...)
					changed = append(changed, saved[index+1:]...)
					*list = changed
					if reducer.stillFails(item) {
						hasChanged = true
						break
					}
					*list = saved
				}
			}
		}
		hasProgress = hasProgress || hasChanged
	}
	return hasProgress
}

// expressionSlots collects every position that holds an expression, outermost first.
func expressionSlots(item *program) []**node {
	var slots []**node
	var visitNode func(slot **node)
	visitNode = func(slot **node) {
		slots = append(slots, slot)
		for index := range (*slot).operands {
			visitNode(&(*slot).operands[index])
		}
	}
	var visitList func(list []*statement)
	visitList = func(list []*statement) {
		for _, found := range list {
			if found.value != nil {
				visitNode(&found.value)
			}
			if found.condition != nil {
				visitNode(&found.condition)
			}
			if found.target != nil {
				for index := range found.target.operands {
					visitNode(&found.target.operands[index])
				}
			}
			for index := range found.operands {
				visitNode(&found.operands[index])
			}
			visitList(found.body)
			visitList(found.otherwise)
		}
	}
	for _, found := range item.functions {
		if !found.isFixed {
			visitList(found.body)
		}
	}
	for _, list := range [][]*variable{item.constants, item.globals} {
		for _, found := range list {
			if found.initial != nil {
				visitNode(&found.initial)
			}
		}
	}
	return slots
}

func (reducer *reducer) reduceExpressions(item *program) bool {
	hasProgress := false
	for hasChanged := true; hasChanged && reducer.hasBudget(); {
		hasChanged = false
		for _, slot := range expressionSlots(item) {
			if !reducer.hasBudget() {
				break
			}
			original := *slot
			if original.operation == operationLiteral || original.nodeType == nil {
				continue
			}
			var replacements []*node
			for _, operand := range original.operands {
				if operand.nodeType == original.nodeType && operand.isArray == original.isArray {
					replacements = append(replacements, operand)
				}
			}
			if original.nodeType.kind <= kindF64 {
				replacements = append(replacements, &node{operation: operationLiteral, nodeType: original.nodeType, integer: 0}, &node{operation: operationLiteral, nodeType: original.nodeType, integer: 1, real: 1})
			}
			for _, replacement := range replacements {
				*slot = replacement
				if reducer.stillFails(item) {
					hasChanged = true
					break
				}
				*slot = original
			}
			if hasChanged {
				// The slots below the replaced one are gone; collect them anew.
				break
			}
		}
		hasProgress = hasProgress || hasChanged
	}
	return hasProgress
}
