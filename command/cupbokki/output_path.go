package main

import (
	"path/filepath"
	"runtime"
	"strings"
)

type outputPlacement int

const (
	placeBesideInput outputPlacement = iota
	placeInFolder
	placeAsFile
)

// plannedInput is one input with its format and the files it writes. An empty path means "not written".
type plannedInput struct {
	path                               string
	format                             inputFormat
	wasmPath                           string
	watPath                            string
	jsPath, tsPath, mtsPath, debugPath string
}

// outputPlan is every input in the order given, and the folder to create before writing, if any.
type outputPlan struct {
	inputs []plannedInput
	folder string
}

func endsWithSeparator(path string) bool {
	return strings.HasSuffix(path, "/") || strings.HasSuffix(path, "\\")
}

// decidePlacement applies the --output rules. outputIsExistingFolder is what the file system says about
// command.output; it is ignored when the path ends with a separator.
func decidePlacement(command commandLine, outputIsExistingFolder bool) outputPlacement {
	if !command.hasOutput {
		return placeBesideInput
	}
	namesFolder := endsWithSeparator(command.output) || outputIsExistingFolder
	if namesFolder {
		return placeInFolder
	}
	return placeAsFile
}

// formatOfInput decides how an input is read: --from when given, otherwise the extension.
func formatOfInput(path string, from inputFormat) (inputFormat, bool) {
	if from != formatFromExtension {
		return from, true
	}
	extension := filepath.Ext(path)
	if strings.EqualFold(extension, ".bokki") {
		return formatBokki, true
	}
	if strings.EqualFold(extension, ".wat") {
		return formatWat, true
	}
	return formatFromExtension, false
}

// outputFileName replaces the extension of the input's file name.
func outputFileName(inputPath string, extension string) string {
	name := filepath.Base(inputPath)
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	if stem == "" {
		stem = name
	}
	return stem + extension
}

// pathIdentity returns a key that is equal for two spellings of the same file.
func pathIdentity(path string) string {
	identity := filepath.Clean(path)
	if absolute, failure := filepath.Abs(identity); failure == nil {
		identity = absolute
	}
	ignoresCase := runtime.GOOS == "windows" || runtime.GOOS == "darwin"
	if ignoresCase {
		identity = strings.ToLower(identity)
	}
	return identity
}

// planOutputs decides the format and the output files of every input, or explains why the arguments cannot work.
// With --check no input has an output file.
func planOutputs(command commandLine, outputIsExistingFolder bool) (outputPlan, error) {
	plan := outputPlan{}
	writesWat := command.emitWat && !command.check
	writesWasm := (command.emitWasm || !command.emitWat) && !command.check
	placement := decidePlacement(command, outputIsExistingFolder)

	hasBokkiInput := false
	for _, input := range command.inputs {
		format, known := formatOfInput(input, command.from)
		if !known {
			return plan, newUsageError("cannot tell the format of '%s': use the extension '.bokki' or '.wat', or give '--from'", input)
		}
		if format == formatWat && (command.js || command.debug) {
			return plan, newUsageError("--debug and JavaScript bindings require bokki input")
		}
		if format == formatBokki {
			hasBokkiInput = true
		}
		plan.inputs = append(plan.inputs, plannedInput{path: input, format: format})
	}
	hasUselessOption := !hasBokkiInput && len(command.bokkiOnlyOptions) > 0
	if hasUselessOption {
		return plan, newUsageError("option '%s' applies to bokki script only, and every input is WAT", command.bokkiOnlyOptions[0])
	}

	if placement == placeAsFile {
		hasOneInput := len(plan.inputs) == 1
		hasOneFormat := !(writesWasm && writesWat)
		if !hasOneInput {
			return plan, newUsageError("'--output %s' names one file but there are several inputs; end the path with '/' to name a folder", command.output)
		}
		if !hasOneFormat {
			return plan, newUsageError("'--output %s' names one file but both '--wasm' and '--wat' are given; end the path with '/' to name a folder", command.output)
		}
	}
	if placement == placeInFolder {
		plan.folder = command.output
	}

	for index := range plan.inputs {
		planned := &plan.inputs[index]
		folder := filepath.Dir(planned.path)
		if placement == placeInFolder {
			folder = command.output
		}
		if writesWasm {
			planned.wasmPath = filepath.Join(folder, outputFileName(planned.path, ".wasm"))
		}
		if writesWat {
			planned.watPath = filepath.Join(folder, outputFileName(planned.path, ".wat"))
		}
		if placement == placeAsFile {
			if writesWasm {
				planned.wasmPath = command.output
			} else {
				planned.watPath = command.output
			}
		}
		stem := strings.TrimSuffix(planned.wasmPath, filepath.Ext(planned.wasmPath))
		if command.js {
			planned.jsPath = stem + ".mjs"
		}
		if command.typescript {
			planned.tsPath = stem + ".d.ts"
			planned.mtsPath = stem + ".d.mts"
		}
		if command.debug {
			planned.debugPath = stem + ".debug.json"
		}
	}
	if command.profileFile != "" {
		return plan, checkCollisions(append(plan.inputs, plannedInput{path: command.profileFile}))
	}
	return plan, checkCollisions(plan.inputs)
}

func outputsOf(planned plannedInput) []string {
	outputs := []string{}
	if planned.wasmPath != "" {
		outputs = append(outputs, planned.wasmPath)
	}
	if planned.watPath != "" {
		outputs = append(outputs, planned.watPath)
	}
	for _, p := range []string{planned.jsPath, planned.tsPath, planned.mtsPath, planned.debugPath} {
		if p != "" {
			outputs = append(outputs, p)
		}
	}
	return outputs
}

// checkCollisions rejects an output that would overwrite an input, and two inputs that write the same file.
func checkCollisions(inputs []plannedInput) error {
	inputByIdentity := map[string]string{}
	for _, planned := range inputs {
		identity := pathIdentity(planned.path)
		if _, exists := inputByIdentity[identity]; !exists {
			inputByIdentity[identity] = planned.path
		}
	}
	writerByIdentity := map[string]string{}
	for _, planned := range inputs {
		for _, output := range outputsOf(planned) {
			identity := pathIdentity(output)
			if input, isInput := inputByIdentity[identity]; isInput {
				return newUsageError("the output '%s' would overwrite the input '%s'", output, input)
			}
			if writer, isTaken := writerByIdentity[identity]; isTaken {
				if writer == planned.path {
					return newUsageError("the input '%s' is given more than once", writer)
				}
				return newUsageError("the inputs '%s' and '%s' would both write '%s'", writer, planned.path, output)
			}
			writerByIdentity[identity] = planned.path
		}
	}
	return nil
}
