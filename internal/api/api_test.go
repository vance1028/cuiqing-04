package api_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"cuiqing/internal/api"
	"cuiqing/internal/errs"
	"cuiqing/internal/model"
	"cuiqing/internal/seed"
)

func TestHealthz(t *testing.T) {
	server, _ := newServer(t)

	var body map[string]any
	rec := getJSON(t, server, "/healthz", &body)
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if body["status"] != "ok" {
		t.Errorf("status = %v", body["status"])
	}
}

func TestReadRoutesNeedNoKeeper(t *testing.T) {
	server, _ := newServer(t)

	cases := []struct {
		path string
		want int
	}{
		{"/api/lots", 10},
		{"/api/lots?state=chilled", 2},
		{"/api/lots?state=forcing", 3},
		{"/api/lots?state=hatched", 2},
		{"/api/lots?room_id=CQ-C1", 2},
		{"/api/lots?variety=" + seed.VarietyQiufeng, 4},
		{"/api/lots?acided=yes", 4},
		{"/api/lots?acided=no", 6},
		{"/api/rooms", 6},
		{"/api/rooms?kind=cold", 2},
		{"/api/rooms?kind=force", 4},
		{"/api/rooms?sensor=gone", 1},
		{"/api/schedule", 13},
		{"/api/report/lots", 10},
		{"/api/report/cards", 10},
		{"/api/report/chill", 10},
		{"/api/report/rooms", 6},
		{"/api/report/hatch", 2},
		{"/api/report/bands", 3},
		{"/api/report/varieties", 3},
		{"/api/report/states", 6},
		{"/api/report/worst", 1},
		{"/api/rooms/CQ-F1/readings", 0},
		// Reading the climate goes to every sensor, so it books readings; it comes
		// last so the count above is still the count before any read.
		{"/api/report/climate", 6},
	}
	for _, tc := range cases {
		var body listBody
		getJSON(t, server, tc.path, &body)
		if body.Count != tc.want {
			t.Errorf("GET %s count = %d, want %d", tc.path, body.Count, tc.want)
		}
	}
}

func TestGetLot(t *testing.T) {
	server, _ := newServer(t)

	var view struct {
		ID             string `json:"id"`
		Name           string `json:"name"`
		StateLabel     string `json:"state_label"`
		Sheets         int    `json:"sheets"`
		Eggs           int    `json:"eggs"`
		ChilledDays    int    `json:"chilled_days"`
		ChillTempLabel string `json:"chill_temp_label"`
		ChillReady     bool   `json:"chill_ready"`
		Bathed         bool   `json:"bathed"`
		BathMinutes    int    `json:"bath_minutes"`
		OnTheShelf     bool   `json:"on_the_shelf"`
		Done           bool   `json:"done"`
	}
	getJSON(t, server, "/api/lots/"+seed.PlainLotID, &view)
	if view.ID != seed.PlainLotID || view.Name != "一号批" || view.StateLabel != "冷藏" {
		t.Fatalf("the lot = %+v", view)
	}
	if view.Sheets != 40 || view.Eggs != 1000000 {
		t.Errorf("the lot = %d sheet(s) / %d egg(s)", view.Sheets, view.Eggs)
	}
	if view.ChilledDays != 45 || view.ChillTempLabel != "3.2℃" || !view.ChillReady {
		t.Errorf("the cold storage = %+v", view)
	}
	if view.Bathed || view.BathMinutes != 0 {
		t.Errorf("an unbathed lot renders as bathed: %+v", view)
	}
	if !view.OnTheShelf || view.Done {
		t.Errorf("the lot = %+v", view)
	}

	getJSON(t, server, "/api/lots/"+seed.BathedLotID, &view)
	if !view.Bathed || view.BathMinutes != 6 {
		t.Errorf("a bathed lot renders as %+v", view)
	}

	rec := do(t, server, http.MethodGet, "/api/lots/CQ-9999", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("a lot that does not exist answered %d", rec.Code)
	}
	if got := decodeError(t, rec).Code; got != string(errs.CodeLotNotFound) {
		t.Errorf("code = %q", got)
	}
}

