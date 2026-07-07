package rpc

import (
	"context"

	"chatgptsrv/pkg/chatgpt"

	"github.com/vmkteam/embedlog"
	"github.com/vmkteam/zenrpc/v2"
)

type ChatGPTService struct {
	zenrpc.Service
	embedlog.Logger

	cgm *chatgpt.Manager
}

func NewChatGPTService(logger embedlog.Logger, cgm *chatgpt.Manager) ChatGPTService {
	return ChatGPTService{
		Logger: logger,
		cgm:    cgm,
	}
}

func (cgs ChatGPTService) Send(ctx context.Context, request string) (string, error) {
	return cgs.cgm.AnswerReview(ctx, request)
}
