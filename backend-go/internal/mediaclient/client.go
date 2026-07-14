// Package mediaclient calls the Python media worker (ingestion + render)
// over internal HTTP.
package mediaclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"trimengine/internal/model"
)

type Client struct {
	BaseURL string
	HTTP    *http.Client
}

func New(baseURL string) *Client {
	return &Client{BaseURL: baseURL, HTTP: &http.Client{Timeout: 5 * time.Minute}}
}

func (c *Client) postJSON(path string, in any, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	resp, err := c.HTTP.Post(c.BaseURL+path, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("media worker error %d: %s", resp.StatusCode, string(respBody))
	}
	if out != nil {
		return json.Unmarshal(respBody, out)
	}
	return nil
}

func (c *Client) getJSON(path string, out any) (int, error) {
	resp, err := c.HTTP.Get(c.BaseURL + path)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, err
	}
	if resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("media worker error %d: %s", resp.StatusCode, string(respBody))
	}
	if out != nil {
		return resp.StatusCode, json.Unmarshal(respBody, out)
	}
	return resp.StatusCode, nil
}

func (c *Client) StartIngest(videoPath string) (string, error) {
	var out struct {
		JobID string `json:"job_id"`
	}
	err := c.postJSON("/ingest", map[string]string{"video_path": videoPath}, &out)
	return out.JobID, err
}

type IngestStatus struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

func (c *Client) IngestStatus(jobID string) (IngestStatus, error) {
	var out IngestStatus
	_, err := c.getJSON("/ingest/"+jobID+"/status", &out)
	return out, err
}

func (c *Client) IngestResult(jobID string) (model.SegmentTable, error) {
	var out model.SegmentTable
	_, err := c.getJSON("/ingest/"+jobID+"/result", &out)
	return out, err
}

func (c *Client) Render(videoPath string, edl []model.Clip, outputPath, aspect string) (string, error) {
	var out struct {
		OutputPath string `json:"output_path"`
	}
	body := map[string]any{
		"video_path":  videoPath,
		"edl":         edl,
		"output_path": outputPath,
	}
	if aspect != "" {
		body["aspect"] = aspect
	}
	err := c.postJSON("/render", body, &out)
	return out.OutputPath, err
}
