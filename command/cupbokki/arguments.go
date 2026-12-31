package main

import (
	"strconv"
	"strings"

	"github.com/multteog/cupbokki"
	"github.com/multteog/cupbokki/internal/suggestion"
)

type inputFormat int

const (
	formatFromExtension inputFormat = iota
	formatBokki
	formatWat
)

type diagnosticFormat int

const (
	diagnosticsAsText diagnosticFormat = iota
	diagnosticsAsJSON
)

type commandAction int

const (
	actionCompile commandAction = iota
	actionShowHelp
	actionShowVersion
)

const (
	largestJobs        = 1024
	largestMemoryPages = 65536
	largestUint32      = 4294967295
)

// warningMode says what becomes of the warnings of a compilation.
type warningMode int

const (
	warningsShown warningMode = iota
	warningsHidden
	warningsAsErrors
)

// commandLine is what the arguments ask for, before any file is looked at.
type commandLine struct {
	watch, js, typescript, debug bool
	changes                      *watchState
	action                       commandAction
	inputs                       []string
	from                         inputFormat
	emitWasm                     bool
	emitWat                      bool
	output                       string
	hasOutput                    bool
	names                        bool
	validate                     bool
	relaxedSimd                  bool
	libraries                    []string
	stackSize                    uint32
	hasStackSize                 bool
	memoryPages                  uint32
	memoryLimit                  uint32
	inlineLimit                  uint32
	hasInlineLimit               bool
	jobs                         int
	check                        bool
	diagnostics                  diagnosticFormat
	unoptimized                  bool
	optimizeLoops                bool
	shrink                       bool
	safe                         bool
	reportLoops                  bool
	profileGenerate              bool
	profileFile                  string
	profile                      map[string]uint64
	warnings                     warningMode
	bokkiOnlyOptions             []string
}

// usageError is a mistake in the arguments. It ends the run with exit code 2.
type usageError struct {
	message string
}

func (failure usageError) Error() string {
	return failure.message
}

// newUsageError puts each value where the pattern has its next "%s".
func newUsageError(pattern string, values ...string) usageError {
	pieces := strings.Split(pattern, "%s")
	var message strings.Builder
	for index, piece := range pieces {
		message.WriteString(piece)
		hasValue := index < len(values) && index < len(pieces)-1
		if hasValue {
			message.WriteString(values[index])
		}
	}
	return usageError{message: message.String()}
}

type optionKind int

const (
	optionSwitch optionKind = iota
	optionWithValue
)

type optionDefinition struct {
	name       string
	kind       optionKind
	repeatable bool
	bokkiOnly  bool
}

func optionDefinitions() []optionDefinition {
	return []optionDefinition{
		{name: "--from", kind: optionWithValue},
		{name: "--wasm", kind: optionSwitch},
		{name: "--wat", kind: optionSwitch},
		{name: "--output", kind: optionWithValue},
		{name: "--js", kind: optionSwitch, bokkiOnly: true},
		{name: "--typescript", kind: optionSwitch, bokkiOnly: true},
		{name: "--debug", kind: optionSwitch, bokkiOnly: true},
		{name: "--watch", kind: optionSwitch},
		{name: "--names", kind: optionSwitch},
		{name: "--opt-report", kind: optionSwitch, bokkiOnly: true},
		{name: "--profile-generate", kind: optionSwitch, bokkiOnly: true},
		{name: "--profile-use", kind: optionWithValue, bokkiOnly: true},
		{name: "--safe", kind: optionSwitch, bokkiOnly: true},
		{name: "--shrink", kind: optionSwitch, bokkiOnly: true},
		{name: "--validate", kind: optionSwitch},
		{name: "--feature", kind: optionWithValue, repeatable: true, bokkiOnly: true},
		{name: "--library", kind: optionWithValue, repeatable: true, bokkiOnly: true},
		{name: "--stack-size", kind: optionWithValue, bokkiOnly: true},
		{name: "--memory-pages", kind: optionWithValue, bokkiOnly: true},
		{name: "--memory-limit", kind: optionWithValue, bokkiOnly: true},
		{name: "--inline-limit", kind: optionWithValue, bokkiOnly: true},
		{name: "--optimize", kind: optionWithValue, bokkiOnly: true},
		{name: "--jobs", kind: optionWithValue},
		{name: "--check", kind: optionSwitch},
		{name: "--diagnostics", kind: optionWithValue},
		{name: "--warnings", kind: optionWithValue},
		{name: "--help", kind: optionSwitch},
		{name: "--version", kind: optionSwitch},
	}
}

func findOption(definitions []optionDefinition, name string) (optionDefinition, bool) {
	for _, definition := range definitions {
		if definition.name == name {
			return definition, true
		}
	}
	return optionDefinition{}, false
}

// requestedInformation finds --help or --version among the options. --help wins over --version,
// and both win over every other argument.
func requestedInformation(arguments []string) (commandAction, bool) {
	wantsHelp := false
	wantsVersion := false
	for _, argument := range arguments {
		if argument == "--" {
			break
		}
		if argument == "--help" {
			wantsHelp = true
		}
		if argument == "--version" {
			wantsVersion = true
		}
	}
	if wantsHelp {
		return actionShowHelp, true
	}
	if wantsVersion {
		return actionShowVersion, true
	}
	return actionCompile, false
}

