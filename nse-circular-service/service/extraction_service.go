package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"text/template"
	"time"

	"nse-circular-service/config"
	"nse-circular-service/models"
	"nse-circular-service/repository"
)

type ExtractionService interface {
	ExtractStructuredData(ctx context.Context, circular models.Circular) (*models.StructuredCircularData, error)
}

type extractionService struct {
	repo    repository.CircularRepository
	baseURL string
	model   string
}

func NewExtractionService(repo repository.CircularRepository) ExtractionService {
	appConf := config.Application()
	baseURL := appConf.Ollama.BaseURL
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	return &extractionService{
		repo:    repo,
		baseURL: baseURL,
		model:   appConf.Ollama.GenerationModel,
	}
}

type ollamaGenerateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
	Format string `json:"format,omitempty"` // For JSON output
}

type ollamaGenerateResponse struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
}

func (s *extractionService) ExtractStructuredData(ctx context.Context, circular models.Circular) (*models.StructuredCircularData, error) {
	extractionConf := config.Extraction()

	for _, mapping := range extractionConf.Mappings {
		matched, err := regexp.MatchString(mapping.Pattern, circular.Title)
		if err != nil {
			continue
		}

		if matched {
			// Found a mapping, execute prompt
			prompt, err := s.renderPrompt(mapping.Prompt, circular)
			if err != nil {
				return nil, fmt.Errorf("failed to render prompt: %w", err)
			}

			jsonData, err := s.callOllama(ctx, prompt)
			if err != nil {
				return nil, fmt.Errorf("ollama call failed: %w", err)
			}

			structuredData := &models.StructuredCircularData{
				CircularID: circular.ID,
				DataType:   mapping.DataType,
				Data:       json.RawMessage(jsonData),
			}

			// Save to repository
			err = s.repo.SaveStructuredData(ctx, *structuredData)
			if err != nil {
				return nil, fmt.Errorf("failed to save structured data: %w", err)
			}

			// If it's an ISIN change, also populate the dedicated table
			if mapping.DataType == "ISIN_CHANGE" {
				var isinData struct {
					CompanyName   string `json:"company_name"`
					NewIsin       string `json:"new_isin"`
					EffectiveDate string `json:"effective_date"`
				}
				if err := json.Unmarshal(json.RawMessage(jsonData), &isinData); err == nil {
					effDate, _ := time.Parse("2006-01-02", isinData.EffectiveDate)
					isinChange := models.IsinChange{
						CircularID:    circular.ID,
						CompanyName:   isinData.CompanyName,
						NewIsin:       isinData.NewIsin,
						EffectiveDate: effDate,
					}
					_ = s.repo.SaveIsinChange(ctx, isinChange)
				}
			}

			return structuredData, nil
		}
	}

	return nil, nil // No match found
}

func (s *extractionService) renderPrompt(promptTmpl string, circular models.Circular) (string, error) {
	tmpl, err := template.New("prompt").Parse(promptTmpl)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	err = tmpl.Execute(&buf, circular)
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}

func (s *extractionService) callOllama(ctx context.Context, prompt string) (string, error) {
	payload, err := json.Marshal(ollamaGenerateRequest{
		Model:  s.model,
		Prompt: prompt,
		Stream: false,
		Format: "json", // Request JSON output from Ollama
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/api/generate", s.baseURL), bytes.NewBuffer(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("ollama api error (status %d): %s", resp.StatusCode, string(body))
	}

	var result ollamaGenerateResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	return strings.TrimSpace(result.Response), nil
}
