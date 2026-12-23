package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/antifraud-knowledgehub/antifraud-knowledgehub/backend/internal/llmassist"
)

const (
	minSubmissionWriteTokenLength               = 32
	minSubmissionReviewTokenLength              = 32
	minSubmissionPublicationTokenLength         = 32
	minLLMAssistedAnalysisTokenLength            = 32
	maxSubmissionReviewActorLabelBytes          = 120
	maxSubmissionPublicationActorLabelBytes     = 120
	defaultSubmissionCredentialLimit      int64 = 5
	defaultSubmissionGlobalLimit          int64 = 50
	defaultSubmissionRateWindow                 = 10 * time.Minute
	defaultLLMAssistanceTimeout                  = 5 * time.Second
	defaultLLMAssistedCredentialLimit      int64 = 10
	defaultLLMAssistedGlobalLimit          int64 = 50
	defaultLLMAssistedRateWindow                 = time.Minute
)

type Config struct {
	AppEnv                              string
	AppPort                             string
	DatabaseDriver                      string
	DatabaseDSN                         string
	RedisAddr                           string
	CORSAllowOrigins                    []string
	LLMAssistanceEnabled                bool
	LLMAssistanceProvider               string
	LLMAssistanceModel                  string
	LLMAssistanceTimeout                time.Duration
	OpenAIAPIKey                        string
	GeminiAPIKey                        string
	DeepSeekAPIKey                      string
	XAIAPIKey                           string
	LLMAssistedAnalysisHTTPEnabled      bool
	LLMAssistedAnalysisToken            string
	LLMAssistedAnalysisCredentialLimit  int64
	LLMAssistedAnalysisGlobalLimit      int64
	LLMAssistedAnalysisRateWindow       time.Duration
	RuleSubmissionsEnabled              bool
	RuleSubmissionWriteToken            string
	RuleSubmissionCredentialLimit       int64
	RuleSubmissionGlobalLimit           int64
	RuleSubmissionRateWindow            time.Duration
	RuleSubmissionReviewsEnabled        bool
	RuleSubmissionReviewToken           string
	RuleSubmissionReviewActorLabel      string
	RuleSubmissionPublicationsEnabled   bool
	RuleSubmissionPublicationToken      string
	RuleSubmissionPublicationActorLabel string
}