func TestCardRoute(t *testing.T) {
	server, _ := newServer(t)

	var one struct {
		LotID string `json:"lot_id"`
		Bath  struct {
			Given        bool   `json:"given"`
			Minutes      int    `json:"minutes"`
			Label        string `json:"label"`
			GravityLabel string `json:"gravity_label"`
		} `json:"bath"`
		Chill struct {
			Days  int    `json:"days"`
			Ready bool   `json:"ready"`
			Note  string `json:"note"`
		} `json:"chill"`
		Stage      string `json:"stage"`
		StageLabel string `json:"stage_label"`
		Shelf      int    `json:"shelf"`
		ForceDay   int    `json:"force_day"`
	}
	getJSON(t, server, "/api/lots/"+seed.PlainLotID+"/card", &one)
	if one.Bath.Given || one.Bath.Label != "未浸酸" {
		t.Fatalf("the card of an unbathed lot = %+v", one.Bath)
	}
	if one.Chill.Days != 45 || !one.Chill.Ready {
		t.Errorf("the cold storage half = %+v", one.Chill)
	}
	if one.ForceDay != 0 || one.Stage != "" || one.Shelf != 0 {
		t.Errorf("a lot that is not being forced = day %d / %q / shelf %d",
			one.ForceDay, one.Stage, one.Shelf)
	}

	getJSON(t, server, "/api/lots/"+seed.BathedLotID+"/card", &one)
	if !one.Bath.Given || one.Bath.Minutes != 6 || one.Bath.GravityLabel != "1.092" {
		t.Errorf("the card of a bathed lot = %+v", one.Bath)
	}
	if one.ForceDay != 7 || one.Stage != string(model.StageLate) || one.Shelf != 2 {
		t.Errorf("the forcing half = day %d / %q / shelf %d",
			one.ForceDay, one.Stage, one.Shelf)
	}

	if rec := do(t, server, http.MethodGet, "/api/lots/CQ-9999/card", ""); rec.Code != http.StatusNotFound {
		t.Errorf("the card of a lot that does not exist answered %d", rec.Code)
	}
}

func TestChillRoute(t *testing.T) {
	server, _ := newServer(t)

	var verdict struct {
		LotID     string `json:"lot_id"`
		Days      int    `json:"days"`
		TempLabel string `json:"temp_label"`
		Short     bool   `json:"short"`
		Long      bool   `json:"long"`
		Warm      bool   `json:"warm"`
		Ready     bool   `json:"ready"`
		DaysShort int    `json:"days_short"`
		Note      string `json:"note"`
	}
	getJSON(t, server, "/api/lots/"+seed.ShortChillLotID+"/chill", &verdict)
	if !verdict.Short || verdict.Ready || verdict.DaysShort != 10 {
		t.Fatalf("the verdict = %+v", verdict)
	}
	if verdict.Note != "冷藏不足，还差 10 天" {
		t.Errorf("the note reads %q", verdict.Note)
	}

	getJSON(t, server, "/api/lots/"+seed.ScrappedLotID+"/chill", &verdict)
	if !verdict.Warm || verdict.TempLabel != "7.2℃" {
		t.Errorf("the verdict = %+v", verdict)
	}
}

func TestHatchRoute(t *testing.T) {
	server, _ := newServer(t)

	var row struct {
		LotID   string `json:"lot_id"`
		Band    string `json:"band"`
		Eggs    int    `json:"eggs"`
		Hatched int    `json:"hatched"`
		Bathed  bool   `json:"bathed"`
	}
	getJSON(t, server, "/api/lots/"+seed.HatchedLotID+"/hatch", &row)
	if row.Band != "good" || row.Eggs != 375000 || row.Hatched != 360000 {
		t.Fatalf("the row = %+v", row)
	}
	if !row.Bathed {
		t.Errorf("the row says the lot was not bathed")
	}

	rec := do(t, server, http.MethodGet, "/api/lots/"+seed.PlainLotID+"/hatch", "")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("a lot that has not hatched answered %d", rec.Code)
	}
	if got := decodeError(t, rec).Code; got != string(errs.CodeLotIdle) {
		t.Errorf("code = %q", got)
	}
}

