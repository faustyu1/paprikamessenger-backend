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

// ---- InitiateCall ----

func TestInitiateCall_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	userA, tokenA := testutil.CreateUser(t, testDB, "callerA", "Password1!")
	userB, _ := testutil.CreateUser(t, testDB, "calleeB", "Password1!")

	e := echo.New()
	body := map[string]interface{}{
		"callee_id": userB.ID,
		"call_type": "audio",
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/calls", body, tokenA)
	c := e.NewContext(req, rec)
	_ = userA

	InitiateCall(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var call map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&call)
	if call["status"] != string(models.CallStatusInitiated) {
		t.Errorf("expected status=%s, got %v", models.CallStatusInitiated, call["status"])
	}
}

func TestInitiateCall_CalleeNotFound(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, tokenA := testutil.CreateUser(t, testDB, "callerNotFound", "Password1!")

	e := echo.New()
	body := map[string]interface{}{
		"callee_id": 99999,
		"call_type": "audio",
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/calls", body, tokenA)
	c := e.NewContext(req, rec)

	InitiateCall(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestInitiateCall_Unauthorized(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	body := map[string]interface{}{
		"callee_id": 1,
		"call_type": "audio",
	}
	req, rec := testutil.NewRequest(http.MethodPost, "/calls", body, "")
	c := e.NewContext(req, rec)

	InitiateCall(c)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}

// ---- GetCallHistory ----

func TestGetCallHistory_Empty(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "historyempty", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/calls/history", nil, token)
	c := e.NewContext(req, rec)

	GetCallHistory(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var calls []interface{}
	json.NewDecoder(rec.Body).Decode(&calls)
	if len(calls) != 0 {
		t.Errorf("expected empty array, got %d calls", len(calls))
	}
}

func TestGetCallHistory_ShowsCalls(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	userA, tokenA := testutil.CreateUser(t, testDB, "histshowA", "Password1!")
	userB, _ := testutil.CreateUser(t, testDB, "histshowB", "Password1!")

	call := models.Call{CallerID: userA.ID, CalleeID: userB.ID, Status: models.CallStatusInitiated, CallType: models.CallTypeAudio}
	testDB.Create(&call)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/calls/history", nil, tokenA)
	c := e.NewContext(req, rec)

	GetCallHistory(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var calls []interface{}
	json.NewDecoder(rec.Body).Decode(&calls)
	if len(calls) < 1 {
		t.Errorf("expected at least 1 call, got %d", len(calls))
	}
}

// ---- AcceptCall ----

func TestAcceptCall_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	userA, _ := testutil.CreateUser(t, testDB, "acceptcallerA", "Password1!")
	userB, tokenB := testutil.CreateUser(t, testDB, "acceptcalleeB", "Password1!")

	call := models.Call{CallerID: userA.ID, CalleeID: userB.ID, Status: models.CallStatusInitiated, CallType: models.CallTypeAudio}
	testDB.Create(&call)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/calls/%d/accept", call.ID), nil, tokenB)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", call.ID))

	AcceptCall(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["status"] != string(models.CallStatusActive) {
		t.Errorf("expected status=active, got %v", resp["status"])
	}
}

func TestAcceptCall_OnlyCaller_Cannot(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	userA, tokenA := testutil.CreateUser(t, testDB, "onlycallerA", "Password1!")
	userB, _ := testutil.CreateUser(t, testDB, "onlycalleeB", "Password1!")

	call := models.Call{CallerID: userA.ID, CalleeID: userB.ID, Status: models.CallStatusInitiated, CallType: models.CallTypeAudio}
	testDB.Create(&call)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/calls/%d/accept", call.ID), nil, tokenA)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", call.ID))

	AcceptCall(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

func TestAcceptCall_NotFound(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "acceptnotfound", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/calls/99999/accept", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("99999")

	AcceptCall(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

// ---- RejectCall ----

func TestRejectCall_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	userA, _ := testutil.CreateUser(t, testDB, "rejectcallerA", "Password1!")
	userB, tokenB := testutil.CreateUser(t, testDB, "rejectcalleeB", "Password1!")

	call := models.Call{CallerID: userA.ID, CalleeID: userB.ID, Status: models.CallStatusInitiated, CallType: models.CallTypeAudio}
	testDB.Create(&call)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/calls/%d/reject", call.ID), nil, tokenB)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", call.ID))

	RejectCall(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["status"] != string(models.CallStatusRejected) {
		t.Errorf("expected status=rejected, got %v", resp["status"])
	}
}

func TestRejectCall_OnlyCallee(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	userA, tokenA := testutil.CreateUser(t, testDB, "rejectonlyA", "Password1!")
	userB, _ := testutil.CreateUser(t, testDB, "rejectonlyB", "Password1!")

	call := models.Call{CallerID: userA.ID, CalleeID: userB.ID, Status: models.CallStatusInitiated, CallType: models.CallTypeAudio}
	testDB.Create(&call)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/calls/%d/reject", call.ID), nil, tokenA)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", call.ID))

	RejectCall(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

// ---- EndCall ----

func TestEndCall_ByCaller(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	userA, tokenA := testutil.CreateUser(t, testDB, "endcallerA", "Password1!")
	userB, _ := testutil.CreateUser(t, testDB, "endcalleeB", "Password1!")

	call := models.Call{CallerID: userA.ID, CalleeID: userB.ID, Status: models.CallStatusInitiated, CallType: models.CallTypeAudio}
	testDB.Create(&call)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/calls/%d/end", call.ID), nil, tokenA)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", call.ID))

	EndCall(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestEndCall_ByCallee(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	userA, _ := testutil.CreateUser(t, testDB, "endcallerC", "Password1!")
	userB, tokenB := testutil.CreateUser(t, testDB, "endcalleeD", "Password1!")

	call := models.Call{CallerID: userA.ID, CalleeID: userB.ID, Status: models.CallStatusInitiated, CallType: models.CallTypeAudio}
	testDB.Create(&call)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/calls/%d/end", call.ID), nil, tokenB)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", call.ID))

	EndCall(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestEndCall_NotParticipant(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	userA, _ := testutil.CreateUser(t, testDB, "endpartA", "Password1!")
	userB, _ := testutil.CreateUser(t, testDB, "endpartB", "Password1!")
	_, tokenC := testutil.CreateUser(t, testDB, "endpartC", "Password1!")

	call := models.Call{CallerID: userA.ID, CalleeID: userB.ID, Status: models.CallStatusInitiated, CallType: models.CallTypeAudio}
	testDB.Create(&call)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, fmt.Sprintf("/calls/%d/end", call.ID), nil, tokenC)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(fmt.Sprintf("%d", call.ID))

	EndCall(c)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

func TestEndCall_NotFound(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "endnotfound", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/calls/99999/end", nil, token)
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("99999")

	EndCall(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}
