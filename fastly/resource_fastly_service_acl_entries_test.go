package fastly

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	gofastly "github.com/fastly/go-fastly/v19/fastly"
)

func TestResourceFastlyFlattenAclEntries(t *testing.T) {
	cases := []struct {
		remote []*gofastly.ACLEntry
		local  []map[string]any
	}{
		{
			remote: []*gofastly.ACLEntry{
				{
					ServiceID: new("service-id"),
					ACLID:     new("1234567890"),
					IP:        new("127.0.0.1"),
					Subnet:    new(24),
					Negated:   new(false),
					Comment:   new("ACL Entry 1"),
				},
				{
					ServiceID: new("service-id"),
					ACLID:     new("0987654321"),
					IP:        new("192.168.0.1"),
					Subnet:    new(16),
					Negated:   new(true),
					Comment:   new("ACL Entry 2"),
				},
			},
			local: []map[string]any{
				{
					"ip":      "127.0.0.1",
					"subnet":  "24",
					"negated": false,
					"comment": "ACL Entry 1",
				},
				{
					"ip":      "192.168.0.1",
					"subnet":  "16",
					"negated": true,
					"comment": "ACL Entry 2",
				},
			},
		},
	}

	for _, c := range cases {
		out := flattenACLEntries(c.remote)
		if !reflect.DeepEqual(out, c.local) {
			t.Fatalf("Error matching:\nexpected: %#v\ngot: %#v", c.local, out)
		}
	}
}

func TestNewACLEntryKeyIgnoresID(t *testing.T) {
	configured := map[string]any{
		"id":      "",
		"ip":      "127.0.0.1",
		"subnet":  "24",
		"negated": false,
		"comment": "ACL Entry 1",
	}
	remote := map[string]any{
		"id":      "entry-id",
		"ip":      "127.0.0.1",
		"subnet":  "24",
		"negated": false,
		"comment": "ACL Entry 1",
	}

	if newACLEntryKey(configured) != newACLEntryKey(remote) {
		t.Fatal("expected ACL entry keys to ignore the state-only entry ID")
	}

	remote["ip"] = "127.0.0.2"
	if newACLEntryKey(configured) == newACLEntryKey(remote) {
		t.Fatal("expected ACL entry keys to include configurable fields")
	}
}

