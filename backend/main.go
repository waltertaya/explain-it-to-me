package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

const (
	groqBaseURL      = "https://api.groq.com/openai/v1"
	defaultGroqModel = "openai/gpt-oss-120b"
	requestTimeout   = 180 * time.Second
)

var systemPrompt = map[string]string{
	"grade5": `You are an expert at explaining complex topics to 5th graders (ages 10-11).
Use simple words, short sentences, and relatable examples.
Use analogies children understand. Avoid jargon.
Make explanations fun, engaging, and accurate.`,

	"highschool": `Explain topics to high school students aged 14-18.
Use clear, conversational language, relevant examples, and some academic vocabulary.
Make complex concepts accessible while maintaining accuracy.`,

	"college": `Explain topics to college students with general academic knowledge.
Use appropriate academic vocabulary and provide thorough explanations.
Include nuanced details while remaining clear and organized.`,

	"expert": `Provide expert-level explanations for professionals and specialists.
Use technical terminology appropriately.
Include comprehensive analysis, relevant context, implications, and connections.`,
}

type ExplainRequest struct {
	Text  string `json:"text"`
	Level string `json:"level"`
}

type ConversationMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type FollowUpContext struct {
	OriginalText string `json:"originalText"`
	Explanation  string `json:"explanation"`
	Level        string `json:"level"`
}

type FollowUpRequest struct {
	Question string                `json:"question"`
	Context  FollowUpContext       `json:"context"`
	History  []ConversationMessage `json:"history"`
}

func requestContext(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(parent), requestTimeout)
}

// complete sends a chat completion request to Groq and returns the reply text.
func complete(ctx context.Context, client openai.Client, messages []openai.ChatCompletionMessageParamUnion) (string, error) {
	model := os.Getenv("GROQ_MODEL")
	if model == "" {
		model = defaultGroqModel
	}

	result, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model:    openai.ChatModel(model),
		Messages: messages,
	})
	if err != nil {
		return "", err
	}

	if len(result.Choices) == 0 {
		return "", errors.New("no choices returned from Groq")
	}

	return result.Choices[0].Message.Content, nil
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file loaded: %v", err)
	}

	apiKey := os.Getenv("GROQ_KEY")
	if apiKey == "" {
		log.Fatal("GROQ_KEY is not set")
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSHandshakeTimeout = 60 * time.Second
	transport.ResponseHeaderTimeout = 120 * time.Second

	client := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL(groqBaseURL),
		option.WithHTTPClient(&http.Client{
			Transport: transport,
			Timeout:   requestTimeout,
		}),
	)

	http.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "OK",
			"version": "v3.1.1",
		})
	})

	http.HandleFunc("/api/v1/explain", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		log.Printf("Request: %s %s", r.Method, r.URL.Path)

		r.Body = http.MaxBytesReader(w, r.Body, 100*1024)

		var body ExplainRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		body.Text = strings.TrimSpace(body.Text)
		if body.Text == "" {
			http.Error(w, "Text is required", http.StatusBadRequest)
			return
		}

		prompt, ok := systemPrompt[body.Level]
		if !ok {
			http.Error(
				w,
				"Invalid level. Must be one of: grade5, highschool, college, expert",
				http.StatusBadRequest,
			)
			return
		}

		reqCtx, cancel := requestContext(r.Context())
		defer cancel()

		explanation, err := complete(reqCtx, client, []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(prompt),
			openai.UserMessage("Explain the following text:\n" + body.Text),
		})
		if err != nil {
			log.Printf("Groq API request failed: %v", err)
			http.Error(
				w,
				"Failed to generate explanation",
				http.StatusBadGateway,
			)
			return
		}

		if explanation == "" {
			http.Error(
				w,
				"No explanation returned from Groq",
				http.StatusBadGateway,
			)
			return
		}

		// log.Printf("Generated explanation: %s", explanation)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]string{
			"explanation": explanation,
		}); err != nil {
			log.Printf("Failed to encode response: %v", err)
		}
	})

	http.HandleFunc("/api/v1/follow-up", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		log.Printf("Request: %s %s", r.Method, r.URL.Path)
		r.Body = http.MaxBytesReader(w, r.Body, 200*1024)

		var body FollowUpRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		body.Question = strings.TrimSpace(body.Question)
		body.Context.OriginalText = strings.TrimSpace(body.Context.OriginalText)
		if body.Question == "" || body.Context.OriginalText == "" {
			http.Error(w, "Question and original text are required", http.StatusBadRequest)
			return
		}

		levelDescriptions := map[string]string{
			"grade5":     "a 5th grader using simple language and fun analogies",
			"highschool": "a high school student using clear, relatable language",
			"college":    "a college student using academic, structured language",
			"expert":     "an expert audience using technical, precise language",
		}
		levelDescription, ok := levelDescriptions[body.Context.Level]
		if !ok {
			http.Error(w, "Invalid level", http.StatusBadRequest)
			return
		}

		messages := []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(
				"You are a helpful AI assistant continuing a conversation about explaining text to " +
					levelDescription + ".\n\n" +
					"Original text being discussed: \"" + body.Context.OriginalText + "\"\n\n" +
					"Please provide helpful, clear responses that maintain the same explanation level. " +
					"Keep responses focused and concise.",
			),
		}
		for _, message := range body.History {
			if message.Role == "user" {
				messages = append(messages, openai.UserMessage(message.Content))
			} else {
				messages = append(messages, openai.AssistantMessage(message.Content))
			}
		}
		messages = append(messages, openai.UserMessage(body.Question))

		reqCtx, cancel := requestContext(r.Context())
		defer cancel()

		response, err := complete(reqCtx, client, messages)
		if err != nil {
			log.Printf("Groq follow-up request failed: %v", err)
			http.Error(w, "Failed to generate follow-up response", http.StatusBadGateway)
			return
		}

		if response == "" {
			http.Error(w, "No response returned from Groq", http.StatusBadGateway)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]string{
			"response": response,
		}); err != nil {
			log.Printf("Failed to encode follow-up response: %v", err)
		}
	})

	log.Println("Server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
