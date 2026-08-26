package console

import (
	"net/http"

	"github.com/myfei57/zxy-77/internal/audit"
	"github.com/myfei57/zxy-77/internal/cluster"
	"github.com/myfei57/zxy-77/internal/crane"
	"github.com/myfei57/zxy-77/internal/hoist"
	"github.com/myfei57/zxy-77/internal/limit"
	"github.com/myfei57/zxy-77/internal/slew"
	"github.com/myfei57/zxy-77/internal/store"
	"github.com/myfei57/zxy-77/internal/trolley"
	"github.com/myfei57/zxy-77/internal/wind"
	"github.com/myfei57/zxy-77/internal/zone"
)

type Console struct {
	Store    store.Store
	Cluster  *cluster.Cluster
	Zone     *zone.State
	Slew     *slew.Slew
	Trolley  *trolley.Trolley
	Hoist    *hoist.Hoist
	Wind     *wind.Wind
	Limit    *limit.Limit
	Audit    *audit.Audit
	Cranes   map[string]*crane.Crane
	Feedback *slew.SpeedFeedback
	Ramp      *slew.Ramp
	Drum      *hoist.Drum
	Speedo    *trolley.Speedometer
	Gust      *wind.Gust
	Load      *crane.Load
	webRoot  string
	router   http.Handler
}

func New(
	st store.Store,
	cl *cluster.Cluster,
	z *zone.State,
	sl *slew.Slew,
	tr *trolley.Trolley,
	h *hoist.Hoist,
	w *wind.Wind,
	lim *limit.Limit,
	a *audit.Audit,
	cranes map[string]*crane.Crane,
	fb *slew.SpeedFeedback,
	webRoot string,
) *Console {
	cs := &Console{
		Store:    st,
		Cluster:  cl,
		Zone:     z,
		Slew:     sl,
		Trolley:  tr,
		Hoist:    h,
		Wind:     w,
		Limit:    lim,
		Audit:    a,
		Cranes:   cranes,
		Feedback: fb,
		Ramp:     slew.NewRamp(),
		Drum:     hoist.NewDrum(0.8),
		Speedo:   trolley.NewSpeedometer(),
		Gust:     wind.NewGust(),
		Load:     crane.NewLoad(2.4),
		webRoot:  webRoot,
	}
	cs.router = cs.routes()
	return cs
}

func (cs *Console) Router() http.Handler {
	return cs.router
}

func (cs *Console) crane(id string) *crane.Crane {
	if id == "" {
		id = "crane-1"
	}
	if c, ok := cs.Cranes[id]; ok {
		return c
	}
	return nil
}
