package lemlist_test

import (
	"errors"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-lemlist"
)

func client() *lemlist.Client {
	cfg := lemlist.DefaultConfig()
	cfg.APIKey = "key"
	return lemlist.WithConfig(cfg)
}

func TestCallsTheAPI(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{lemlist.New()}})
	http := httpclienttest.New(app).
		Respond("*/activities*", httpclienttest.JSON([]any{map[string]any{"type": "emailsSent"}})).
		Respond("*", httpclienttest.JSON(map[string]any{"_id": "lea_1"}))
	ctx := app.Context()
	c := client()

	if lead, err := c.AddLead(ctx, "cam_1", "ann+x@acme.com", lemlist.Lead{FirstName: "Ann"}); err != nil || lead["_id"] != "lea_1" {
		t.Fatalf("lead = %v, %v", lead, err)
	}
	if rows, err := c.Activities(ctx, "cam_1", "", lemlist.Page{Limit: 5}); err != nil || len(rows) != 1 {
		t.Fatalf("activities = %v, %v", rows, err)
	}
	if _, err := c.CampaignStats(ctx, "cam_1"); err != nil {
		t.Fatal(err)
	}

	sent := http.Sent()
	if sent[0].URL != "https://api.lemlist.com/api/campaigns/cam_1/leads/ann%2Bx%40acme.com" ||
		!sent[0].HasHeader("Authorization", "Basic OmtleQ==") {
		t.Errorf("sent[0] = %s %v", sent[0].URL, sent[0].Header)
	}
	if body, _ := sent[0].JSON[map[string]any](); !reflect.DeepEqual(body, map[string]any{"firstName": "Ann"}) {
		t.Errorf("body = %v", body)
	}
	if sent[1].URL != "https://api.lemlist.com/api/activities?campaignId=cam_1&limit=5" {
		t.Errorf("sent[1] = %s", sent[1].URL)
	}
	if sent[2].URL != "https://api.lemlist.com/api/campaigns/cam_1/stats" {
		t.Errorf("sent[2] = %s", sent[2].URL)
	}
}

func TestReportsErrors(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{})
	httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{"message": "Campaign not found"}).WithStatus(404))

	_, err := client().Campaign(app.Context(), "nope")
	var api *lemlist.APIError
	if !errors.As(err, &api) || api.Status != 404 || api.Message != "Campaign not found" {
		t.Errorf("err = %v", err)
	}
}
