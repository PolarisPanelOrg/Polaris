package panel

import (
	"slices"
	"sort"
	"testing"

	"github.com/cuijianzhuang/polaris/internal/model"
	"github.com/cuijianzhuang/polaris/internal/store"
)

// TestGroupLevelGateNullLevels reproduces the production shape: nodes
// and groups created before the level column existed carry NULL
// levels. NULL must behave as 0 — before the fix, the hard gate's
// comparisons against NULL were never true and every explicitly
// granted node vanished for every user.
func TestGroupLevelGateNullLevels(t *testing.T) {
	s, _, _ := newAdminClient(t)
	s.st.DB.Create(&store.Node{ID: "nn", Name: "nn", Address: "203.0.113.9"})
	s.st.DB.Create(&store.Inbound{ID: "in-nn", NodeID: "nn", Tag: "t-nn", Core: model.CoreXray, Port: 21001, Enabled: true})
	s.st.DB.Create(&store.Group{ID: "gn", Name: "gn"})
	s.st.DB.Create(&store.GroupInbound{GroupID: "gn", InboundID: "in-nn"})
	s.st.DB.Create(&store.User{ID: "un", Username: "un", UUID: "un", Status: "active", SubToken: "un"})
	s.st.DB.Create(&store.UserGroup{UserID: "un", GroupID: "gn"})
	// The pre-level-era rows: levels never written.
	s.st.DB.Exec("UPDATE nodes SET level = NULL WHERE id = 'nn'")
	s.st.DB.Exec("UPDATE groups SET level = NULL WHERE id = 'gn'")
	var ids []string
	s.st.DB.Raw("SELECT DISTINCT inbound_id FROM ("+store.GrantsSQL+") g WHERE user_id = ?", "un").Scan(&ids)
	sort.Strings(ids)
	if !slices.Equal(ids, []string{"in-nn"}) {
		t.Fatalf("NULL-level node/group reaches %v, want [in-nn]", ids)
	}
	// A NULL group level must not satisfy a real node level either.
	s.st.DB.Exec("UPDATE nodes SET level = 5 WHERE id = 'nn'")
	ids = nil
	s.st.DB.Raw("SELECT DISTINCT inbound_id FROM ("+store.GrantsSQL+") g WHERE user_id = ?", "un").Scan(&ids)
	if len(ids) != 0 {
		t.Fatalf("level-5 node reached via NULL-level group: %v", ids)
	}
}
