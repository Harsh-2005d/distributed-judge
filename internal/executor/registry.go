package executor

import "fmt"

// supported language
var registry = map[string]Executor{
	"python": NewPythonExecutor(),
}

// verify request language and return language executor
func Get(language string) (Executor, error) {
	exec, ok := registry[language]
	if !ok {
		return nil, fmt.Errorf("unsupported language: %s", language)
	}
	return exec, nil
}
