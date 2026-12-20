package base

// BaseEnvActionType mirrors the Python BaseEnvActionType IntEnum.
// Concrete environments extend this with their own action type constants.
type BaseEnvActionType int

// BaseEnvAction carries an action type and optional parameters.
// Python used a pydantic model with arbitrary_types_allowed; in Go we use
// a struct with a generic Params map for extensibility.
type BaseEnvAction struct {
	ActionType int            `json:"action_type"`
	Params     map[string]any `json:"params,omitempty"`
}

// BaseEnvObsType mirrors the Python BaseEnvObsType IntEnum.
type BaseEnvObsType int

// BaseEnvObsParams specifies which observation to fetch from an environment.
type BaseEnvObsParams struct {
	ObsType int            `json:"obs_type"`
	Params  map[string]any `json:"params,omitempty"`
}
