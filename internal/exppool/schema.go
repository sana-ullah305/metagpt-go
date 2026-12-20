package exppool

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"time"
)

const (
	MaxScore               = 10
	DefaultSimilarityTopK  = 2
	LogNewExperiencePrefix = "New experience: "
	ExperienceMask         = "[EXPERIENCE]" // local fallback; original uses metagpt.const.EXPERIENCE_MASK
)

type QueryType string

const (
	QueryTypeExact    QueryType = "exact"
	QueryTypeSemantic QueryType = "semantic"
)

type ExperienceType string

const (
	ExperienceTypeSuccess ExperienceType = "success"
	ExperienceTypeFailure ExperienceType = "failure"
	ExperienceTypeInsight ExperienceType = "insight"
)

type EntryType string

const (
	EntryTypeAutomatic EntryType = "Automatic"
	EntryTypeManual    EntryType = "Manual"
)

// Score represents the score in a metric.
type Score struct {
	Val    int    `json:"val"`
	Reason string `json:"reason"`
}

func NewScore(val int, reason string) Score {
	if val == 0 {
		val = 1
	}
	return Score{Val: val, Reason: reason}
}

// Metric represents experience metric.
type Metric struct {
	TimeCost  float64 `json:"time_cost"`
	MoneyCost float64 `json:"money_cost"`
	Score     *Score  `json:"score,omitempty"`
}

// Trajectory represents an experience trajectory.
type Trajectory struct {
	Plan        string `json:"plan"`
	Action      string `json:"action"`
	Observation string `json:"observation"`
	Reward      int    `json:"reward"`
}

// Experience represents a cached experience entry.
type Experience struct {
	Req       string         `json:"req"`
	Resp      string         `json:"resp"`
	Metric    *Metric        `json:"metric,omitempty"`
	ExpType   ExperienceType `json:"exp_type"`
	EntryType EntryType      `json:"entry_type"`
	Tag       string         `json:"tag"`
	Traj      *Trajectory    `json:"traj,omitempty"`
	Timestamp float64        `json:"timestamp"`
	UUID      string         `json:"uuid"`
}

// NewExperience creates an Experience with defaults mirroring the Python schema.
func NewExperience(req, resp string) Experience {
	return Experience{
		Req:       req,
		Resp:      resp,
		ExpType:   ExperienceTypeSuccess,
		EntryType: EntryTypeAutomatic,
		Timestamp: float64(time.Now().UnixNano()) / 1e9,
		UUID:      newUUID(),
	}
}

func (e Experience) RAGKey() string {
	return e.Req
}

func newUUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return time.Now().Format("20060102150405.000000000")
	}
	// Set version 4 and variant bits for a UUID-like value.
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	hexv := hex.EncodeToString(b)
	return hexv[0:8] + "-" + hexv[8:12] + "-" + hexv[12:16] + "-" + hexv[16:20] + "-" + hexv[20:32]
}

func (e Experience) MarshalLogJSON() string {
	// Mirrors LOG_NEW_EXPERIENCE_PREFIX payload fields.
	payload := map[string]any{
		"uuid": e.UUID,
		"req":  e.Req,
		"resp": e.Resp,
		"tag":  e.Tag,
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return "{}"
	}
	return string(b)
}
