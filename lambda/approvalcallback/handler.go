package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"slices"
	"strings"

	ac "github.com/Bouzomgi/nycares-project-welcomer/internal/app/approvalcallback"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/config"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/notify"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/platform/discord"
	"github.com/aws/aws-lambda-go/events"
)

// Interaction and response types from Discord's interactions API.
const (
	interactionPing      = 1
	interactionComponent = 3
	interactionModal     = 5

	responsePong    = 1
	responseMessage = 4
	responseUpdate  = 7
	responseModal   = 9

	flagEphemeral = 64
)

type user struct {
	ID string `json:"id"`
}

type interaction struct {
	Type   int `json:"type"`
	Member *struct {
		User user `json:"user"`
	} `json:"member"`
	User *user `json:"user"`
	Data struct {
		CustomID   string              `json:"custom_id"`
		Components []discord.Component `json:"components"`
	} `json:"data"`
	Message struct {
		Content string `json:"content"`
	} `json:"message"`
}

func (i interaction) userID() string {
	switch {
	case i.Member != nil:
		return i.Member.User.ID
	case i.User != nil:
		return i.User.ID
	}
	return ""
}

type response struct {
	Type int `json:"type"`
	Data any `json:"data,omitempty"`
}

type TokenReader interface {
	GetTaskToken(ctx context.Context, approvalID string) (string, error)
}

type ApprovalCallbackHandler struct {
	usecase *ac.ApprovalCallbackUseCase
	cfg     *ac.Config
	tokens  TokenReader
	poster  discord.Poster
}

func NewApprovalCallbackHandler(u *ac.ApprovalCallbackUseCase, cfg *ac.Config, tokens TokenReader, poster discord.Poster) *ApprovalCallbackHandler {
	return &ApprovalCallbackHandler{usecase: u, cfg: cfg, tokens: tokens, poster: poster}
}

// Handle is the Discord application's interactions endpoint. Discord expects an
// answer within three seconds.
func (h *ApprovalCallbackHandler) Handle(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	ctx, cancel := config.HandlerDeadline(ctx, config.DefaultHandlerTimeout)
	defer cancel()

	body := request.Body
	if request.IsBase64Encoded {
		decoded, err := base64.StdEncoding.DecodeString(body)
		if err != nil {
			return status(400), nil
		}
		body = string(decoded)
	}

	header := func(name string) string {
		for k, v := range request.Headers {
			if strings.EqualFold(k, name) {
				return v
			}
		}
		return ""
	}
	if !discord.VerifySignature(h.cfg.Discord.PublicKey, header("X-Signature-Ed25519"), header("X-Signature-Timestamp"), body) {
		slog.Warn("approvalcallback rejected: bad signature")
		return status(401), nil
	}

	var in interaction
	if err := json.Unmarshal([]byte(body), &in); err != nil {
		return status(400), nil
	}

	if in.Type == interactionPing {
		return reply(response{Type: responsePong})
	}

	allowed := strings.Split(strings.ReplaceAll(h.cfg.Discord.AllowedUserIDs, " ", ""), ",")
	if id := in.userID(); id == "" || !slices.Contains(allowed, id) {
		slog.Warn("approvalcallback rejected: user not allowed", "userId", id)
		return private("You are not allowed to approve messages.")
	}

	action, approvalID, _ := strings.Cut(in.Data.CustomID, ":")
	slog.Info("approvalcallback invoked", "action", action)

	// Refine and manual need text first: open a modal with the same custom_id.
	if in.Type == interactionComponent && (action == notify.Refine || action == notify.Manual) {
		return reply(response{Type: responseModal, Data: modal(action, in.Data.CustomID)})
	}
	if in.Type != interactionComponent && in.Type != interactionModal {
		return status(400), nil
	}

	var refinementContext, manualMessage string
	if in.Type == interactionModal {
		text := textInput(in.Data.Components)
		if strings.TrimSpace(text) == "" {
			return private("Nothing was entered.")
		}
		if action == notify.Refine {
			refinementContext = text
		} else {
			manualMessage = text
		}
	}

	token, err := h.tokens.GetTaskToken(ctx, approvalID)
	if err != nil {
		return h.fail(ctx, err)
	}
	if token == "" {
		return private("This approval was not found.")
	}
	if err := h.usecase.Execute(ctx, token, action, refinementContext, manualMessage); err != nil {
		return h.fail(ctx, err)
	}

	outcome := map[string]string{
		notify.Approve:    "✅ Approved. The message will be sent shortly.",
		notify.Reject:     "🚫 Rejected. The message will not be sent.",
		notify.Regenerate: "🔁 Regenerating. A new request will follow.",
		notify.Refine:     "🔁 Regenerating with your context. A new request will follow.",
		notify.Manual:     "✍️ Your message will be sent shortly.",
	}[action]

	// Replace the buttons with what happened, so they can't be clicked again.
	return reply(response{Type: responseUpdate, Data: map[string]any{
		"content":    in.Message.Content + "\n\n" + outcome,
		"components": []discord.Component{},
	}})
}

// fail reports an error to the person who clicked and to the channel. An
// expired or already-used task token ends up here too.
func (h *ApprovalCallbackHandler) fail(ctx context.Context, err error) (events.APIGatewayProxyResponse, error) {
	slog.Error("approvalcallback failed", "error", err)
	if h.poster != nil {
		if postErr := h.poster.PostMessage(ctx, notify.WorkflowFailed("ApprovalCallback", err.Error())); postErr != nil {
			slog.Error("approvalcallback failed to report error", "error", postErr)
		}
	}
	return private("That did not work. The approval may have expired or already been used.")
}

func modal(action, customID string) map[string]any {
	title, label, limit := "Refine the message", "What should it mention?", 500
	if action == notify.Manual {
		title, label, limit = "Write your own message", "Thank-you message", 2000
	}
	return map[string]any{
		"custom_id": customID,
		"title":     title,
		"components": []discord.Component{{
			Type:      discord.TypeLabel,
			Label:     label,
			Component: &discord.Component{Type: discord.TypeTextInput, CustomID: "text", Style: discord.TextParagraph, MaxLength: limit},
		}},
	}
}

// textInput returns the value of the first text input in a modal submission.
func textInput(components []discord.Component) string {
	for _, c := range components {
		if c.Type == discord.TypeTextInput {
			return c.Value
		}
		children := c.Components
		if c.Component != nil {
			children = append(children, *c.Component)
		}
		if v := textInput(children); v != "" {
			return v
		}
	}
	return ""
}

func status(code int) events.APIGatewayProxyResponse {
	return events.APIGatewayProxyResponse{StatusCode: code}
}

func private(content string) (events.APIGatewayProxyResponse, error) {
	return reply(response{Type: responseMessage, Data: map[string]any{"content": content, "flags": flagEphemeral}})
}

func reply(r response) (events.APIGatewayProxyResponse, error) {
	body, err := json.Marshal(r)
	if err != nil {
		return status(500), err
	}
	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(body),
	}, nil
}