// requestedDiagnosticFormat finds the format --diagnostics asks for without judging the other
// arguments, so that even a mistake in the arguments is reported in that format.
func requestedDiagnosticFormat(arguments []string) diagnosticFormat {
	for index, argument := range arguments {
		if argument == "--" {
			break
		}
		value, isInline := strings.CutPrefix(argument, "--diagnostics=")
		isSeparate := argument == "--diagnostics" && index+1 < len(arguments)
		if isSeparate {
			value = arguments[index+1]
		}
		if isInline || isSeparate {
			if value == "json" {
				return diagnosticsAsJSON
			}
			return diagnosticsAsText
		}
	}
	return diagnosticsAsText
}

// optionsWithoutEffectInCheck are the options that only say what is written.
func optionsWithoutEffectInCheck() []string {
	return []string{"--output", "--wasm", "--wat", "--names", "--profile-generate", "--js", "--typescript", "--debug"}
}

func parseArguments(arguments []string) (commandLine, error) {
	command := commandLine{}
	if action, found := requestedInformation(arguments); found {
		command.action = action
		return command, nil
	}
	definitions := optionDefinitions()
	seen := map[string]bool{}
	onlyInputsRemain := false
	for index := 0; index < len(arguments); index++ {
		argument := arguments[index]
		isInput := onlyInputsRemain || !strings.HasPrefix(argument, "-")
		if isInput {
			if argument == "" {
				return command, newUsageError("an input path is empty")
			}
			command.inputs = append(command.inputs, argument)
			continue
		}
		if argument == "--" {
			onlyInputsRemain = true
			continue
		}
		name, inlineValue, hasInlineValue := strings.Cut(argument, "=")
		definition, found := findOption(definitions, name)
		if !found {
			return command, unknownOptionError(name, definitions)
		}
		isForbiddenRepeat := seen[name] && !definition.repeatable
		if isForbiddenRepeat {
			return command, newUsageError("option '%s' is given more than once", name)
		}
		isFirstBokkiOnlyUse := definition.bokkiOnly && !seen[name]
		if isFirstBokkiOnlyUse {
			command.bokkiOnlyOptions = append(command.bokkiOnlyOptions, name)
		}
		seen[name] = true
		if definition.kind == optionSwitch {
			if hasInlineValue {
				return command, newUsageError("option '%s' does not take a value", name)
			}
			applySwitch(&command, name)
			continue
		}
		value := inlineValue
		if !hasInlineValue {
			hasNext := index+1 < len(arguments)
			nextIsValue := hasNext && !strings.HasPrefix(arguments[index+1], "--")
			if !nextIsValue {
				return command, newUsageError("option '%s' needs a value", name)
			}
			index++
			value = arguments[index]
		}
		if value == "" {
			return command, newUsageError("option '%s' needs a value", name)
		}
		if failure := applyValue(&command, name, value); failure != nil {
			return command, failure
		}
	}
	if len(command.inputs) == 0 {
		return command, newUsageError("no input file is given")
	}
	if command.check {
		for _, name := range optionsWithoutEffectInCheck() {
			if seen[name] {
				return command, newUsageError("option '%s' cannot be used with '--check', which writes no file", name)
			}
		}
	}
	if command.debug {
		if command.profileFile != "" || command.profileGenerate || command.shrink || command.hasInlineLimit || (seen["--optimize"] && !command.unoptimized) || command.reportLoops {
			return command, newUsageError("--debug requires unoptimized code without inlining, loop reports or profiling")
		}
		command.names, command.safe, command.unoptimized = true, true, true
		command.hasInlineLimit = true
	}
	if (command.debug || command.js) && command.emitWat && !command.emitWasm {
		return command, newUsageError("--debug and JavaScript bindings require Wasm output")
	}
	if command.watch && (command.profileFile != "" || command.diagnostics == diagnosticsAsJSON) {
		return command, newUsageError("--watch requires text diagnostics and cannot use a profile file")
	}
	if command.profileFile != "" && (command.profileGenerate || command.unoptimized || command.shrink || (command.hasInlineLimit && command.inlineLimit == 0)) {
		return command, newUsageError("--profile-use requires automatic inlining and cannot be combined with --profile-generate, --shrink or --optimize 0")
	}
	limitIsBelowStart := command.memoryLimit != 0 && command.memoryPages > command.memoryLimit
	if limitIsBelowStart {
		return command, newUsageError("'--memory-limit %s' is smaller than '--memory-pages %s'",
			strconv.FormatUint(uint64(command.memoryLimit), 10), strconv.FormatUint(uint64(command.memoryPages), 10))
	}
	return command, nil
}

func applySwitch(command *commandLine, name string) {
	switch name {
	case "--wasm":
		command.emitWasm = true
	case "--wat":
		command.emitWat = true
	case "--watch":
		command.watch = true
	case "--debug":
		command.debug = true
	case "--js", "--typescript":
		command.js = true
		if name == "--typescript" {
			command.typescript = true
		}
	case "--names":
		command.names = true
	case "--profile-generate":
		command.profileGenerate = true
	case "--opt-report":
		command.reportLoops = true
	case "--safe":
		command.safe = true
	case "--shrink":
		command.shrink = true
	case "--validate":
		command.validate = true
	case "--check":
		command.check = true
	}
}

