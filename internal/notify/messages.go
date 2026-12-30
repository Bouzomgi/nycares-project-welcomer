// Package notify builds the Discord messages the workflow sends.
package notify

import (
	"fmt"

	"github.com/Bouzomgi/nycares-project-welcomer/internal/platform/discord"
)

// Discord's limit on an embed description.
const maxDescription = 4096

// Approval actions, used as the first part of a button's custom_id.
const (
	Approve    = "approve"
	Reject     = "reject"
	Regenerate = "regenerate"
	Refine     = "refine"
	Manual     = "manual"
)

func destination(mockMode bool) string {
	if mockMode {
		return "mock server"
	}
	return "real NYCares platform"
}

func WorkflowFailed(failedStep, errorMessage string) discord.Message {
	return discord.Message{
		Content: "❌ **Workflow step failed:** " + discord.Truncate(failedStep, 200),
		Embeds:  []discord.Embed{{Description: discord.Truncate(errorMessage, maxDescription)}},
	}
}

// Completion reports a sent message. A non-empty pinError means it was posted
// but not pinned.
func Completion(messageType, projectName, projectDate string, mockMode bool, pinError string) discord.Message {
	content := fmt.Sprintf("✅ Sent the **%s** message to **%s** on %s (%s).", messageType, projectName, projectDate, destination(mockMode))
	if pinError != "" {
		content += "\n⚠️ It could not be pinned. Pin it by hand; do not resend."
	}
	return discord.Message{Content: content}
}

// ApprovalRequest shows the message to be sent, with a button for each action.
// Buttons carry approvalID, which stands in for the Step Functions task token.
func ApprovalRequest(projectName, projectDate, messageType, messageContent, approvalID string, mockMode bool) discord.Message {
	button := func(action, label string, style int) discord.Component {
		return discord.Component{Type: discord.TypeButton, Style: style, Label: label, CustomID: action + ":" + approvalID}
	}

	buttons := []discord.Component{
		button(Approve, "Approve", discord.ButtonSuccess),
		button(Reject, "Reject", discord.ButtonDanger),
	}
	if messageType == "thankYou" {
		buttons = append(buttons,
			button(Regenerate, "Regenerate", discord.ButtonSecondary),
			button(Refine, "Refine", discord.ButtonSecondary),
			button(Manual, "Write my own", discord.ButtonSecondary),
		)
	}

	return discord.Message{
		Content: fmt.Sprintf("📝 **Approval needed:** %s message for **%s** on %s\nDestination: %s",
			messageType, projectName, projectDate, destination(mockMode)),
		Embeds:     []discord.Embed{{Description: discord.Truncate(messageContent, maxDescription)}},
		Components: []discord.Component{{Type: discord.TypeActionRow, Components: buttons}},
	}
}
