package server

import "testing"

func TestSweepRemovedNodeAlerts(t *testing.T) {
	store := newTestStore(t)
	ctx := t.Context()
	kept, err := store.CreateNode(ctx, "kept", []byte("kept-token-hash"), true)
	if err != nil {
		t.Fatal(err)
	}
	gone, err := store.CreateNode(ctx, "gone", []byte("gone-token-hash"), true)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{
		"node:" + kept.ID.String() + ":offline",
		"node:" + gone.ID.String() + ":lost",
		"node:" + gone.ID.String() + ":disk",
		"platform:backup",
	} {
		if _, err := store.db.Exec(ctx, `INSERT INTO platform_alerts (key,state,message) VALUES ($1,'alerting','x')`, key); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.DeleteNode(ctx, gone.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.sweepRemovedNodeAlerts(ctx); err != nil {
		t.Fatal(err)
	}
	rows, err := store.db.Query(ctx, `SELECT key FROM platform_alerts ORDER BY key`)
	if err != nil {
		t.Fatal(err)
	}
	var left []string
	for rows.Next() {
		var k string
		_ = rows.Scan(&k)
		left = append(left, k)
	}
	rows.Close()
	want := []string{"node:" + kept.ID.String() + ":offline", "platform:backup"}
	if len(left) != 2 || left[0] != want[0] || left[1] != want[1] {
		t.Errorf("alerts left = %v, want %v (the removed server's gone, the rest kept)", left, want)
	}
}