func Load() Config {
	return Config{
		AppEnv:                              getEnv("APP_ENV", "development"),
		AppPort:                             getEnv("APP_PORT", "8080"),
		DatabaseDriver:                      getEnv("DATABASE_DRIVER", "postgres"),
		DatabaseDSN:                         getEnv("DATABASE_DSN", "host=localhost user=postgres password=postgres dbname=antifraud port=5432 sslmode=disable TimeZone=Asia/Shanghai"),
		RedisAddr:                           getEnv("REDIS_ADDR", "localhost:6379"),
		CORSAllowOrigins:                    splitEnv("CORS_ALLOW_ORIGINS", []string{"http://localhost:5173", "http://localhost:3000"}),
		LLMAssistanceEnabled:                boolEnv("LLM_ASSISTANCE_ENABLED"),
		LLMAssistanceProvider:               strings.TrimSpace(os.Getenv("LLM_ASSISTANCE_PROVIDER")),
		LLMAssistanceModel:                  strings.TrimSpace(os.Getenv("LLM_ASSISTANCE_MODEL")),
		LLMAssistanceTimeout:                durationEnv("LLM_ASSISTANCE_TIMEOUT", defaultLLMAssistanceTimeout),
		OpenAIAPIKey:                        os.Getenv("OPENAI_API_KEY"),
		GeminiAPIKey:                        os.Getenv("GEMINI_API_KEY"),
		DeepSeekAPIKey:                      os.Getenv("DEEPSEEK_API_KEY"),
		XAIAPIKey:                           os.Getenv("XAI_API_KEY"),
		LLMAssistedAnalysisHTTPEnabled:      boolEnv("LLM_ASSISTED_ANALYSIS_HTTP_ENABLED"),
		LLMAssistedAnalysisToken:            os.Getenv("LLM_ASSISTED_ANALYSIS_TOKEN"),
		LLMAssistedAnalysisCredentialLimit:  int64Env("LLM_ASSISTED_ANALYSIS_CREDENTIAL_LIMIT", defaultLLMAssistedCredentialLimit),
		LLMAssistedAnalysisGlobalLimit:      int64Env("LLM_ASSISTED_ANALYSIS_GLOBAL_LIMIT", defaultLLMAssistedGlobalLimit),
		LLMAssistedAnalysisRateWindow:       durationEnv("LLM_ASSISTED_ANALYSIS_RATE_WINDOW", defaultLLMAssistedRateWindow),
		RuleSubmissionsEnabled:              boolEnv("RULE_SUBMISSIONS_ENABLED"),
		RuleSubmissionWriteToken:            os.Getenv("RULE_SUBMISSION_WRITE_TOKEN"),
		RuleSubmissionCredentialLimit:       int64Env("RULE_SUBMISSION_CREDENTIAL_LIMIT", defaultSubmissionCredentialLimit),
		RuleSubmissionGlobalLimit:           int64Env("RULE_SUBMISSION_GLOBAL_LIMIT", defaultSubmissionGlobalLimit),
		RuleSubmissionRateWindow:            durationEnv("RULE_SUBMISSION_RATE_WINDOW", defaultSubmissionRateWindow),
		RuleSubmissionReviewsEnabled:        boolEnv("RULE_SUBMISSION_REVIEWS_ENABLED"),
		RuleSubmissionReviewToken:           os.Getenv("RULE_SUBMISSION_REVIEW_TOKEN"),
		RuleSubmissionReviewActorLabel:      os.Getenv("RULE_SUBMISSION_REVIEW_ACTOR_LABEL"),
		RuleSubmissionPublicationsEnabled:   boolEnv("RULE_SUBMISSION_PUBLICATIONS_ENABLED"),
		RuleSubmissionPublicationToken:      os.Getenv("RULE_SUBMISSION_PUBLICATION_TOKEN"),
		RuleSubmissionPublicationActorLabel: os.Getenv("RULE_SUBMISSION_PUBLICATION_ACTOR_LABEL"),
	}
}

