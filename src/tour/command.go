package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

var newCommand = exec.CommandContext

func hideCommandWindow(command *exec.Cmd) {
	if runtime.GOOS == "windows" {
		setHiddenWindow(command)
	}
}

// shownCommand is a command as the page's transcripts show it: what ran, with every option, and without the folders
// that only say whose computer it is.
func (p *pipelineRunner) shownCommand(workDir string, env []string, name string, args ...string) string {
	home, _ := os.UserHomeDir()
	return displayCommand(env, append([]string{name}, args...), workDir, p.repoRoot, home)
}

// displayCommand joins a command's words. The program loses its folder and its .exe or .cmd; a path in the lesson's
// workspace is relative to it, the clone is <repo>, and the reader's home folder is ~.
func displayCommand(env, command []string, workDir, repoRoot, home string) string {
	words := append(append([]string(nil), env...), command...)
	for i, word := range words {
		if i == len(env) {
			word = filepath.Base(word)
			if extension := strings.ToLower(filepath.Ext(word)); extension == ".exe" || extension == ".cmd" {
				word = word[:len(word)-len(extension)]
			}
		}
		word = replaceFolder(word, workDir, "")
		word = replaceFolder(word, repoRoot, "<repo>")
		word = replaceFolder(word, home, "~")
		if strings.ContainsAny(word, " \t") {
			word = `"` + word + `"`
		}
		words[i] = word
	}
	return strings.Join(words, " ")
}

// replaceFolder writes short for a folder that a word names or that a path in the word starts with. With an empty
// short, the rest of the path is relative.
func replaceFolder(word, folder, short string) string {
	start := strings.Index(word, folder)
	if len(folder) < 2 || start < 0 {
		return word
	}
	before, rest := word[:start], word[start+len(folder):]
	if rest != "" && !os.IsPathSeparator(rest[0]) {
		return word // another folder, whose name only begins like this one
	}
	if short == "" {
		if rest = strings.TrimLeft(rest, `/\`); rest == "" {
			rest = "."
		}
	}
	return before + short + rest
}
