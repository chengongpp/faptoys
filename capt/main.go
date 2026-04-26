package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Endpoint string
	APIKey   string
	Model    string
	Prompt   string
}

type OpenAIRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type Message struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"`
}

type TextContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type ImageContent struct {
	Type     string   `json:"type"`
	ImageURL ImageURL `json:"image_url"`
}

type ImageURL struct {
	URL string `json:"url"`
}

type OpenAIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type Result struct {
	OK      bool   `json:"ok"`
	Captcha string `json:"captcha,omitempty"`
	Error   string `json:"error,omitempty"`
}

func main() {
	var imagePath string
	flag.StringVar(&imagePath, "f", "", "path to captcha image")
	flag.Parse()

	if imagePath == "" {
		printResult(Result{OK: false, Error: "missing -f flag"})
		os.Exit(1)
	}

	cfg, err := loadConfig()
	if err != nil {
		printResult(Result{OK: false, Error: "load config: " + err.Error()})
		os.Exit(1)
	}

	imageData, err := os.ReadFile(imagePath)
	if err != nil {
		printResult(Result{OK: false, Error: "read image: " + err.Error()})
		os.Exit(1)
	}

	mimeType := detectMimeType(imagePath)
	base64Image := base64.StdEncoding.EncodeToString(imageData)
	dataURL := fmt.Sprintf("data:%s;base64,%s", mimeType, base64Image)

	captcha, err := callVLM(cfg, dataURL)
	if err != nil {
		printResult(Result{OK: false, Error: err.Error()})
		os.Exit(1)
	}

	printResult(Result{OK: true, Captcha: captcha})
}

func loadConfig() (*Config, error) {
	paths := []string{"capt.toml"}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".config", "faptoys", "capt.toml"))
	}
	paths = append(paths, "/etc/faptoys/capt.toml")

	var data []byte
	var path string
	for _, p := range paths {
		var err error
		data, err = os.ReadFile(p)
		if err == nil {
			path = p
			break
		}
	}
	if data == nil {
		return nil, fmt.Errorf("capt.toml not found in any of: %v", paths)
	}
	_ = path

	cfg := &Config{
		Endpoint: "http://localhost:8080",
		Model:    "default",
		Prompt:   "请识别图片中的验证码，只返回验证码文本，不要任何解释。",
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		val = strings.Trim(val, `"`)
		switch key {
		case "endpoint":
			cfg.Endpoint = val
		case "api_key":
			cfg.APIKey = val
		case "model":
			cfg.Model = val
		case "prompt":
			cfg.Prompt = val
		}
	}
	return cfg, nil
}

func detectMimeType(path string) string {
	ext := filepath.Ext(path)
	switch ext {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	default:
		return "image/png"
	}
}

func callVLM(cfg *Config, dataURL string) (string, error) {
	content := []interface{}{
		TextContent{Type: "text", Text: cfg.Prompt},
		ImageContent{Type: "image_url", ImageURL: ImageURL{URL: dataURL}},
	}

	reqBody := OpenAIRequest{
		Model: cfg.Model,
		Messages: []Message{
			{Role: "user", Content: content},
		},
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", cfg.Endpoint+"/v1/chat/completions", bytes.NewReader(jsonBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	var result OpenAIResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if result.Error != nil {
		return "", fmt.Errorf("API error: %s", result.Error.Message)
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	return strings.TrimSpace(result.Choices[0].Message.Content), nil
}

func printResult(r Result) {
	b, _ := json.Marshal(r)
	fmt.Println(string(b))
}
