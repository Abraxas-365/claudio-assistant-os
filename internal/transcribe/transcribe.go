package transcribe

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

const (
	maxFileSize = 25 * 1024 * 1024 // 25 MB — OpenAI hard limit
	apiURL      = "https://api.openai.com/v1/audio/transcriptions"

	ModelDefault  = "gpt-4o-transcribe-diarize"
	ModelMini     = "gpt-4o-mini-transcribe"
	ModelDiarize  = "gpt-4o-transcribe-diarize"
	ModelWhisper  = "whisper-1"
)

// Options for a transcription request.
type Options struct {
	// Model selects the transcription engine.
	// Defaults to gpt-4o-transcribe when empty.
	Model string

	// Language is an optional ISO 639-1 code (e.g. "en", "es").
	// Omit to let the model auto-detect.
	Language string

	// Prompt is optional context to improve accuracy for domain-specific terms,
	// proper nouns, or meeting context. E.g. "Métrica, Delfosti, InEdge".
	Prompt string

	// Format is the response format. One of: text, json, srt, vtt, verbose_json, diarized_json.
	// Defaults to "text".
	Format string
}

// File transcribes an audio or video file and returns the transcript.
// Supported extensions: mp3, mp4, mpeg, mpga, m4a, wav, webm.
// Requires OPENAI_API_KEY environment variable.
func File(filePath string, opts Options) (string, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("OPENAI_API_KEY environment variable is not set")
	}

	info, err := os.Stat(filePath)
	if err != nil {
		return "", fmt.Errorf("cannot access file: %w", err)
	}
	if info.Size() > maxFileSize {
		sizeMB := info.Size() / 1024 / 1024
		return "", fmt.Errorf("file is %d MB — OpenAI limit is 25 MB; compress or split the audio first", sizeMB)
	}

	// Defaults
	if opts.Model == "" {
		opts.Model = ModelDefault
	}
	if opts.Format == "" {
		if opts.Model == ModelDiarize {
			opts.Format = "diarized_json"
		} else {
			opts.Format = "text"
		}
	}

	f, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("opening file: %w", err)
	}
	defer f.Close()

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)

	fw, err := mw.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return "", fmt.Errorf("creating multipart field: %w", err)
	}
	if _, err = io.Copy(fw, f); err != nil {
		return "", fmt.Errorf("reading file: %w", err)
	}

	_ = mw.WriteField("model", opts.Model)
	_ = mw.WriteField("response_format", opts.Format)
	if opts.Language != "" {
		_ = mw.WriteField("language", opts.Language)
	}
	if opts.Prompt != "" {
		_ = mw.WriteField("prompt", opts.Prompt)
	}
	mw.Close()

	req, err := http.NewRequest(http.MethodPost, apiURL, &buf)
	if err != nil {
		return "", fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("calling OpenAI API: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		// Try to surface the API error message
		var apiErr struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(body, &apiErr) == nil && apiErr.Error.Message != "" {
			return "", fmt.Errorf("OpenAI error (%d): %s", resp.StatusCode, apiErr.Error.Message)
		}
		return "", fmt.Errorf("OpenAI error (%d): %s", resp.StatusCode, string(body))
	}

	// text / srt / vtt → plain text response
	if opts.Format == "text" || opts.Format == "srt" || opts.Format == "vtt" {
		return string(body), nil
	}

	// json / verbose_json / diarized_json → pretty-print
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, body, "", "  "); err != nil {
		return string(body), nil // return raw if indent fails
	}
	return pretty.String(), nil
}
