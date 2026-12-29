package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/axonops/cqlai/internal/logger"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/packages/param"
	"github.com/openai/openai-go/shared"
	"github.com/openai/openai-go/shared/constant"
)

// retryWithBackoffOpenAI retries a function with exponential backoff on rate limit or server errors
func retryWithBackoffOpenAI[T any](ctx context.Context, maxRetries int, fn func(context.Context) (T, error)) (T, error) {
	var result T
	var lastErr error

	for attempt := 0; attempt < maxRetries; attempt++ {
		result, err := fn(ctx)
		if err == nil {
			return result, nil
		}

		lastErr = err

		if !retryable(err) {
			return result, err
		}

		if attempt < maxRetries-1 {
			// Calculate backoff with jitter
			// Cap exponent at 10 to prevent overflow
			exp := attempt
			if exp > 10 {
				exp = 10
			}
			backoff := time.Duration(1<<uint(exp)) * time.Second // #nosec G115 - exp is capped at 10
			// Add 10% jitter to avoid thundering herd
			jitter := time.Duration(float64(backoff) * 0.1)
			sleepTime := backoff + jitter

			logger.DebugfToFile("OpenAI", "Retrying after %v (attempt %d/%d): %v", sleepTime, attempt+1, maxRetries, err)

			select {
			case <-time.After(sleepTime):
				// Continue to next retry
			case <-ctx.Done():
				return result, ctx.Err()
			}
		}
	}

	return result, fmt.Errorf("failed after %d retries: %w", maxRetries, lastErr)
}

// getOpenAITools returns all tool definitions for OpenAI's function calling API
func getOpenAITools() []openai.ChatCompletionToolParam {
	// Get common tool definitions
	commonTools := GetCommonToolDefinitions()

	// Convert to OpenAI format
	tools := make([]openai.ChatCompletionToolParam, len(commonTools))
	for i, tool := range commonTools {
		tools[i] = openai.ChatCompletionToolParam{
			Type: constant.Function("function"),
			Function: shared.FunctionDefinitionParam{
				Name:        tool.Name,
				Description: param.NewOpt(tool.Description),
				Parameters:  toolSchema(tool),
			},
		}
	}
	return tools
}

// toolSchema is the JSON schema of a tool's arguments.
func toolSchema(tool ToolDefinition) map[string]any {
	return map[string]any{
		"type":       "object",
		"properties": tool.Parameters,
		"required":   tool.Required,
	}
}

// openAIReply is a model's reply, whichever of OpenAI's two APIs it came by.
type openAIReply struct {
	text  string
	calls []openAIToolCall
}

type openAIToolCall struct {
	name      string
	arguments string // JSON, as the model wrote it
}

// askChatCompletions sends the conversation to a /chat/completions endpoint.
func (conv *AIConversation) askChatCompletions(ctx context.Context, history []ConversationMessage) (*openAIReply, error) {
	messages := make([]openai.ChatCompletionMessageParamUnion, 0, len(history))
	for _, msg := range history {
		switch msg.Role {
		case "system":
			messages = append(messages, openai.SystemMessage(msg.Content))
		case "user":
			messages = append(messages, openai.UserMessage(msg.Content))
		case "assistant":
			messages = append(messages, openai.AssistantMessage(msg.Content))
		}
	}

	params := openai.ChatCompletionNewParams{
		Messages: messages,
		Model:    openai.ChatModel(conv.Model),
		Tools:    getOpenAITools(),
	}
	if Provider(conv.Provider) == ProviderOpenRouter && strings.HasPrefix(conv.Model, "openai/") {
		// OpenAI's current models refuse a temperature and max_tokens.
		params.MaxCompletionTokens = param.NewOpt(int64(openRouterOpenAIMaxTokens))
	} else {
		params.MaxTokens = param.NewOpt(int64(1024))
		params.Temperature = param.NewOpt(0.2) // Low temperature for more deterministic output
	}

	completion, err := retryWithBackoffOpenAI(ctx, 3, func(ctx context.Context) (*openai.ChatCompletion, error) {
		return conv.openaiClient.Chat.Completions.New(ctx, params)
	})
	if err != nil {
		return nil, err
	}
	if len(completion.Choices) == 0 {
		return nil, fmt.Errorf("no response from %s", conv.Provider)
	}

	message := completion.Choices[0].Message
	reply := &openAIReply{text: message.Content}
	for _, call := range message.ToolCalls {
		reply.calls = append(reply.calls, openAIToolCall{name: call.Function.Name, arguments: call.Function.Arguments})
	}
	return reply, nil
}

