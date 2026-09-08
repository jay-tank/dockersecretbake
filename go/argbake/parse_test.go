package main

import "testing"

func TestParseFileStages(t *testing.T) {
	path := t.TempDir() + "/Dockerfile"
	if err := writeFile(path, `FROM alpine AS build
ARG X=1
FROM alpine
ARG Y=2
`); err != nil {
		t.Fatal(err)
	}
	instructions, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var stages []int
	for _, ins := range instructions {
		if ins.Kind == "ARG" {
			stages = append(stages, ins.Stage)
		}
	}
	if len(stages) != 2 || stages[0] != 0 || stages[1] != 1 {
		t.Fatalf("expected ARG stages [0 1], got %v", stages)
	}
}

func TestParseFileContinuation(t *testing.T) {
	path := t.TempDir() + "/Dockerfile"
	if err := writeFile(path, "FROM alpine\nRUN echo a \\\n  && echo b\n"); err != nil {
		t.Fatal(err)
	}
	instructions, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var run *Instruction
	for i := range instructions {
		if instructions[i].Kind == "RUN" {
			run = &instructions[i]
		}
	}
	if run == nil {
		t.Fatal("expected a RUN instruction")
	}
	if run.Raw != "echo a    && echo b" {
		t.Errorf("unexpected joined RUN text: %q", run.Raw)
	}
}

func TestFindDockerfilesMissingDir(t *testing.T) {
	if _, err := FindDockerfiles(t.TempDir()); err == nil {
		t.Fatal("expected error for empty directory with no Dockerfile")
	}
}

func TestFindDockerfilesExplicitFile(t *testing.T) {
	path := t.TempDir() + "/anything.txt"
	if err := writeFile(path, "FROM alpine\n"); err != nil {
		t.Fatal(err)
	}
	files, err := FindDockerfiles(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0] != path {
		t.Fatalf("expected explicit path trusted as-is, got %v", files)
	}
}
