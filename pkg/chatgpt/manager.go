package chatgpt

import (
	"context"

	"github.com/openai/openai-go/v3"
	opt "github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/shared"
)

type Manager struct {
	client openai.Client
	model  string
}

func NewManager(token string, model string) *Manager {
	return &Manager{
		client: openai.NewClient(
			opt.WithAPIKey(token),
		),
		model: model}
}

func (s *Manager) AnswerReview(ctx context.Context, request string) (string, error) {
	chatCompletion, err := s.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(request),
		},
		Model: s.model,
		// The review prompt asks for a strict JSON object ({answer, to_operator}).
		ResponseFormat: openai.ChatCompletionNewParamsResponseFormatUnion{
			OfJSONObject: &shared.ResponseFormatJSONObjectParam{},
		},
	})
	if err != nil {
		return "", err
	}
	return chatCompletion.Choices[0].Message.Content, nil
}