func TestResourceFastlyServiceACLEntriesUpdateOperations(t *testing.T) {
	type entry struct {
		ID, IP, Subnet, Comment string
		Negated                 bool
	}

	type operation struct {
		Op      string `json:"op"`
		ID      string `json:"id"`
		IP      string `json:"ip"`
		Subnet  int    `json:"subnet"`
		Comment string `json:"comment"`
		Negated string `json:"negated"`
	}

	toRawEntries := func(items []entry, includeID bool) []any {
		result := make([]any, 0, len(items))
		for _, item := range items {
			value := map[string]any{
				"ip":      item.IP,
				"subnet":  item.Subnet,
				"comment": item.Comment,
				"negated": item.Negated,
			}
			if includeID {
				value["id"] = item.ID
			}
			result = append(result, value)
		}
		return result
	}

	tests := []struct {
		name    string
		before  []entry
		after   []entry
		want    []operation
		wantErr string
	}{
		{
			name: "comment-only change updates existing entry",
			before: []entry{
				{ID: "entry-a", IP: "192.0.2.10", Subnet: "32", Comment: "old comment"},
			},
			after: []entry{
				{IP: "192.0.2.10", Subnet: "32", Comment: "new comment"},
			},
			want: []operation{
				{
					Op:      "update",
					ID:      "entry-a",
					IP:      "192.0.2.10",
					Subnet:  32,
					Comment: "new comment",
					Negated: "0",
				},
			},
		},
		{
			name: "equivalent subnet strings update existing entry",
			before: []entry{
				{ID: "entry-a", IP: "192.0.2.10", Subnet: "32", Comment: "old"},
			},
			after: []entry{
				{IP: "192.0.2.10", Subnet: "032", Comment: "new"},
			},
			want: []operation{
				{
					Op:      "update",
					ID:      "entry-a",
					IP:      "192.0.2.10",
					Subnet:  32,
					Comment: "new",
					Negated: "0",
				},
			},
		},
		{
			name:   "negated change updates existing entry",
			before: []entry{{ID: "entry-a", IP: "192.0.2.10", Subnet: "32", Comment: "same"}},
			after:  []entry{{IP: "192.0.2.10", Subnet: "32", Comment: "same", Negated: true}},
			want: []operation{
				{Op: "update", ID: "entry-a", IP: "192.0.2.10", Subnet: 32, Comment: "same", Negated: "1"},
			},
		},
		{
			name:   "ip change replaces entry",
			before: []entry{{ID: "entry-a", IP: "192.0.2.10", Subnet: "32", Comment: "same"}},
			after:  []entry{{IP: "192.0.2.11", Subnet: "32", Comment: "same"}},
			want: []operation{
				{Op: "delete", ID: "entry-a"},
				{Op: "create", IP: "192.0.2.11", Subnet: 32, Comment: "same", Negated: "0"},
			},
		},
		{
			name:   "subnet change replaces entry",
			before: []entry{{ID: "entry-a", IP: "192.0.2.10", Subnet: "32", Comment: "same"}},
			after:  []entry{{IP: "192.0.2.10", Subnet: "24", Comment: "same"}},
			want: []operation{
				{Op: "delete", ID: "entry-a"},
				{Op: "create", IP: "192.0.2.10", Subnet: 24, Comment: "same", Negated: "0"},
			},
		},
		{
			name: "mixed update delete and create",
			before: []entry{
				{ID: "entry-a", IP: "192.0.2.10", Subnet: "32", Comment: "old"},
				{ID: "entry-b", IP: "192.0.2.20", Subnet: "32", Comment: "remove"},
			},
			after: []entry{
				{IP: "192.0.2.10", Subnet: "32", Comment: "new"},
				{IP: "192.0.2.30", Subnet: "32", Comment: "add"},
			},
			want: []operation{
				{Op: "delete", ID: "entry-b"},
				{Op: "create", IP: "192.0.2.30", Subnet: 32, Comment: "add", Negated: "0"},
				{Op: "update", ID: "entry-a", IP: "192.0.2.10", Subnet: 32, Comment: "new", Negated: "0"},
			},
		},

		{
			name: "multiple comments updated with overlapping IPs",
			before: []entry{
				{ID: "entry-a", IP: "192.0.2.10", Subnet: "24", Comment: "old a"},
				{ID: "entry-b", IP: "192.0.2.10", Subnet: "32", Comment: "old b"},
			},
			after: []entry{
				{IP: "192.0.2.10", Subnet: "24", Comment: "new a"},
				{IP: "192.0.2.10", Subnet: "32", Comment: "new b"},
			},
			want: []operation{
				{Op: "update", ID: "entry-a", IP: "192.0.2.10", Subnet: 24, Comment: "new a", Negated: "0"},
				{Op: "update", ID: "entry-b", IP: "192.0.2.10", Subnet: 32, Comment: "new b", Negated: "0"},
			},
		},
		{
			name: "duplicate prior-state address is rejected",
			before: []entry{
				{ID: "entry-a", IP: "192.0.2.10", Subnet: "32", Comment: "old a"},
				{ID: "entry-b", IP: "192.0.2.10", Subnet: "32", Comment: "old b"},
			},
			after: []entry{
				{IP: "192.0.2.10", Subnet: "32", Comment: "new"},
			},
			wantErr: "duplicate ACL entry address",
		},
		{
			name: "duplicate configured address is rejected",
			before: []entry{
				{ID: "entry-a", IP: "192.0.2.10", Subnet: "32", Comment: "old"},
			},
			after: []entry{
				{IP: "192.0.2.10", Subnet: "32", Comment: "new a"},
				{IP: "192.0.2.10", Subnet: "032", Comment: "new b"},
			},
			wantErr: "duplicate ACL entry address",
		},
		{
			name: "unchanged entry is not updated",
			before: []entry{
				{ID: "entry-a", IP: "192.0.2.10", Subnet: "32", Comment: "old"},
				{ID: "entry-b", IP: "192.0.2.20", Subnet: "32", Comment: "untouched"},
			},
			after: []entry{
				{IP: "192.0.2.10", Subnet: "32", Comment: "new"},
				{IP: "192.0.2.20", Subnet: "32", Comment: "untouched"},
			},
			want: []operation{
				{Op: "update", ID: "entry-a", IP: "192.0.2.10", Subnet: 32, Comment: "new", Negated: "0"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got []operation
			var gotMu sync.Mutex

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")

				switch r.Method {
				case http.MethodPatch:
					var batch struct {
						Entries []operation `json:"entries"`
					}
					if err := json.NewDecoder(r.Body).Decode(&batch); err != nil {
						t.Errorf("invalid batch request: %v", err)
						http.Error(w, "invalid request", http.StatusBadRequest)
						return
					}
					gotMu.Lock()
					got = append(got, batch.Entries...)
					gotMu.Unlock()

					_, _ = w.Write([]byte(`{"status":"ok"}`))

				case http.MethodGet:
					_, _ = w.Write([]byte(`[]`))

				default:
					t.Errorf("unexpected request method: %s", r.Method)
					http.Error(w, "unexpected method", http.StatusMethodNotAllowed)
				}
			}))
			defer server.Close()

			conn, err := gofastly.NewClientForEndpoint("test-key", server.URL)
			if err != nil {
				t.Fatal(err)
			}

			resource := resourceServiceACLEntries()

			existing := schema.TestResourceDataRaw(t, resource.Schema, map[string]any{
				"service_id":     "service-id",
				"acl_id":         "acl-id",
				"manage_entries": true,
			})
			existing.SetId("service-id/acl-id")

			if err := existing.Set("entry", toRawEntries(tc.before, true)); err != nil {
				t.Fatal(err)
			}
			state := existing.State()

			config := terraform.NewResourceConfigRaw(map[string]any{
				"service_id":     "service-id",
				"acl_id":         "acl-id",
				"manage_entries": true,
				"entry":          toRawEntries(tc.after, false),
			})

			diff, err := resource.Diff(context.Background(), state, config, nil)
			if err != nil {
				t.Fatal(err)
			}

			d, err := schema.InternalMap(resource.Schema).Data(state, diff)
			if err != nil {
				t.Fatal(err)
			}

			oldValue, newValue := d.GetChange("entry")
			oldEntries := oldValue.(*schema.Set).List()
			newEntries := newValue.(*schema.Set).List()

			if len(oldEntries) != len(tc.before) || len(newEntries) != len(tc.after) {
				t.Fatalf("unexpected ACL state: old=%+v new=%+v", oldEntries, newEntries)
			}

			for _, rawEntry := range oldEntries {
				entryID := rawEntry.(map[string]any)["id"].(string)
				if entryID == "" {
					t.Fatalf("existing ACL entry is missing its ID: %+v", rawEntry)
				}
			}

			if !d.HasChange("entry") {
				t.Fatal("expected ACL entry change")
			}

			diags := resourceServiceACLEntriesUpdate(
				context.Background(), d, &APIClient{conn: conn},
			)

			gotMu.Lock()
			defer gotMu.Unlock()

			if tc.wantErr != "" {
				if !diags.HasError() {
					t.Fatalf(
						"expected error containing %q, got operations: %+v",
						tc.wantErr, got,
					)
				}

				if !strings.Contains(fmt.Sprint(diags), tc.wantErr) {
					t.Fatalf("unexpected error: %v", diags)
				}

				if len(got) != 0 {
					t.Fatalf("API operations sent despite invalid ACL entries: %+v", got)
				}

				return
			}

			if diags.HasError() {
				t.Fatalf("ACL update failed: %v", diags)
			}
			want := append([]operation(nil), tc.want...)

			less := func(a, b operation) bool {
				switch {
				case a.Op != b.Op:
					return a.Op < b.Op
				case a.ID != b.ID:
					return a.ID < b.ID
				case a.IP != b.IP:
					return a.IP < b.IP
				case a.Subnet != b.Subnet:
					return a.Subnet < b.Subnet
				case a.Comment != b.Comment:
					return a.Comment < b.Comment
				default:
					return a.Negated < b.Negated
				}
			}
			sort.Slice(got, func(i, j int) bool {
				return less(got[i], got[j])
			})
			sort.Slice(want, func(i, j int) bool {
				return less(want[i], want[j])
			})

			if !reflect.DeepEqual(got, want) {
				t.Fatalf("unexpected operations:\ngot:  %+v\nwant: %+v", got, want)
			}
		})
	}
}