func (c Config) Validate() error {
	if c.LLMAssistanceEnabled {
		if c.LLMAssistanceTimeout < time.Millisecond {
			return fmt.Errorf("LLM_ASSISTANCE_TIMEOUT must be at least 1ms when LLM assistance is enabled")
		}
		if _, err := llmassist.NormalizeModelIdentifier(c.LLMAssistanceModel); err != nil {
			return fmt.Errorf("LLM_ASSISTANCE_MODEL is invalid: %w", err)
		}
		credential, err := c.LLMAssistanceCredential()
		if err != nil {
			return err
		}
		registry, err := llmassist.NewDefaultRegistry()
		if err != nil {
			return fmt.Errorf("LLM provider registry initialization failed")
		}
		if _, err := registry.Create(c.LLMAssistanceProvider, llmassist.ProviderConfig{
			Model:  c.LLMAssistanceModel,
			APIKey: credential,
		}); err != nil {
			return fmt.Errorf("LLM provider configuration is invalid: %w", err)
		}
	}

	if c.LLMAssistedAnalysisHTTPEnabled {
		if !c.LLMAssistanceEnabled {
			return fmt.Errorf("LLM_ASSISTANCE_ENABLED must be true when assisted-analysis HTTP transport is enabled")
		}
		if strings.TrimSpace(c.LLMAssistedAnalysisToken) == "" {
			return fmt.Errorf("LLM_ASSISTED_ANALYSIS_TOKEN is required when assisted-analysis HTTP transport is enabled")
		}
		if len(c.LLMAssistedAnalysisToken) < minLLMAssistedAnalysisTokenLength {
			return fmt.Errorf("LLM_ASSISTED_ANALYSIS_TOKEN must be at least %d characters when assisted-analysis HTTP transport is enabled", minLLMAssistedAnalysisTokenLength)
		}
		if c.LLMAssistedAnalysisCredentialLimit <= 0 {
			return fmt.Errorf("LLM_ASSISTED_ANALYSIS_CREDENTIAL_LIMIT must be positive when assisted-analysis HTTP transport is enabled")
		}
		if c.LLMAssistedAnalysisGlobalLimit <= 0 {
			return fmt.Errorf("LLM_ASSISTED_ANALYSIS_GLOBAL_LIMIT must be positive when assisted-analysis HTTP transport is enabled")
		}
		if c.LLMAssistedAnalysisGlobalLimit < c.LLMAssistedAnalysisCredentialLimit {
			return fmt.Errorf("LLM_ASSISTED_ANALYSIS_GLOBAL_LIMIT must be greater than or equal to LLM_ASSISTED_ANALYSIS_CREDENTIAL_LIMIT")
		}
		if c.LLMAssistedAnalysisRateWindow < time.Millisecond {
			return fmt.Errorf("LLM_ASSISTED_ANALYSIS_RATE_WINDOW must be at least 1ms when assisted-analysis HTTP transport is enabled")
		}
		for name, token := range map[string]string{
			"RULE_SUBMISSION_WRITE_TOKEN":       c.RuleSubmissionWriteToken,
			"RULE_SUBMISSION_REVIEW_TOKEN":      c.RuleSubmissionReviewToken,
			"RULE_SUBMISSION_PUBLICATION_TOKEN": c.RuleSubmissionPublicationToken,
		} {
			if token != "" && c.LLMAssistedAnalysisToken == token {
				return fmt.Errorf("LLM_ASSISTED_ANALYSIS_TOKEN must be different from %s", name)
			}
		}
	}

	if c.RuleSubmissionsEnabled {
		if strings.TrimSpace(c.RuleSubmissionWriteToken) == "" {
			return fmt.Errorf("rule submissions are enabled but RULE_SUBMISSION_WRITE_TOKEN is not configured")
		}
		if len(c.RuleSubmissionWriteToken) < minSubmissionWriteTokenLength {
			return fmt.Errorf("RULE_SUBMISSION_WRITE_TOKEN must be at least %d characters when rule submissions are enabled", minSubmissionWriteTokenLength)
		}
		if c.RuleSubmissionCredentialLimit <= 0 {
			return fmt.Errorf("RULE_SUBMISSION_CREDENTIAL_LIMIT must be positive when rule submissions are enabled")
		}
		if c.RuleSubmissionGlobalLimit <= 0 {
			return fmt.Errorf("RULE_SUBMISSION_GLOBAL_LIMIT must be positive when rule submissions are enabled")
		}
		if c.RuleSubmissionGlobalLimit < c.RuleSubmissionCredentialLimit {
			return fmt.Errorf("RULE_SUBMISSION_GLOBAL_LIMIT must be greater than or equal to RULE_SUBMISSION_CREDENTIAL_LIMIT")
		}
		if c.RuleSubmissionRateWindow < time.Millisecond {
			return fmt.Errorf("RULE_SUBMISSION_RATE_WINDOW must be at least 1ms when rule submissions are enabled")
		}
	}

	if c.RuleSubmissionReviewsEnabled {
		if strings.TrimSpace(c.RuleSubmissionReviewToken) == "" {
			return fmt.Errorf("rule submission reviews are enabled but RULE_SUBMISSION_REVIEW_TOKEN is not configured")
		}
		if len(c.RuleSubmissionReviewToken) < minSubmissionReviewTokenLength {
			return fmt.Errorf("RULE_SUBMISSION_REVIEW_TOKEN must be at least %d characters when rule submission reviews are enabled", minSubmissionReviewTokenLength)
		}
		actorLabel := strings.TrimSpace(c.RuleSubmissionReviewActorLabel)
		if actorLabel == "" {
			return fmt.Errorf("rule submission reviews are enabled but RULE_SUBMISSION_REVIEW_ACTOR_LABEL is not configured")
		}
		if len([]byte(actorLabel)) > maxSubmissionReviewActorLabelBytes {
			return fmt.Errorf("RULE_SUBMISSION_REVIEW_ACTOR_LABEL must be at most %d UTF-8 bytes when rule submission reviews are enabled", maxSubmissionReviewActorLabelBytes)
		}
		if c.RuleSubmissionWriteToken != "" && c.RuleSubmissionReviewToken == c.RuleSubmissionWriteToken {
			return fmt.Errorf("RULE_SUBMISSION_REVIEW_TOKEN must be different from RULE_SUBMISSION_WRITE_TOKEN")
		}
	}

	if c.RuleSubmissionPublicationsEnabled {
		if strings.TrimSpace(c.RuleSubmissionPublicationToken) == "" {
			return fmt.Errorf("rule submission publications are enabled but RULE_SUBMISSION_PUBLICATION_TOKEN is not configured")
		}
		if len(c.RuleSubmissionPublicationToken) < minSubmissionPublicationTokenLength {
			return fmt.Errorf("RULE_SUBMISSION_PUBLICATION_TOKEN must be at least %d characters when rule submission publications are enabled", minSubmissionPublicationTokenLength)
		}
		actorLabel := strings.TrimSpace(c.RuleSubmissionPublicationActorLabel)
		if actorLabel == "" {
			return fmt.Errorf("rule submission publications are enabled but RULE_SUBMISSION_PUBLICATION_ACTOR_LABEL is not configured")
		}
		if len([]byte(actorLabel)) > maxSubmissionPublicationActorLabelBytes {
			return fmt.Errorf("RULE_SUBMISSION_PUBLICATION_ACTOR_LABEL must be at most %d UTF-8 bytes when rule submission publications are enabled", maxSubmissionPublicationActorLabelBytes)
		}
		if c.RuleSubmissionWriteToken != "" && c.RuleSubmissionPublicationToken == c.RuleSubmissionWriteToken {
			return fmt.Errorf("RULE_SUBMISSION_PUBLICATION_TOKEN must be different from RULE_SUBMISSION_WRITE_TOKEN")
		}
		if c.RuleSubmissionReviewToken != "" && c.RuleSubmissionPublicationToken == c.RuleSubmissionReviewToken {
			return fmt.Errorf("RULE_SUBMISSION_PUBLICATION_TOKEN must be different from RULE_SUBMISSION_REVIEW_TOKEN")
		}
	}

	return nil
}