func TestRoomAndLayoutRoutes(t *testing.T) {
	server, _ := newServer(t)

	var room struct {
		ID         string `json:"id"`
		KindLabel  string `json:"kind_label"`
		Trays      int    `json:"trays"`
		Sheets     int    `json:"sheets"`
		TempLabel  string `json:"temp_label"`
		TempOK     bool   `json:"temp_ok"`
		HumidityOK bool   `json:"humidity_ok"`
		Answers    bool   `json:"answers"`
	}
	getJSON(t, server, "/api/rooms/"+seed.ForceRoomID, &room)
	if room.KindLabel != "催青室" || room.Trays != 24 || room.Sheets != 360 {
		t.Fatalf("the room = %+v", room)
	}
	if room.TempLabel != "22.8℃" || !room.TempOK || !room.HumidityOK || !room.Answers {
		t.Errorf("the room = %+v", room)
	}

	getJSON(t, server, "/api/rooms/"+seed.BlindRoomID, &room)
	if room.Answers {
		t.Errorf("the blind room says it answers")
	}

	var layout struct {
		RoomID        string `json:"room_id"`
		SheetsPerTray int    `json:"sheets_per_tray"`
		Lots          int    `json:"lots"`
		Sheets        int    `json:"sheets"`
		Covered       int    `json:"covered"`
		Over          bool   `json:"over"`
		Trays         []struct {
			Index  int    `json:"index"`
			LotID  string `json:"lot_id"`
			Sheets int    `json:"sheets"`
			Shelf  int    `json:"shelf"`
		} `json:"trays"`
	}
	getJSON(t, server, "/api/rooms/"+seed.ColdRoomID+"/layout", &layout)
	if layout.Lots != 2 || layout.Sheets != 70 || layout.Covered != 70 {
		t.Fatalf("the layout = %+v", layout)
	}
	if len(layout.Trays) != 4 {
		t.Fatalf("%d tray(s), want 4", len(layout.Trays))
	}
	if layout.Trays[0].LotID != "CQ-0001" || layout.Trays[0].Sheets != 20 {
		t.Errorf("tray 0 = %+v", layout.Trays[0])
	}
	if layout.Over {
		t.Errorf("the layout says it is over")
	}

	for _, path := range []string{"/api/rooms/CQ-R9", "/api/rooms/CQ-R9/layout",
		"/api/rooms/CQ-R9/readings"} {
		if rec := do(t, server, http.MethodGet, path, ""); rec.Code != http.StatusNotFound {
			t.Errorf("GET %s answered %d, want 404", path, rec.Code)
		}
	}
}

func TestReadingRoute(t *testing.T) {
	server, _ := newServer(t)

	var reading struct {
		RoomID          string `json:"room_id"`
		Minute          int    `json:"minute"`
		TempDeci        int    `json:"temp_deci"`
		HumidityPercent int    `json:"humidity_percent"`
		Attempts        int    `json:"attempts"`
	}
	getJSON(t, server, "/api/rooms/"+seed.ForceRoomID+"/reading", &reading)
	if reading.TempDeci != 228 || reading.HumidityPercent != 80 || reading.Attempts != 1 {
		t.Fatalf("the reading = %+v", reading)
	}

	// The cold store with the busy sensor answers on its second attempt.
	getJSON(t, server, "/api/rooms/"+seed.ColdRoomID+"/reading", &reading)
	if reading.Attempts != 2 || reading.TempDeci != 32 {
		t.Errorf("the retried reading = %+v", reading)
	}

	// A read that failed is classified by what the last attempt found.
	cases := []struct {
		roomID string
		status int
		code   errs.Code
	}{
		{seed.WarmColdRoomID, http.StatusUnprocessableEntity, errs.CodeTempOutOfBand},
		{seed.DampRoomID, http.StatusUnprocessableEntity, errs.CodeHumidityOutOfBand},
		{seed.BlindRoomID, http.StatusServiceUnavailable, errs.CodeSensorGone},
	}
	for _, tc := range cases {
		rec := do(t, server, http.MethodGet, "/api/rooms/"+tc.roomID+"/reading", "")
		if rec.Code != tc.status {
			t.Errorf("%s answered %d, want %d: %s",
				tc.roomID, rec.Code, tc.status, rec.Body.String())
			continue
		}
		if got := decodeError(t, rec).Code; got != string(tc.code) {
			t.Errorf("%s reported %q, want %q", tc.roomID, got, tc.code)
		}
	}

	// The good reads were booked and can be read back.
	var body listBody
	getJSON(t, server, "/api/rooms/"+seed.ForceRoomID+"/readings", &body)
	if body.Count != 1 {
		t.Errorf("%d reading(s) of %s, want 1", body.Count, seed.ForceRoomID)
	}
}

