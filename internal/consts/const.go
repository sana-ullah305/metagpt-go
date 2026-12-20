package consts

import (
	"os"
	"path/filepath"
)

// Common paths and constants mirroring MetaGPT's const.py at a practical level.
var (
	// Root paths
	MetaGPTRepoRoot = func() string {
		if v := os.Getenv("METAGPT_REPO_ROOT"); v != "" {
			return v
		}
		wd, _ := os.Getwd()
		return wd
	}()

	DefaultWorkspaceName = "workspace"

	// Directories
	DataDir            = filepath.Join(MetaGPTRepoRoot, "data")
	WorkspaceRoot      = filepath.Join(MetaGPTRepoRoot, DefaultWorkspaceName)
	TempDir            = filepath.Join(MetaGPTRepoRoot, "tmp")
	ConfigDir          = filepath.Join(MetaGPTRepoRoot, "config")
	TutorialDir        = filepath.Join(DataDir, "tutorial_docx")
	UTPath             = filepath.Join(DataDir, "ut")
	APIReviewPath      = filepath.Join(DataDir, "api_review")
	PromptPath         = filepath.Join(DataDir, "prompt")
	SkillDir           = filepath.Join(DataDir, "skill")
	ExamplePath        = filepath.Join(DataDir, "examples")
	ExperiencePoolPath = filepath.Join(DataDir, "experience_pool")

	// Files
	RequirementsFile          = "requirements.txt"
	PackageJSONFile           = "package.json"
	RequirementFilename       = "requirement.txt"
	BugFixFilename            = "bug_fix.txt"
	DesignFilename            = "design.json"
	PRDFilename               = "prd.json"
	TaskFilename              = "task.json"
	CodePlanAndChangeFilename = "code_plan_and_change.json"
	UseCaseFilename           = "use_case.json"
	SDOutputFileRepo          = ".gpt"
	TestCodesFileRepo         = "tests"
	TestOutputsFileRepo       = "test_outputs"
	CodeSummariesFileRepo     = "docs"
)

// Message/role constants
const (
	// Common roles
	MessageRoleSystem    = "system"
	MessageRoleUser      = "user"
	MessageRoleAssistant = "assistant"

	// Special routing
	All = "<all>"

	// Default LLM
	DefaultLLMProvider = "openai"
	DefaultLLMModel    = "gpt-4o-mini"
)

// Env keys
const (
	EnvOpenAIAPIKey    = "OPENAI_API_KEY"
	EnvMetagptProvider = "METAGPT_PROVIDER"
	EnvMetagptModel    = "METAGPT_MODEL"
	EnvMetagptBaseURL  = "METAGPT_BASE_URL"
	EnvMetagptRepoRoot = "METAGPT_REPO_ROOT"
)

func GetWorkspaceRoot() string { return WorkspaceRoot }

func WorkspacePath(parts ...string) string {
	all := append([]string{WorkspaceRoot}, parts...)
	return filepath.Join(all...)
}
