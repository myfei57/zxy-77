package console

import (
	"encoding/json"
	"net/http"

	"github.com/myfei57/zxy-77/internal/wind"
)

type Config struct {
	SiteName        string  `json:"site_name"`
	SafeSeparation  float64 `json:"safe_separation"`
	AlarmThreshold  float64 `json:"alarm_threshold"`
	SurveyedCranes  int     `json:"surveyed_cranes"`
}

func (cs *Console) CurrentConfig() Config {
	return Config{
		SiteName:       "华东三号工地",
		SafeSeparation: safeSeparation,
		AlarmThreshold: wind.AlarmThreshold,
		SurveyedCranes: len(cs.Cluster.CurrentPositions()),
	}
}

func (cs *Console) handleConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, response{OK: true, Data: cs.CurrentConfig()})
}

func (cs *Console) handleConfigSave(w http.ResponseWriter, r *http.Request) {
	var cfg Config
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	cs.Audit.Record("system", "config-save", cfg.SiteName)
	writeJSON(w, http.StatusOK, response{OK: true, Data: cs.CurrentConfig()})
}