func TestScheduleRoutes(t *testing.T) {
	server, _ := newServer(t)

	var step struct {
		Day             int    `json:"day"`
		Stage           string `json:"stage"`
		StageLabel      string `json:"stage_label"`
		TargetTempDeci  int    `json:"target_temp_deci"`
		TargetTempLabel string `json:"target_temp_label"`
		TargetHumidity  int    `json:"target_humidity"`
		Shelf           int    `json:"shelf"`
		LitHours        int    `json:"lit_hours"`
	}
	getJSON(t, server, "/api/schedule/7", &step)
	if step.Stage != string(model.StageLate) || step.StageLabel != "后期" {
		t.Fatalf("day 7 = %+v", step)
	}
	if step.TargetTempDeci != 252 || step.TargetTempLabel != "25.2℃" ||
		step.TargetHumidity != 82 || step.Shelf != 2 || step.LitHours != 18 {
		t.Errorf("day 7 = %+v", step)
	}

	// The preparation days are counted backwards from the start of the schedule.
	getJSON(t, server, "/api/schedule/-1", &step)
	if step.Day != -1 || step.Stage != string(model.StagePrep) || step.Shelf != 3 {
		t.Errorf("day -1 = %+v", step)
	}
	getJSON(t, server, "/api/schedule/-2", &step)
	if step.Day != -2 || step.Shelf != 2 {
		t.Errorf("day -2 = %+v", step)
	}

	for _, path := range []string{"/api/schedule/0", "/api/schedule/-3",
		"/api/schedule/12", "/api/schedule/abc"} {
		if rec := do(t, server, http.MethodGet, path, ""); rec.Code != http.StatusBadRequest {
			t.Errorf("GET %s answered %d, want 400", path, rec.Code)
		}
	}
}

func TestLightRoute(t *testing.T) {
	server, _ := newServer(t)

	var light struct {
		HourOffset int    `json:"hour_offset"`
		HourOfDay  int    `json:"hour_of_day"`
		Light      string `json:"light"`
		Label      string `json:"label"`
	}
	cases := []struct {
		hour  int
		ofDay int
		light string
		label string
	}{
		{0, 0, string(model.LightOn), "明"},
		{17, 17, string(model.LightOn), "明"},
		{18, 18, string(model.LightOff), "暗"},
		{25, 1, string(model.LightOn), "明"},
		{-1, 23, string(model.LightOff), "暗"},
		{-3, 21, string(model.LightOff), "暗"},
		{-7, 17, string(model.LightOn), "明"},
		{-24, 0, string(model.LightOn), "明"},
		{-48, 0, string(model.LightOn), "明"},
	}
	for _, tc := range cases {
		path := "/api/light/" + itoa(tc.hour)
		getJSON(t, server, path, &light)
		if light.HourOffset != tc.hour || light.HourOfDay != tc.ofDay {
			t.Errorf("GET %s = hour %d of day %d, want %d",
				path, light.HourOffset, light.HourOfDay, tc.ofDay)
		}
		if light.Light != tc.light || light.Label != tc.label {
			t.Errorf("GET %s = %q / %q, want %q / %q",
				path, light.Light, light.Label, tc.light, tc.label)
		}
	}

	for _, path := range []string{"/api/light/-49", "/api/light/264", "/api/light/abc"} {
		if rec := do(t, server, http.MethodGet, path, ""); rec.Code != http.StatusBadRequest {
			t.Errorf("GET %s answered %d, want 400", path, rec.Code)
		}
	}
}

