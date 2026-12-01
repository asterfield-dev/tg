// SPDX-License-Identifier: Apache-2.0
package tg

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
)

// Only what is set goes out: a pointer to false and to "" are values, nil
// is not.
func TestSetMySettingsSendsOnlyWhatChanges(t *testing.T) {
	handler, method, body := capture(t, `{"ok":true,"result":true}`)
	c, _ := newTestClient(t, handler)
	no, yes, none, every := false, true, "", 1
	err := c.SetMySettings(context.Background(), BotSettings{
		SupportsInlineQueries: &yes, InlineQueryPlaceholder: &none, CanReadAllGroupMessages: &no,
		InlineFeedbackShareDenominator: &every, HasTopicSidebar: &yes, CallbackQueryMode: CallbackQueryModeAuto,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"supports_inline_queries": true, "inline_query_placeholder": "",
		"can_read_all_group_messages": false, "inline_feedback_share_denominator": float64(1),
		"has_topic_sidebar": true, "callback_query_mode": "auto"}
	if *method != "setMySettings" || !reflect.DeepEqual(*body, want) {
		t.Fatalf("%s %v", *method, *body)
	}
}

func TestSettingsTelegramWouldRefuseAreNotSent(t *testing.T) {
	handler, method, _ := capture(t, `{"ok":true,"result":true}`)
	c, _ := newTestClient(t, handler)
	seven := 7
	for name, s := range map[string]BotSettings{
		"empty":       {},
		"mode":        {CallbackQueryMode: "message"},
		"denominator": {InlineFeedbackShareDenominator: &seven},
	} {
		if err := c.SetMySettings(context.Background(), s); err == nil {
			t.Errorf("%s: sent", name)
		}
	}
	if *method != "" {
		t.Fatalf("called %s", *method)
	}
}

// getMe of a 10.5 server: the bot's settings and every username it answers
// to. A 10.4 server sends the same object without the new fields.
func TestMeDecodesTheBotFullInfo(t *testing.T) {
	var me Me
	raw := `{"id":5,"is_bot":true,"first_name":"vido","username":"vidoshortsbot","active_usernames":["vidoshortsbot","vidoapp"],` +
		`"can_join_groups":true,"can_read_all_group_messages":false,"supports_inline_queries":true,"inline_query_placeholder":"Paste a link",` +
		`"needs_inline_query_location":false,"supports_guest_queries":true,"can_connect_to_business":false,"has_main_web_app":false,` +
		`"has_topics_enabled":false,"has_topic_sidebar":true,"allows_users_to_create_topics":false,"can_manage_bots":false,` +
		`"supports_join_request_queries":false}`
	if err := json.Unmarshal([]byte(raw), &me); err != nil {
		t.Fatal(err)
	}
	if !me.CanJoinGroups || !me.SupportsInlineQueries || me.InlineQueryPlaceholder != "Paste a link" || !me.HasTopicSidebar ||
		!me.SupportsGuestQueries || len(me.ActiveUsernames) != 2 {
		t.Fatalf("me = %+v", me)
	}
	for _, name := range []string{"vidoshortsbot", "@vidoapp", "VidoApp"} {
		if !me.Answers(name) {
			t.Errorf("%q is the bot's", name)
		}
	}
	for _, name := range []string{"", "@", "otherbot"} {
		if me.Answers(name) {
			t.Errorf("%q is not the bot's", name)
		}
	}
	old := Me{Username: "vidoshortsbot"}
	if !old.Answers("@VIDOSHORTSBOT") || old.Answers("vidoapp") {
		t.Fatal("a 10.4 getMe answers to its username alone")
	}
}