// continueOpenAI continues a conversation with anything that speaks the
// OpenAI API: OpenAI itself, OpenRouter, Gemini and Ollama. OpenAI's own
// models are asked through its Responses API and everything else through chat
// completions; what is made of the reply is the same.
//
// OpenRouter had its own copy of this file, identical to the character apart
// from the names in it. Two copies of a conversation are two places to fix a
// bug in one, and the second copy is the one nobody remembers.
func (conv *AIConversation) continueOpenAI(ctx context.Context, userInput string) (*AIResult, *InteractionRequest, error) {
	// What is sent is the history, except where the model is told something
	// other than what is recorded.
	var history []ConversationMessage

	if len(conv.Messages) == 0 {
		// On the first call, the system prompt and the original request
		conv.Messages = append(conv.Messages,
			ConversationMessage{Role: "system", Content: SystemPrompt},
			ConversationMessage{Role: "user", Content: UserPrompt(conv.OriginalRequest, conv.SchemaContext)})
		history = append(history, conv.Messages...)
	} else {
		for _, msg := range conv.Messages {
			if msg.ToolResult {
				msg.Role = "user"
			}
			history = append(history, msg)
		}

		if userInput != "" {
			// Make it clear to the model that this is a follow-up, and keep
			// what the user typed for the history.
			history = append(history, ConversationMessage{
				Role:    "user",
				Content: "Follow-up question (answer only this, don't repeat previous response): " + userInput,
			})
			conv.Messages = append(conv.Messages, ConversationMessage{Role: "user", Content: userInput})
		}
	}

	// Use the existing client from the conversation
	if conv.openaiClient == nil {
		return nil, nil, fmt.Errorf("%s client not initialized", conv.Provider)
	}

	logger.DebugfToFile("AIConversation", "[%s] Calling %s with %d messages", conv.ID, conv.Provider, len(history))

	ask := conv.askChatCompletions
	if takesResponses(conv.BaseURL) {
		ask = conv.askResponses
	}
	reply, err := ask(ctx, history)
	if err != nil {
		return nil, nil, fmt.Errorf("%s API error: %w", conv.Provider, providerFailure(ctx, conv.Provider, conv.Model, conv.APIKey, err))
	}

	// Check if the model wants to call functions
	if len(reply.calls) > 0 {
		logger.DebugfToFile("AIConversation", "[%s] Model requested %d tool calls", conv.ID, len(reply.calls))

		// Process tool calls similarly to ProcessRequestWithTools
		for _, toolCall := range reply.calls {
			logger.DebugfToFile("AIConversation", "[%s] Processing tool call: %s", conv.ID, toolCall.name)

			// Parse the arguments
			var args map[string]any
			if err := json.Unmarshal([]byte(toolCall.arguments), &args); err != nil {
				logger.DebugfToFile("AIConversation", "[%s] Failed to parse tool arguments: %v", conv.ID, err)
				continue
			}

			// Execute the tool
			result := conv.executeToolCall(toolCall.name, args)

			// Check if this is a submit_query_plan tool and it succeeded
			if toolCall.name == ToolSubmitQueryPlan.String() && result.Success && result.QueryPlan != nil {
				logger.DebugfToFile("AIConversation", "[%s] Query plan submitted via tool", conv.ID)
				return result.QueryPlan, nil, nil
			}

			// Check if this is an info tool
			if toolCall.name == ToolInfo.String() && result.Success && result.InfoResponse != nil {
				logger.DebugfToFile("AIConversation", "[%s] Info response submitted via tool", conv.ID)
				// Return a QueryPlan that represents an informational response
				return &AIResult{
					Operation:   "INFO",
					Confidence:  result.InfoResponse.Confidence,
					ReadOnly:    true,
					InfoContent: result.InfoResponse.Content,
					InfoTitle:   result.InfoResponse.Title,
				}, nil, nil
			}

			// Check if user interaction is needed
			if result.NeedsUserSelection {
				return nil, &InteractionRequest{
					Type:             "selection",
					SelectionType:    result.SelectionType,
					SelectionOptions: result.SelectionOptions,
					ConversationID:   conv.ID,
				}, nil
			}

			if result.NeedsMoreInfo {
				return nil, &InteractionRequest{
					Type:           "info",
					InfoMessage:    result.InfoMessage,
					ConversationID: conv.ID,
				}, nil
			}

			if result.NotRelevant {
				return nil, &InteractionRequest{
					Type:           "not_relevant",
					InfoMessage:    result.InfoMessage,
					ConversationID: conv.ID,
				}, nil
			}

			// If we have a result, we need to continue the conversation with the tool result
			responseContent := result.Data
			if result.Error != nil {
				responseContent = fmt.Sprintf("Error: %v", result.Error)
			}

			// Add the tool result and continue
			conv.Messages = append(conv.Messages, ConversationMessage{
				Role:       "assistant",
				Content:    fmt.Sprintf("Tool %s result: %s", toolCall.name, responseContent),
				ToolResult: true,
			})

			// Continue the conversation
			return conv.Continue(ctx, "")
		}
	}

	// Handle text response
	responseText := reply.text
	logger.DebugfToFile("AIConversation", "[%s] Response: %s", conv.ID, responseText)

	// Add assistant response to conversation history
	conv.Messages = append(conv.Messages, ConversationMessage{Role: "assistant", Content: responseText})

	// Check if the response contains a command
	if cmd, arg, found := ParseCommand(responseText); found {
		logger.DebugfToFile("AIConversation", "[%s] Executing command: %s with arg: %s", conv.ID, cmd, arg)

		result := conv.runCommand(cmd, arg)

		// Check if user interaction is needed
		if result.NeedsUserSelection {
			logger.DebugfToFile("AIConversation", "[%s] User selection needed for %s", conv.ID, result.SelectionType)
			return nil, &InteractionRequest{
				Type:             "selection",
				SelectionType:    result.SelectionType,
				SelectionOptions: result.SelectionOptions,
				ConversationID:   conv.ID,
			}, nil
		}

		if result.NeedsMoreInfo {
			logger.DebugfToFile("AIConversation", "[%s] More info needed: %s", conv.ID, result.InfoMessage)
			return nil, &InteractionRequest{
				Type:           "info",
				InfoMessage:    result.InfoMessage,
				ConversationID: conv.ID,
			}, nil
		}

		// Handle command result
		var resultMessage string
		if result.Error != nil {
			resultMessage = fmt.Sprintf("Error: %v\nNow generate the QueryPlan JSON for the original request.", result.Error)
		} else {
			resultMessage = result.Data + "\nNow generate the QueryPlan JSON for the original request."
		}

		// Add result to conversation and continue
		conv.Messages = append(conv.Messages, ConversationMessage{Role: "user", Content: resultMessage})

		// Recursively continue
		return conv.Continue(ctx, "")
	}

	// Try to parse as QueryPlan JSON
	jsonStr := extractJSON(responseText)
	if jsonStr == "" {
		jsonStr = responseText
	}

	var plan AIResult
	if err := json.Unmarshal([]byte(jsonStr), &plan); err != nil {
		logger.DebugfToFile("AIConversation", "[%s] Failed to parse JSON: %v", conv.ID, err)

		// Ask for clarification
		clarification := "Please respond with ONLY the QueryPlan JSON object, no other text."
		conv.Messages = append(conv.Messages, ConversationMessage{Role: "user", Content: clarification, SystemGenerated: true})

		// Try again
		return conv.Continue(ctx, "")
	}

	logger.DebugfToFile("AIConversation", "[%s] Successfully parsed QueryPlan", conv.ID)
	return &plan, nil, nil
}