func TestOverviewRoute(t *testing.T) {
	server, _ := newServer(t)

	var body struct {
		Lots             int `json:"lots"`
		Sheets           int `json:"sheets"`
		Eggs             int `json:"eggs"`
		Chilling         int `json:"chilling"`
		Forcing          int `json:"forcing"`
		Bathed           int `json:"bathed"`
		ChillReady       int `json:"chill_ready"`
		Rooms            int `json:"rooms"`
		Trays            int `json:"trays"`
		TraysUsed        int `json:"trays_used"`
		TrayPercent      int `json:"tray_percent"`
		SensorsOut       int `json:"sensors_out"`
		OffBand          int `json:"off_band"`
		MeanHatchPercent int `json:"mean_hatch_percent"`
		Varieties        int `json:"varieties"`
	}
	getJSON(t, server, "/api/report/overview", &body)

	want := map[string][2]int{
		"lots":               {body.Lots, 10},
		"sheets":             {body.Sheets, 208},
		"eggs":               {body.Eggs, 5200000},
		"chilling":           {body.Chilling, 2},
		"forcing":            {body.Forcing, 3},
		"bathed":             {body.Bathed, 4},
		"chill_ready":        {body.ChillReady, 6},
		"rooms":              {body.Rooms, 6},
		"trays":              {body.Trays, 136},
		"trays_used":         {body.TraysUsed, 12},
		"tray_percent":       {body.TrayPercent, 8},
		"sensors_out":        {body.SensorsOut, 1},
		"off_band":           {body.OffBand, 2},
		"mean_hatch_percent": {body.MeanHatchPercent, 93},
		"varieties":          {body.Varieties, 3},
	}
	for name, pair := range want {
		if pair[0] != pair[1] {
			t.Errorf("%s = %d, want %d", name, pair[0], pair[1])
		}
	}
}

func TestWriteRoutesNeedAKeeper(t *testing.T) {
	server, _ := newServer(t)

	cases := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/api/lots/" + seed.PlainLotID + "/state", `{"state":"forcing"}`},
		{http.MethodPost, "/api/lots/" + seed.PlainLotID + "/chill", `{"days":40,"temp_deci":32}`},
		{http.MethodPost, "/api/lots/" + seed.PlainLotID + "/acid", `{"minutes":5,"gravity":1075,"temp_deci":460}`},
		{http.MethodPost, "/api/lots/" + seed.PlainLotID + "/room", `{"room_id":"CQ-C1"}`},
		{http.MethodPost, "/api/lots/" + seed.PlainLotID + "/day", `{"day":1}`},
		{http.MethodPost, "/api/report/sweep", ""},
	}
	for _, tc := range cases {
		rec := do(t, server, tc.method, tc.path, tc.body)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without a keeper answered %d, want 401: %s",
				tc.method, tc.path, rec.Code, rec.Body.String())
			continue
		}
		if got := decodeError(t, rec).Code; got != string(errs.CodeNoKeeper) {
			t.Errorf("%s %s reported %q", tc.method, tc.path, got)
		}
	}
}

func TestSetStateOverHTTP(t *testing.T) {
	server, _ := newServer(t)

	var view struct {
		State      string `json:"state"`
		StateLabel string `json:"state_label"`
		Done       bool   `json:"done"`
	}
	postJSON(t, server, "/api/lots/"+seed.PlainLotID+"/state",
		`{"state":"forcing"}`, seed.Keeper, http.StatusOK, &view)
	if view.State != string(model.LotForcing) || view.StateLabel != "催青" {
		t.Fatalf("the lot = %+v", view)
	}

	cases := []struct {
		path string
		body string
		want int
	}{
		{"/api/lots/" + seed.PlainLotID + "/state", `{"state":"frozen"}`, http.StatusBadRequest},
		{"/api/lots/" + seed.PlainLotID + "/state", `{"mode":"forcing"}`, http.StatusBadRequest},
		{"/api/lots/CQ-9999/state", `{"state":"forcing"}`, http.StatusNotFound},
	}
	for _, tc := range cases {
		rec := asKeeper(t, server, http.MethodPost, tc.path, tc.body, seed.Keeper)
		if rec.Code != tc.want {
			t.Errorf("POST %s %s answered %d, want %d", tc.path, tc.body, rec.Code, tc.want)
		}
	}
}

