package chatgpt

import (
	"context"
	"github.com/openai/openai-go/v3"
	opt "github.com/openai/openai-go/v3/option"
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
	})
	if err != nil {
		return "", err
	}
	return chatCompletion.Choices[0].Message.Content, nil
}
