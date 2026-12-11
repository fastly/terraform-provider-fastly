package fastly

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"github.com/google/go-cmp/cmp"

	gofastly "github.com/fastly/go-fastly/v19/fastly"
	"github.com/fastly/go-fastly/v19/fastly/airuntimecontrol/v1/key"
	arcprovider "github.com/fastly/go-fastly/v19/fastly/airuntimecontrol/v1/provider"
	"github.com/fastly/go-fastly/v19/fastly/airuntimecontrol/v1/providerconnection"
)

func TestDiffSuppressEquivalentRFC3339(t *testing.T) {
	for _, tc := range []struct {
		name string
		old  string
		new  string
		want bool
	}{
		{
			name: "identical",
			old:  "2026-08-05T17:13:36Z",
			new:  "2026-08-05T17:13:36Z",
			want: true,
		},
		{
			name: "same instant with offset",
			old:  "2026-08-05T17:13:36Z",
			new:  "2026-08-05T13:13:36-04:00",
			want: true,
		},
		{
			name: "different instant",
			old:  "2026-08-05T17:13:36Z",
			new:  "2026-08-06T17:13:36Z",
			want: false,
		},
		{
			name: "empty old",
			old:  "",
			new:  "2026-08-05T17:13:36Z",
			want: false,
		},
		{
			name: "empty new",
			old:  "2026-08-05T17:13:36Z",
			new:  "",
			want: false,
		},
		{
			name: "unparseable",
			old:  "not-a-timestamp",
			new:  "2026-08-05T17:13:36Z",
			want: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := diffSuppressEquivalentRFC3339("expires_at", tc.old, tc.new, nil); got != tc.want {
				t.Errorf("want %t, got %t", tc.want, got)
			}
		})
	}
}

func TestFlattenAIRuntimeControlProviders(t *testing.T) {
	remoteState := []arcprovider.Provider{
		{
			ID:             "anthropic",
			DisplayName:    "Anthropic",
			DefaultBaseURL: "https://api.anthropic.com",
			Models: []arcprovider.Model{
				{ID: "claude-sonnet-4-20250514", DisplayName: "Claude Sonnet 4", ProviderID: "anthropic"},
			},
		},
		{
			ID:             "openai",
			DisplayName:    "Open AI",
			DefaultBaseURL: "https://api.openai.com",
		},
	}

	want := []map[string]any{
		{
			"id":               "anthropic",
			"display_name":     "Anthropic",
			"default_base_url": "https://api.anthropic.com",
			"models": []map[string]any{
				{
					"id":           "claude-sonnet-4-20250514",
					"display_name": "Claude Sonnet 4",
					"provider_id":  "anthropic",
				},
			},
		},
		{
			"id":               "openai",
			"display_name":     "Open AI",
			"default_base_url": "https://api.openai.com",
			"models":           []map[string]any{},
		},
	}

	if diff := cmp.Diff(want, flattenAIRuntimeControlProviders(remoteState)); diff != "" {
		t.Fatalf("unexpected result (-want +got):\n%s", diff)
	}
}

func TestFlattenAIRuntimeControlProviderConnections(t *testing.T) {
	remoteState := []providerconnection.ProviderConnection{
		{
			ID:        "3Yv86B123RGMSfghHajB",
			Name:      "OpenAI",
			Models:    []string{"gpt-4o", "gpt-4o-mini"},
			BaseURL:   "https://api.openai.com",
			SecretID:  "test-hash",
			CreatedAt: "2026-05-07T17:13:56Z",
			UpdatedAt: "2026-05-20T12:10:02Z",
		},
	}

	want := []map[string]any{
		{
			"id":         "3Yv86B123RGMSfghHajB",
			"name":       "OpenAI",
			"models":     []string{"gpt-4o", "gpt-4o-mini"},
			"base_url":   "https://api.openai.com",
			"secret_id":  "test-hash",
			"created_at": "2026-05-07T17:13:56Z",
			"updated_at": "2026-05-20T12:10:02Z",
		},
	}

	if diff := cmp.Diff(want, flattenAIRuntimeControlProviderConnections(remoteState)); diff != "" {
		t.Fatalf("unexpected result (-want +got):\n%s", diff)
	}
}