func TestSetChillOverHTTP(t *testing.T) {
	server, _ := newServer(t)

	var verdict struct {
		Days      int    `json:"days"`
		Ready     bool   `json:"ready"`
		Short     bool   `json:"short"`
		DaysShort int    `json:"days_short"`
		Note      string `json:"note"`
	}
	postJSON(t, server, "/api/lots/"+seed.ShortChillLotID+"/chill",
		`{"days":45,"temp_deci":34}`, seed.Keeper, http.StatusOK, &verdict)
	if verdict.Days != 45 || !verdict.Ready || verdict.Short || verdict.DaysShort != 0 {
		t.Fatalf("the verdict = %+v", verdict)
	}
	if verdict.Note != "冷藏合格 45 天" {
		t.Errorf("the note reads %q", verdict.Note)
	}

	// Overshooting the band comes back as a warm verdict rather than a refusal: it
	// is a record of what happened, not a request.
	postJSON(t, server, "/api/lots/"+seed.ShortChillLotID+"/chill",
		`{"days":45,"temp_deci":90}`, seed.Keeper, http.StatusOK, &verdict)
	if verdict.Ready {
		t.Errorf("a lot held at 9.0℃ is ready")
	}

	for _, one := range []struct {
		path string
		body string
		want int
	}{
		{"/api/lots/" + seed.PlainLotID + "/chill", `{"days":-1}`, http.StatusBadRequest},
		{"/api/lots/" + seed.PlainLotID + "/chill", `{"weeks":4}`, http.StatusBadRequest},
		{"/api/lots/CQ-9999/chill", `{"days":40}`, http.StatusNotFound},
	} {
		rec := asKeeper(t, server, http.MethodPost, one.path, one.body, seed.Keeper)
		if rec.Code != one.want {
			t.Errorf("POST %s %s answered %d, want %d",
				one.path, one.body, rec.Code, one.want)
		}
	}
}

func TestSetAcidOverHTTP(t *testing.T) {
	server, _ := newServer(t)

	var one struct {
		LotID string `json:"lot_id"`
		Bath  struct {
			Given        bool   `json:"given"`
			Minutes      int    `json:"minutes"`
			GravityLabel string `json:"gravity_label"`
			Label        string `json:"label"`
		} `json:"bath"`
	}
	postJSON(t, server, "/api/lots/"+seed.PlainLotID+"/acid",
		`{"minutes":5,"gravity":1075,"temp_deci":460}`, seed.Keeper, http.StatusOK, &one)
	if !one.Bath.Given || one.Bath.Minutes != 5 || one.Bath.GravityLabel != "1.075" {
		t.Fatalf("the bath = %+v", one.Bath)
	}

	// And it can be taken off again, which puts the card back to unbathed.
	postJSON(t, server, "/api/lots/"+seed.PlainLotID+"/acid",
		`{"clear":true}`, seed.Keeper, http.StatusOK, &one)
	if one.Bath.Given || one.Bath.Label != "未浸酸" {
		t.Errorf("the bath after clearing = %+v", one.Bath)
	}

	for _, tc := range []struct {
		path string
		body string
		want int
	}{
		{"/api/lots/" + seed.PlainLotID + "/acid", `{"gravity":1075}`, http.StatusBadRequest},
		{"/api/lots/" + seed.PlainLotID + "/acid", `{"soak":5}`, http.StatusBadRequest},
		{"/api/lots/CQ-9999/acid", `{"minutes":5}`, http.StatusNotFound},
	} {
		rec := asKeeper(t, server, http.MethodPost, tc.path, tc.body, seed.Keeper)
		if rec.Code != tc.want {
			t.Errorf("POST %s %s answered %d, want %d", tc.path, tc.body, rec.Code, tc.want)
		}
	}
}

func TestMoveLotOverHTTP(t *testing.T) {
	server, _ := newServer(t)

	var layout struct {
		RoomID  string `json:"room_id"`
		Lots    int    `json:"lots"`
		Sheets  int    `json:"sheets"`
		Covered int    `json:"covered"`
		Trays   []struct {
			LotID  string `json:"lot_id"`
			Sheets int    `json:"sheets"`
		} `json:"trays"`
	}
	postJSON(t, server, "/api/lots/"+seed.StoredLotID+"/room",
		`{"room_id":"`+seed.EmptyRoomID+`"}`, seed.Keeper, http.StatusOK, &layout)
	if layout.RoomID != seed.EmptyRoomID || layout.Lots != 1 {
		t.Fatalf("the layout = %+v", layout)
	}
	if layout.Sheets != 22 || layout.Covered != 22 {
		t.Fatalf("the trays cover %d of %d sheet(s)", layout.Covered, layout.Sheets)
	}
	if len(layout.Trays) != 2 {
		t.Fatalf("%d tray(s), want 2", len(layout.Trays))
	}

	for _, tc := range []struct {
		path string
		body string
		want int
	}{
		{"/api/lots/" + seed.ScrappedLotID + "/room",
			`{"room_id":"` + seed.ForceRoomID + `"}`, http.StatusUnprocessableEntity},
		{"/api/lots/CQ-0003/room",
			`{"room_id":"` + seed.ColdRoomID + `"}`, http.StatusUnprocessableEntity},
		{"/api/lots/" + seed.PlainLotID + "/room", `{"room_id":"CQ-R9"}`, http.StatusNotFound},
		{"/api/lots/CQ-9999/room", `{"room_id":"CQ-C1"}`, http.StatusNotFound},
		{"/api/lots/" + seed.PlainLotID + "/room", `{"shelf":1}`, http.StatusBadRequest},
	} {
		rec := asKeeper(t, server, http.MethodPost, tc.path, tc.body, seed.Keeper)
		if rec.Code != tc.want {
			t.Errorf("POST %s %s answered %d, want %d: %s",
				tc.path, tc.body, rec.Code, tc.want, rec.Body.String())
		}
	}
}