func TestResourceFastlyServiceACLEntriesReadClearsEntriesWhenManageEntriesFalse(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceServiceACLEntries().Schema, map[string]any{
		"service_id":     "service-id",
		"acl_id":         "acl-id",
		"manage_entries": false,
	})
	if err := d.Set("entry", []map[string]any{
		{
			"id":      "entry-id",
			"ip":      "127.0.0.1",
			"subnet":  "24",
			"negated": false,
			"comment": "ACL Entry 1",
		},
	}); err != nil {
		t.Fatalf("failed to seed ACL entries in test state: %v", err)
	}
	d.SetId("service-id/acl-id")

	diags := resourceServiceACLEntriesRead(context.Background(), d, nil)
	if diags.HasError() {
		t.Fatalf("expected ACL entries read to clear unmanaged entries without refreshing, got diagnostics: %v", diags)
	}

	entries := d.Get("entry").(*schema.Set)
	if entries.Len() != 0 {
		t.Fatalf("expected unmanaged ACL entries to be cleared from state, got %d entries", entries.Len())
	}
}

func TestResourceFastlyServiceACLEntriesImportEnablesManageEntries(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceServiceACLEntries().Schema, map[string]any{})
	d.SetId("service-id/acl-id")

	result, err := resourceServiceACLEntriesImport(context.Background(), d, nil)
	if err != nil {
		t.Fatalf("unexpected import error: %s", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected one imported resource, got %d", len(result))
	}

	if got := result[0].Get("manage_entries").(bool); !got {
		t.Fatalf("expected manage_entries to be true after import")
	}
}

