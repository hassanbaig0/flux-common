package workflow

import "time"

// StepFunc is the signature every step function must implement.
type StepFunc func(ctx Context, input any) (any, error)

// Context carries workflow execution metadata through step functions.
type Context struct {
	WorkflowID string
	StepName   string
	Attempt    int
}

// StepDefinition describes a single step in a workflow.
type StepDefinition struct {
	Name        string
	DependsOn   []string      // step names that must complete before this one runs
	MaxRetries  int           // default: 3
	Timeout     time.Duration // default: 30s
	Fn          StepFunc      // the actual function to execute
}

// Definition describes a complete workflow.
type Definition struct {
	Name  string
	Steps []StepDefinition
}

// Registry holds all registered workflow definitions.
type Registry struct {
	definitions map[string]Definition
}

// NewRegistry creates an empty registry.
func NewRegistry() *Registry {
	return &Registry{definitions: make(map[string]Definition)}
}

// Register adds a workflow definition to the registry.
func (r *Registry) Register(d Definition) {
	r.definitions[d.Name] = d
}

// Get retrieves a workflow definition by name.
func (r *Registry) Get(name string) (Definition, bool) {
	d, ok := r.definitions[name]
	return d, ok
}
