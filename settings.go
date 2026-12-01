// SPDX-License-Identifier: Apache-2.0
package tg

import (
	"context"
	"fmt"
	"slices"
)

// Bot settings (Bot API 10.5) are what BotFather used to be the only way to
// change: inline mode and its placeholder, privacy mode, whether the bot can
// join groups, topics in private chats, and how a press of the bot's own
// buttons arrives. [Client.SetMySettings] changes them; [Client.GetMe] reads
// them back in [Me].

// CallbackQueryMode is how a press of a button under the bot's own message
// arrives: in [CallbackQuery.Message], or by [CallbackQuery.InlineMessageID].
type CallbackQueryMode string

const (
	// CallbackQueryModeDefault always fills Message; for a message the bot
	// can no longer reach it is an inaccessible one, with no content.
	CallbackQueryModeDefault CallbackQueryMode = "default"
	// CallbackQueryModeAuto gives InlineMessageID instead of Message when the
	// message is inaccessible, so the bot can still edit it.
	CallbackQueryModeAuto CallbackQueryMode = "auto"
	// CallbackQueryModeInline always gives InlineMessageID instead of
	// Message.
	CallbackQueryModeInline CallbackQueryMode = "inline"
)

// BotSettings is what [Client.SetMySettings] changes. A nil field, and an
// empty CallbackQueryMode, is left as it is.
type BotSettings struct {
	SupportsInlineQueries *bool `json:"supports_inline_queries,omitempty"`
	// InlineQueryPlaceholder is the hint in the input field after the bot's
	// username; a pointer to "" restores Telegram's default.
	InlineQueryPlaceholder   *string `json:"inline_query_placeholder,omitempty"`
	NeedsInlineQueryLocation *bool   `json:"needs_inline_query_location,omitempty"`
	// InlineFeedbackShareDenominator is 1 for every chosen inline result, 10,
	// 100 or 1000 for one in that many, and 0 for none.
	InlineFeedbackShareDenominator *int  `json:"inline_feedback_share_denominator,omitempty"`
	CanJoinGroups                  *bool `json:"can_join_groups,omitempty"`
	// CanReadAllGroupMessages false is privacy mode on.
	CanReadAllGroupMessages    *bool `json:"can_read_all_group_messages,omitempty"`
	CanConnectToBusiness       *bool `json:"can_connect_to_business,omitempty"`
	CanManageBots              *bool `json:"can_manage_bots,omitempty"`
	SupportsGuestQueries       *bool `json:"supports_guest_queries,omitempty"`
	SupportsJoinRequestQueries *bool `json:"supports_join_request_queries,omitempty"`
	// HasTopicsEnabled turns forum topics on in private chats with the bot.
	HasTopicsEnabled          *bool `json:"has_topics_enabled,omitempty"`
	AllowsUsersToCreateTopics *bool `json:"allows_users_to_create_topics,omitempty"`
	// HasTopicSidebar shows the topics of a private chat in a sidebar.
	HasTopicSidebar        *bool             `json:"has_topic_sidebar,omitempty"`
	CanCommunicateWithBots *bool             `json:"can_communicate_with_bots,omitempty"`
	CallbackQueryMode      CallbackQueryMode `json:"callback_query_mode,omitempty"`
}

// feedbackDenominators are the values inline_feedback_share_denominator takes.
var feedbackDenominators = []int{0, 1, 10, 100, 1000}

// SetMySettings changes the bot's settings (Bot API 10.5). Settings with
// nothing to change, a CallbackQueryMode Telegram does not know and an
// inline feedback share other than 0, 1, 10, 100 or 1000 are refused before
// sending. A Bot API server older than 10.5 answers "method not found".
func (c *Client) SetMySettings(ctx context.Context, s BotSettings) error {
	if s == (BotSettings{}) {
		return fmt.Errorf("setMySettings: nothing to change")
	}
	switch s.CallbackQueryMode {
	case "", CallbackQueryModeDefault, CallbackQueryModeAuto, CallbackQueryModeInline:
	default:
		return fmt.Errorf("setMySettings: callback_query_mode %q is not default, auto or inline", s.CallbackQueryMode)
	}
	if d := s.InlineFeedbackShareDenominator; d != nil && !slices.Contains(feedbackDenominators, *d) {
		return fmt.Errorf("setMySettings: inline_feedback_share_denominator %d is not 0, 1, 10, 100 or 1000", *d)
	}
	var resp struct {
		OK bool `json:"ok"`
	}
	return c.post(ctx, "setMySettings", s, &resp)
}