func TestAccFastlyServiceAclEntries_create(t *testing.T) {
	var service gofastly.ServiceDetail
	serviceName := fmt.Sprintf("tf-test-%s", acctest.RandString(10))
	aclName := fmt.Sprintf("ACL %s", acctest.RandString(10))

	expectedRemoteEntries := []map[string]any{
		{
			"id":      "",
			"ip":      "127.0.0.1",
			"subnet":  "24",
			"negated": false,
			"comment": "ACL Entry 1",
		},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckServiceVCLDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceACLEntriesConfigOneACLWithEntries(serviceName, aclName, expectedRemoteEntries, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					testAccCheckFastlyServiceACLEntriesRemoteState(&service, serviceName, aclName, expectedRemoteEntries),
					resource.TestCheckResourceAttr("fastly_service_acl_entries.entries", "entry.#", "1"),
				),
			},
			{
				ResourceName:            "fastly_service_acl_entries.entries",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"manage_entries"},
			},
		},
	})
}

func TestAccFastlyServiceAclEntries_create_more_than_one_page(t *testing.T) {
	var service gofastly.ServiceDetail
	serviceName := fmt.Sprintf("tf-test-%s", acctest.RandString(10))
	aclName := fmt.Sprintf("ACL %s", acctest.RandString(10))

	defaultPerPage := 100
	var expectedRemoteEntries []map[string]any
	for i := 1; i <= defaultPerPage*2; i++ {
		entry := map[string]any{
			"id":      "",
			"ip":      fmt.Sprintf("%d.0.0.1", i),
			"subnet":  "24",
			"negated": false,
			"comment": "ACL Entry 1",
		}
		expectedRemoteEntries = append(expectedRemoteEntries, entry)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckServiceVCLDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceACLEntriesConfigOneACLWithEntries(serviceName, aclName, expectedRemoteEntries, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					testAccCheckFastlyServiceACLEntriesRemoteState(&service, serviceName, aclName, expectedRemoteEntries),
					resource.TestCheckResourceAttr("fastly_service_acl_entries.entries", "entry.#", "200"),
				),
			},
			{
				ResourceName:            "fastly_service_acl_entries.entries",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"manage_entries"},
			},
		},
	})
}

