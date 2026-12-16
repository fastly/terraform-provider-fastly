package fastly

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"sync"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	gofastly "github.com/fastly/go-fastly/v19/fastly"
	"github.com/fastly/go-fastly/v19/fastly/ngwaf/v1/scope"
	"github.com/fastly/go-fastly/v19/fastly/ngwaf/v1/signals"
)

// fakeNGWAFSignalAPI is an in-memory NGWAF signals API. Account signals live
// under /ngwaf/v1/signals and, as in the real API, report the scope ["*"];
// workspace signals live under /ngwaf/v1/workspaces/{workspace_id}/signals.
type fakeNGWAFSignalAPI struct {
	t *testing.T

	mu       sync.Mutex
	nextID   int
	signals  map[string]signals.Signal // keyed by URL path
	requests []string
}

func (f *fakeNGWAFSignalAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.requests = append(f.requests, r.Method+" "+r.URL.Path)

	collection := r.URL.Path
	if !strings.HasSuffix(collection, "/signals") {
		collection = path.Dir(collection)
	}
	signalScope, ok := fakeNGWAFSignalScope(collection)
	if !ok {
		f.t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		http.NotFound(w, r)
		return
	}

	if collection == r.URL.Path {
		if r.Method != http.MethodPost {
			f.t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var input signals.CreateInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			f.t.Errorf("decoding %s %s request: %s", r.Method, r.URL.Path, err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f.nextID++
		signal := signals.Signal{
			SignalID:    fmt.Sprintf("signal-%d", f.nextID),
			Name:        *input.Name,
			ReferenceID: fmt.Sprintf("corp.signal-%d", f.nextID),
			Scope:       signalScope,
		}
		if input.Description != nil {
			signal.Description = *input.Description
		}
		f.signals[collection+"/"+signal.SignalID] = signal
		f.writeSignal(w, signal)
		return
	}

	signal, ok := f.signals[r.URL.Path]
	if !ok {
		f.t.Errorf("request for unknown signal: %s %s", r.Method, r.URL.Path)
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case http.MethodGet:
		f.writeSignal(w, signal)
	case http.MethodPatch:
		var input signals.UpdateInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			f.t.Errorf("decoding %s %s request: %s", r.Method, r.URL.Path, err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		signal.Description = *input.Description
		f.signals[r.URL.Path] = signal
		f.writeSignal(w, signal)
	case http.MethodDelete:
		delete(f.signals, r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	default:
		f.t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (f *fakeNGWAFSignalAPI) writeSignal(w http.ResponseWriter, signal signals.Signal) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(signal); err != nil {
		f.t.Errorf("encoding signal response: %s", err)
	}
}

// takeRequests returns the requests received since it was last called.
func (f *fakeNGWAFSignalAPI) takeRequests() []string {
	f.mu.Lock()
	defer f.mu.Unlock()

	requests := f.requests
	f.requests = nil
	return requests
}

// fakeNGWAFSignalScope returns the scope of the signals in collection.
func fakeNGWAFSignalScope(collection string) (signals.Scope, bool) {
	if collection == "/ngwaf/v1/signals" {
		return signals.Scope{Type: string(scope.ScopeTypeAccount), AppliesTo: []string{"*"}}, true
	}

	workspaceID, ok := strings.CutPrefix(collection, "/ngwaf/v1/workspaces/")
	if !ok {
		return signals.Scope{}, false
	}
	workspaceID, ok = strings.CutSuffix(workspaceID, "/signals")
	if !ok || workspaceID == "" || strings.Contains(workspaceID, "/") {
		return signals.Scope{}, false
	}
	return signals.Scope{Type: string(scope.ScopeTypeWorkspace), AppliesTo: []string{workspaceID}}, true
}

// ngwafSignalTest drives a signal resource registered in the provider through
// the same SDK entry points that Terraform's plan, apply, refresh and import
// requests use, against a fakeNGWAFSignalAPI.
type ngwafSignalTest struct {
	t        *testing.T
	api      *fakeNGWAFSignalAPI
	p        *schema.Provider
	r        *schema.Resource
	typeName string
}

func newNGWAFSignalTest(t *testing.T, typeName string) *ngwafSignalTest {
	t.Helper()

	api := &fakeNGWAFSignalAPI{t: t, signals: map[string]signals.Signal{}}
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)

	conn, err := gofastly.NewClientForEndpoint("test-key", server.URL)
	if err != nil {
		t.Fatal(err)
	}

	p := Provider()
	p.SetMeta(&APIClient{conn: conn})

	return &ngwafSignalTest{t: t, api: api, p: p, r: p.ResourcesMap[typeName], typeName: typeName}
}

// plan diffs config against prior with Resource.SimpleDiff, the planner behind
// the SDK's PlanResourceChange. An empty prior state plans a create.
func (h *ngwafSignalTest) plan(prior *terraform.InstanceState, config cty.Value) *terraform.InstanceDiff {
	h.t.Helper()

	diff, err := h.r.SimpleDiff(context.Background(), prior, terraform.NewResourceConfigShimmed(config, h.r.CoreConfigSchema()), h.p.Meta())
	if err != nil {
		h.t.Fatalf("planning: %s", err)
	}
	return diff
}

func (h *ngwafSignalTest) apply(prior *terraform.InstanceState, diff *terraform.InstanceDiff) *terraform.InstanceState {
	h.t.Helper()

	state, diags := h.r.Apply(context.Background(), prior, diff, h.p.Meta())
	if diags.HasError() {
		h.t.Fatalf("applying: %v", diags)
	}
	return state
}

func (h *ngwafSignalTest) create(config cty.Value) *terraform.InstanceState {
	h.t.Helper()

	return h.apply(&terraform.InstanceState{}, h.plan(&terraform.InstanceState{}, config))
}

func (h *ngwafSignalTest) refresh(state *terraform.InstanceState) *terraform.InstanceState {
	h.t.Helper()

	refreshed, diags := h.r.RefreshWithoutUpgrade(context.Background(), state, h.p.Meta())
	if diags.HasError() {
		h.t.Fatalf("refreshing: %v", diags)
	}
	return refreshed
}

// importID imports id and reads the imported resource, as `terraform import`
// does.
func (h *ngwafSignalTest) importID(id string) *terraform.InstanceState {
	h.t.Helper()

	states, err := h.p.ImportState(context.Background(), &terraform.InstanceInfo{Type: h.typeName}, id)
	if err != nil {
		h.t.Fatalf("importing %q: %s", id, err)
	}
	if len(states) != 1 {
		h.t.Fatalf("importing %q: got %d states, want 1", id, len(states))
	}
	return h.refresh(states[0])
}

// requireNoChanges fails unless diff is empty, which the SDK reports to
// Terraform as a no-op plan.
func (h *ngwafSignalTest) requireNoChanges(diff *terraform.InstanceDiff) {
	h.t.Helper()

	if len(diff.Attributes) != 0 {
		h.t.Fatalf("expected no changes, got %#v", diff.Attributes)
	}
}

// requireRequests fails unless the API received exactly want since the
// previous check.
func (h *ngwafSignalTest) requireRequests(want ...string) {
	h.t.Helper()

	if d := cmp.Diff(want, h.api.takeRequests()); d != "" {
		h.t.Fatalf("unexpected API requests (-want +got):\n%s", d)
	}
}

func (h *ngwafSignalTest) requireAttributes(state *terraform.InstanceState, want map[string]string) {
	h.t.Helper()

	if state == nil {
		h.t.Fatal("expected a state, got none")
	}
	for k, v := range want {
		if got, ok := state.Attributes[k]; !ok || got != v {
			h.t.Errorf("attribute %s: got %q (set: %t), want %q", k, got, ok, v)
		}
	}
}

// ngwafConfigValue returns the configuration value Terraform sends for a block
// of resource r that sets only attrs; every other argument is null, as when it
// is omitted.
func ngwafConfigValue(r *schema.Resource, attrs map[string]cty.Value) cty.Value {
	vals := map[string]cty.Value{}
	for name, ty := range r.CoreConfigSchema().ImpliedType().AttributeTypes() {
		vals[name] = cty.NullVal(ty)
	}
	for name, v := range attrs {
		vals[name] = v
	}
	return cty.ObjectVal(vals)
}

func ngwafStringList(values ...string) cty.Value {
	if len(values) == 0 {
		return cty.ListValEmpty(cty.String)
	}

	elems := make([]cty.Value, len(values))
	for i, v := range values {
		elems[i] = cty.StringVal(v)
	}
	return cty.ListVal(elems)
}