func TestFlattenAIRuntimeControlVirtualKeys(t *testing.T) {
	remoteState := []key.VirtualKeyListItem{
		{
			ID:         "1Ui8CsZVOkUS1234567",
			Type:       "token",
			Name:       "production chatbot",
			Model:      "claude-sonnet-4-20250514",
			Provider:   "Anthropic",
			UserID:     "6zhNCY1236787aJIwUgN",
			UserName:   "Ellen Ripley",
			CustomerID: "2Hrt8ZCgxHgkZ123nNX6",
			CreatedAt:  "2026-05-07T16:42:01Z",
			CreatedBy:  "Ellen Ripley",
			UpdatedAt:  "2026-05-07T16:42:01Z",
			ExpiresAt:  new("2026-05-08T04:42:01Z"),
			LastUsedAt: new("2026-05-07T16:52:14Z"),

			SecurityEnabled:     new(true),
			SecurityAction:      new("block"),
			RPMLimit:            new(60),
			TPMLimit:            new(100000),
			SpendLimitEnabled:   true,
			SpendLimitEnabledOn: new("2026-05-07T17:00:00Z"),
		},
		{
			// Null timestamps must flatten to empty strings rather than panic.
			ID:   "2Ui8CsZVOkUS7654321",
			Name: "staging chatbot",
		},
	}

	want := []map[string]any{
		{
			"id":           "1Ui8CsZVOkUS1234567",
			"type":         "token",
			"name":         "production chatbot",
			"model":        "claude-sonnet-4-20250514",
			"provider":     "Anthropic",
			"user_id":      "6zhNCY1236787aJIwUgN",
			"user_name":    "Ellen Ripley",
			"customer_id":  "2Hrt8ZCgxHgkZ123nNX6",
			"created_at":   "2026-05-07T16:42:01Z",
			"created_by":   "Ellen Ripley",
			"updated_at":   "2026-05-07T16:42:01Z",
			"expires_at":   "2026-05-08T04:42:01Z",
			"deleted_at":   "",
			"last_used_at": "2026-05-07T16:52:14Z",

			"security_enabled":       true,
			"security_action":        "block",
			"rpm_limit":              60,
			"tpm_limit":              100000,
			"spend_limit_enabled":    true,
			"spend_limit_enabled_on": "2026-05-07T17:00:00Z",
		},
		{
			"id":           "2Ui8CsZVOkUS7654321",
			"type":         "",
			"name":         "staging chatbot",
			"model":        "",
			"provider":     "",
			"user_id":      "",
			"user_name":    "",
			"customer_id":  "",
			"created_at":   "",
			"created_by":   "",
			"updated_at":   "",
			"expires_at":   "",
			"deleted_at":   "",
			"last_used_at": "",

			"security_enabled":       false,
			"security_action":        "",
			"rpm_limit":              0,
			"tpm_limit":              0,
			"spend_limit_enabled":    false,
			"spend_limit_enabled_on": "",
		},
	}

	if diff := cmp.Diff(want, flattenAIRuntimeControlVirtualKeys(remoteState)); diff != "" {
		t.Fatalf("unexpected result (-want +got):\n%s", diff)
	}
}

func TestNullableLimit(t *testing.T) {
	for _, tc := range []struct {
		in   int
		want string
	}{
		{in: 0, want: "null"},
		{in: 60, want: "60"},
	} {
		b, err := json.Marshal(nullableLimit(tc.in))
		if err != nil {
			t.Fatal(err)
		}
		if string(b) != tc.want {
			t.Errorf("nullableLimit(%d): want %s, got %s", tc.in, tc.want, b)
		}
	}
}

