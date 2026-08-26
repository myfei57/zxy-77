package console

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/myfei57/zxy-77/internal/crane"
	"github.com/myfei57/zxy-77/internal/hoist"
	"github.com/myfei57/zxy-77/internal/limit"
	"github.com/myfei57/zxy-77/internal/ns"
	"github.com/myfei57/zxy-77/internal/slew"
	"github.com/myfei57/zxy-77/internal/store"
	"github.com/myfei57/zxy-77/internal/trolley"
	"github.com/myfei57/zxy-77/internal/wind"
	"github.com/myfei57/zxy-77/internal/zone"
)

const safeSeparation = 12.0

type response struct {
	OK    bool        `json:"ok"`
	Error string      `json:"error,omitempty"`
	Data  interface{} `json:"data,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, payload response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeErr(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, response{OK: false, Error: message})
}

func (cs *Console) routes() http.Handler {
	r := chi.NewRouter()
	r.Route("/api", func(r chi.Router) {
		r.Get("/state", cs.handleState)
		r.Get("/zone/state", cs.handleZoneState)
		r.Post("/zone/occupy", cs.handleZoneOccupy)
		r.Post("/zone/vacate", cs.handleZoneVacate)
		r.Post("/zone/clear", cs.handleZoneClear)
		r.Get("/cluster/survey", cs.handleClusterSurvey)
		r.Post("/cluster/survey", cs.handleClusterSurveyPost)
		r.Post("/slew/start", cs.handleSlewStart)
		r.Post("/slew/stop", cs.handleSlewStop)
		r.Post("/wind/alarm", cs.handleWindAlarm)
		r.Post("/wind/clear", cs.handleWindClear)
		r.Post("/crane/command", cs.handleCraneCommand)
		r.Get("/crane/state", cs.handleCraneState)
		r.Get("/crane/load", cs.handleCraneLoad)
		r.Post("/crane/reset", cs.handleCraneReset)
		r.Get("/trolley/state", cs.handleTrolleyState)
		r.Get("/hoist/state", cs.handleHoistState)
		r.Get("/limit/state", cs.handleLimitState)
		r.Post("/limit/check", cs.handleLimitCheck)
		r.Post("/slew/target", cs.handleSlewTarget)
		r.Post("/hoist/payout", cs.handleHoistPayout)
		r.Post("/hoist/feedback", cs.handleHoistFeedback)
		r.Post("/hoist/release", cs.handleHoistRelease)
		r.Post("/hoist/stop", cs.handleHoistStop)
		r.Post("/trolley/resume", cs.handleTrolleyResume)
		r.Get("/config", cs.handleConfig)
		r.Post("/config", cs.handleConfigSave)
		r.Get("/audit", cs.handleAudit)
	})
	if cs.webRoot != "" {
		r.Handle("/*", cs.StaticHandler())
	} else {
		r.Handle("/*", http.NotFoundHandler())
	}
	return r
}

type zoneView struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Boundary  []ns.Point `json:"boundary"`
	Revision  uint64     `json:"revision"`
	Durable   bool       `json:"durable"`
	Occupants []string   `json:"occupants"`
	Conflict  bool       `json:"conflict"`
	Latch     bool       `json:"latch"`
	Coverage  zone.Coverage `json:"coverage"`
	Occupied  map[string]bool `json:"occupied"`
	Registrations int        `json:"registrations"`
	BoundaryArea  float64     `json:"boundary_area"`
	OccupantCount int         `json:"occupant_count"`
	Separation    zone.DistanceReport `json:"separation"`
	LatestRegistrationSeq uint64 `json:"latest_registration_seq"`
	LatchGeneration       uint64 `json:"latch_generation"`
	PendingReleases       []zone.ReleaseEntry `json:"pending_releases"`
	OccupancyVersion     uint64 `json:"occupancy_version"`
}

func (cs *Console) zoneView() zoneView {
	coverage := zone.CoverageCheck(cs.Zone, cs.Cluster.CurrentPositions())
	occupied := make(map[string]bool)
	for _, id := range zone.OccupantsSnapshot(cs.Zone) {
		occupied[id] = cs.Zone.OccupiedBy(id)
	}
	occupantCount := cs.Zone.OccupantCount()
	separation, _ := zone.Separation(cs.Zone, cs.Cluster.BaselinePositions())
	return zoneView{
		ID:        cs.Zone.ID,
		Name:      cs.Zone.Name,
		Boundary:  cs.Zone.BoundaryCopy(),
		Revision:  cs.Zone.DurableRevision(),
		Durable:   cs.Zone.IsDurable(),
		Occupants: zone.OccupantsSnapshot(cs.Zone),
		Conflict:  cs.Zone.IsConflict(),
		Latch:     zone.IsLatched(cs.Zone),
		Coverage:  coverage,
		Occupied:  occupied,
		Registrations: zone.RegistrationCount(cs.Zone),
		BoundaryArea:  zone.BoundaryArea(cs.Zone),
		OccupantCount: occupantCount,
		Separation:    separation,
		LatestRegistrationSeq: zone.LatestRegistrationSeq(cs.Zone),
		LatchGeneration: zone.LatchGeneration(cs.Zone),
		PendingReleases: zone.PendingReleases(cs.Zone),
		OccupancyVersion: zone.OccupancyVersion(cs.Zone),
	}
}

func (cs *Console) handleState(w http.ResponseWriter, r *http.Request) {
	storeSize, _ := store.Size(cs.Store)
	storeKeys, _ := store.Count(cs.Store)
	alarmCount := cs.Audit.CountByAction("wind-alarm") + cs.Audit.CountByAction("zone-conflict")
	latestWindStop := cs.Audit.Latest("wind-slew-stop")
	writeJSON(w, http.StatusOK, response{OK: true, Data: map[string]interface{}{
		"zone":    cs.zoneView(),
		"slew":    slewView(cs),
		"trolley": trolleyView(cs),
		"hoist":   hoistView(cs),
		"wind":    windView(cs),
		"limit":   limitView(cs),
		"cluster": clusterView(cs),
		"crane":   craneView(cs),
		"audit":   cs.Audit.Count(),
		"alarms":  alarmCount,
		"store":   map[string]interface{}{"keys": storeKeys, "bytes": storeSize},
		"audit_capacity": cs.Audit.Capacity(),
		"latest_wind_stop": latestWindStop,
	}})
}

func slewView(cs *Console) map[string]interface{} {
	return map[string]interface{}{
		"angle":      cs.Slew.AngleNow(),
		"moving":     cs.Slew.IsMoving(),
		"stopped":    cs.Slew.IsStopped(),
		"wind_held":  cs.Slew.HeldByWind(),
		"latch_held": cs.Slew.HeldByLatch(),
		"stop_count":        cs.Slew.StopCountNow(),
		"last_stop_sequence": cs.Slew.LastStopSequenceNow(),
		"stop_reason":       slew.StopReason(cs.Slew, "slew"),
		"axis_stopped": map[string]bool{
			"slew": slew.IsAxisStopped(cs.Slew, "slew"),
		},
		"ramp_target":   cs.Ramp.TargetNow(),
		"ramp_velocity": cs.Ramp.VelocityNow(),
	}
}

func trolleyView(cs *Console) map[string]interface{} {
	return map[string]interface{}{
		"position": cs.Trolley.PositionNow(),
		"moving":   cs.Trolley.IsMoving(),
		"last_speed": cs.Speedo.LastSpeed(),
	}
}

func hoistView(cs *Console) map[string]interface{} {
	return map[string]interface{}{
		"hook_lowered":   cs.Hoist.HookLowered(),
		"brake_engaged":  cs.Hoist.BrakeOn(),
		"moving":         cs.Hoist.IsMoving(),
		"drum_layers":    cs.Drum.LayerCount(),
		"cable_height":   cs.Drum.HeightFromCable(cs.Drum.WoundTotal()),
		"feedback_speed": cs.Feedback.SpeedNow(),
	}
}

func windView(cs *Console) map[string]interface{} {
	return map[string]interface{}{
		"level":        cs.Wind.CurrentLevel(),
		"active":       cs.Wind.IsActive(),
		"latch":        cs.Wind.IsLatched(),
		"gust_peak":    cs.Gust.Peak(),
		"gust_samples": cs.Gust.Samples(),
		"alarm_sequence": cs.Wind.AlarmSequence(),
		"level_history":  cs.Wind.History(),
		"generation":     cs.Wind.GenerationNow(),
	}
}

func limitView(cs *Console) map[string]interface{} {
	return map[string]interface{}{
		"tripped": map[string]bool{
			"slew":    isTripped(cs, "slew"),
			"trolley": isTripped(cs, "trolley"),
			"hoist":   isTripped(cs, "hoist"),
		},
		"stopped": map[string]bool{
			"slew":    isStopped(cs, "slew"),
			"trolley": isStopped(cs, "trolley"),
			"hoist":   isStopped(cs, "hoist"),
		},
		"latch": limitIsLatched(cs),
		"generation": limit.GenerationNow(cs.Limit),
	}
}

func isTripped(cs *Console, axis string) bool {
	return cs.Limit != nil && limit.IsTripped(cs.Limit, axis)
}

func isStopped(cs *Console, axis string) bool {
	return cs.Limit != nil && limit.IsStopped(cs.Limit, axis)
}

func limitIsLatched(cs *Console) bool {
	if cs.Limit == nil {
		return false
	}
	return limit.IsLatched(cs.Limit)
}

func clusterView(cs *Console) map[string]interface{} {
	current := make(map[string]ns.Point)
	releaseCounts := make(map[string]int)
	for id := range cs.Cluster.CurrentPositions() {
		if position, ok := cs.Cluster.CurrentPosition(id); ok {
			current[id] = position
		}
		releaseCounts[id] = cs.Cluster.ReleaseCount(id)
	}
	return map[string]interface{}{
		"positions": current,
		"baseline":  cs.Cluster.BaselinePositions(),
		"revision":  cs.Cluster.RevisionNow(),
		"baseline_revision": cs.Cluster.BaselineRevision(),
		"released":  cs.Cluster.ReleasedSnapshot(),
		"release_generation": cs.Cluster.ReleaseGenerationNow(),
		"release_counts": releaseCounts,
		"release_ledger": cs.Cluster.ReleaseLedgerNow(),
		"nearest_pair": nearestPairView(cs),
		"fleet_center": cs.Cluster.FleetCenter(),
		"spread":       cs.Cluster.Spread(),
	}
}

func nearestPairView(cs *Console) interface{} {
	pair, found := cs.Cluster.NearestPair()
	if !found {
		return nil
	}
	separation := ns.ComputeSeparation(pair.Line.A, pair.Line.B, safeSeparation)
	return map[string]interface{}{
		"pair":         pair,
		"center":       pair.Center(),
		"clearance":    pair.Line.DistanceTo(cs.Cluster.FleetCenter()),
		"length":       pair.Line.Length(),
		"safe_margin":  ns.SafeMargin(separation),
		"below_safe":   separation.BelowSafe,
	}
}

func craneView(cs *Console) map[string]interface{} {
	c := cs.crane("")
	if c == nil {
		return map[string]interface{}{}
	}
	return map[string]interface{}{
		"id":           c.ID,
		"last_command": c.LastCommand(),
		"stops_pending": c.StopsPending(),
		"sway_angle":   cs.Load.SwayAngle(),
		"momentum":     cs.Load.Momentum(),
		"load_height":  cs.Load.Height(),
		"command_sequence": c.CommandSequence(),
		"stop_sequence":    c.StopSequenceNow(),
		"blocked_moves":    c.BlockedMovesNow(),
	}
}

func (cs *Console) handleZoneState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, response{OK: true, Data: cs.zoneView()})
}

type occupyRequest struct {
	ZoneID  string `json:"zone_id"`
	CraneID string `json:"crane_id"`
}

func (cs *Console) handleZoneOccupy(w http.ResponseWriter, r *http.Request) {
	var req occupyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	if req.CraneID == "" {
		writeErr(w, http.StatusBadRequest, "crane_id required")
		return
	}
	zone.Occupy(cs.Zone, req.CraneID)
	if err := zone.Persist(cs.Zone, cs.Store); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	conflicts, mismatches := cs.Cluster.CheckConflicts(cs.Zone, safeSeparation)
	if len(conflicts) > 0 {
		zone.RegisterConflict(cs.Zone, conflicts[0].CraneIDs)
		zone.Lock(cs.Zone)
		_ = zone.Persist(cs.Zone, cs.Store)
		cs.Audit.Record(req.CraneID, "zone-conflict", "pair detected")
	}
	if len(mismatches) > 0 {
		cs.Audit.Record(req.CraneID, "occupancy-reconcile", "mismatch")
	}
	writeJSON(w, http.StatusOK, response{OK: true, Data: map[string]interface{}{
		"occupants": zone.OccupantsSnapshot(cs.Zone),
		"conflicts": conflicts,
		"mismatches": mismatches,
	}})
}

func (cs *Console) handleZoneVacate(w http.ResponseWriter, r *http.Request) {
	var req occupyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	zone.Vacate(cs.Zone, req.CraneID)
	_ = zone.Persist(cs.Zone, cs.Store)
	writeJSON(w, http.StatusOK, response{OK: true, Data: zone.OccupantsSnapshot(cs.Zone)})
}

func (cs *Console) handleZoneClear(w http.ResponseWriter, r *http.Request) {
	zone.ClearConflict(cs.Zone, cs.Cluster)
	for id := range cs.Cranes {
		if cs.Cluster.IsReleased(id) {
			slew.ReleaseLatchHold(cs.Slew)
		}
	}
	_ = zone.Persist(cs.Zone, cs.Store)
	cs.Audit.Record("system", "zone-clear", cs.Zone.ID)
	writeJSON(w, http.StatusOK, response{OK: true, Data: cs.zoneView()})
}

func (cs *Console) handleClusterSurvey(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, response{OK: true, Data: clusterView(cs)})
}

type surveyRequest struct {
	Cranes map[string]ns.Point `json:"cranes"`
}

func (cs *Console) handleClusterSurveyPost(w http.ResponseWriter, r *http.Request) {
	var req surveyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	if err := cs.Cluster.Survey(req.Cranes); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if _, err := cs.Cluster.RefreshBaseline(cs.Store); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	cs.Audit.Record("system", "cluster-survey", "baseline refreshed")
	writeJSON(w, http.StatusOK, response{OK: true, Data: clusterView(cs)})
}

func (cs *Console) handleSlewStart(w http.ResponseWriter, r *http.Request) {
	c := cs.crane("")
	if c == nil {
		writeErr(w, http.StatusNotFound, "crane not found")
		return
	}
	if zone.IsLatched(cs.Zone) {
		writeErr(w, http.StatusConflict, "zone latch held")
		return
	}
	if err := slew.Start(cs.Slew, cs.Zone, cs.Store, cs.Audit); err != nil {
		switch {
		case errors.Is(err, slew.ErrZoneNotDurable):
			writeErr(w, http.StatusConflict, "zone state not durable")
		case errors.Is(err, slew.ErrSlewBlocked):
			writeErr(w, http.StatusConflict, "slew blocked by interlock")
		case errors.Is(err, slew.ErrSlewBusy):
			writeErr(w, http.StatusConflict, "slew already moving")
		default:
			writeErr(w, http.StatusConflict, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, response{OK: true, Data: slewView(cs)})
}

func (cs *Console) handleSlewStop(w http.ResponseWriter, r *http.Request) {
	if err := slew.Stop(cs.Slew, cs.Audit); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response{OK: true, Data: slewView(cs)})
}

type alarmRequest struct {
	Level float64 `json:"level"`
}

func (cs *Console) handleWindAlarm(w http.ResponseWriter, r *http.Request) {
	var req alarmRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	wind.SetLevel(cs.Wind, req.Level)
	cs.Gust.Observe(req.Level)
	wind.LatchLimits(cs.Wind, cs.Limit)
	if err := wind.Alarm(cs.Wind, cs.Slew, cs.Hoist, cs.Audit); err != nil {
		switch {
		case errors.Is(err, slew.ErrSlewAlreadyStopped):
			writeErr(w, http.StatusConflict, "slew already stopped")
		default:
			writeErr(w, http.StatusConflict, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, response{OK: true, Data: windView(cs)})
}

func (cs *Console) handleWindClear(w http.ResponseWriter, r *http.Request) {
	if _, err := wind.Clear(cs.Wind, cs.Limit); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	slew.ReleaseWindHold(cs.Slew)
	writeJSON(w, http.StatusOK, response{OK: true, Data: windView(cs)})
}

type commandRequest struct {
	CraneID string  `json:"crane_id"`
	Source  string  `json:"source"`
	Action  string  `json:"action"`
	Axis    string  `json:"axis"`
	Angle   float64 `json:"angle"`
}

func (cs *Console) handleCraneCommand(w http.ResponseWriter, r *http.Request) {
	var req commandRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	c := cs.crane(req.CraneID)
	if c == nil {
		writeErr(w, http.StatusNotFound, "crane not found")
		return
	}
	cmd := crane.Command{Source: req.Source, Action: req.Action, Axis: req.Axis, Angle: req.Angle}
	if req.Source == crane.SourceRemote {
		cs.ApplyRemote(c, cmd)
	} else {
		cs.ApplyCab(c, cmd)
	}
	switch cmd.Action {
	case crane.ActionSwing:
		cs.Ramp.SetTarget(cmd.Angle)
		cs.Load.Update(0.3, 0.1)
	case crane.ActionLower:
		cs.Drum.PayOut(1.5)
		cs.Load.SetVertical(8)
		_ = hoist.PersistHoist(cs.Hoist, cs.Store)
	case crane.ActionTrolley:
		cs.Speedo.Sample(cs.Trolley.PositionNow(), 0.5)
	case crane.ActionStop:
		cs.Ramp.SetTarget(0)
		cs.Load.Update(-0.2, 0.1)
	}
	if err := cs.ExecuteLast(c); err != nil {
		switch {
		case errors.Is(err, slew.ErrSlewIdle):
			writeErr(w, http.StatusConflict, "slew is idle")
		case errors.Is(err, trolley.ErrHookNotLowered):
			writeErr(w, http.StatusConflict, "hook not lowered")
		case errors.Is(err, hoist.ErrHoistBusy):
			writeErr(w, http.StatusConflict, "hoist busy")
		default:
			writeErr(w, http.StatusConflict, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, response{OK: true, Data: c.LastCommand()})
}

func (cs *Console) handleCraneState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, response{OK: true, Data: craneView(cs)})
}

func (cs *Console) handleCraneLoad(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, response{OK: true, Data: map[string]interface{}{
		"sway_angle": cs.Load.SwayAngle(),
		"momentum":   cs.Load.Momentum(),
		"height":     cs.Load.Height(),
	}})
}

func (cs *Console) handleCraneReset(w http.ResponseWriter, r *http.Request) {
	c := cs.crane("")
	if c == nil {
		writeErr(w, http.StatusNotFound, "crane not found")
		return
	}
	cs.ResetCommand(c)
	limit.ResetArbitration(cs.Limit)
	writeJSON(w, http.StatusOK, response{OK: true, Data: c.LastCommand()})
}

func (cs *Console) handleTrolleyState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, response{OK: true, Data: trolleyView(cs)})
}

func (cs *Console) handleHoistState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, response{OK: true, Data: hoistView(cs)})
}

type payoutRequest struct {
	Length float64 `json:"length"`
}

func (cs *Console) handleHoistPayout(w http.ResponseWriter, r *http.Request) {
	var req payoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	cs.Drum.PayOut(req.Length)
	writeJSON(w, http.StatusOK, response{OK: true, Data: hoistView(cs)})
}

type feedbackRequest struct {
	Speed float64 `json:"speed"`
}

func (cs *Console) handleHoistFeedback(w http.ResponseWriter, r *http.Request) {
	var req feedbackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	cs.Feedback.Confirm(req.Speed)
	if err := slew.PersistFeedback(cs.Feedback, cs.Store); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	cs.Audit.Record("crane-1", "speed-feedback", "confirmed")
	writeJSON(w, http.StatusOK, response{OK: true, Data: hoistView(cs)})
}

func (cs *Console) handleHoistRelease(w http.ResponseWriter, r *http.Request) {
	if err := hoist.ReleaseBrake(cs.Hoist, cs.Feedback); err != nil {
		switch {
		case errors.Is(err, hoist.ErrFeedbackNotConfirmed):
			writeErr(w, http.StatusConflict, "feedback not confirmed")
		default:
			writeErr(w, http.StatusConflict, err.Error())
		}
		return
	}
	_ = slew.PersistFeedback(cs.Feedback, cs.Store)
	writeJSON(w, http.StatusOK, response{OK: true, Data: hoistView(cs)})
}

func (cs *Console) handleHoistStop(w http.ResponseWriter, r *http.Request) {
	if err := hoist.Stop(cs.Hoist, cs.Audit); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	hoist.EngageBrake(cs.Hoist)
	writeJSON(w, http.StatusOK, response{OK: true, Data: hoistView(cs)})
}

func (cs *Console) handleTrolleyResume(w http.ResponseWriter, r *http.Request) {
	if err := trolley.MoveResume(cs.Trolley, cs.Hoist, cs.Store); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	if err := hoist.ResumeRelease(cs.Hoist, cs.Feedback, cs.Store); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response{OK: true, Data: map[string]interface{}{
		"trolley": trolleyView(cs),
		"hoist":   hoistView(cs),
	}})
}

type targetRequest struct {
	Angle float64 `json:"angle"`
}

func (cs *Console) handleSlewTarget(w http.ResponseWriter, r *http.Request) {
	var req targetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	cs.Ramp.SetTarget(req.Angle)
	cs.Ramp.Step(0.1)
	writeJSON(w, http.StatusOK, response{OK: true, Data: slewView(cs)})
}

func (cs *Console) handleLimitCheck(w http.ResponseWriter, r *http.Request) {
	positions := cs.Cluster.CurrentPositions()
	slewPoint, okSlew := positions["crane-1"]
	trolleyPoint, okTrolley := positions["crane-2"]
	var envelopes []limit.Envelope
	if okSlew {
		envelopes = append(envelopes, limit.PositionEnvelope(limit.AxisSlew, limit.SlewPosition(slewPoint)))
	}
	if okTrolley {
		envelopes = append(envelopes, limit.PositionEnvelope(limit.AxisTrolley, limit.TrolleyPosition(trolleyPoint)))
	}
	exceeded := limit.EnforceEnvelopes(cs.Limit, envelopes)
	if len(exceeded) > 0 {
		_ = limit.Arbitrate(cs.Limit, cs.Slew, cs.Trolley, cs.Hoist)
		cs.Audit.Record("system", "limit-enforce", "axes="+joinStrings(exceeded))
	}
	writeJSON(w, http.StatusOK, response{OK: true, Data: map[string]interface{}{
		"exceeded": exceeded,
		"margins":  limit.EnvelopeMargins(envelopes),
		"limit":    limitView(cs),
	}})
}

func joinStrings(values []string) string {
	out := ""
	for index, value := range values {
		if index > 0 {
			out += ","
		}
		out += value
	}
	return out
}

func (cs *Console) handleLimitState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, response{OK: true, Data: limitView(cs)})
}

func (cs *Console) handleAudit(w http.ResponseWriter, r *http.Request) {
	craneID := r.URL.Query().Get("crane")
	actions := r.URL.Query()["action"]
	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	if len(actions) > 0 {
		entries := cs.Audit.FilterByActions(actions...)
		if len(entries) > limit {
			entries = entries[:limit]
		}
		writeJSON(w, http.StatusOK, response{OK: true, Data: entries})
		return
	}
	writeJSON(w, http.StatusOK, response{OK: true, Data: cs.Audit.Query(craneID, limit)})
}