func (c Config) LLMAssistanceCredential() (string, error) {
	switch c.LLMAssistanceProvider {
	case llmassist.ProviderOpenAI:
		if strings.TrimSpace(c.OpenAIAPIKey) == "" {
			return "", fmt.Errorf("OPENAI_API_KEY is required when OpenAI LLM assistance is enabled")
		}
		return c.OpenAIAPIKey, nil
	case llmassist.ProviderGemini:
		if strings.TrimSpace(c.GeminiAPIKey) == "" {
			return "", fmt.Errorf("GEMINI_API_KEY is required when Gemini LLM assistance is enabled")
		}
		return c.GeminiAPIKey, nil
	case llmassist.ProviderDeepSeek:
		if strings.TrimSpace(c.DeepSeekAPIKey) == "" {
			return "", fmt.Errorf("DEEPSEEK_API_KEY is required when DeepSeek LLM assistance is enabled")
		}
		return c.DeepSeekAPIKey, nil
	case llmassist.ProviderGrok:
		if strings.TrimSpace(c.XAIAPIKey) == "" {
			return "", fmt.Errorf("XAI_API_KEY is required when Grok LLM assistance is enabled")
		}
		return c.XAIAPIKey, nil
	default:
		return "", fmt.Errorf("LLM_ASSISTANCE_PROVIDER %q has no credential resolver in this build", c.LLMAssistanceProvider)
	}
}

func (c Config) IsProduction() bool {
	return c.AppEnv == "production"
}

func (c Config) PortInt() int {
	port, err := strconv.Atoi(c.AppPort)
	if err != nil {
		return 8080
	}
	return port
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func boolEnv(key string) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return false
	}
	enabled, err := strconv.ParseBool(value)
	if err != nil {
		return false
	}
	return enabled
}

func int64Env(key string, fallback int64) int64 {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return -1
	}
	return parsed
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0
	}
	return parsed
}

func splitEnv(key string, fallback []string) []string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if item := strings.TrimSpace(part); item != "" {
			out = append(out, item)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}