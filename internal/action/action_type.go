package action

// ActionType mirrors the Python ActionType enum from actions/__init__.py.
// It maps logical action names to constructor-like factory functions.
type ActionType string

const (
	ActionTypeAddRequirement        ActionType = "ADD_REQUIREMENT"
	ActionTypeWritePRD              ActionType = "WRITE_PRD"
	ActionTypeWritePRDReview        ActionType = "WRITE_PRD_REVIEW"
	ActionTypeWriteDesign           ActionType = "WRITE_DESIGN"
	ActionTypeDesignReview          ActionType = "DESIGN_REVIEW"
	ActionTypeWriteCode             ActionType = "WRITE_CODE"
	ActionTypeWriteCodeReview       ActionType = "WRITE_CODE_REVIEW"
	ActionTypeWriteTest             ActionType = "WRITE_TEST"
	ActionTypeRunCode               ActionType = "RUN_CODE"
	ActionTypeDebugError            ActionType = "DEBUG_ERROR"
	ActionTypeWriteTasks            ActionType = "WRITE_TASKS"
	ActionTypeSearchAndSummarize    ActionType = "SEARCH_AND_SUMMARIZE"
	ActionTypeCollectLinks          ActionType = "COLLECT_LINKS"
	ActionTypeWebBrowseAndSummarize ActionType = "WEB_BROWSE_AND_SUMMARIZE"
	ActionTypeConductResearch       ActionType = "CONDUCT_RESEARCH"
	ActionTypeExecuteNbCode         ActionType = "EXECUTE_NB_CODE"
	ActionTypeWriteAnalysisCode     ActionType = "WRITE_ANALYSIS_CODE"
	ActionTypeWritePlan             ActionType = "WRITE_PLAN"
)

// NewActionByType returns a default action instance for a known type.
// Unknown/optional types return nil.
func NewActionByType(t ActionType) Action {
	switch t {
	case ActionTypeAddRequirement:
		return UserRequirement{}
	case ActionTypeWritePRD:
		return WritePRD{}
	case ActionTypeWriteDesign:
		return WriteDesign{}
	case ActionTypeWriteTasks:
		return WriteTasks{}
	case ActionTypeWriteCode:
		return WriteCode{}
	default:
		// Other actions exist as files in this codebase but may have
		// optional dependencies; keep the registry safe.
		return nil
	}
}
