// Command cuiqing runs the cold storage and forcing workshop of a silkworm egg
// station.
//
// Eggs arrive as lots and are held cold to hold them back; some are given an acid
// bath; then they are forced, which is ten or so days in a warm room on a rising
// temperature schedule with the lamps on eighteen hours a day, until the eggs turn
// blue green and hatch. The workshop tracks the cold storage of every lot, lays the
// lots out into trays, reads the room sensors and adds up how the lots hatched.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cuiqing/internal/api"
	"cuiqing/internal/card"
	"cuiqing/internal/chill"
	"cuiqing/internal/errs"
	"cuiqing/internal/force"
	"cuiqing/internal/hatch"
	"cuiqing/internal/model"
	"cuiqing/internal/place"
	"cuiqing/internal/probe"
	"cuiqing/internal/report"
	"cuiqing/internal/seed"
	"cuiqing/internal/store"
	"cuiqing/internal/sweep"
)

// version is the build identity reported by the version subcommand.
const version = "cuiqing 0.6.0"

const usage = `cuiqing - 蚕种冷藏催青工作台

usage: cuiqing <command> [flags]

commands:
  overview    print the whole station on one screen
  lots        print one line per lot
  rooms       print how full every room is
  cards       print the card of every lot
  chill       print the cold storage verdict of every lot
  schedule    print the forcing schedule
  light       print the lighting day
  layout      print the tray layout of one room
  climate     read the sensor of every room
  sweep       walk every room in one round
  hatch       print how every hatched lot did
  bands       print how many lots fall into each hatch grade
  varieties   print one line per variety
  states      print how many lots sit in each state
  worst       print the hatched lots that graded below good
  serve       run the HTTP API
  version     print the build identity
  help        print this text

flags:
  layout -room <id>     which room to lay out (default the first forcing room)
  light  -hour <n>      which hour of the schedule to print, may be negative
  serve  -addr <addr>   listen address (default 127.0.0.1:8800)
`

// app bundles the service graph.
type app struct {
	store  *store.Store
	chill  *chill.Service
	place  *place.Service
	card   *card.Service
	hatch  *hatch.Service
	probe  *probe.Service
	sweep  *sweep.Service
	report *report.Service
	out    io.Writer
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "cuiqing:", err)
		os.Exit(exitCode(err))
	}
}

// exitCode maps a failure onto a process exit code.
func exitCode(err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errs.ShedBusy):
		return 4
	case errors.Is(err, errs.Cancelled),
		errors.Is(err, context.Canceled),
		errors.Is(err, context.DeadlineExceeded):
		return 3
	case errors.Is(err, errs.BadRequest):
		return 2
	default:
		return 1
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(out, usage)
		return nil
	}

	command, rest := args[0], args[1:]
	switch command {
	case "version":
		fmt.Fprintln(out, version)
		return nil
	case "help", "-h", "--help":
		fmt.Fprint(out, usage)
		return nil
	}

	application, err := newApp(out)
	if err != nil {
		return err
	}

	switch command {
	case "overview":
		return application.overview()
	case "lots":
		return application.lots()
	case "rooms":
		return application.rooms()
	case "cards":
		return application.cards()
	case "chill":
		return application.chilled()
	case "schedule":
		return application.schedule()
	case "light":
		return application.light(rest)
	case "layout":
		return application.layout(rest)
	case "climate":
		return application.climate()
	case "sweep":
		return application.walk()
	case "hatch":
		return application.hatched()
	case "bands":
		return application.bands()
	case "varieties":
		return application.varieties()
	case "states":
		return application.states()
	case "worst":
		return application.worst()
	case "serve":
		return application.serve(rest)
	default:
		fmt.Fprint(out, usage)
		return errs.New(errs.CodeBadRequest, "unknown command %q", command)
	}
}

