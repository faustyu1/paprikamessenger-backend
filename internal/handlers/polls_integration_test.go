package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"paprika-backend/internal/models"
	"paprika-backend/internal/testutil"

	"github.com/labstack/echo/v4"
)

// createTestPoll inserts a poll with two options into the DB and returns the poll and its options.
func createTestPoll(t *testing.T, chatID, userID uint) (models.Poll, models.PollOption, models.PollOption) {
	t.Helper()

	msg := testutil.CreateMessage(t, testDB, chatID, userID, `{"question":"Q?","options":["A","B"],"is_multiple":false}`)
	msg.Type = "poll"
	testDB.Save(&msg)

	poll := models.Poll{MessageID: msg.ID, Question: "Q?", IsMultiple: false}
	testDB.Create(&poll)

	opt1 := models.PollOption{PollID: poll.ID, Text: "A"}
	opt2 := models.PollOption{PollID: poll.ID, Text: "B"}
	testDB.Create(&opt1)
	testDB.Create(&opt2)

	return poll, opt1, opt2
}

// ---- GetPoll ----

func TestGetPoll_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "getpolluser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)
	poll, _, _ := createTestPoll(t, chat.ID, user.ID)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, fmt.Sprintf("/polls/%d", poll.ID), nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", poll.ID))

	GetPoll(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["question"] != "Q?" {
		t.Errorf("expected question=Q?, got %v", resp["question"])
	}
	opts, ok := resp["options"].([]interface{})
	if !ok || len(opts) != 2 {
		t.Errorf("expected 2 options, got %v", resp["options"])
	}
}

func TestGetPoll_NotFound(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "pollnotfound", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/polls/99999", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("99999")

	GetPoll(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestGetPoll_ShowsVotedOptions(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "pollvoteduser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)
	poll, opt1, _ := createTestPoll(t, chat.ID, user.ID)

	// Cast vote directly
	testDB.Create(&models.PollVote{PollID: poll.ID, OptionID: opt1.ID, UserID: user.ID})
	testDB.Model(&models.PollOption{}).Where("id = ?", opt1.ID).UpdateColumn("votes_count", 1)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, fmt.Sprintf("/polls/%d", poll.ID), nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", poll.ID))

	GetPoll(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	opts, ok := resp["options"].([]interface{})
	if !ok || len(opts) == 0 {
		t.Fatal("expected options in response")
	}

	found := false
	for _, o := range opts {
		opt := o.(map[string]interface{})
		if opt["text"] == "A" {
			if opt["is_voted_by_me"] != true {
				t.Errorf("expected is_voted_by_me=true for option A, got %v", opt["is_voted_by_me"])
			}
			found = true
		}
	}
	if !found {
		t.Error("option A not found in response")
	}
}

// ---- VotePoll ----

func TestVotePoll_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "votepolluser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)
	poll, opt1, _ := createTestPoll(t, chat.ID, user.ID)

	e := echo.New()
	body := map[string]interface{}{"option_id": opt1.ID}
	req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/polls/%d/vote", poll.ID), body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", poll.ID))

	VotePoll(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestVotePoll_ToggleVote(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "togglevoteuser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)
	poll, opt1, _ := createTestPoll(t, chat.ID, user.ID)

	voteOnce := func() {
		e := echo.New()
		body := map[string]interface{}{"option_id": opt1.ID}
		req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/polls/%d/vote", poll.ID), body, token)
		c := e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues(fmt.Sprintf("%d", poll.ID))
		VotePoll(c)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
	}

	// Vote first time
	voteOnce()

	// Vote second time (toggle off)
	e := echo.New()
	body := map[string]interface{}{"option_id": opt1.ID}
	req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/polls/%d/vote", poll.ID), body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", poll.ID))

	VotePoll(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	opts, ok := resp["options"].([]interface{})
	if !ok {
		t.Fatal("expected options in response")
	}
	for _, o := range opts {
		opt := o.(map[string]interface{})
		if opt["text"] == "A" && opt["is_voted_by_me"] == true {
			t.Errorf("expected is_voted_by_me=false after toggle, got true")
		}
	}
}

func TestVotePoll_ClosedPoll(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, token := testutil.CreateUser(t, testDB, "closedpolluser", "Password1!")
	chat := testutil.CreateGroup(t, testDB, user.ID)
	poll, opt1, _ := createTestPoll(t, chat.ID, user.ID)

	// Close the poll
	testDB.Model(&poll).Update("is_closed", true)

	e := echo.New()
	body := map[string]interface{}{"option_id": opt1.ID}
	req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/polls/%d/vote", poll.ID), body, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", poll.ID))

	VotePoll(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for closed poll, got %d", rec.Code)
	}
}