func TestAccFastlyServiceAclEntries_create_update(t *testing.T) {
	var service gofastly.ServiceDetail
	serviceName := fmt.Sprintf("tf-test-%s", acctest.RandString(10))
	aclName := fmt.Sprintf("ACL %s", acctest.RandString(10))

	expectedRemoteEntries := []map[string]any{
		{
			"id":      "",
			"ip":      "127.0.0.1",
			"subnet":  "24",
			"negated": false,
			"comment": "ACL Entry 1",
		},
	}

	expectedRemoteEntriesAfterUpdate := []map[string]any{
		{
			"id":      "",
			"ip":      "127.0.0.2",
			"subnet":  "24",
			"negated": false,
			"comment": "ACL Entry 1",
		},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckServiceVCLDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceACLEntriesConfigOneACLWithEntries(serviceName, aclName, expectedRemoteEntries, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					testAccCheckFastlyServiceACLEntriesRemoteState(&service, serviceName, aclName, expectedRemoteEntries),
					resource.TestCheckResourceAttr("fastly_service_acl_entries.entries", "entry.#", "1"),
				),
			},
			{
				Config: testAccServiceACLEntriesConfigOneACLWithEntries(serviceName, aclName, expectedRemoteEntriesAfterUpdate, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					testAccCheckFastlyServiceACLEntriesRemoteState(&service, serviceName, aclName, expectedRemoteEntriesAfterUpdate),
					resource.TestCheckResourceAttr("fastly_service_acl_entries.entries", "entry.#", "1"),
				),
			},
			{
				ResourceName:            "fastly_service_acl_entries.entries",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"manage_entries"},
			},
		},
	})
}

func TestAccFastlyServiceAclEntries_update_additional_fields(t *testing.T) {
	var service gofastly.ServiceDetail
	serviceName := fmt.Sprintf("tf-test-%s", acctest.RandString(10))
	aclName := "ACL Test Update Negated Field"

	expectedRemoteEntries := []map[string]any{
		{
			"id":      "",
			"ip":      "127.0.0.1",
			"subnet":  "24",
			"negated": false,
			"comment": "ACL Entry 1",
		},
	}

	expectedRemoteEntriesAfterUpdate := []map[string]any{
		{
			"id":      "",
			"ip":      "127.0.0.1",
			"subnet":  "20",
			"negated": true,
			"comment": "ACL Entry 1 Updated",
		},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckServiceVCLDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceACLEntriesConfigOneACLWithEntries(serviceName, aclName, expectedRemoteEntries, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					testAccCheckFastlyServiceACLEntriesRemoteState(&service, serviceName, aclName, expectedRemoteEntries),
					resource.TestCheckResourceAttr("fastly_service_acl_entries.entries", "entry.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("fastly_service_acl_entries.entries", "entry.*", map[string]string{
						"ip":      "127.0.0.1",
						"subnet":  "24",
						"negated": "false",
						"comment": "ACL Entry 1",
					}),
				),
			},
			{
				Config: testAccServiceACLEntriesConfigOneACLWithEntries(serviceName, aclName, expectedRemoteEntriesAfterUpdate, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					testAccCheckFastlyServiceACLEntriesRemoteState(&service, serviceName, aclName, expectedRemoteEntriesAfterUpdate),
					resource.TestCheckResourceAttr("fastly_service_acl_entries.entries", "entry.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("fastly_service_acl_entries.entries", "entry.*", map[string]string{
						"ip":      "127.0.0.1",
						"subnet":  "20",
						"negated": "true",
						"comment": "ACL Entry 1 Updated",
					}),
				),
			},
		},
	})
}