func TestSetDayOverHTTP(t *testing.T) {
	server, _ := newServer(t)

	var view struct {
		ForceDay int `json:"force_day"`
		DaysLeft int `json:"days_left"`
		Progress int `json:"progress"`
	}
	postJSON(t, server, "/api/lots/CQ-0003/day",
		`{"day":6}`, seed.Keeper, http.StatusOK, &view)
	if view.ForceDay != 6 || view.DaysLeft != 5 || view.Progress != 54 {
		t.Fatalf("the lot = %+v", view)
	}

	// And the card follows it: day 6 is the late stage on the first shelf.
	var one struct {
		Stage string `json:"stage"`
		Shelf int    `json:"shelf"`
	}
	getJSON(t, server, "/api/lots/CQ-0003/card", &one)
	if one.Stage != string(model.StageLate) || one.Shelf != 1 {
		t.Errorf("the card = %q / shelf %d", one.Stage, one.Shelf)
	}

	for _, tc := range []struct {
		path string
		body string
		want int
	}{
		{"/api/lots/CQ-0003/day", `{"day":-1}`, http.StatusBadRequest},
		{"/api/lots/CQ-0003/day", `{"day":99}`, http.StatusBadRequest},
		{"/api/lots/CQ-0003/day", `{"stage":"late"}`, http.StatusBadRequest},
		{"/api/lots/CQ-9999/day", `{"day":1}`, http.StatusNotFound},
	} {
		rec := asKeeper(t, server, http.MethodPost, tc.path, tc.body, seed.Keeper)
		if rec.Code != tc.want {
			t.Errorf("POST %s %s answered %d, want %d", tc.path, tc.body, rec.Code, tc.want)
		}
	}
}

func TestSweepOverHTTP(t *testing.T) {
	server, _ := newServer(t)

	var round struct {
		Looked    int `json:"looked"`
		Skipped   int `json:"skipped"`
		Failed    int `json:"failed"`
		OffTarget int `json:"off_target"`
		Lots      int `json:"lots"`
		Sheets    int `json:"sheets"`
		Rooms     []struct {
			RoomID  string `json:"room_id"`
			Skipped bool   `json:"skipped"`
			Code    string `json:"code"`
		} `json:"rooms"`
	}
	postJSON(t, server, "/api/report/sweep", "", seed.Keeper, http.StatusOK, &round)
	if round.Looked != 5 || round.Skipped != 1 {
		t.Fatalf("the round = %d looked / %d skipped", round.Looked, round.Skipped)
	}
	if round.Failed != 3 || round.OffTarget != 4 {
		t.Errorf("the round = %d failed / %d off target", round.Failed, round.OffTarget)
	}
	if round.Lots != 7 || round.Sheets != 151 {
		t.Errorf("the round covered %d lot(s) and %d sheet(s)", round.Lots, round.Sheets)
	}
	if len(round.Rooms) != 6 {
		t.Fatalf("%d room(s) in the round, want 6", len(round.Rooms))
	}
	if round.Rooms[5].RoomID != seed.EmptyRoomID || !round.Rooms[5].Skipped {
		t.Errorf("the last room = %+v", round.Rooms[5])
	}

	var totals struct {
		Rounds  int `json:"rounds"`
		Walked  int `json:"walked"`
		Skipped int `json:"skipped"`
	}
	getJSON(t, server, "/api/report/sweep", &totals)
	if totals.Rounds != 1 || totals.Walked != 5 || totals.Skipped != 1 {
		t.Errorf("the sweep totals = %+v", totals)
	}
}

