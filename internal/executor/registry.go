package executor

var registry = map[string]Language{
	"python": {
		name:       "python",
		compileCmd: nil,
		runCmd:     []string{"/usr/bin/python3", "main.py"},
		sourceFile: "main.py",
	},
	"cpp": {
		name:       "cpp",
		compileCmd: []string{"/usr/bin/g++", "-O2", "-o", "main", "main.cpp"},
		runCmd:     []string{"./main"},
		sourceFile: "main.cpp",
	},
	// "go": {
	// 	name:       "go",
	// 	compileCmd: []string{"go", "build", "-o", "main", "main.go"},
	// 	runCmd:     []string{"./main"},
	// 	sourceFile: "main.go",
	// },
}
