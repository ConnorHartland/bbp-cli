package api

import (
	"encoding/json"
	"fmt"
	"io"
)

// PipelineService defines the interface for pipeline operations.
type PipelineService interface {
	ListPipelines(opts ListPipelinesOptions) (*PaginatedResponse[Pipeline], error)
	GetPipeline(idOrNumber string) (*Pipeline, error)
	GetPipelineSteps(pipelineUUID string) ([]PipelineStep, error)
	GetStepLog(pipelineUUID, stepUUID string) (string, error)
	GetStepLogStream(pipelineUUID, stepUUID string) (io.ReadCloser, error)
	TriggerPipeline(opts TriggerOptions) (*Pipeline, error)
	StopPipeline(pipelineUUID string) error
}

var _ PipelineService = (*Client)(nil)

func (c *Client) ListPipelines(opts ListPipelinesOptions) (*PaginatedResponse[Pipeline], error) {
	url := fmt.Sprintf("%s/pipelines/?sort=-created_on", c.repoPath())

	if opts.PageLen > 0 {
		url += fmt.Sprintf("&pagelen=%d", opts.PageLen)
	}
	if opts.Page > 0 {
		url += fmt.Sprintf("&page=%d", opts.Page)
	}
	if opts.Sort != "" {
		url = fmt.Sprintf("%s/pipelines/?sort=%s", c.repoPath(), opts.Sort)
		if opts.PageLen > 0 {
			url += fmt.Sprintf("&pagelen=%d", opts.PageLen)
		}
		if opts.Page > 0 {
			url += fmt.Sprintf("&page=%d", opts.Page)
		}
	}

	resp, err := c.get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result PaginatedResponse[Pipeline]
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return &result, nil
}

func (c *Client) GetPipeline(idOrNumber string) (*Pipeline, error) {
	url := fmt.Sprintf("%s/pipelines/%s", c.repoPath(), idOrNumber)

	resp, err := c.get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var pipeline Pipeline
	if err := json.NewDecoder(resp.Body).Decode(&pipeline); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return &pipeline, nil
}

func (c *Client) GetPipelineSteps(pipelineUUID string) ([]PipelineStep, error) {
	url := fmt.Sprintf("%s/pipelines/%s/steps/", c.repoPath(), pipelineUUID)

	resp, err := c.get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result PaginatedResponse[PipelineStep]
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return result.Values, nil
}

func (c *Client) GetStepLog(pipelineUUID, stepUUID string) (string, error) {
	url := fmt.Sprintf("%s/pipelines/%s/steps/%s/log", c.repoPath(), pipelineUUID, stepUUID)

	body, err := c.getStream(url)
	if err != nil {
		return "", err
	}
	defer body.Close()

	data, err := io.ReadAll(body)
	if err != nil {
		return "", fmt.Errorf("reading log: %w", err)
	}

	return string(data), nil
}

func (c *Client) GetStepLogStream(pipelineUUID, stepUUID string) (io.ReadCloser, error) {
	url := fmt.Sprintf("%s/pipelines/%s/steps/%s/log", c.repoPath(), pipelineUUID, stepUUID)
	return c.getStream(url)
}

func (c *Client) TriggerPipeline(opts TriggerOptions) (*Pipeline, error) {
	url := fmt.Sprintf("%s/pipelines/", c.repoPath())

	reqBody := TriggerPipelineRequest{
		Target: TriggerTarget{
			Type:    "pipeline_ref_target",
			RefType: "branch",
			RefName: opts.Branch,
		},
		Variables: opts.Variables,
	}

	if opts.Pipeline != "" {
		reqBody.Target.Selector = &Selector{
			Type:    "custom",
			Pattern: opts.Pipeline,
		}
	}

	resp, err := c.post(url, reqBody)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var pipeline Pipeline
	if err := json.NewDecoder(resp.Body).Decode(&pipeline); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return &pipeline, nil
}

func (c *Client) StopPipeline(pipelineUUID string) error {
	url := fmt.Sprintf("%s/pipelines/%s/stopPipeline", c.repoPath(), pipelineUUID)

	resp, err := c.post(url, nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}