// newApp builds the service graph and loads the demo data set.
func newApp(out io.Writer) (*app, error) {
	st := store.New()
	if err := seed.Load(st); err != nil {
		return nil, err
	}
	chills := chill.New(st)
	places := place.New(st)
	cards := card.New(st, chills)
	hatches := hatch.New(st)
	probes := probe.New(st)
	sweeps := sweep.New(st, probes)
	return &app{
		store:  st,
		chill:  chills,
		place:  places,
		card:   cards,
		hatch:  hatches,
		probe:  probes,
		sweep:  sweeps,
		report: report.New(st, chills, places, cards, hatches, probes, sweeps),
		out:    out,
	}, nil
}

func (a *app) overview() error {
	overview, err := a.report.Overview()
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "蚕种 %d 批，%d 张，%d 卵，品种 %d 个\n",
		overview.Lots, overview.Sheets, overview.Eggs, overview.Varieties)
	fmt.Fprintf(a.out, "冷藏 %d 批（%d%%），催青 %d 批，转青 %d 批，孵化 %d 批，淘汰 %d 批\n",
		overview.Chilling, overview.ChilledPercent(), overview.Forcing,
		overview.Greened, overview.Hatched, overview.Scrapped)
	fmt.Fprintf(a.out, "浸酸 %d 批，冷藏合格 %d 批\n", overview.Bathed, overview.ChillReady)
	fmt.Fprintf(a.out, "房间 %d 间（冷库 %d，催青室 %d），蚕种框 %d/%d（%d%%）\n",
		overview.Rooms, overview.ColdRooms, overview.ForceRooms,
		overview.TraysUsed, overview.Trays, overview.TrayPercent())
	fmt.Fprintf(a.out, "传感器失联 %d 间，越限 %d 间，平均孵化率 %d%%\n",
		overview.SensorsOut, overview.OffBand, overview.MeanHatchPercent)
	return nil
}

func (a *app) lots() error {
	rows, err := a.report.Lots()
	if err != nil {
		return err
	}
	for _, row := range rows {
		fmt.Fprintf(a.out, "%s %s %s %d 张 %s 冷藏 %d 天 %s %s 第 %d 日 %d%%\n",
			row.LotID, row.Name, row.Variety, row.Sheets, row.StateLabel,
			row.ChilledDays, ready(row.ChillReady), row.BathLabel,
			row.ForceDay, row.Progress)
	}
	fmt.Fprintf(a.out, "合计 %d 批\n", len(rows))
	return nil
}

// ready renders whether a lot's cold storage passed.
func ready(ok bool) string {
	if ok {
		return "合格"
	}
	return "不合格"
}

func (a *app) rooms() error {
	rows, err := a.report.Rooms()
	if err != nil {
		return err
	}
	for _, row := range rows {
		fmt.Fprintf(a.out, "%s %s %s 蚕种 %d 批 %d 张 框 %d/%d（%d%%）覆盖 %d 张%s\n",
			row.RoomID, row.Name, model.RoomKindLabel(row.Kind), row.Lots, row.Sheets,
			row.Trays, row.TraysAvailable, row.FullPercent, row.Covered, over(row.Over))
	}
	fmt.Fprintf(a.out, "合计 %d 间\n", len(rows))
	return nil
}

// over renders whether a layout needs more trays than the room has.
func over(yes bool) string {
	if yes {
		return " 超容"
	}
	return ""
}

func (a *app) cards() error {
	cards, err := a.report.Cards()
	if err != nil {
		return err
	}
	for _, one := range cards {
		fmt.Fprintf(a.out, "%s %s %s %d 张 %s\n",
			one.LotID, one.Name, one.Variety, one.Sheets, one.StateLabel)
		fmt.Fprintf(a.out, "    %s\n", one.Bath.Label)
		fmt.Fprintf(a.out, "    %s\n", one.Chill.Note)
		if one.ForceDay > 0 {
			fmt.Fprintf(a.out, "    催青第 %d 日 %s 第 %d 层 余 %d 日 %d%%\n",
				one.ForceDay, one.StageLabel, one.Shelf, one.DaysLeft, one.Progress)
		}
		if one.HatchPercent > 0 {
			fmt.Fprintf(a.out, "    孵化 %d%%（%s）转青 %d%%\n",
				one.HatchPercent, one.HatchBand, one.GreenPercent)
		}
	}
	fmt.Fprintf(a.out, "合计 %d 张卡\n", len(cards))
	return nil
}

