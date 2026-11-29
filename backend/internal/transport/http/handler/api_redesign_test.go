package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"findus/backend/internal/domain"
)

type listResp struct {
	Items []struct {
		ID           string
		Name         string
		LocationName string                             `json:"location_name"`
		Labels       []struct{ ID, Name, Color string } `json:"labels"`
		LocationPath []struct{ ID, Name string }        `json:"location_path"`
		TemplateName string                             `json:"template_name"`
		HasPhoto     bool                               `json:"has_photo"`
	} `json:"items"`
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

func (r listResp) names() []string {
	out := []string{}
	for _, it := range r.Items {
		out = append(out, it.Name)
	}
	return out
}

// seed: Home > Shelf > Box (items a-box, b-box), Home (c-home), Garage (d-garage).
type seed struct {
	home, shelf, box, garage *domain.Location
	lblRed, lblBlue          *domain.Label
	byName                   map[string]*domain.Item
}

func seedInventory(t *testing.T, e env) seed {
	ctx := context.Background()
	inv := e.s.Inventory
	mk := func(name string, parent *domain.Location) *domain.Location {
		var pid *string
		if parent != nil {
			pid = &parent.ID
		}
		l, err := inv.CreateLocation(ctx, name, "", "", pid)
		require.NoError(t, err)
		return l
	}
	sd := seed{byName: map[string]*domain.Item{}}
	sd.home = mk("Home", nil)
	sd.shelf = mk("Shelf", sd.home)
	sd.box = mk("Box", sd.shelf)
	sd.garage = mk("Garage", nil)
	var err error
	sd.lblRed, err = inv.CreateLabel(ctx, "red", "#f00", nil)
	require.NoError(t, err)
	sd.lblBlue, err = inv.CreateLabel(ctx, "blue", "#00f", nil)
	require.NoError(t, err)
	add := func(name, tpl string, loc *domain.Location, labels ...string) {
		it, err := inv.CreateItemFromQR(ctx, "", name, "", loc.ID, domain.TemplateType(tpl), json.RawMessage(`{}`), json.RawMessage(`{}`), labels)
		require.NoError(t, err)
		sd.byName[name] = it
		time.Sleep(2 * time.Millisecond) // distinct created_at for sort tests
	}
	add("a-box", "standard", sd.box, sd.lblRed.ID)
	add("b-box", "clothing", sd.box, sd.lblBlue.ID)
	add("c-home", "standard", sd.home, sd.lblRed.ID, sd.lblBlue.ID)
	add("d-garage", "standard", sd.garage)
	p := "images/b-box.webp"
	it := sd.byName["b-box"]
	it.PhotoPath = &p
	it.UpdatedAt = time.Now().UTC()
	require.NoError(t, e.s.Items.Update(ctx, it))
	return sd
}

func getList(t *testing.T, e env, session string, q url.Values) listResp {
	w := e.do("GET", "/api/items?"+q.Encode(), "", nil, session)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var out listResp
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
	return out
}

func TestItemsListFilters(t *testing.T) {
	e := newEnv(t)
	admin := sess(e.register("owner", ""))
	sd := seedInventory(t, e)

	all := getList(t, e, admin, url.Values{})
	require.Equal(t, []string{"a-box", "b-box", "c-home", "d-garage"}, all.names())
	require.Equal(t, 4, all.Total)
	require.Equal(t, 100, all.Limit)

	// Enrichment: labels, path, template name, photo flag.
	a, b := all.Items[0], all.Items[1]
	require.Equal(t, "red", a.Labels[0].Name)
	require.Equal(t, "#f00", a.Labels[0].Color)
	require.Equal(t, "Home / Shelf / Box", a.LocationName)
	require.Len(t, a.LocationPath, 3)
	require.Equal(t, sd.home.ID, a.LocationPath[0].ID)
	require.Equal(t, sd.box.ID, a.LocationPath[2].ID)
	require.Equal(t, "Standard", a.TemplateName)
	require.False(t, a.HasPhoto)
	require.Equal(t, "Clothing", b.TemplateName)
	require.True(t, b.HasPhoto)

	// Location: exact vs recursive.
	require.Equal(t, []string{"c-home"}, getList(t, e, admin, url.Values{"location_id": {sd.home.ID}}).names())
	rec := getList(t, e, admin, url.Values{"location_id": {sd.home.ID}, "recursive": {"1"}})
	require.Equal(t, []string{"a-box", "b-box", "c-home"}, rec.names())
	require.Equal(t, 3, rec.Total)

	// Labels are OR-ed.
	require.Equal(t, []string{"a-box", "c-home"}, getList(t, e, admin, url.Values{"label": {sd.lblRed.ID}}).names())
	require.Equal(t, []string{"a-box", "b-box", "c-home"}, getList(t, e, admin, url.Values{"label": {sd.lblRed.ID, sd.lblBlue.ID}}).names())

	require.Equal(t, []string{"b-box"}, getList(t, e, admin, url.Values{"template": {"clothing"}}).names())
	require.Equal(t, []string{"b-box"}, getList(t, e, admin, url.Values{"has_photo": {"1"}}).names())
	require.Equal(t, []string{"a-box", "c-home", "d-garage"}, getList(t, e, admin, url.Values{"has_photo": {"0"}}).names())

	// Combined filters.
	require.Equal(t, []string{"a-box"}, getList(t, e, admin, url.Values{"location_id": {sd.home.ID}, "recursive": {"1"}, "label": {sd.lblRed.ID}, "has_photo": {"0"}, "template": {"standard"}, "sort": {"id"}, "order": {"asc"}}).names()[:1])

	// updated_since: whole days or RFC3339.
	old := sd.byName["d-garage"]
	old.UpdatedAt = time.Now().UTC().AddDate(0, 0, -10)
	require.NoError(t, e.s.Items.Update(context.Background(), old))
	require.Equal(t, []string{"a-box", "b-box", "c-home"}, getList(t, e, admin, url.Values{"updated_since": {"7"}}).names())
	require.Equal(t, 4, getList(t, e, admin, url.Values{"updated_since": {"30"}}).Total)
	require.Equal(t, []string{"d-garage"}, getList(t, e, admin, url.Values{"updated_since": {"2000-01-01T00:00:00Z"}, "q": {"garage"}}).names())
	require.Zero(t, getList(t, e, admin, url.Values{"updated_since": {time.Now().Add(time.Hour).UTC().Format(time.RFC3339)}}).Total)
	require.Equal(t, http.StatusBadRequest, e.do("GET", "/api/items?updated_since=yesterday", "", nil, admin).Code)

	// Full-text search matches /api/search.
	q := getList(t, e, admin, url.Values{"q": {"garage"}})
	require.Equal(t, []string{"d-garage"}, q.names())
	require.Empty(t, getList(t, e, admin, url.Values{"q": {"nomatchzzz"}}).Items)
	require.Zero(t, getList(t, e, admin, url.Values{"q": {"nomatchzzz"}}).Total)
}

func TestItemsListSortAndPaging(t *testing.T) {
	e := newEnv(t)
	admin := sess(e.register("owner", ""))
	seedInventory(t, e)

	require.Equal(t, []string{"d-garage", "c-home", "b-box", "a-box"}, getList(t, e, admin, url.Values{"order": {"desc"}}).names())
	// created: insertion order a, b, c, d.
	require.Equal(t, []string{"d-garage", "c-home", "b-box", "a-box"}, getList(t, e, admin, url.Values{"sort": {"created"}, "order": {"desc"}}).names())
	// updated: b-box was touched last (photo set).
	require.Equal(t, "b-box", getList(t, e, admin, url.Values{"sort": {"updated"}, "order": {"desc"}}).names()[0])

	p1 := getList(t, e, admin, url.Values{"limit": {"3"}})
	require.Equal(t, []string{"a-box", "b-box", "c-home"}, p1.names())
	require.Equal(t, 4, p1.Total)
	p2 := getList(t, e, admin, url.Values{"limit": {"3"}, "offset": {"3"}})
	require.Equal(t, []string{"d-garage"}, p2.names())
	require.Equal(t, 4, p2.Total)
	require.Equal(t, 500, getList(t, e, admin, url.Values{"limit": {"9999"}}).Limit)

	for _, bad := range []url.Values{{"sort": {"bogus"}}, {"order": {"up"}}, {"has_photo": {"x"}}, {"limit": {"-1"}}, {"offset": {"z"}}} {
		require.Equal(t, http.StatusBadRequest, e.do("GET", "/api/items?"+bad.Encode(), "", nil, admin).Code, bad.Encode())
	}
}

func TestItemsBulkMove(t *testing.T) {
	e := newEnv(t)
	admin := sess(e.register("owner", ""))
	sd := seedInventory(t, e)
	ctx := context.Background()
	a, c := sd.byName["a-box"], sd.byName["c-home"]

	body, _ := json.Marshal(map[string]any{"item_ids": []string{a.ID, c.ID, "ghost", a.ID}, "location_id": sd.garage.ID})
	w := e.json("POST", "/api/items/move", string(body), admin)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var res struct {
		Moved    int `json:"moved"`
		Failures []struct {
			ItemID string `json:"item_id"`
			Error  string `json:"error"`
		} `json:"failures"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	require.Equal(t, 2, res.Moved)
	require.Len(t, res.Failures, 1)
	require.Equal(t, "ghost", res.Failures[0].ItemID)
	for _, id := range []string{a.ID, c.ID} {
		got, err := e.s.Items.GetByID(ctx, id)
		require.NoError(t, err)
		require.Equal(t, sd.garage.ID, got.LocationID)
	}
	// Search denormalization follows the move.
	hits, err := e.s.Items.Search(ctx, "Garage", 20)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(hits), 3)

	// Unknown location: nothing moves.
	b := sd.byName["b-box"]
	body, _ = json.Marshal(map[string]any{"item_ids": []string{b.ID}, "location_id": "nope"})
	require.Equal(t, http.StatusBadRequest, e.json("POST", "/api/items/move", string(body), admin).Code)
	got, _ := e.s.Items.GetByID(ctx, b.ID)
	require.Equal(t, sd.box.ID, got.LocationID)

	// Empty list and missing permission.
	require.Equal(t, http.StatusBadRequest, e.json("POST", "/api/items/move", `{"item_ids":[],"location_id":"`+sd.box.ID+`"}`, admin).Code)
	e.json("POST", "/api/admin/settings/registration", `{"mode":"open"}`, admin)
	user := sess(e.register("plain", ""))
	body, _ = json.Marshal(map[string]any{"item_ids": []string{b.ID}, "location_id": sd.garage.ID})
	require.Equal(t, http.StatusForbidden, e.json("POST", "/api/items/move", string(body), user).Code)
	got, _ = e.s.Items.GetByID(ctx, b.ID)
	require.Equal(t, sd.box.ID, got.LocationID)
}

func TestCommandSearchLocations(t *testing.T) {
	e := newEnv(t)
	admin := sess(e.register("owner", ""))
	sd := seedInventory(t, e)

	w := e.do("GET", "/api/command-search?q=box", "", nil, admin)
	require.Equal(t, http.StatusOK, w.Code)
	var out struct {
		Items     []struct{ ID, Name string } `json:"items"`
		Locations []struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			Path      string `json:"path"`
			ItemCount int    `json:"item_count"`
		} `json:"locations"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
	require.NotEmpty(t, out.Items)
	require.Len(t, out.Locations, 1)
	require.Equal(t, sd.box.ID, out.Locations[0].ID)
	require.Equal(t, "Home / Shelf / Box", out.Locations[0].Path)
	require.Equal(t, 2, out.Locations[0].ItemCount)

	// LIKE wildcards in the query are literal.
	w = e.do("GET", "/api/command-search?q=%25", "", nil, admin)
	require.JSONEq(t, `{"items":[],"locations":[]}`, w.Body.String())
	w = e.do("GET", "/api/command-search?q=", "", nil, admin)
	require.JSONEq(t, `{"items":[],"locations":[]}`, w.Body.String())
}

func TestAdminInviteRevoke(t *testing.T) {
	e := newEnv(t)
	admin := sess(e.register("owner", ""))
	e.json("POST", "/api/admin/settings/registration", `{"mode":"invite"}`, admin)
	e.json("POST", "/api/admin/invites", `{"role":"user","ttl_hours":24}`, admin)
	e.json("POST", "/api/admin/invites", `{"role":"user","ttl_hours":24}`, admin)
	list, err := e.s.Invites.ListRecent(context.Background(), 5)
	require.NoError(t, err)
	require.Len(t, list, 2)
	// expire one directly so all three statuses show up.
	_, err = e.s.DB.Exec(`UPDATE invites SET expires_at = '2000-01-01T00:00:00Z' WHERE id = ?`, list[1].ID)
	require.NoError(t, err)

	status := func() map[string]string {
		w := e.do("GET", "/api/admin/users", "", nil, admin)
		require.Equal(t, http.StatusOK, w.Code)
		var out struct {
			Invites []struct {
				ID     string
				Token  string
				Status string `json:"status"`
			} `json:"invites"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
		m := map[string]string{}
		for _, inv := range out.Invites {
			require.NotEmpty(t, inv.Token)
			m[inv.ID] = inv.Status
		}
		return m
	}
	require.Equal(t, map[string]string{list[0].ID: "open", list[1].ID: "expired"}, status())

	w := e.json("POST", "/api/admin/invites/"+list[0].ID+"/revoke", "", admin)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, "revoked", status()[list[0].ID])
	// The revoked link no longer registers anyone.
	require.Equal(t, http.StatusForbidden, e.register("late", list[0].Token).Code)

	require.Equal(t, http.StatusConflict, e.json("POST", "/api/admin/invites/"+list[0].ID+"/revoke", "", admin).Code)
	require.Equal(t, http.StatusNotFound, e.json("POST", "/api/admin/invites/nope/revoke", "", admin).Code)

	// A used invite reports "used" and cannot be revoked; non-admins are refused.
	e.json("POST", "/api/admin/invites", `{"role":"user","ttl_hours":24}`, admin)
	var id, token string
	openInvite := `SELECT id, token FROM invites WHERE used_at IS NULL AND revoked_at IS NULL AND expires_at > '2020'`
	require.NoError(t, e.s.DB.QueryRow(openInvite).Scan(&id, &token))
	require.Equal(t, http.StatusOK, e.register("joiner", token).Code)
	require.Equal(t, "used", status()[id])
	require.Equal(t, http.StatusConflict, e.json("POST", "/api/admin/invites/"+id+"/revoke", "", admin).Code)
	joiner := sess(e.json("POST", "/api/auth/login", `{"username":"joiner","password":"password1234"}`, ""))
	require.Equal(t, http.StatusForbidden, e.json("POST", "/api/admin/invites/"+id+"/revoke", "", joiner).Code)
}

func TestInviteLookupAndGroups(t *testing.T) {
	e := newEnv(t)
	admin := sess(e.register("owner", ""))
	e.json("POST", "/api/admin/settings/registration", `{"mode":"invite"}`, admin)
	w := e.json("POST", "/api/admin/groups", `{"name":"Helpers","permissions":["items.write"]}`, admin)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var g struct{ ID string }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &g))

	// Unknown groups are refused.
	require.Equal(t, http.StatusBadRequest, e.json("POST", "/api/admin/invites", `{"role":"user","ttl_hours":24,"group_ids":["nope"]}`, admin).Code)
	require.Equal(t, http.StatusOK, e.json("POST", "/api/admin/invites", `{"role":"user","ttl_hours":24,"group_ids":["`+g.ID+`"]}`, admin).Code)
	var token string
	require.NoError(t, e.s.DB.QueryRow(`SELECT token FROM invites`).Scan(&token))

	// Public lookup: no session needed.
	var info struct {
		Valid     bool   `json:"valid"`
		Inviter   string `json:"inviter"`
		Role      string `json:"role"`
		ExpiresAt string `json:"expires_at"`
	}
	w = e.do("GET", "/api/auth/invite?token="+token, "", nil, "")
	require.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &info))
	require.True(t, info.Valid)
	require.Equal(t, "owner", info.Inviter)
	require.Equal(t, "user", info.Role)
	require.NotEmpty(t, info.ExpiresAt)
	w = e.do("GET", "/api/auth/invite?token=bogus", "", nil, "")
	require.JSONEq(t, `{"valid":false}`, w.Body.String())

	// Using the invite applies its groups and invalidates the lookup.
	require.Equal(t, http.StatusOK, e.register("joiner", token).Code)
	u, err := e.s.Users.GetByUsername(context.Background(), "joiner")
	require.NoError(t, err)
	gs, err := e.s.Groups.ListGroupsForUser(context.Background(), u.ID)
	require.NoError(t, err)
	require.Len(t, gs, 1)
	require.Equal(t, g.ID, gs[0].ID)
	require.JSONEq(t, `{"valid":false}`, e.do("GET", "/api/auth/invite?token="+token, "", nil, "").Body.String())
}

func TestAdminUserDelete(t *testing.T) {
	e := newEnv(t)
	admin := sess(e.register("owner", ""))
	e.json("POST", "/api/admin/settings/registration", `{"mode":"open"}`, admin)
	member := e.register("member", "")
	require.Equal(t, http.StatusOK, member.Code)
	ctx := context.Background()
	owner, _ := e.s.Users.GetByUsername(ctx, "owner")
	m, _ := e.s.Users.GetByUsername(ctx, "member")

	// Not for yourself, not for non-admins, not for unknown ids.
	require.Equal(t, http.StatusConflict, e.json("POST", "/api/admin/users/"+owner.ID+"/delete", "", admin).Code)
	require.Equal(t, http.StatusForbidden, e.json("POST", "/api/admin/users/"+owner.ID+"/delete", "", sess(member)).Code)
	require.Equal(t, http.StatusNotFound, e.json("POST", "/api/admin/users/nope/delete", "", admin).Code)

	// Last admin: promote the member, then a second admin may delete the first but not the remaining one.
	require.Equal(t, http.StatusOK, e.json("POST", "/api/admin/users/"+m.ID+"/role", `{"role":"admin"}`, admin).Code)
	mAdmin := e.json("POST", "/api/auth/login", `{"username":"member","password":"password1234"}`, "")
	require.Equal(t, http.StatusOK, mAdmin.Code, mAdmin.Body.String())
	require.Equal(t, http.StatusOK, e.json("POST", "/api/admin/users/"+owner.ID+"/delete", "", sess(mAdmin)).Code)
	require.NotEqual(t, http.StatusOK, e.do("GET", "/api/me", "", nil, admin).Code) // the old session is dead
	require.Equal(t, http.StatusConflict, e.json("POST", "/api/admin/users/"+m.ID+"/delete", "", sess(mAdmin)).Code)
}

func TestItemCounts(t *testing.T) {
	e := newEnv(t)
	admin := sess(e.register("owner", ""))
	sd := seedInventory(t, e)

	var tree struct {
		Tree []struct {
			ID                 string
			ItemCount          int64 `json:"item_count"`
			ItemCountRecursive int64 `json:"item_count_recursive"`
			Children           []struct {
				ItemCount          int64 `json:"item_count"`
				ItemCountRecursive int64 `json:"item_count_recursive"`
			} `json:"children"`
		} `json:"tree"`
	}
	w := e.do("GET", "/api/locations", "", nil, admin)
	require.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &tree))
	byID := map[string]int{}
	for i, n := range tree.Tree {
		byID[n.ID] = i
	}
	g, h := tree.Tree[byID[sd.garage.ID]], tree.Tree[byID[sd.home.ID]]
	require.Equal(t, int64(1), g.ItemCount)
	require.Equal(t, int64(1), h.ItemCount)
	require.Equal(t, int64(3), h.ItemCountRecursive)
	require.Equal(t, int64(0), h.Children[0].ItemCount) // Shelf
	require.Equal(t, int64(2), h.Children[0].ItemCountRecursive)

	var labels struct {
		Rows []struct {
			Label     struct{ Name string }
			ItemCount int64 `json:"item_count"`
		} `json:"label_rows"`
	}
	w = e.do("GET", "/api/labels", "", nil, admin)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &labels))
	got := map[string]int64{}
	for _, r := range labels.Rows {
		got[r.Label.Name] = r.ItemCount
	}
	require.Equal(t, int64(2), got["red"])
	require.Equal(t, int64(2), got["blue"])

	var home struct {
		Locs []struct {
			Location         struct{ ID string }
			SubLocationCount int64 `json:"sub_location_count"`
			ItemCount        int64 `json:"item_count"`
		} `json:"home_locations"`
	}
	w = e.do("GET", "/api/home", "", nil, admin)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &home))
	for _, l := range home.Locs {
		if l.Location.ID == sd.home.ID {
			require.Equal(t, int64(3), l.ItemCount)
			require.Equal(t, int64(1), l.SubLocationCount)
		}
	}
}

func TestLocationIconAPI(t *testing.T) {
	e := newEnv(t)
	admin := sess(e.register("owner", ""))
	js := "application/json"

	w := e.do("POST", "/api/locations", js, []byte(`{"name":"Bad","icon":"rocket"}`), admin)
	require.Equal(t, http.StatusBadRequest, w.Code)

	w = e.do("POST", "/api/locations", js, []byte(`{"name":"Wohnzimmer","icon":"sofa"}`), admin)
	require.Equal(t, http.StatusOK, w.Code)
	var created struct{ ID string }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))

	w = e.do("GET", "/api/locations/"+created.ID, "", nil, admin)
	require.Contains(t, w.Body.String(), `"Icon":"sofa"`)
	w = e.do("GET", "/api/locations", "", nil, admin)
	require.Contains(t, w.Body.String(), `"Icon":"sofa"`)
	w = e.do("GET", "/api/command-search?q=Wohn", "", nil, admin)
	require.Contains(t, w.Body.String(), `"icon":"sofa"`)

	w = e.do("POST", "/api/locations/"+created.ID, js, []byte(`{"name":"Wohnzimmer","icon":"bed"}`), admin)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	w = e.do("GET", "/api/locations/"+created.ID, "", nil, admin)
	require.Contains(t, w.Body.String(), `"Icon":"bed"`)
}

func TestLocationUpdateKeepsIconWhenOmitted(t *testing.T) {
	e := newEnv(t)
	admin := sess(e.register("owner", ""))
	ctx := context.Background()
	l, err := e.s.Inventory.CreateLocation(ctx, "Cellar", "", "cellar", nil)
	require.NoError(t, err)

	w := e.do("POST", "/api/locations/"+l.ID, "application/json", []byte(`{"name":"Basement"}`), admin)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	got, err := e.s.Locs.GetByID(ctx, l.ID)
	require.NoError(t, err)
	require.Equal(t, "Basement", got.Name)
	require.Equal(t, "cellar", got.Icon)

	w = e.do("POST", "/api/locations/"+l.ID, "application/json", []byte(`{"name":"Basement","icon":""}`), admin)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	got, _ = e.s.Locs.GetByID(ctx, l.ID)
	require.Equal(t, "", got.Icon)
}

// The edit form sends template fields as named fields; they must be stored, not dropped.
func TestItemUpdateKeepsTemplateFields(t *testing.T) {
	e := newEnv(t)
	admin := sess(e.register("owner", ""))
	ctx := context.Background()
	loc, err := e.s.Inventory.CreateLocation(ctx, "Closet", "", "", nil)
	require.NoError(t, err)
	it, err := e.s.Inventory.CreateItemFromQR(ctx, "", "Coat", "", loc.ID, "clothing", json.RawMessage(`{}`), json.RawMessage(`{"season":"winter","size":"M"}`), nil)
	require.NoError(t, err)

	post := func(fields [][2]string) {
		var b bytes.Buffer
		mw := multipart.NewWriter(&b)
		for _, kv := range append([][2]string{{"name", "Coat"}, {"location_id", loc.ID}, {"template_type", "clothing"}}, fields...) {
			require.NoError(t, mw.WriteField(kv[0], kv[1]))
		}
		require.NoError(t, mw.Close())
		w := e.do("POST", "/api/items/"+it.ID, mw.FormDataContentType(), b.Bytes(), admin)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	}
	stored := func() map[string]string {
		got, err := e.s.Items.GetByID(ctx, it.ID)
		require.NoError(t, err)
		m := map[string]string{}
		require.NoError(t, json.Unmarshal(got.AdditionalData, &m))
		return m
	}

	post([][2]string{{"season", "summer"}, {"size", "L"}, {"add_k", "color"}, {"add_v", "red"}})
	require.Equal(t, map[string]string{"season": "summer", "size": "L", "color": "red"}, stored())

	// Label picker style: everything as add_k/add_v pairs, no named template fields.
	post([][2]string{{"add_k", "season"}, {"add_v", "summer"}, {"add_k", "size"}, {"add_v", "L"}})
	require.Equal(t, map[string]string{"season": "summer", "size": "L"}, stored())
}