func TestKeeperOnAContext(t *testing.T) {
	if _, err := api.KeeperOf(nil); err == nil {
		t.Error("a nil context carried a keeper")
	}
	if _, err := api.KeeperOf(context.Background()); err == nil {
		t.Error("an empty context carried a keeper")
	}
	if _, err := api.KeeperOf(api.WithKeeper(context.Background(), "")); err == nil {
		t.Error("an empty keeper was accepted")
	}
	got, err := api.KeeperOf(api.WithKeeper(context.Background(), seed.Keeper))
	if err != nil {
		t.Fatalf("read the keeper: %v", err)
	}
	if got != seed.Keeper {
		t.Errorf("the keeper is %q, want %q", got, seed.Keeper)
	}
}

func TestStatusFor(t *testing.T) {
	cases := []struct {
		code errs.Code
		want int
	}{
		{errs.CodeLotNotFound, http.StatusNotFound},
		{errs.CodeRoomNotFound, http.StatusNotFound},
		{errs.CodeNoKeeper, http.StatusUnauthorized},
		{errs.CodeLotBusy, http.StatusConflict},
		{errs.CodeLotScrapped, http.StatusUnprocessableEntity},
		{errs.CodeLotIdle, http.StatusUnprocessableEntity},
		{errs.CodeRoomWrongUse, http.StatusUnprocessableEntity},
		{errs.CodeRoomFull, http.StatusUnprocessableEntity},
		{errs.CodeChillShort, http.StatusUnprocessableEntity},
		{errs.CodeChillLong, http.StatusUnprocessableEntity},
		{errs.CodeChillWarm, http.StatusUnprocessableEntity},
		{errs.CodeTempOutOfBand, http.StatusUnprocessableEntity},
		{errs.CodeHumidityOutOfBand, http.StatusUnprocessableEntity},
		{errs.CodeAcidMissing, http.StatusUnprocessableEntity},
		{errs.CodeBadRequest, http.StatusBadRequest},
		{errs.CodeCancelled, http.StatusRequestTimeout},
		{errs.CodeSensorBusy, http.StatusServiceUnavailable},
		{errs.CodeSensorGone, http.StatusServiceUnavailable},
		{errs.CodeShedBusy, http.StatusServiceUnavailable},
	}
	for _, tc := range cases {
		if got := api.StatusFor(errs.New(tc.code, "raised")); got != tc.want {
			t.Errorf("StatusFor(%s) = %d, want %d", tc.code, got, tc.want)
		}
		wrapped := errs.Wrap(tc.code, errs.New(tc.code, "inner"), "outer")
		if got := api.StatusFor(wrapped); got != tc.want {
			t.Errorf("StatusFor(a wrapped %s) = %d, want %d", tc.code, got, tc.want)
		}
	}
	if got := api.StatusFor(nil); got != http.StatusOK {
		t.Errorf("StatusFor(nil) = %d", got)
	}
}

func TestUnknownRouteAndWrongMethod(t *testing.T) {
	server, _ := newServer(t)

	if rec := do(t, server, http.MethodGet, "/api/nothing", ""); rec.Code != http.StatusNotFound {
		t.Errorf("an unknown route answered %d", rec.Code)
	}
	if rec := do(t, server, http.MethodPost, "/api/lots", `{}`); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST on a listing answered %d", rec.Code)
	}
}

func TestListShapesAreAlwaysArrays(t *testing.T) {
	server, _ := newServer(t)

	// The readings of a room start out empty and still have to render as an array.
	rec := do(t, server, http.MethodGet, "/api/rooms/"+seed.ForceRoomID+"/readings", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET the readings answered %d", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, `"items":[]`) {
		t.Errorf("empty readings rendered as %s", body)
	}

	// So does the layout of a room that holds nothing.
	second := do(t, server, http.MethodGet, "/api/rooms/"+seed.EmptyRoomID+"/layout", "")
	if body := second.Body.String(); !strings.Contains(body, `"trays":[]`) {
		t.Errorf("an empty layout rendered as %s", body)
	}
}

// itoa renders a whole number for a path.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	digits := [20]byte{}
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return sign + string(digits[i:])
}