func TestExpandFlattenAIRuntimeControlFailoverTargets(t *testing.T) {
	config := []any{
		map[string]any{"provider_connection_id": "primary"},
		map[string]any{"provider_connection_id": "fallback"},
	}

	wantTargets := []key.FailoverTarget{
		{ProviderConnectionID: "primary"},
		{ProviderConnectionID: "fallback"},
	}
	gotTargets := expandAIRuntimeControlFailoverTargets(config)
	if diff := cmp.Diff(wantTargets, gotTargets); diff != "" {
		t.Fatalf("unexpected expand result (-want +got):\n%s", diff)
	}

	wantFlat := []map[string]any{
		{"provider_connection_id": "primary"},
		{"provider_connection_id": "fallback"},
	}
	if diff := cmp.Diff(wantFlat, flattenAIRuntimeControlFailoverTargets(gotTargets)); diff != "" {
		t.Fatalf("unexpected flatten result (-want +got):\n%s", diff)
	}
}

func TestForceNewOnExpiresAtRemoval(t *testing.T) {
	for _, tc := range []struct {
		name        string
		oldExpires  string
		newExpires  string
		wantReplace bool
	}{
		{name: "removed", oldExpires: "2026-08-05T17:13:36Z", newExpires: "", wantReplace: true},
		{name: "changed", oldExpires: "2026-08-05T17:13:36Z", newExpires: "2026-09-05T17:13:36Z", wantReplace: false},
		{name: "added", oldExpires: "", newExpires: "2026-08-05T17:13:36Z", wantReplace: false},
		{name: "never set", oldExpires: "", newExpires: "", wantReplace: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &terraform.InstanceState{
				ID: "1Ui8CsZVOkUS1234567",
				Attributes: map[string]string{
					"id":                  "1Ui8CsZVOkUS1234567",
					"name":                "production chatbot",
					"provider_name":       "Anthropic",
					"spend_limit_enabled": "false",
				},
			}
			if tc.oldExpires != "" {
				state.Attributes["expires_at"] = tc.oldExpires
			}

			raw := map[string]any{
				"name":          "production chatbot",
				"provider_name": "Anthropic",
			}
			if tc.newExpires != "" {
				raw["expires_at"] = tc.newExpires
			}

			diff, err := resourceFastlyAIRuntimeControlVirtualKey().Diff(context.Background(), state, terraform.NewResourceConfigRaw(raw), nil)
			if err != nil {
				t.Fatal(err)
			}
			if got := diff != nil && diff.RequiresNew(); got != tc.wantReplace {
				t.Errorf("want replace %t, got %t", tc.wantReplace, got)
			}
		})
	}
}

// A failed spend_limit_enabled update on create must warn rather than error,
// so the key is not tainted and its access token is kept.
func TestAIRuntimeControlVirtualKeyCreateSpendLimitFailureWarns(t *testing.T) {
	const keyID = "1Ui8CsZVOkUS1234567"

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/ai-runtime-control/v1/keys":
			_, _ = w.Write([]byte(`{"id":"` + keyID + `","name":"chatbot","provider":"Anthropic","access_token":"secret-token"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/ai-runtime-control/v1/keys/"+keyID:
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"title":"internal error"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/ai-runtime-control/v1/keys/"+keyID:
			_, _ = w.Write([]byte(`{"id":"` + keyID + `","name":"chatbot","provider":"Anthropic","spend_limit_enabled":false}`))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	conn, err := gofastly.NewClientForEndpoint("test-key", ts.URL)
	if err != nil {
		t.Fatal(err)
	}

	d := schema.TestResourceDataRaw(t, resourceFastlyAIRuntimeControlVirtualKey().Schema, map[string]any{
		"name":                "chatbot",
		"provider_name":       "Anthropic",
		"spend_limit_enabled": true,
	})

	diags := resourceFastlyAIRuntimeControlVirtualKeyCreate(context.Background(), d, &APIClient{conn: conn})

	if diags.HasError() {
		t.Fatalf("expected no errors, got %v", diags)
	}
	if len(diags) != 1 || diags[0].Severity != diag.Warning {
		t.Fatalf("expected one warning, got %v", diags)
	}
	if d.Id() != keyID {
		t.Errorf("expected ID %q, got %q", keyID, d.Id())
	}
	if got := d.Get("access_token").(string); got != "secret-token" {
		t.Errorf("expected access_token to be kept, got %q", got)
	}
	if d.Get("spend_limit_enabled").(bool) {
		t.Errorf("expected spend_limit_enabled to reflect the API (false)")
	}
}
