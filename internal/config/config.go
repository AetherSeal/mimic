package config

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
)

type Config struct {
	LLMProvider      string   `json:"llm_provider"`
	BaseURL          string   `json:"base_url"`
	Model            string   `json:"model"`
	APIKey           string   `json:"api_key"`
	DBPath           string   `json:"db_path"`
	Categories       []string `json:"categories"`
	ImportanceRubric string   `json:"importance_rubric"`
	MinTags          int      `json:"min_tags"`
	MaxTags          int      `json:"max_tags"`
	DedupeWindowMins int      `json:"dedupe_window_mins"`

	// Automation features
	AutoSummarizeEnabled        bool `json:"auto_summarize_enabled"`
	AutoSummarizeIntervalMins   int  `json:"auto_summarize_interval_mins"`
	AutoInactivityThresholdMins int  `json:"auto_inactivity_threshold_mins"`
	PassiveCaptureEnabled       bool `json:"passive_capture_enabled"`
	ContextReminderThreshold    int  `json:"context_reminder_threshold"`
	AutoSaveOnChangesEnabled    bool `json:"auto_save_on_changes_enabled"`
	SignificantChangesThreshold int  `json:"significant_changes_threshold"`
}

func LoadConfig() *Config {
	cfg := &Config{
		LLMProvider:      "openai",
		BaseURL:          "https://api.groq.com/openai/v1",
		Model:            "llama-3.2-3b-instruct",
		APIKey:           getEnvOrFallback("MIMIC_API_KEY", "COFFER_API_KEY", "GEMINI_API_KEY"),
		DBPath:           os.Getenv("MIMIC_DB_PATH"),
		Categories:       []string{"Architecture", "Bugfix", "Feature", "Refactor", "Configuration", "Snippet", "Session Summary"},
		ImportanceRubric: "1-3: Minor/trivial, 4-7: Standard work, 8-10: Critical/Core decisions",
		MinTags:          3,
		MaxTags:          5,
		DedupeWindowMins: 15,

		// Automation defaults
		AutoSummarizeEnabled:        true,
		AutoSummarizeIntervalMins:   30,
		AutoInactivityThresholdMins: 15,
		PassiveCaptureEnabled:       true,
		ContextReminderThreshold:    10,
		AutoSaveOnChangesEnabled:    true,
		SignificantChangesThreshold: 3,
	}

	// 1. Check .mimic local config (New Standard)
	mimicPath := "./.mimic/mimic_config.json"
	if fileExists(mimicPath) {
		slog.Info("Loading .mimic configuration", "path", mimicPath)
		mergeConfigFromFile(mimicPath, cfg)
		if cfg.DBPath == "" {
			cfg.DBPath = "./.mimic/mimic.sqlite"
		}
		return cfg
	}

	// 2. Check local root config (Legacy Support)
	localPath := "./mimic_config.json"
	if fileExists(localPath) {
		slog.Info("Loading local configuration", "path", localPath)
		mergeConfigFromFile(localPath, cfg)
		if cfg.DBPath == "" {
			cfg.DBPath = "./mimic.sqlite"
		}
		return cfg
	}

	// 3. Check global config
	homeDir, err := os.UserHomeDir()
	if err == nil {
		globalPath := filepath.Join(homeDir, ".mimic", "mimic_config.json")
		if fileExists(globalPath) {
			slog.Info("Loading global configuration", "path", globalPath)
			mergeConfigFromFile(globalPath, cfg)
			if cfg.DBPath == "" {
				cfg.DBPath = filepath.Join(homeDir, ".mimic", "mimic.sqlite")
			}
			return cfg
		}
	}

	// 4. Fallback database path if not set by ENV
	if cfg.DBPath == "" {
		cfg.DBPath = "./.mimic/mimic.sqlite"
	}

	if cfg.APIKey == "" {
		slog.Warn("No MIMIC_API_KEY (or COFFER_API_KEY or GEMINI_API_KEY) found in config or environment. Saving context will fail.")
	}

	return cfg
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

func getEnvOrFallback(primary string, fallbacks ...string) string {
	if val := os.Getenv(primary); val != "" {
		return val
	}
	for _, fb := range fallbacks {
		if val := os.Getenv(fb); val != "" {
			return val
		}
	}
	return ""
}

func mergeConfigFromFile(path string, cfg *Config) {
	data, err := os.ReadFile(path)
	if err != nil {
		slog.Error("Failed to read config file", "path", path, "error", err)
		return
	}

	// Temporary struct to capture only present values
	var temp struct {
		LLMProvider                 *string   `json:"llm_provider"`
		BaseURL                     *string   `json:"base_url"`
		Model                       *string   `json:"model"`
		APIKey                      *string   `json:"api_key"`
		DBPath                      *string   `json:"db_path"`
		Categories                  *[]string `json:"categories"`
		ImportanceRubric            *string   `json:"importance_rubric"`
		MinTags                     *int      `json:"min_tags"`
		MaxTags                     *int      `json:"max_tags"`
		DedupeWindowMins            *int      `json:"dedupe_window_mins"`
		AutoSummarizeEnabled        *bool     `json:"auto_summarize_enabled"`
		AutoSummarizeIntervalMins   *int      `json:"auto_summarize_interval_mins"`
		AutoInactivityThresholdMins *int      `json:"auto_inactivity_threshold_mins"`
		PassiveCaptureEnabled       *bool     `json:"passive_capture_enabled"`
		ContextReminderThreshold    *int      `json:"context_reminder_threshold"`
		AutoSaveOnChangesEnabled    *bool     `json:"auto_save_on_changes_enabled"`
		SignificantChangesThreshold *int      `json:"significant_changes_threshold"`
	}

	if err := json.Unmarshal(data, &temp); err != nil {
		slog.Error("Failed to parse config file", "path", path, "error", err)
		return
	}

	if temp.LLMProvider != nil {
		cfg.LLMProvider = *temp.LLMProvider
	}
	if temp.BaseURL != nil {
		cfg.BaseURL = *temp.BaseURL
	}
	if temp.Model != nil {
		cfg.Model = *temp.Model
	}
	if temp.APIKey != nil {
		cfg.APIKey = *temp.APIKey
	}
	if temp.DBPath != nil {
		cfg.DBPath = *temp.DBPath
	}
	if temp.Categories != nil {
		cfg.Categories = *temp.Categories
	}
	if temp.ImportanceRubric != nil {
		cfg.ImportanceRubric = *temp.ImportanceRubric
	}
	if temp.MinTags != nil {
		cfg.MinTags = *temp.MinTags
	}
	if temp.MaxTags != nil {
		cfg.MaxTags = *temp.MaxTags
	}
	if temp.DedupeWindowMins != nil {
		cfg.DedupeWindowMins = *temp.DedupeWindowMins
	}
	if temp.AutoSummarizeEnabled != nil {
		cfg.AutoSummarizeEnabled = *temp.AutoSummarizeEnabled
	}
	if temp.AutoSummarizeIntervalMins != nil {
		cfg.AutoSummarizeIntervalMins = *temp.AutoSummarizeIntervalMins
	}
	if temp.AutoInactivityThresholdMins != nil {
		cfg.AutoInactivityThresholdMins = *temp.AutoInactivityThresholdMins
	}
	if temp.PassiveCaptureEnabled != nil {
		cfg.PassiveCaptureEnabled = *temp.PassiveCaptureEnabled
	}
	if temp.ContextReminderThreshold != nil {
		cfg.ContextReminderThreshold = *temp.ContextReminderThreshold
	}
	if temp.AutoSaveOnChangesEnabled != nil {
		cfg.AutoSaveOnChangesEnabled = *temp.AutoSaveOnChangesEnabled
	}
	if temp.SignificantChangesThreshold != nil {
		cfg.SignificantChangesThreshold = *temp.SignificantChangesThreshold
	}
}
