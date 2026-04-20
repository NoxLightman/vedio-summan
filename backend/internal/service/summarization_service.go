package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"vedio-summan/config"
)

type ChapterResult struct {
	Title     string   `json:"title"`
	StartTime float64  `json:"start_time"`
	EndTime   float64  `json:"end_time"`
	Summary   string   `json:"summary"`
	KeyPoints []string `json:"key_points"`
}

type SummarizationResult struct {
	OverallSummary        string          `json:"overall_summary"`
	Chapters              []ChapterResult `json:"chapters"`
	ModelUsed             string          `json:"model_used"`
	ProcessingTimeSeconds int             `json:"processing_time_seconds"`
}

type GPTRequest struct {
	Model          string       `json:"model"`
	Messages       []GPTMessage `json:"messages"`
	ResponseFormat *struct {
		Type string `json:"type"`
	} `json:"response_format"`
	Temperature float64 `json:"temperature"`
}

type GPTMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type GPTResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

type SummarizationService struct {
	apiKey string
}

const systemPrompt = `You are an expert video summarizer. Given a video transcription with timestamps,
you will analyze the content and create a structured summary with timestamped chapters.

Your task:
1. Analyze the transcription to identify natural topic changes and chapter boundaries
2. Generate concise, informative chapter titles that describe each section
3. Create detailed summaries for each chapter (2-3 sentences)
4. Extract 3-5 key points per chapter that capture the most important information
5. Generate an overall video summary (3-4 sentences)

Guidelines:
- Chapters should typically be 2-10 minutes long
- Each chapter's key points should be concise (one sentence each)
- Focus on actionable insights and key information
- Use the timestamps to understand the video structure

Format your response as valid JSON with this structure:
{
    "overall_summary": "Comprehensive summary of the entire video...",
    "chapters": [
        {
            "title": "Chapter Title",
            "start_time": 0.0,
            "end_time": 120.5,
            "summary": "Brief summary of what this chapter covers...",
            "key_points": ["Point 1", "Point 2", "Point 3"]
        }
    ]
}`

func NewSummarizationService() *SummarizationService {
	return &SummarizationService{
		apiKey: config.Settings.OpenAIKey,
	}
}

func (s *SummarizationService) Summarize(transcription *TranscriptionResult, videoTitle string, model string) (*SummarizationResult, error) {
	if s.apiKey == "" {
		return nil, fmt.Errorf("OpenAI API key not configured")
	}

	if model == "" {
		model = "gpt-4o"
	}

	startTime := time.Now()

	// Format transcript for the prompt
	transcriptText := s.formatTranscript(transcription)

	userPrompt := fmt.Sprintf(`Video Title: %s

Transcription with timestamps:
%s

Please analyze this transcription and create a structured summary with timestamped chapters.
Consider the natural topic transitions in the content to divide the video into meaningful sections.`, videoTitle, transcriptText)

	// Build request
	gptReq := GPTRequest{
		Model: model,
		Messages: []GPTMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		ResponseFormat: &struct {
			Type string `json:"type"`
		}{Type: "json_object"},
		Temperature: 0.5,
	}

	jsonData, err := json.Marshal(gptReq)
	if err != nil {
		return nil, err
	}

	// Make request
	req, err := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GPT API error: %s", string(respBody))
	}

	var gptResp GPTResponse
	if err := json.Unmarshal(respBody, &gptResp); err != nil {
		return nil, err
	}

	if len(gptResp.Choices) == 0 {
		return nil, fmt.Errorf("no response from GPT")
	}

	// Parse JSON response
	var result struct {
		OverallSummary string `json:"overall_summary"`
		Chapters       []struct {
			Title     string   `json:"title"`
			StartTime float64  `json:"start_time"`
			EndTime   float64  `json:"end_time"`
			Summary   string   `json:"summary"`
			KeyPoints []string `json:"key_points"`
		} `json:"chapters"`
	}

	if err := json.Unmarshal([]byte(gptResp.Choices[0].Message.Content), &result); err != nil {
		return nil, fmt.Errorf("failed to parse GPT response: %v", err)
	}

	// Convert to our result type
	chapters := make([]ChapterResult, len(result.Chapters))
	for i, ch := range result.Chapters {
		chapters[i] = ChapterResult{
			Title:     ch.Title,
			StartTime: ch.StartTime,
			EndTime:   ch.EndTime,
			Summary:   ch.Summary,
			KeyPoints: ch.KeyPoints,
		}
	}

	processingTime := int(time.Since(startTime).Seconds())

	return &SummarizationResult{
		OverallSummary:        result.OverallSummary,
		Chapters:              chapters,
		ModelUsed:             model,
		ProcessingTimeSeconds: processingTime,
	}, nil
}

func (s *SummarizationService) formatTranscript(transcription *TranscriptionResult) string {
	var result string
	for _, seg := range transcription.Segments {
		startMin := int(seg.Start / 60)
		startSec := int(int(seg.Start) % 60)
		endMin := int(seg.End / 60)
		endSec := int(int(seg.End) % 60)
		timestamp := fmt.Sprintf("[%02d:%02d - %02d:%02d]", startMin, startSec, endMin, endSec)
		result += fmt.Sprintf("%s %s\n", timestamp, seg.Text)
	}
	return result
}
