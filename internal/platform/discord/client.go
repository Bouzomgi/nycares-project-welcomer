// Package discord posts messages through a Discord bot and verifies the
// interactions Discord sends back when someone uses a button or modal.
package discord

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const DefaultBaseURL = "https://discord.com/api/v10"

// Config is shared by every Lambda that posts to Discord.
type Config struct {
	BotToken   string `mapstructure:"botToken"`
	ChannelID  string `mapstructure:"channelId"`
	ApiBaseURL string `mapstructure:"apiBaseUrl,omitempty"`
}

type Message struct {
	Content         string          `json:"content,omitempty"`
	Embeds          []Embed         `json:"embeds,omitempty"`
	Components      []Component     `json:"components,omitempty"`
	AllowedMentions AllowedMentions `json:"allowed_mentions"`
}

// AllowedMentions with an empty Parse list stops message text from pinging anyone.
type AllowedMentions struct {
	Parse []string `json:"parse"`
}

type Embed struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

type Component struct {
	Type       int         `json:"type"`
	Components []Component `json:"components,omitempty"`
	Component  *Component  `json:"component,omitempty"`
	CustomID   string      `json:"custom_id,omitempty"`
	Label      string      `json:"label,omitempty"`
	Style      int         `json:"style,omitempty"`
	MaxLength  int         `json:"max_length,omitempty"`
	Value      string      `json:"value,omitempty"`
}

const (
	TypeActionRow = 1
	TypeButton    = 2
	TypeTextInput = 4
	TypeLabel     = 18

	ButtonSecondary = 2
	ButtonSuccess   = 3
	ButtonDanger    = 4

	TextParagraph = 2
)

// Truncate shortens s to at most max characters, to stay within Discord's limits.
func Truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "…"
}

// Poster posts a message to the configured channel.
type Poster interface {
	PostMessage(ctx context.Context, msg Message) error
}

type Client struct {
	cfg  Config
	http *http.Client
}

func NewClient(cfg Config) *Client {
	if cfg.ApiBaseURL == "" {
		cfg.ApiBaseURL = DefaultBaseURL
	}
	return &Client{cfg: cfg, http: &http.Client{Timeout: 8 * time.Second}}
}

func (c *Client) PostMessage(ctx context.Context, msg Message) error {
	if msg.AllowedMentions.Parse == nil {
		msg.AllowedMentions.Parse = []string{}
	}
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal Discord message: %w", err)
	}

	url := strings.TrimRight(c.cfg.ApiBaseURL, "/") + "/channels/" + c.cfg.ChannelID + "/messages"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to build Discord request: %w", err)
	}
	req.Header.Set("Authorization", "Bot "+c.cfg.BotToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "DiscordBot (https://discord.com, 1)")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("Discord request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 500))
		return fmt.Errorf("Discord answered %d: %s", resp.StatusCode, detail)
	}
	return nil
}

// VerifySignature reports whether an interaction request was signed by Discord.
func VerifySignature(publicKeyHex, signatureHex, timestamp, body string) bool {
	key, err := hex.DecodeString(publicKeyHex)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return false
	}
	sig, err := hex.DecodeString(signatureHex)
	if err != nil || len(sig) != ed25519.SignatureSize || timestamp == "" {
		return false
	}
	return ed25519.Verify(key, []byte(timestamp+body), sig)
}
