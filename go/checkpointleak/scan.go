package main

import (
	"os"
	"path/filepath"
	"strings"
)

// defaultExcludeDirs are directory names that are skipped entirely while
// walking the repo looking for checkpoint/weight files. These are the
// usual large, vendored, or VCS-internal trees where a matching filename
// would never be a real model artifact worth flagging.
var defaultExcludeDirs = []string{
	"node_modules",
	"vendor",
	".git",
}

// alwaysFlagExtensions are file extensions (lowercase, with leading dot)
// that are unambiguously ML model checkpoint/weight formats regardless of
// surrounding context: nothing else plausibly produces a ".safetensors" or
// ".ckpt" file, so no additional heuristic is applied to these.
var alwaysFlagExtensions = map[string]bool{
	".pt":          true, // PyTorch
	".pth":         true, // PyTorch
	".ckpt":        true, // Lightning / generic checkpoint
	".h5":          true, // Keras/TF HDF5
	".hdf5":        true, // HDF5 weights
	".safetensors": true, // Hugging Face safetensors
	".onnx":        true, // ONNX
	".pb":          true, // TensorFlow frozen graph
	".npz":         true, // NumPy compressed array archive (common for weights)
}

// contextExtensions are extensions that are ALSO used for plenty of
// non-model data (a stray ".pkl" or ".bin" is not automatically a
// checkpoint), so they are only flagged when found alongside other
// ML-shaped context in the same directory. See isModelDirContext for the
// exact heuristic, documented precisely in DETAILS.md.
var contextExtensions = map[string]bool{
	".pkl":    true,
	".pickle": true,
	".bin":    true,
}

// modelDirNameMarkers are directory-basename substrings (checked
// case-insensitively) that suggest the directory holds model artifacts.
var modelDirNameMarkers = []string{
	"model",
	"checkpoint",
	"weights",
	"ckpt",
}

// modelDirSiblingFiles are filenames whose presence in a directory strongly
// suggests that directory holds a serialized model (the classic Hugging
// Face / Keras save-directory layout).
var modelDirSiblingFiles = []string{
	"config.json",
	"tokenizer.json",
	"tokenizer_config.json",
	"vocab.txt",
	"model_index.json",
	"saved_model.pb",
}

// candidateFile is a discovered checkpoint/weight-shaped file, prior to any
// tracked/LFS/gitignore analysis.
type candidateFile struct {
	// AbsPath is the absolute path to the file on disk.
	AbsPath string
	// RelPath is the path relative to the scanned repo root, using forward
	// slashes, matching the form `git ls-files` reports paths in.
	RelPath string
	// Size is the file size in bytes, from os.Stat.
	Size int64
}

// isCheckpointFilename reports whether name (lowercased) should be treated
// as an ML checkpoint/weight file. dirEntries is the list of other entry
// names (basenames) present in the same directory, used to resolve the
// context-dependent extensions (.pkl/.pickle/.bin).
func isCheckpointFilename(name string, dirPath string, dirEntries []string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	if ext == "" {
		return false
	}
	if alwaysFlagExtensions[ext] {
		return true
	}
	if contextExtensions[ext] {
		return isModelDirContext(dirPath, dirEntries)
	}
	return false
}

// isModelDirContext implements the documented context heuristic for the
// ambiguous extensions (.pkl, .pickle, .bin): a directory "looks like" it
// holds model artifacts if EITHER
//  1. the directory's own basename contains one of modelDirNameMarkers
//     (case-insensitive), e.g. "checkpoints/", "model_weights/"; OR
//  2. the directory also directly contains one of modelDirSiblingFiles
//     (e.g. a Hugging Face-style "config.json" next to "pytorch_model.bin");
//     OR
//  3. the directory also directly contains a file with one of
//     alwaysFlagExtensions (e.g. a ".safetensors" file sitting next to a
//     ".bin" file).
//
// This is a deliberately narrow, documented heuristic — see DETAILS.md for
// its exact scope and known false-negative shape (a lone ".pkl" file with
// no other context is never flagged, by design, since ".pkl" is used for
// all kinds of non-model Python data).
func isModelDirContext(dirPath string, dirEntries []string) bool {
	// dirPath is expected to be relative to the scanned repo root (see
	// FindCheckpointFiles), never an absolute filesystem path — that way an
	// unrelated ancestor directory outside the repo (e.g. a clone checked
	// out under "~/my-model-experiments/repo") can never itself trigger a
	// false positive purely by coincidence of its own name. Every path
	// segment below the repo root is checked (not just the immediate
	// basename) so that, e.g., "models/run-42/weights.bin" is recognized
	// via the "models" segment even though "run-42" itself carries no
	// marker. See DETAILS.md.
	for _, seg := range strings.Split(filepath.ToSlash(dirPath), "/") {
		lowerSeg := strings.ToLower(seg)
		for _, marker := range modelDirNameMarkers {
			if strings.Contains(lowerSeg, marker) {
				return true
			}
		}
	}
	for _, entry := range dirEntries {
		lower := strings.ToLower(entry)
		for _, sibling := range modelDirSiblingFiles {
			if lower == sibling {
				return true
			}
		}
		if alwaysFlagExtensions[strings.ToLower(filepath.Ext(entry))] {
			return true
		}
	}
	return false
}

// FindCheckpointFiles walks repoRoot looking for files that match the
// checkpoint/weight extension list (applying the context heuristic for
// ambiguous extensions), skipping excludeDirs entirely (by directory base
// name, anywhere in the tree).
func FindCheckpointFiles(repoRoot string, excludeDirs []string) ([]candidateFile, error) {
	excluded := make(map[string]bool, len(excludeDirs))
	for _, d := range excludeDirs {
		excluded[d] = true
	}

	// Cache directory listings (basenames only) so the context heuristic
	// doesn't re-read each directory once per candidate file in it.
	dirEntryCache := make(map[string][]string)
	entriesFor := func(dir string) []string {
		if cached, ok := dirEntryCache[dir]; ok {
			return cached
		}
		entries, err := os.ReadDir(dir)
		var names []string
		if err == nil {
			names = make([]string, 0, len(entries))
			for _, e := range entries {
				names = append(names, e.Name())
			}
		}
		dirEntryCache[dir] = names
		return names
	}

	var out []candidateFile
	err := filepath.WalkDir(repoRoot, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			// A file/dir might disappear mid-walk; skip rather than abort.
			return nil
		}
		if d.IsDir() {
			if p != repoRoot && excluded[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		dir := filepath.Dir(p)
		// Use the directory path relative to repoRoot (not the absolute
		// path) for the context heuristic, so that an unrelated ancestor
		// directory outside the repo — including, incidentally, a Go test's
		// own t.TempDir() path, which embeds the test's function name —
		// can never accidentally match a model-dir-name marker.
		relDir, relDirErr := filepath.Rel(repoRoot, dir)
		if relDirErr != nil {
			relDir = dir
		}
		if !isCheckpointFilename(name, relDir, entriesFor(dir)) {
			return nil
		}
		info, statErr := d.Info()
		if statErr != nil {
			return nil
		}
		rel, relErr := filepath.Rel(repoRoot, p)
		if relErr != nil {
			return nil
		}
		out = append(out, candidateFile{
			AbsPath: p,
			RelPath: filepath.ToSlash(rel),
			Size:    info.Size(),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
