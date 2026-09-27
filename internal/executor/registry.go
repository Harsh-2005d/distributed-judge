package executor

import "fmt"

var registry = map[string]Executor{
	"python": NewGenericExecutor(Language{
		Name:       "python",
		CompileCmd: nil,
		RunCmd:     []string{"/usr/bin/python3", "main.py"},
		SourceFile: "main.py",
	}),
	"cpp": NewGenericExecutor(Language{
		Name: "cpp",
		CompileCmd: []string{"/usr/bin/g++",
			"-O2",
			"-B /box/bin",
			"-fuse-ld=bfd",
			"-std=c++17",
			"-o",
			"main",
			"main.cpp"},
		RunCmd:     []string{"./main"},
		SourceFile: "main.cpp",
	}),
	// "go": NewGenericExecutor(Language{
	// 	Name:       "go",
	// 	CompileCmd: []string{"go", "build", "-o", "main", "main.go"},
	// 	RunCmd:     []string{"./main"},
	// 	SourceFile: "main.go",
	// }),
}

func Get(language string) (Executor, error) {
	exec, ok := registry[language]
	if !ok {
		return nil, fmt.Errorf("unsupported language: %s", language)
	}
	return exec, nil
}
