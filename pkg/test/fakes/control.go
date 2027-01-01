package fakes

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/samber/oops"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/usecase/logstream"
)

// Control lets the tests operate the fakes over HTTP, with JSON bodies.
// dashboard/e2e/support/outside.ts is the client.
type Control struct {
	Git     *Git
	Builder *Builder
	Backend *Backend
	Logger  *Logger
	// BuildLogs are the live logs that the controller has in memory.
	BuildLogs *logstream.Service
}

var buildStatuses = map[string]domain.BuildStatus{
	"succeeded": domain.BuildStatusSucceeded,
	"failed":    domain.BuildStatusFailed,
}

var containerStates = map[string]domain.ContainerState{
	"missing":    domain.ContainerStateMissing,
	"starting":   domain.ContainerStateStarting,
	"restarting": domain.ContainerStateRestarting,
	"running":    domain.ContainerStateRunning,
	"exited":     domain.ContainerStateExited,
	"errored":    domain.ContainerStateErrored,
}

func (c *Control) Handler() http.Handler {
	mux := http.NewServeMux()

	handle(mux, "POST /git/remotes", func(_ *http.Request, req struct {
		URL string `json:"url"`
		Remote
	}) error {
		c.Git.SetRemote(req.URL, req.Remote)
		return nil
	})
	handle(mux, "POST /git/commits", func(_ *http.Request, req Commit) error {
		c.Git.AddCommit(req)
		return nil
	})

	mux.HandleFunc("GET /builds", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(c.Builder.Running())
	})
	handle(mux, "POST /builds/{id}/log", func(r *http.Request, req struct {
		Text string `json:"text"`
	}) error {
		return c.Builder.WriteLog(r.PathValue("id"), req.Text)
	})
	// as when the controller was restarted
	handle(mux, "POST /builds/{id}/lose-log", func(r *http.Request, _ struct{}) error {
		c.BuildLogs.CloseBuildLog(r.PathValue("id"))
		return nil
	})
	handle(mux, "POST /builds/{id}/finish", func(r *http.Request, req struct {
		Status string `json:"status"`
		// Website is base64 in JSON.
		Website []byte `json:"website"`
	}) error {
		status, ok := buildStatuses[req.Status]
		if !ok {
			return oops.Errorf("unknown status %q", req.Status)
		}
		return c.Builder.Finish(r.Context(), r.PathValue("id"), status, req.Website)
	})

	handle(mux, "POST /apps/{id}/container", func(r *http.Request, req struct {
		State   string `json:"state"`
		Message string `json:"message"`
	}) error {
		state, ok := containerStates[req.State]
		if !ok {
			return oops.Errorf("unknown state %q", req.State)
		}
		return c.Backend.SetContainer(r.PathValue("id"), state, req.Message)
	})
	handle(mux, "POST /apps/{id}/log", func(r *http.Request, req struct {
		Time time.Time `json:"time"`
		Log  string    `json:"log"`
	}) error {
		c.Logger.Write(r.PathValue("id"), domain.ContainerLog{Time: req.Time, Log: req.Log})
		return nil
	})

	return mux
}

func handle[Req any](mux *http.ServeMux, pattern string, fn func(r *http.Request, req Req) error) {
	mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		var req Req
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := fn(r, req); err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
