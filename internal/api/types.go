package api

import "time"

// PaginatedResponse is the generic Bitbucket pagination wrapper.
type PaginatedResponse[T any] struct {
	PageLen  int    `json:"pagelen"`
	Size     int    `json:"size"`
	Page     int    `json:"page"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Values   []T    `json:"values"`
}

type Pipeline struct {
	UUID            string         `json:"uuid"`
	BuildNumber     int            `json:"build_number"`
	Creator         User           `json:"creator"`
	Repository      Repository     `json:"repository"`
	State           PipelineState  `json:"state"`
	Target          PipelineTarget `json:"target"`
	Trigger         PipelineTrigger `json:"trigger"`
	CreatedOn       time.Time      `json:"created_on"`
	CompletedOn     *time.Time     `json:"completed_on"`
	DurationInSeconds int          `json:"duration_in_seconds"`
	BuildSecondsUsed  int          `json:"build_seconds_used"`
	Links           Links          `json:"links"`
}

type PipelineState struct {
	Name   string          `json:"name"`
	Type   string          `json:"type"`
	Stage  *PipelineStage  `json:"stage,omitempty"`
	Result *PipelineResult `json:"result,omitempty"`
}

type PipelineStage struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type PipelineResult struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type PipelineTarget struct {
	Type     string  `json:"type"`
	RefType  string  `json:"ref_type"`
	RefName  string  `json:"ref_name"`
	Selector Selector `json:"selector"`
	Commit   Commit  `json:"commit"`
}

type Selector struct {
	Type    string `json:"type"`
	Pattern string `json:"pattern"`
}

type PipelineTrigger struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type PipelineStep struct {
	UUID              string        `json:"uuid"`
	Name              string        `json:"name"`
	State             PipelineState `json:"state"`
	StartedOn         *time.Time    `json:"started_on"`
	CompletedOn       *time.Time    `json:"completed_on"`
	DurationInSeconds int           `json:"duration_in_seconds"`
	SetupCommands     []Command     `json:"setup_commands"`
	ScriptCommands    []Command     `json:"script_commands"`
	Image             *Image        `json:"image,omitempty"`
	Links             Links         `json:"links"`
}

type Command struct {
	Name        string `json:"name"`
	Action      string `json:"action"`
	CommandType string `json:"command_type"`
}

type Image struct {
	Name string `json:"name"`
}

type User struct {
	DisplayName string `json:"display_name"`
	UUID        string `json:"uuid"`
	Nickname    string `json:"nickname"`
	AccountID   string `json:"account_id"`
	Links       Links  `json:"links"`
}

type Commit struct {
	Type    string `json:"type"`
	Hash    string `json:"hash"`
	Message string `json:"message"`
}

type Repository struct {
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	UUID     string `json:"uuid"`
	Links    Links  `json:"links"`
}

type Links struct {
	Self   *Link `json:"self,omitempty"`
	HTML   *Link `json:"html,omitempty"`
	Avatar *Link `json:"avatar,omitempty"`
}

type Link struct {
	Href string `json:"href"`
}

// Request types

type TriggerPipelineRequest struct {
	Target    TriggerTarget      `json:"target"`
	Variables []PipelineVariable `json:"variables,omitempty"`
}

type TriggerTarget struct {
	Type     string    `json:"type"`
	RefType  string    `json:"ref_type"`
	RefName  string    `json:"ref_name"`
	Selector *Selector `json:"selector,omitempty"`
}

type PipelineVariable struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Secured bool   `json:"secured"`
}

// Query options

type ListPipelinesOptions struct {
	PageLen int
	Page    int
	Sort    string
}

type TriggerOptions struct {
	Branch   string
	Pipeline string
	Variables []PipelineVariable
}

// APIError represents an error response from the Bitbucket API.
type APIError struct {
	StatusCode int
	Message    string
	Body       string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Body
}