func (a *app) chilled() error {
	verdicts := a.report.ChillVerdicts()
	for _, verdict := range verdicts {
		fmt.Fprintf(a.out, "%s %d 天 %s %s\n",
			verdict.LotID, verdict.Days, verdict.TempLabel, verdict.Note)
	}
	totals := a.report.ChillTallies()
	fmt.Fprintf(a.out, "合计 %d 批：合格 %d，不足 %d，超期 %d，越温 %d，累计 %d 天\n",
		totals.Lots, totals.Ready, totals.Short, totals.Long, totals.Warm, totals.Days)
	return nil
}

func (a *app) schedule() error {
	steps := a.report.Schedule()
	for _, step := range steps {
		fmt.Fprintf(a.out, "第 %d 日 %s %s 湿度 %d%% 第 %d 层 明 %d 小时\n",
			step.Day, step.StageLabel, step.TargetTempLabel,
			step.TargetHumidity, step.Shelf, step.LitHours)
	}
	fmt.Fprintf(a.out, "合计 %d 日\n", len(steps))
	return nil
}

func (a *app) light(args []string) error {
	fs := flag.NewFlagSet("light", flag.ContinueOnError)
	fs.SetOutput(a.out)
	hour := fs.Int("hour", 0, "which hour of the schedule to print")
	if err := fs.Parse(args); err != nil {
		return errs.New(errs.CodeBadRequest, "light: %v", err)
	}
	if *hour < -force.PrepHours || *hour >= model.ForceDays*model.HoursPerDay {
		return errs.New(errs.CodeBadRequest, "hour %d is not on the schedule", *hour)
	}
	one := force.LightAt(*hour)
	fmt.Fprintf(a.out, "第 %d 小时（当日第 %d 小时）%s\n",
		*hour, force.HourOfDay(*hour), model.LightLabel(one))
	lit := force.LightHoursIn(0, model.HoursPerDay)
	fmt.Fprintf(a.out, "一昼夜 %d 小时：明 %d 小时，暗 %d 小时\n",
		model.HoursPerDay, lit, model.HoursPerDay-lit)
	return nil
}

func (a *app) layout(args []string) error {
	fs := flag.NewFlagSet("layout", flag.ContinueOnError)
	fs.SetOutput(a.out)
	room := fs.String("room", seed.ForceRoomID, "which room to lay out")
	if err := fs.Parse(args); err != nil {
		return errs.New(errs.CodeBadRequest, "layout: %v", err)
	}
	layout, err := a.report.Layout(*room)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "%s %s 每框 %d 张，共 %d 框\n",
		layout.RoomID, layout.Name, layout.SheetsPerTray, layout.TraysAvailable)
	for _, tray := range layout.Trays {
		fmt.Fprintf(a.out, "  第 %d 框 %s %d 张 第 %d 层\n",
			tray.Index, tray.LotID, tray.Sheets, tray.Shelf)
	}
	fmt.Fprintf(a.out, "蚕种 %d 批 %d 张，装框 %d 个覆盖 %d 张，缺 %d 张\n",
		layout.Lots, layout.Sheets, len(layout.Trays), layout.Covered, layout.Missing())
	return nil
}

func (a *app) climate() error {
	rows, err := a.report.Climate(context.Background())
	if err != nil {
		return err
	}
	for _, row := range rows {
		if row.Code != "" {
			fmt.Fprintf(a.out, "%s %s 读数失败 %s（%d 次尝试）\n",
				row.RoomID, row.Name, row.Code, row.Tries)
			continue
		}
		fmt.Fprintf(a.out, "%s %s %s 湿度 %d%%（%d 次尝试）\n",
			row.RoomID, row.Name, row.TempLabel, row.HumidityPercent, row.Tries)
	}
	fmt.Fprintf(a.out, "合计 %d 间\n", len(rows))
	return nil
}