func applyValue(command *commandLine, name string, value string) error {
	switch name {
	case "--from":
		switch value {
		case "bokki":
			command.from = formatBokki
		case "wat":
			command.from = formatWat
		default:
			return newUsageError("invalid value '%s' for '--from': expected 'bokki' or 'wat'", value)
		}
	case "--output":
		command.output = value
		command.hasOutput = true
	case "--feature":
		if value != "relaxed-simd" {
			return newUsageError("unknown feature '%s' for '--feature': the only feature is 'relaxed-simd'", value)
		}
		command.relaxedSimd = true
	case "--library":
		command.libraries = append(command.libraries, value)
	case "--stack-size":
		number, failure := parseNumber(name, value, 1, cupbokki.LargestStackSize)
		if failure != nil {
			return failure
		}
		command.stackSize = uint32(number)
		command.hasStackSize = true
	case "--memory-pages":
		number, failure := parseNumber(name, value, 0, largestMemoryPages)
		if failure != nil {
			return failure
		}
		command.memoryPages = uint32(number)
	case "--memory-limit":
		number, failure := parseNumber(name, value, 0, largestMemoryPages)
		if failure != nil {
			return failure
		}
		command.memoryLimit = uint32(number)
	case "--profile-use":
		command.profileFile = value
	case "--inline-limit":
		number, failure := parseNumber(name, value, 0, largestUint32)
		if failure != nil {
			return failure
		}
		command.inlineLimit = uint32(number)
		command.hasInlineLimit = true
	case "--optimize":
		switch value {
		case "0":
			command.unoptimized = true
		case "1", "2":
			command.optimizeLoops = value == "2"
		default:
			return newUsageError("invalid value '%s' for '--optimize': expected '0', '1' or '2'", value)
		}
	case "--warnings":
		switch value {
		case "on":
			command.warnings = warningsShown
		case "off":
			command.warnings = warningsHidden
		case "error":
			command.warnings = warningsAsErrors
		default:
			return newUsageError("invalid value '%s' for '--warnings': expected 'on', 'off' or 'error'", value)
		}
	case "--diagnostics":
		switch value {
		case "text":
			command.diagnostics = diagnosticsAsText
		case "json":
			command.diagnostics = diagnosticsAsJSON
		default:
			return newUsageError("invalid value '%s' for '--diagnostics': expected 'text' or 'json'", value)
		}
	case "--jobs":
		number, failure := parseNumber(name, value, 1, largestJobs)
		if failure != nil {
			return failure
		}
		command.jobs = int(number)
	}
	return nil
}

// parseNumber accepts decimal digits only: no sign, no separators, no other base.
func parseNumber(name string, value string, smallest uint64, largest uint64) (uint64, error) {
	rangeText := "must be between " + strconv.FormatUint(smallest, 10) + " and " + strconv.FormatUint(largest, 10)
	for _, character := range value {
		isDigit := character >= '0' && character <= '9'
		if !isDigit {
			return 0, newUsageError("invalid value '%s' for '%s': expected a whole number", value, name)
		}
	}
	number, failure := strconv.ParseUint(value, 10, 64)
	isOutOfRange := failure != nil || number < smallest || number > largest
	if isOutOfRange {
		return 0, newUsageError("invalid value '%s' for '%s': %s", value, name, rangeText)
	}
	return number, nil
}

func unknownOptionError(name string, definitions []optionDefinition) usageError {
	isSingleDash := !strings.HasPrefix(name, "--")
	candidate := name
	if isSingleDash {
		candidate = "-" + name
	}
	suggestion, found := nearestOption(candidate, definitions)
	if len(candidate) < 4 {
		found = false
	}
	if isSingleDash {
		if _, exact := findOption(definitions, candidate); exact {
			suggestion, found = candidate, true
		}
		if found {
			return newUsageError("unknown option '%s': options are whole words that start with '--'; did you mean '%s'?", name, suggestion)
		}
		return newUsageError("unknown option '%s': options are whole words that start with '--'", name)
	}
	if found {
		return newUsageError("unknown option '%s'; did you mean '%s'?", name, suggestion)
	}
	return newUsageError("unknown option '%s'", name)
}

// nearestOption returns the option whose name is closest to name, when one is close enough to be a likely typo.
func nearestOption(name string, definitions []optionDefinition) (string, bool) {
	bestName := ""
	bestDistance := -1
	for _, definition := range definitions {
		distance := suggestion.EditDistance(name, definition.name)
		isCloser := bestDistance < 0 || distance < bestDistance
		if isCloser {
			bestName = definition.name
			bestDistance = distance
		}
	}
	allowed := (len(name) - len("--")) / 2
	if allowed < 2 {
		allowed = 2
	}
	isCloseEnough := bestDistance >= 0 && bestDistance <= allowed
	return bestName, isCloseEnough
}
