package role

import (
	"github.com/sana-ullah305/metagpt-go/internal/action"
)

// ProductManager writes PRD from user requirement.
func NewProductManager() *Simple {
	return NewSimple("Alice", "ProductManager", []string{"UserRequirement"}, action.WritePRD{})
}

// Architect writes design from PRD.
func NewArchitect() *Simple {
	return NewSimple("Bob", "Architect", []string{"WritePRD"}, action.WriteDesign{})
}

// ProjectManager writes tasks from PRD+Design.
func NewProjectManager() *Simple {
	return NewSimple("Eve", "ProjectManager", []string{"WriteDesign"}, action.WriteTasks{})
}

// Engineer writes code from tasks/design/prd.
func NewEngineer() *Simple {
	return NewSimple("Alex", "Engineer", []string{"WriteTasks"}, action.WriteCode{})
}