func TestAccFastlyServiceAclEntries_delete(t *testing.T) {
	var service gofastly.ServiceDetail
	serviceName := fmt.Sprintf("tf-test-%s", acctest.RandString(10))
	aclName := fmt.Sprintf("ACL %s", acctest.RandString(10))

	expectedRemoteEntries := []map[string]any{
		{
			"id":      "",
			"ip":      "127.0.0.1",
			"subnet":  "24",
			"negated": false,
			"comment": "ACL Entry 1",
		},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckServiceVCLDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceACLEntriesConfigOneACLWithEntries(serviceName, aclName, expectedRemoteEntries, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					testAccCheckFastlyServiceACLEntriesRemoteState(&service, serviceName, aclName, expectedRemoteEntries),
					resource.TestCheckResourceAttr("fastly_service_acl_entries.entries", "entry.#", "1"),
				),
			},
			{
				Config: testAccServiceDictionaryItemsV1ConfigOneACLNoEntries(serviceName, aclName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					resource.TestCheckNoResourceAttr("fastly_service_vcl.foo", "entry"),
				),
			},
		},
	})
}

func TestAccFastlyServiceAclEntries_process_1001_entries(t *testing.T) {
	var service gofastly.ServiceDetail

	name := fmt.Sprintf("tf-test-%s", acctest.RandString(10))
	aclName := fmt.Sprintf("acl %s", acctest.RandString(10))

	expectedBatchSize := gofastly.BatchModifyMaximumOperations + 1

	expectedRemoteEntries := make([]map[string]any, 0)

	ipPart3 := 0
	ipPart4 := 1
	for i := 0; i < expectedBatchSize; i++ {
		if ipPart4 > 254 {
			ipPart3++
			ipPart4 = 1
		}

		expectedRemoteEntries = append(expectedRemoteEntries, map[string]any{
			"id":      "",
			"ip":      fmt.Sprintf("127.0.%d.%d", ipPart3, ipPart4),
			"subnet":  "22",
			"negated": false,
			"comment": fmt.Sprintf("ACL Entry %d %d", ipPart3, ipPart4),
		})

		ipPart4++
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckServiceVCLDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceACLEntriesConfigOneACLWithEntries(name, aclName, expectedRemoteEntries, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					testAccCheckFastlyServiceACLEntriesRemoteState(&service, name, aclName, expectedRemoteEntries),
					resource.TestCheckResourceAttr("fastly_service_acl_entries.entries", "entry.#", strconv.Itoa(expectedBatchSize)),
				),
			},
		},
	})
}

func TestAccFastlyServiceAclEntries_manage_entries_false(t *testing.T) {
	var service gofastly.ServiceDetail
	serviceName := fmt.Sprintf("tf-test-%s", acctest.RandString(10))
	aclName := fmt.Sprintf("ACL %s", acctest.RandString(10))

	initialEntries := []map[string]any{
		{
			"id":      "",
			"ip":      "127.0.0.1",
			"subnet":  "24",
			"negated": false,
			"comment": "ACL Entry 1",
		},
	}

	updatedEntries := []map[string]any{
		{
			"id":      "",
			"ip":      "127.0.0.1",
			"subnet":  "24",
			"negated": false,
			"comment": "ACL Entry 1",
		},
		{
			"id":      "",
			"ip":      "127.0.0.2",
			"subnet":  "24",
			"negated": false,
			"comment": "ACL Entry 2",
		},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckServiceVCLDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceACLEntriesConfigOneACLWithEntries(serviceName, aclName, initialEntries, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					testAccCheckFastlyServiceACLEntriesRemoteState(&service, serviceName, aclName, initialEntries),
				),
			},
			{
				Config: testAccServiceACLEntriesConfigOneACLWithEntries(serviceName, aclName, updatedEntries, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					testAccCheckFastlyServiceACLEntriesRemoteState(&service, serviceName, aclName, initialEntries),
					resource.TestCheckResourceAttr("fastly_service_acl_entries.entries", "entry.#", "0"),
				),
			},
			{
				Config: testAccServiceACLEntriesConfigOneACLWithEntries(serviceName, aclName, updatedEntries, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					testAccCheckFastlyServiceACLEntriesRemoteState(&service, serviceName, aclName, updatedEntries),
					resource.TestCheckResourceAttr("fastly_service_acl_entries.entries", "entry.#", "2"),
				),
			},
		},
	})
}

