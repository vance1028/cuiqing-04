// Package api exposes the egg station over HTTP.
//
// The keeper of a request is read off the X-Keeper header and put on the request
// context, which is what the write routes read it back off. A write without that
// header is refused rather than booked to nobody; reading is open.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"cuiqing/internal/card"
	"cuiqing/internal/chill"
	"cuiqing/internal/errs"
	"cuiqing/internal/force"
	"cuiqing/internal/hatch"
	"cuiqing/internal/model"
	"cuiqing/internal/place"
	"cuiqing/internal/probe"
	"cuiqing/internal/report"
	"cuiqing/internal/store"
	"cuiqing/internal/sweep"
)

// KeeperHeader is the header the keeper of a request rides in on.
const KeeperHeader = "X-Keeper"

// keeperKey is the key the keeper of a request sits under on its context.
type keeperKey struct{}

// WithKeeper hands back a context that carries who is making the change.
func WithKeeper(ctx context.Context, keeper string) context.Context {
	return context.WithValue(ctx, keeperKey{}, keeper)
}

// KeeperOf reads who is making the change off a context.
func KeeperOf(ctx context.Context) (string, error) {
	if ctx == nil {
		return "", errs.New(errs.CodeNoKeeper, "no context was handed in")
	}
	keeper, ok := ctx.Value(keeperKey{}).(string)
	if !ok || keeper == "" {
		return "", errs.New(errs.CodeNoKeeper, "the context carries no keeper")
	}
	return keeper, nil
}

// Deps are the services the HTTP layer talks to.
type Deps struct {
	Store  *store.Store
	Chill  *chill.Service
	Place  *place.Service
	Card   *card.Service
	Hatch  *hatch.Service
	Probe  *probe.Service
	Sweep  *sweep.Service
	Report *report.Service
	Logger *log.Logger
}

// Server is the cuiqing HTTP handler.
type Server struct {
	deps Deps
	mux  *http.ServeMux
}

// NewServer wires the routes.
func NewServer(deps Deps) *Server {
	s := &Server{deps: deps, mux: http.NewServeMux()}
	s.routes()
	return s
}

// ServeHTTP implements http.Handler and turns panics into 500 responses.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if rec := recover(); rec != nil {
			if s.deps.Logger != nil {
				s.deps.Logger.Printf("panic serving %s %s: %v", r.Method, r.URL.Path, rec)
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"code":   string(errs.CodeShedBusy),
				"detail": "internal error",
			})
		}
	}()
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.healthz)

	s.mux.HandleFunc("GET /api/lots", s.listLots)
	s.mux.HandleFunc("GET /api/lots/{id}", s.getLot)
	s.mux.HandleFunc("GET /api/lots/{id}/card", s.getCard)
	s.mux.HandleFunc("GET /api/lots/{id}/chill", s.getChill)
	s.mux.HandleFunc("GET /api/lots/{id}/hatch", s.getHatch)
	s.mux.HandleFunc("POST /api/lots/{id}/state", s.setState)
	s.mux.HandleFunc("POST /api/lots/{id}/chill", s.setChill)
	s.mux.HandleFunc("POST /api/lots/{id}/acid", s.setAcid)
	s.mux.HandleFunc("POST /api/lots/{id}/room", s.moveLot)
	s.mux.HandleFunc("POST /api/lots/{id}/day", s.setDay)

	s.mux.HandleFunc("GET /api/rooms", s.listRooms)
	s.mux.HandleFunc("GET /api/rooms/{id}", s.getRoom)
	s.mux.HandleFunc("GET /api/rooms/{id}/layout", s.getLayout)
	s.mux.HandleFunc("GET /api/rooms/{id}/reading", s.getReading)
	s.mux.HandleFunc("GET /api/rooms/{id}/readings", s.listReadings)

	s.mux.HandleFunc("GET /api/schedule", s.schedule)
	s.mux.HandleFunc("GET /api/schedule/{day}", s.scheduleDay)
	s.mux.HandleFunc("GET /api/light/{hour}", s.light)

	s.mux.HandleFunc("GET /api/report/overview", s.overview)
	s.mux.HandleFunc("GET /api/report/lots", s.reportLots)
	s.mux.HandleFunc("GET /api/report/cards", s.reportCards)
	s.mux.HandleFunc("GET /api/report/baths", s.reportBaths)
	s.mux.HandleFunc("GET /api/report/chill", s.reportChill)
	s.mux.HandleFunc("GET /api/report/rooms", s.reportRooms)
	s.mux.HandleFunc("GET /api/report/hatch", s.reportHatch)
	s.mux.HandleFunc("GET /api/report/bands", s.reportBands)
	s.mux.HandleFunc("GET /api/report/varieties", s.reportVarieties)
	s.mux.HandleFunc("GET /api/report/states", s.reportStates)
	s.mux.HandleFunc("GET /api/report/worst", s.reportWorst)
	s.mux.HandleFunc("GET /api/report/climate", s.reportClimate)
	s.mux.HandleFunc("GET /api/report/sweep", s.reportSweep)
	s.mux.HandleFunc("POST /api/report/sweep", s.runSweep)
}