func (a *app) walk() error {
	round, err := a.report.Round(context.Background())
	if err != nil {
		return err
	}
	for _, one := range round.Rooms {
		if one.Skipped {
			fmt.Fprintf(a.out, "%s %s 空置，跳过\n", one.RoomID, one.Name)
			continue
		}
		if one.Code != "" {
			fmt.Fprintf(a.out, "%s %s 失败 %s\n", one.RoomID, one.Name, one.Code)
			continue
		}
		fmt.Fprintf(a.out, "%s %s %s 湿度 %d%% 偏差 %d 蚕种 %d 批 %d 张 %s\n",
			one.RoomID, one.Name, one.TempLabel, one.HumidityPercent,
			one.OffTarget, one.Lots, one.Sheets, target(one.OnTarget))
	}
	fmt.Fprintf(a.out, "巡检 %d 间，跳过 %d 间，失败 %d 间，越限 %d 间，蚕种 %d 批 %d 张\n",
		round.Looked, round.Skipped, round.Failed, round.OffTarget,
		round.Lots, round.Sheets)
	return nil
}

// target renders whether a room is close enough to what the schedule asks for.
func target(ok bool) string {
	if ok {
		return "达标"
	}
	return "越限"
}

func (a *app) hatched() error {
	rows := a.report.HatchRows()
	for _, row := range rows {
		fmt.Fprintf(a.out, "%s %s %s %d 张 孵化 %d%%（%s）转青 %d%% %d 头\n",
			row.LotID, row.Name, row.Variety, row.Sheets,
			row.HatchPercent, row.Band, row.GreenPercent, row.Hatched)
	}
	totals := a.report.HatchTotals()
	fmt.Fprintf(a.out, "合计 %d 批 %d 张 %d 卵，孵出 %d 头，平均 %d%%，优 %d，差 %d\n",
		totals.Lots, totals.Sheets, totals.Eggs, totals.Hatched,
		totals.MeanHatchPercent, totals.Good, totals.Poor)
	return nil
}

func (a *app) bands() error {
	for _, band := range a.report.HatchBands() {
		fmt.Fprintf(a.out, "%s %s %d 批 %d 张\n", band.Name, band.Label, band.Lots, band.Sheets)
	}
	return nil
}

func (a *app) varieties() error {
	for _, row := range a.report.Varieties() {
		fmt.Fprintf(a.out, "%s %d 批 %d 张 浸酸 %d 批 孵化 %d 批\n",
			row.Variety, row.Lots, row.Sheets, row.Bathed, row.Hatched)
	}
	for _, row := range a.report.HatchVarieties() {
		fmt.Fprintf(a.out, "%s 平均孵化 %d%% 最好 %s\n",
			row.Variety, row.MeanHatchPercent, row.BestLotID)
	}
	return nil
}

func (a *app) states() error {
	for _, row := range a.report.States() {
		fmt.Fprintf(a.out, "%s %s %d 批 %d 张\n", row.State, row.Label, row.Lots, row.Sheets)
	}
	return nil
}

func (a *app) worst() error {
	rows := a.report.Worst()
	for _, row := range rows {
		fmt.Fprintf(a.out, "%s %s 孵化 %d%%（%s）\n",
			row.LotID, row.Name, row.HatchPercent, row.Band)
	}
	fmt.Fprintf(a.out, "合计 %d 批低于 %d%%\n", len(rows), model.HatchGood)
	return nil
}

// handler builds the HTTP handler of the service.
func (a *app) handler(logger *log.Logger) http.Handler {
	return api.NewServer(api.Deps{
		Store:  a.store,
		Chill:  a.chill,
		Place:  a.place,
		Card:   a.card,
		Hatch:  a.hatch,
		Probe:  a.probe,
		Sweep:  a.sweep,
		Report: a.report,
		Logger: logger,
	})
}

func (a *app) serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(a.out)
	addr := fs.String("addr", "127.0.0.1:8800", "listen address")
	if err := fs.Parse(args); err != nil {
		return errs.New(errs.CodeBadRequest, "serve: %v", err)
	}

	logger := log.New(os.Stderr, "cuiqing ", log.LstdFlags)
	server := &http.Server{
		Addr:              *addr,
		Handler:           a.handler(logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		logger.Printf("listening on %s", *addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}