func testAccCheckFastlyServiceACLEntriesRemoteState(service *gofastly.ServiceDetail, serviceName, aclName string, expectedEntries []map[string]any) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		if gofastly.ToValue(service.Name) != serviceName {
			return fmt.Errorf("bad name, expected (%s), got (%s)", serviceName, gofastly.ToValue(service.Name))
		}

		conn := testAccProvider.Meta().(*APIClient).conn
		acl, err := conn.GetACL(context.TODO(), &gofastly.GetACLInput{
			ServiceID:      gofastly.ToValue(service.ServiceID),
			ServiceVersion: gofastly.ToValue(service.ActiveVersion.Number),
			Name:           aclName,
		})
		if err != nil {
			return fmt.Errorf("error looking up ACL records for (%s), version (%v): %s", gofastly.ToValue(service.Name), gofastly.ToValue(service.ActiveVersion.Number), err)
		}

		aclEntries, err := getAllACLEntriesViaPaginator(context.TODO(), conn, &gofastly.GetACLEntriesInput{
			ServiceID: gofastly.ToValue(service.ServiceID),
			ACLID:     gofastly.ToValue(acl.ACLID),
		})
		if err != nil {
			return fmt.Errorf("error looking up ACL entry records for (%s), ACL (%s): %s", gofastly.ToValue(service.Name), gofastly.ToValue(acl.ACLID), err)
		}

		flatACLEntries := flattenACLEntries(aclEntries)
		// Clear out the id values to allow a deep equal of the other attributes set in terraform.
		for _, val := range flatACLEntries {
			val["id"] = ""
		}

		sort.Slice(flatACLEntries, func(i, j int) bool {
			return flatACLEntries[i]["ip"].(string) < flatACLEntries[j]["ip"].(string)
		})

		sort.Slice(expectedEntries, func(i, j int) bool {
			return expectedEntries[i]["ip"].(string) < expectedEntries[j]["ip"].(string)
		})

		if !reflect.DeepEqual(flatACLEntries, expectedEntries) {
			return fmt.Errorf("error matching:\nexpected: %#v\ngot: %#v", expectedEntries, flatACLEntries)
		}

		return nil
	}
}

func testAccServiceDictionaryItemsV1ConfigOneACLNoEntries(serviceName, aclName string) string {
	backendName := fmt.Sprintf("%s.aws.amazon.com", acctest.RandString(3))
	domainName := fmt.Sprintf("fastly-test.tf-%s.com", acctest.RandString(10))

	return fmt.Sprintf(`
resource "fastly_service_vcl" "foo" {
  name = "%s"
  domain {
    name    = "%s"
    comment = "tf-testing-domain"
	}
  backend {
    address = "%s"
    name    = "tf -test backend"
  }
  acl {
	name       = "%s"
  }
  force_destroy = true
}`, serviceName, domainName, backendName, aclName)
}

func testAccServiceACLEntriesConfigOneACLWithEntries(serviceName, aclName string, aclEntriesList []map[string]any, manageEntries bool) string {
	backendName := fmt.Sprintf("%s.aws.amazon.com", acctest.RandString(3))
	domainName := fmt.Sprintf("fastly-test.tf-%s.com", acctest.RandString(10))

	aclEntries := ""

	for _, val := range aclEntriesList {
		aclEntries += "entry {\n"
		aclEntries += fmt.Sprintf("ip = \"%s\"\n", val["ip"])
		aclEntries += fmt.Sprintf("subnet = \"%s\"\n", val["subnet"])
		aclEntries += fmt.Sprintf("negated = %t\n", val["negated"])
		aclEntries += fmt.Sprintf("comment = \"%s\"\n", val["comment"])
		aclEntries += "}\n"
	}

	return fmt.Sprintf(`
variable "myacl_name" {
	type = string
	default = "%s"
}

resource "fastly_service_vcl" "foo" {
	name = "%s"
	domain {
		name    = "%s"
		comment = "tf-testing-domain"
	}
	backend {
		address = "%s"
		name    = "tf-testing-backend"
	}
	acl {
		name       = var.myacl_name
	}
	force_destroy = true
}
 resource "fastly_service_acl_entries" "entries" {
	service_id = fastly_service_vcl.foo.id
	acl_id = {for s in fastly_service_vcl.foo.acl : s.name => s.acl_id}[var.myacl_name]
	manage_entries = %t
	%s
}`, aclName, serviceName, domainName, backendName, manageEntries, aclEntries)
}