// keeperContext puts the keeper of a request on its context.
func (s *Server) keeperContext(r *http.Request) (*http.Request, error) {
	keeper := r.Header.Get(KeeperHeader)
	if keeper == "" {
		return nil, errs.New(errs.CodeNoKeeper,
			"the request carries no %s header", KeeperHeader)
	}
	return r.WithContext(WithKeeper(r.Context(), keeper)), nil
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (s *Server) listLots(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	items := s.deps.Store.ListLots(store.LotFilter{
		State:   model.LotState(q.Get("state")),
		RoomID:  q.Get("room_id"),
		Variety: q.Get("variety"),
		Acided:  q.Get("acided"),
	})
	views := make([]LotView, 0, len(items))
	for _, lot := range items {
		views = append(views, lotView(lot))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": views, "count": len(views)})
}

func (s *Server) getLot(w http.ResponseWriter, r *http.Request) {
	lot, err := s.deps.Store.Lot(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, lotView(lot))
}

func (s *Server) getCard(w http.ResponseWriter, r *http.Request) {
	one, err := s.deps.Card.Of(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, one)
}

func (s *Server) getChill(w http.ResponseWriter, r *http.Request) {
	verdict, err := s.deps.Chill.Of(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, verdict)
}

func (s *Server) getHatch(w http.ResponseWriter, r *http.Request) {
	row, err := s.deps.Hatch.Of(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, row)
}

func (s *Server) setState(w http.ResponseWriter, r *http.Request) {
	authed, err := s.keeperContext(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var req struct {
		State string `json:"state"`
	}
	if err := decode(authed, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := s.deps.Store.SetLotState(r.PathValue("id"), model.LotState(req.State)); err != nil {
		writeError(w, err)
		return
	}
	lot, err := s.deps.Store.Lot(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, lotView(lot))
}

func (s *Server) setChill(w http.ResponseWriter, r *http.Request) {
	authed, err := s.keeperContext(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var req struct {
		Days     int `json:"days"`
		TempDeci int `json:"temp_deci"`
	}
	if err := decode(authed, &req); err != nil {
		writeError(w, err)
		return
	}
	chilled := model.Chill{Days: req.Days, TempDeci: req.TempDeci}
	if err := s.deps.Store.SetChill(r.PathValue("id"), chilled); err != nil {
		writeError(w, err)
		return
	}
	verdict, err := s.deps.Chill.Of(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, verdict)
}

func (s *Server) setAcid(w http.ResponseWriter, r *http.Request) {
	authed, err := s.keeperContext(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var req struct {
		Minutes  int  `json:"minutes"`
		Gravity  int  `json:"gravity"`
		TempDeci int  `json:"temp_deci"`
		Clear    bool `json:"clear"`
	}
	if err := decode(authed, &req); err != nil {
		writeError(w, err)
		return
	}
	var bath *model.Acid
	if !req.Clear {
		bath = &model.Acid{
			Minutes:  req.Minutes,
			Gravity:  req.Gravity,
			TempDeci: req.TempDeci,
		}
	}
	if err := s.deps.Store.SetAcid(r.PathValue("id"), bath); err != nil {
		writeError(w, err)
		return
	}
	one, err := s.deps.Card.Of(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, one)
}

func (s *Server) moveLot(w http.ResponseWriter, r *http.Request) {
	authed, err := s.keeperContext(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var req struct {
		RoomID string `json:"room_id"`
	}
	if err := decode(authed, &req); err != nil {
		writeError(w, err)
		return
	}
	layout, err := s.deps.Place.Move(r.PathValue("id"), req.RoomID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, layout)
}

func (s *Server) setDay(w http.ResponseWriter, r *http.Request) {
	authed, err := s.keeperContext(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var req struct {
		Day int `json:"day"`
	}
	if err := decode(authed, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := s.deps.Store.SetForceDay(r.PathValue("id"), req.Day); err != nil {
		writeError(w, err)
		return
	}
	lot, err := s.deps.Store.Lot(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, lotView(lot))
}

func (s *Server) listRooms(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	items := s.deps.Store.ListRooms(store.RoomFilter{
		Kind:   model.RoomKind(q.Get("kind")),
		Sensor: model.SensorState(q.Get("sensor")),
	})
	views := make([]RoomView, 0, len(items))
	for _, room := range items {
		views = append(views, roomView(room))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": views, "count": len(views)})
}

func (s *Server) getRoom(w http.ResponseWriter, r *http.Request) {
	room, err := s.deps.Store.Room(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, roomView(room))
}

func (s *Server) getLayout(w http.ResponseWriter, r *http.Request) {
	layout, err := s.deps.Place.Of(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, layout)
}

func (s *Server) getReading(w http.ResponseWriter, r *http.Request) {
	reading, err := s.deps.Probe.Read(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, reading)
}

func (s *Server) listReadings(w http.ResponseWriter, r *http.Request) {
	if _, err := s.deps.Store.Room(r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	items := s.deps.Report.Readings(r.PathValue("id"))
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) schedule(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.Schedule()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) scheduleDay(w http.ResponseWriter, r *http.Request) {
	day, err := strconv.Atoi(r.PathValue("day"))
	if err != nil {
		writeError(w, errs.New(errs.CodeBadRequest, "day: %q is not a number", r.PathValue("day")))
		return
	}
	step, err := force.StepAt(day)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, step)
}

func (s *Server) light(w http.ResponseWriter, r *http.Request) {
	hour, err := strconv.Atoi(r.PathValue("hour"))
	if err != nil {
		writeError(w, errs.New(errs.CodeBadRequest, "hour: %q is not a number", r.PathValue("hour")))
		return
	}
	if hour < -force.PrepHours || hour >= model.ForceDays*model.HoursPerDay {
		writeError(w, errs.New(errs.CodeBadRequest, "hour %d is not on the schedule", hour))
		return
	}
	light := force.LightAt(hour)
	writeJSON(w, http.StatusOK, LightView{
		HourOffset: hour,
		HourOfDay:  force.HourOfDay(hour),
		Light:      light,
		Label:      model.LightLabel(light),
	})
}

func (s *Server) overview(w http.ResponseWriter, _ *http.Request) {
	overview, err := s.deps.Report.Overview()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"lots":               overview.Lots,
		"sheets":             overview.Sheets,
		"eggs":               overview.Eggs,
		"chilling":           overview.Chilling,
		"forcing":            overview.Forcing,
		"greened":            overview.Greened,
		"hatched":            overview.Hatched,
		"scrapped":           overview.Scrapped,
		"bathed":             overview.Bathed,
		"chill_ready":        overview.ChillReady,
		"chilled_percent":    overview.ChilledPercent(),
		"rooms":              overview.Rooms,
		"cold_rooms":         overview.ColdRooms,
		"force_rooms":        overview.ForceRooms,
		"trays":              overview.Trays,
		"trays_used":         overview.TraysUsed,
		"tray_percent":       overview.TrayPercent(),
		"sensors_out":        overview.SensorsOut,
		"off_band":           overview.OffBand,
		"mean_hatch_percent": overview.MeanHatchPercent,
		"varieties":          overview.Varieties,
	})
}

func (s *Server) reportLots(w http.ResponseWriter, _ *http.Request) {
	items, err := s.deps.Report.Lots()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) reportCards(w http.ResponseWriter, _ *http.Request) {
	items, err := s.deps.Report.Cards()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) reportBaths(w http.ResponseWriter, _ *http.Request) {
	tally, err := s.deps.Report.BathTallies()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tally)
}

func (s *Server) reportChill(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.ChillVerdicts()
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "count": len(items), "totals": s.deps.Report.ChillTallies(),
	})
}

func (s *Server) reportRooms(w http.ResponseWriter, _ *http.Request) {
	items, err := s.deps.Report.Rooms()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) reportHatch(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.HatchRows()
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "count": len(items), "totals": s.deps.Report.HatchTotals(),
	})
}

func (s *Server) reportBands(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.HatchBands()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) reportVarieties(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.Varieties()
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "count": len(items), "hatch": s.deps.Report.HatchVarieties(),
	})
}

func (s *Server) reportStates(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.States()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) reportWorst(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.Worst()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) reportClimate(w http.ResponseWriter, r *http.Request) {
	items, err := s.deps.Report.Climate(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) reportSweep(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.deps.Report.SweepTotals())
}

func (s *Server) runSweep(w http.ResponseWriter, r *http.Request) {
	authed, err := s.keeperContext(r)
	if err != nil {
		writeError(w, err)
		return
	}
	round, err := s.deps.Report.Round(authed.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, round)
}

func decode(r *http.Request, target any) error {
	if r.Body == nil {
		return errs.New(errs.CodeBadRequest, "decode body: empty body")
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		return errs.New(errs.CodeBadRequest, "decode body: %v", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, err error) {
	writeJSON(w, StatusFor(err), map[string]string{
		"code":   string(errs.CodeOf(err)),
		"detail": err.Error(),
	})
}

// StatusFor maps a failure onto an HTTP status code.
func StatusFor(err error) int {
	switch {
	case err == nil:
		return http.StatusOK

	case errors.Is(err, errs.LotNotFound),
		errors.Is(err, errs.RoomNotFound):
		return http.StatusNotFound

	case errors.Is(err, errs.NoKeeper):
		return http.StatusUnauthorized

	case errors.Is(err, errs.LotBusy):
		return http.StatusConflict

	case errors.Is(err, errs.LotScrapped),
		errors.Is(err, errs.LotIdle),
		errors.Is(err, errs.RoomWrongUse),
		errors.Is(err, errs.RoomFull),
		errors.Is(err, errs.ChillShort),
		errors.Is(err, errs.ChillLong),
		errors.Is(err, errs.ChillWarm),
		errors.Is(err, errs.TempOutOfBand),
		errors.Is(err, errs.HumidityOutOfBand),
		errors.Is(err, errs.AcidMissing):
		return http.StatusUnprocessableEntity

	case errors.Is(err, errs.BadRequest):
		return http.StatusBadRequest
	case errors.Is(err, errs.Cancelled):
		return http.StatusRequestTimeout
	case errors.Is(err, errs.SensorBusy),
		errors.Is(err, errs.SensorGone),
		errors.Is(err, errs.ShedBusy):
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}
